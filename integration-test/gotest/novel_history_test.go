// Novel history tests: every change to a novel is recorded as a revision and
// can be restored; AI marks are cleared by the author. Changes made through
// MCP are tested in mcp_test.go. They belong to the `novel` area, so
// scripts/novel.sh runs them too.
package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
	"time"
)

type revisionActor struct {
	Kind      string `json:"kind"`
	TokenID   string `json:"tokenId"`
	TokenName string `json:"tokenName"`
}

type revision struct {
	ID        string          `json:"id"`
	NovelID   string          `json:"novelId"`
	Seq       int64           `json:"seq"`
	Target    string          `json:"target"`
	TargetID  string          `json:"targetId"`
	Action    string          `json:"action"`
	Actor     revisionActor   `json:"actor"`
	SessionID string          `json:"sessionId"`
	Summary   string          `json:"summary"`
	CreatedAt string          `json:"createdAt"`
	UpdatedAt string          `json:"updatedAt"`
	Before    json.RawMessage `json:"before"`
	After     json.RawMessage `json:"after"`
}

type revisionPage struct {
	Items     []revision `json:"items"`
	LatestSeq int64      `json:"latestSeq"`
	HasMore   bool       `json:"hasMore"`
}

func revisionsPath(novelID string) string { return "/api/me/novels/" + novelID + "/revisions" }

// listRevisions lists with a raw query string such as "actor=ai&limit=5".
func listRevisions(t *testing.T, token, novelID, query string) revisionPage {
	t.Helper()
	path := revisionsPath(novelID)
	if query != "" {
		path += "?" + query
	}
	r := Do(t, http.MethodGet, path, token, nil)
	Expect(t, r, http.StatusOK, "")
	var p revisionPage
	r.JSON(t, &p)
	return p
}

func getRevision(t *testing.T, token, novelID, id string) revision {
	t.Helper()
	r := Do(t, http.MethodGet, revisionsPath(novelID)+"/"+id, token, nil)
	Expect(t, r, http.StatusOK, "")
	var rev revision
	r.JSON(t, &rev)
	return rev
}

func restoreRevision(t *testing.T, token, novelID, id string) *Response {
	t.Helper()
	return Do(t, http.MethodPost, revisionsPath(novelID)+"/"+id+"/restore", token, map[string]any{})
}

// findRevision is the newest revision of target/targetID with the action.
func findRevision(t *testing.T, page revisionPage, target, targetID, action string) revision {
	t.Helper()
	for _, r := range page.Items {
		if r.Target == target && r.TargetID == targetID && r.Action == action {
			return r
		}
	}
	t.Fatalf("no %s %s of %s %s in %+v", action, target, target, targetID, page.Items)
	return revision{}
}

func TestNovelHistoryRecordsEveryChange(t *testing.T) {
	author := newAuthor(t, "historian")
	nv := createNovel(t, author.Token, "history")

	n := createNote(t, author.Token, nv.ID, "idea", "v1")
	c := createCharacter(t, author.Token, nv.ID, "林月")
	Expect(t, putOutline(t, author.Token, nv.ID, 0, []outlineNode{{ID: "e1", Kind: "event", Title: "開場", CharacterIDs: []string{}}}, nil), http.StatusOK, "")
	info := novelInput("history 2")
	Expect(t, Do(t, http.MethodPut, "/api/me/novels/"+nv.ID, author.Token, info), http.StatusOK, "")

	page := listRevisions(t, author.Token, nv.ID, "")
	if page.LatestSeq == 0 || len(page.Items) < 4 {
		t.Fatalf("history %+v", page)
	}
	for i := 1; i < len(page.Items); i++ {
		if page.Items[i-1].Seq <= page.Items[i].Seq {
			t.Fatalf("not newest first: %d then %d", page.Items[i-1].Seq, page.Items[i].Seq)
		}
	}
	for _, r := range page.Items {
		if r.Actor.Kind != "author" || r.Actor.TokenID != "" || r.SessionID != "" || r.NovelID != nv.ID {
			t.Fatalf("author revision %+v", r)
		}
	}
	created := findRevision(t, page, "note", n.ID, "create")
	if created.Summary != "idea" {
		t.Fatalf("note revision summary %q", created.Summary)
	}
	findRevision(t, page, "character", c.ID, "create")
	findRevision(t, page, "outline", nv.ID, "update")
	findRevision(t, page, "novel", nv.ID, "update")

	// before / after are the item as the API shows it
	full := getRevision(t, author.Token, nv.ID, created.ID)
	var after note
	if err := json.Unmarshal(full.After, &after); err != nil || after.Content != "v1" || len(full.Before) != 0 && string(full.Before) != "null" {
		t.Fatalf("create revision before %s after %s", full.Before, full.After)
	}
}

func TestNovelHistoryMergesQuickAuthorSaves(t *testing.T) {
	author := newAuthor(t, "autosaver")
	nv := createNovel(t, author.Token, "autosave")
	n := createNote(t, author.Token, nv.ID, "draft", "a")

	// autosave: three saves in a row become one revision
	cur := n
	for _, content := range []string{"ab", "abc", "abcd"} {
		r := updateNote(t, author.Token, cur, "draft", content, false)
		Expect(t, r, http.StatusOK, "")
		r.JSON(t, &cur)
		time.Sleep(20 * time.Millisecond)
	}
	page := listRevisions(t, author.Token, nv.ID, "")
	updates := 0
	var merged revision
	for _, r := range page.Items {
		if r.Target == "note" && r.Action == "update" {
			updates++
			merged = r
		}
	}
	if updates != 1 {
		t.Fatalf("%d update revisions, want the autosaves merged into 1", updates)
	}
	if merged.UpdatedAt <= merged.CreatedAt {
		t.Fatalf("merged revision %s..%s", merged.CreatedAt, merged.UpdatedAt)
	}
	full := getRevision(t, author.Token, nv.ID, merged.ID)
	var before, after note
	_ = json.Unmarshal(full.Before, &before)
	_ = json.Unmarshal(full.After, &after)
	if before.Content != "a" || after.Content != "abcd" {
		t.Fatalf("merged revision %q -> %q, want a -> abcd", before.Content, after.Content)
	}

	// another item in between starts a new revision
	createCharacter(t, author.Token, nv.ID, "x")
	Expect(t, updateNote(t, author.Token, cur, "draft", "abcde", false), http.StatusOK, "")
	updates = 0
	for _, r := range listRevisions(t, author.Token, nv.ID, "").Items {
		if r.Target == "note" && r.Action == "update" {
			updates++
		}
	}
	if updates != 2 {
		t.Fatalf("%d note update revisions, want 2", updates)
	}
}

func TestNovelHistoryRestoresNotesAndCharacters(t *testing.T) {
	author := newAuthor(t, "restorer")
	nv := createNovel(t, author.Token, "restore")

	// a note changed and then deleted comes back with its id
	n := createNote(t, author.Token, nv.ID, "keep me", "original")
	Expect(t, Do(t, http.MethodDelete, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNoContent, "")
	del := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "note", n.ID, "delete")
	r := restoreRevision(t, author.Token, nv.ID, del.ID)
	Expect(t, r, http.StatusOK, "")
	var restored revision
	r.JSON(t, &restored)
	if restored.Action != "restore" || restored.Actor.Kind != "author" || restored.TargetID != n.ID || restored.Seq <= del.Seq {
		t.Fatalf("restore revision %+v", restored)
	}
	r = Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var back note
	r.JSON(t, &back)
	if back.Content != "original" || back.Title != "keep me" {
		t.Fatalf("restored note %+v", back)
	}

	// undoing the creation of a character deletes it (and cleans the outline)
	c := createCharacter(t, author.Token, nv.ID, "temporary")
	Expect(t, putOutline(t, author.Token, nv.ID, 0, []outlineNode{{ID: "c1", Kind: "character", CharacterID: c.ID}}, nil), http.StatusOK, "")
	create := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "character", c.ID, "create")
	Expect(t, restoreRevision(t, author.Token, nv.ID, create.ID), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/me/novels/"+nv.ID+"/characters", author.Token, nil), http.StatusOK, "")
	if o := getOutline(t, author.Token, nv.ID); len(o.Nodes) != 0 {
		t.Fatalf("outline still has the removed character's node: %+v", o.Nodes)
	}

	// a character update is undone field by field
	c2 := createCharacter(t, author.Token, nv.ID, "白狐")
	in := characterInput("白狐")
	in["personality"] = "冷靜"
	Expect(t, Do(t, http.MethodPut, "/api/me/novels/"+nv.ID+"/characters/"+c2.ID, author.Token, in), http.StatusOK, "")
	upd := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "character", c2.ID, "update")
	Expect(t, restoreRevision(t, author.Token, nv.ID, upd.ID), http.StatusOK, "")
	r = Do(t, http.MethodGet, "/api/me/novels/"+nv.ID+"/characters", author.Token, nil)
	var chars []map[string]any
	r.JSON(t, &chars)
	for _, ch := range chars {
		if ch["id"] == c2.ID && ch["personality"] != "" {
			t.Fatalf("character not restored: %v", ch)
		}
	}
}

func TestNovelHistoryRestoresAnOutlineSaveAcrossAnotherChange(t *testing.T) {
	author := newAuthor(t, "outlinerestore2")
	nv := createNovel(t, author.Token, "outline restore 2")
	hero := createCharacter(t, author.Token, nv.ID, "hero")
	gone := createCharacter(t, author.Token, nv.ID, "gone")

	nodes := []outlineNode{
		{ID: "e1", Kind: "event", Title: "start", CharacterIDs: []string{hero.ID, gone.ID}},
		{ID: "e2", Kind: "event", Title: "end", CharacterIDs: []string{}},
		{ID: "ch", Kind: "character", CharacterID: gone.ID},
	}
	edges := []outlineEdge{
		{ID: "t1", Source: "e1", Target: "e2", Kind: "timeline"},
		{ID: "g1", Source: "e1", Target: "e2", Kind: "character", CharacterID: gone.ID},
		{ID: "r1", Source: "ch", Target: "e1", Kind: "relation"},
	}
	Expect(t, putOutline(t, author.Token, nv.ID, 0, nodes, edges), http.StatusOK, "")
	// a note in between keeps the next outline save a revision of its own
	createNote(t, author.Token, nv.ID, "between", "")
	Expect(t, putOutline(t, author.Token, nv.ID, 1, nil, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID+"/characters/"+gone.ID, author.Token, nil), http.StatusNoContent, "")

	clearing := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "outline", nv.ID, "update")
	full := getRevision(t, author.Token, nv.ID, clearing.ID)
	var before outline
	if err := json.Unmarshal(full.Before, &before); err != nil || len(before.Nodes) != 3 {
		t.Fatalf("clearing revision before %s", full.Before)
	}
	Expect(t, restoreRevision(t, author.Token, nv.ID, clearing.ID), http.StatusOK, "")

	o := getOutline(t, author.Token, nv.ID)
	if len(o.Nodes) != 2 || len(o.Edges) != 1 || o.Edges[0].ID != "t1" {
		t.Fatalf("restored outline %+v, want e1, e2 and the timeline only", o)
	}
	for _, n := range o.Nodes {
		if n.ID == "e1" && (len(n.CharacterIDs) != 1 || n.CharacterIDs[0] != hero.ID) {
			t.Fatalf("e1 characters %v, want only the hero", n.CharacterIDs)
		}
	}
}

func TestNovelHistoryPagingAndFilters(t *testing.T) {
	author := newAuthor(t, "pager")
	nv := createNovel(t, author.Token, "paging")
	for i := range 7 {
		createCharacter(t, author.Token, nv.ID, fmt.Sprintf("c%d", i))
	}
	first := listRevisions(t, author.Token, nv.ID, "limit=3")
	if len(first.Items) != 3 || !first.HasMore {
		t.Fatalf("first page %+v", first)
	}
	second := listRevisions(t, author.Token, nv.ID, fmt.Sprintf("limit=3&before=%d", first.Items[2].Seq))
	if len(second.Items) != 3 || second.Items[0].Seq >= first.Items[2].Seq {
		t.Fatalf("second page %+v", second)
	}
	if second.LatestSeq != first.LatestSeq {
		t.Fatalf("latestSeq changed: %d vs %d", second.LatestSeq, first.LatestSeq)
	}
	// polling: nothing new after the latest seq
	if p := listRevisions(t, author.Token, nv.ID, fmt.Sprintf("after=%d", first.LatestSeq)); len(p.Items) != 0 {
		t.Fatalf("after latestSeq: %+v", p.Items)
	}
	createNote(t, author.Token, nv.ID, "new", "")
	if p := listRevisions(t, author.Token, nv.ID, fmt.Sprintf("after=%d", first.LatestSeq)); len(p.Items) != 1 || p.LatestSeq <= first.LatestSeq {
		t.Fatalf("after latestSeq once more: %+v", p)
	}
	if p := listRevisions(t, author.Token, nv.ID, "actor=ai"); len(p.Items) != 0 || p.LatestSeq == 0 {
		t.Fatalf("actor=ai on an author-only novel: %+v", p)
	}

	for _, q := range []string{"limit=0", "limit=101", "actor=robot", "after=-1", "before=x"} {
		Expect(t, Do(t, http.MethodGet, revisionsPath(nv.ID)+"?"+q, author.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
	Expect(t, Do(t, http.MethodGet, revisionsPath(nv.ID)+"/nope", author.Token, nil), http.StatusNotFound, "REVISION_NOT_FOUND")
	Expect(t, restoreRevision(t, author.Token, nv.ID, "nope"), http.StatusNotFound, "REVISION_NOT_FOUND")
}

func TestNovelHistoryIsPrivate(t *testing.T) {
	owner := newAuthor(t, "histowner")
	other := newAuthor(t, "histother")
	reader := Register(t, UniqueName("histreader"), "password")
	nv := createNovel(t, owner.Token, "private history")
	createNote(t, owner.Token, nv.ID, "x", "")
	rev := listRevisions(t, owner.Token, nv.ID, "").Items[0]

	for _, req := range []struct{ method, path string }{
		{http.MethodGet, revisionsPath(nv.ID)},
		{http.MethodGet, revisionsPath(nv.ID) + "/" + rev.ID},
		{http.MethodPost, revisionsPath(nv.ID) + "/" + rev.ID + "/restore"},
		{http.MethodPost, revisionsPath(nv.ID) + "/undo-session"},
		{http.MethodPost, "/api/me/novels/" + nv.ID + "/ai-review"},
	} {
		body := map[string]any{"sessionId": "x"}
		Expect(t, Do(t, req.method, req.path, other.Token, body), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, req.method, req.path, reader.Token, body), http.StatusForbidden, "NOT_AUTHOR")
	}
}

func TestNovelHistoryGoesWithTheNovel(t *testing.T) {
	author := newAuthor(t, "histdelete")
	nv := createNovel(t, author.Token, "doomed")
	createNote(t, author.Token, nv.ID, "x", "")
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, revisionsPath(nv.ID), author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelAiReviewValidation(t *testing.T) {
	author := newAuthor(t, "reviewval")
	nv := createNovel(t, author.Token, "review")
	path := "/api/me/novels/" + nv.ID + "/ai-review"
	Expect(t, Do(t, http.MethodPost, path, author.Token, map[string]any{}), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPost, path, author.Token, map[string]any{"target": "novel"}), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPost, path, author.Token, map[string]any{"target": "note"}), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, Do(t, http.MethodPost, path, author.Token, map[string]any{"target": "paragraph", "targetId": "x"}), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, Do(t, http.MethodPost, revisionsPath(nv.ID)+"/undo-session", author.Token, map[string]any{"sessionId": "none"}), http.StatusNotFound, "REVISION_NOT_FOUND")
	Expect(t, Do(t, http.MethodPost, revisionsPath(nv.ID)+"/undo-session", author.Token, map[string]any{}), http.StatusBadRequest, "INVALID_REQUEST")
}
