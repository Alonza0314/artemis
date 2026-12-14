// Novel notes tests: the 隨筆 notes of a novel (free-form Markdown). They
// belong to the `novel` area, so scripts/novel.sh runs them too.
package integrationtest

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

type noteSummary struct {
	ID        string `json:"id"`
	NovelID   string `json:"novelId"`
	Title     string `json:"title"`
	Excerpt   string `json:"excerpt"`
	Pinned    bool   `json:"pinned"`
	AIPending bool   `json:"aiPending"`
	Version   int    `json:"version"`
	UpdatedAt string `json:"updatedAt"`
}

type note struct {
	ID        string `json:"id"`
	NovelID   string `json:"novelId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Pinned    bool   `json:"pinned"`
	AIPending bool   `json:"aiPending"`
	Version   int    `json:"version"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
}

func notesPath(novelID string) string { return "/api/me/novels/" + novelID + "/notes" }

func createNote(t *testing.T, token, novelID, title, content string) note {
	t.Helper()
	r := Do(t, http.MethodPost, notesPath(novelID), token, map[string]string{"title": title, "content": content})
	Expect(t, r, http.StatusCreated, "")
	var n note
	r.JSON(t, &n)
	return n
}

func updateNote(t *testing.T, token string, n note, title, content string, pinned bool) *Response {
	t.Helper()
	return Do(t, http.MethodPut, notesPath(n.NovelID)+"/"+n.ID, token, map[string]any{
		"version": n.Version, "title": title, "content": content, "pinned": pinned,
	})
}

func listNotes(t *testing.T, token, novelID string) []noteSummary {
	t.Helper()
	r := Do(t, http.MethodGet, notesPath(novelID), token, nil)
	Expect(t, r, http.StatusOK, "")
	var list []noteSummary
	r.JSON(t, &list)
	return list
}

func TestNovelNotesCreateReadUpdateDelete(t *testing.T) {
	author := newAuthor(t, "jotter")
	nv := createNovel(t, author.Token, "notes book")

	if list := listNotes(t, author.Token, nv.ID); list == nil || len(list) != 0 {
		t.Fatalf("new novel has notes: %v", list)
	}

	content := "  # 靈感\n\n- 主角其實是**月亮**的孩子\n- [ ] 決定結局\n  "
	n := createNote(t, author.Token, nv.ID, "  第一個想法  ", content)
	if n.Title != "第一個想法" || n.Content != content || n.Version != 1 || n.Pinned || n.NovelID != nv.ID {
		t.Fatalf("created %+v (content must be kept exactly, title trimmed)", n)
	}

	r := Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got note
	r.JSON(t, &got)
	if got.Content != content {
		t.Fatalf("content changed: %q", got.Content)
	}

	r = updateNote(t, author.Token, n, "改過的標題", "新的內容", true)
	Expect(t, r, http.StatusOK, "")
	var updated note
	r.JSON(t, &updated)
	if updated.Version != 2 || updated.Title != "改過的標題" || !updated.Pinned || updated.CreatedAt != n.CreatedAt {
		t.Fatalf("updated %+v", updated)
	}

	// an empty title is fine
	Expect(t, updateNote(t, author.Token, updated, "", "沒有標題的隨筆", false), http.StatusOK, "")

	Expect(t, Do(t, http.MethodDelete, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNotFound, "NOTE_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNotFound, "NOTE_NOT_FOUND")
}

func TestNovelNotesListOrderAndExcerpt(t *testing.T) {
	author := newAuthor(t, "sorter")
	nv := createNovel(t, author.Token, "order")

	old := createNote(t, author.Token, nv.ID, "old", "舊的")
	pinned := createNote(t, author.Token, nv.ID, "pinned", "釘選")
	recent := createNote(t, author.Token, nv.ID, "recent", strings.Repeat("字", 200)+"\n\n  第二段   有   空白")
	Expect(t, updateNote(t, author.Token, pinned, "pinned", "釘選", true), http.StatusOK, "")
	// touching `recent` makes it the most recently updated unpinned note
	r := updateNote(t, author.Token, recent, "recent", "第一行\n\n第二行    多個   空白\t\tTab", false)
	Expect(t, r, http.StatusOK, "")

	list := listNotes(t, author.Token, nv.ID)
	ids := []string{}
	for _, s := range list {
		ids = append(ids, s.Title)
	}
	if strings.Join(ids, ",") != "pinned,recent,old" {
		t.Fatalf("order %v, want pinned first then most recently updated", ids)
	}
	if list[1].Excerpt != "第一行 第二行 多個 空白 Tab" {
		t.Fatalf("excerpt %q: whitespace must collapse to single spaces", list[1].Excerpt)
	}
	_ = old

	long := createNote(t, author.Token, nv.ID, "long", strings.Repeat("長", 300))
	for _, s := range listNotes(t, author.Token, nv.ID) {
		if s.ID == long.ID && len([]rune(s.Excerpt)) != 160 {
			t.Fatalf("excerpt is %d characters, want 160", len([]rune(s.Excerpt)))
		}
	}
}

func TestNovelNotesValidation(t *testing.T) {
	author := newAuthor(t, "noteval")
	nv := createNovel(t, author.Token, "validation")
	n := createNote(t, author.Token, nv.ID, "", "")

	for _, tc := range []struct {
		name, title, content, field string
	}{
		{"title over 100", strings.Repeat("字", 101), "", "title"},
		{"content over 50000", "", strings.Repeat("字", 50001), "content"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Do(t, http.MethodPost, notesPath(nv.ID), author.Token, map[string]string{"title": tc.title, "content": tc.content})
			Expect(t, r, http.StatusBadRequest, "INVALID_NOTE")
			var e struct {
				Field string `json:"field"`
			}
			r.JSON(t, &e)
			if e.Field != tc.field {
				t.Fatalf("field %q, want %q", e.Field, tc.field)
			}
			Expect(t, updateNote(t, author.Token, n, tc.title, tc.content, false), http.StatusBadRequest, "INVALID_NOTE")
		})
	}
	// exactly at the limits is fine
	Expect(t, updateNote(t, author.Token, n, strings.Repeat("字", 100), strings.Repeat("字", 50000), false), http.StatusOK, "")
}

func TestNovelNotesVersionConflict(t *testing.T) {
	author := newAuthor(t, "twotabs")
	nv := createNovel(t, author.Token, "tabs")
	n := createNote(t, author.Token, nv.ID, "shared", "v1")

	Expect(t, updateNote(t, author.Token, n, "shared", "saved in tab A", false), http.StatusOK, "")
	// tab B still holds version 1
	Expect(t, updateNote(t, author.Token, n, "shared", "saved in tab B", false), http.StatusConflict, "NOTE_CONFLICT")
	r := Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil)
	var got note
	r.JSON(t, &got)
	if got.Content != "saved in tab A" || got.Version != 2 {
		t.Fatalf("a conflicting save changed the note: %+v", got)
	}

	// concurrent saves of the same version: exactly one wins
	results := make([]*Response, 4)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = updateNote(t, author.Token, got, "shared", "race", false) })
	}
	wg.Wait()
	ok := 0
	for _, r := range results {
		switch {
		case r.Status == http.StatusOK:
			ok++
		case r.Status == http.StatusConflict && r.ErrorCode() == "NOTE_CONFLICT":
		default:
			t.Fatalf("unexpected %d %s", r.Status, r.Body)
		}
	}
	if ok != 1 {
		t.Fatalf("%d concurrent saves succeeded, want exactly 1", ok)
	}
}

func TestNovelNotesArePrivate(t *testing.T) {
	owner := newAuthor(t, "noteowner")
	intruder := newAuthor(t, "noteintruder")
	reader := Register(t, UniqueName("notereader"), "password")
	nv := createNovel(t, owner.Token, "private notes")
	n := createNote(t, owner.Token, nv.ID, "secret", "秘密")

	for _, req := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, notesPath(nv.ID), nil},
		{http.MethodPost, notesPath(nv.ID), map[string]string{"title": "", "content": ""}},
		{http.MethodGet, notesPath(nv.ID) + "/" + n.ID, nil},
		{http.MethodPut, notesPath(nv.ID) + "/" + n.ID, map[string]any{"version": 1, "title": "x", "content": "x", "pinned": false}},
		{http.MethodDelete, notesPath(nv.ID) + "/" + n.ID, nil},
	} {
		Expect(t, Do(t, req.method, req.path, intruder.Token, req.body), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, req.method, req.path, reader.Token, req.body), http.StatusForbidden, "NOT_AUTHOR")
	}
	if list := listNotes(t, owner.Token, nv.ID); len(list) != 1 || list[0].Title != "secret" {
		t.Fatalf("notes changed by others: %+v", list)
	}
}

func TestNovelNotesBumpTheNovelAndGoWithIt(t *testing.T) {
	author := newAuthor(t, "notecascade")
	nv := createNovel(t, author.Token, "cascade")
	before := getNovel(t, author.Token, nv.ID).UpdatedAt

	n := createNote(t, author.Token, nv.ID, "x", "y")
	if after := getNovel(t, author.Token, nv.ID).UpdatedAt; after == before {
		t.Fatal("creating a note must bump the novel's updatedAt")
	}

	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, notesPath(nv.ID), author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelNotesAreBackedUpAndRestored(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "notebackup")
	nv := createNovel(t, author.Token, "backed up notes")
	n := createNote(t, author.Token, nv.ID, "keep", "# 留著")

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body

	Expect(t, Do(t, http.MethodDelete, notesPath(nv.ID)+"/"+n.ID, author.Token, nil), http.StatusNoContent, "")

	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts map[string]int `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts["notes"] < 1 {
		t.Fatalf("restore counts %v", resp.Counts)
	}
	r = Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.ID, author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got note
	r.JSON(t, &got)
	if got.Content != "# 留著" {
		t.Fatalf("note after restore %+v", got)
	}
}
