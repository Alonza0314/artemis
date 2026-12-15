// Novel tests: novels, the character database and the outline graph.
package integrationtest

import (
	"fmt"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type novel struct {
	ID             string   `json:"id"`
	AuthorID       string   `json:"authorId"`
	Title          string   `json:"title"`
	Synopsis       string   `json:"synopsis"`
	Genres         []string `json:"genres"`
	Tags           []string `json:"tags"`
	Status         string   `json:"status"`
	CharacterCount int      `json:"characterCount"`
	AIPending      bool     `json:"aiPending"`
	AIPendingCount int      `json:"aiPendingCount"`
	HasCover       bool     `json:"hasCover"`
	CoverUpdatedAt string   `json:"coverUpdatedAt"`
	ChapterCount   int      `json:"chapterCount"`
	WordCount      int      `json:"wordCount"`
	CreatedAt      string   `json:"createdAt"`
	UpdatedAt      string   `json:"updatedAt"`
	// set once the first 10 chapters are published (see novel_publish_test.go)
	ListedAt              string `json:"listedAt"`
	PublishedChapterCount int    `json:"publishedChapterCount"`
}

type character struct {
	ID      string   `json:"id"`
	NovelID string   `json:"novelId"`
	Name    string   `json:"name"`
	Aliases []string `json:"aliases"`
	Role    string   `json:"role"`
	Color   string   `json:"color"`
	// set by the AI, cleared when the author edits it or marks it seen
	AIPending bool `json:"aiPending"`
}

type outlineNode struct {
	ID           string   `json:"id"`
	Kind         string   `json:"kind"`
	X            float64  `json:"x"`
	Y            float64  `json:"y"`
	Title        string   `json:"title"`
	Summary      string   `json:"summary"`
	TimeLabel    string   `json:"timeLabel,omitempty"`
	Category     string   `json:"category,omitempty"`
	CharacterID  string   `json:"characterId,omitempty"`
	CharacterIDs []string `json:"characterIds,omitempty"`
}

type outlineEdge struct {
	ID          string `json:"id"`
	Source      string `json:"source"`
	Target      string `json:"target"`
	Kind        string `json:"kind"`
	Label       string `json:"label"`
	CharacterID string `json:"characterId,omitempty"`
}

type outline struct {
	NovelID string        `json:"novelId"`
	Version int           `json:"version"`
	Nodes   []outlineNode `json:"nodes"`
	Edges   []outlineEdge `json:"edges"`
	// nodes the AI added or changed that the author has not seen
	AIPendingNodeIDs []string `json:"aiPendingNodeIds"`
}

func createNovel(t *testing.T, token, title string) novel {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/me/novels", token, map[string]string{"title": title})
	Expect(t, r, http.StatusCreated, "")
	var n novel
	r.JSON(t, &n)
	return n
}

func getNovel(t *testing.T, token, id string) novel {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/novels/"+id, token, nil)
	Expect(t, r, http.StatusOK, "")
	var n novel
	r.JSON(t, &n)
	return n
}

func characterInput(name string) map[string]any {
	return map[string]any{
		"name": name, "aliases": []string{}, "role": "supporting", "gender": "", "age": "",
		"appearance": "", "personality": "", "background": "", "notes": "", "color": "teal",
	}
}

func createCharacter(t *testing.T, token, novelID, name string) character {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/me/novels/"+novelID+"/characters", token, characterInput(name))
	Expect(t, r, http.StatusCreated, "")
	var c character
	r.JSON(t, &c)
	return c
}

func getOutline(t *testing.T, token, novelID string) outline {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/novels/"+novelID+"/outline", token, nil)
	Expect(t, r, http.StatusOK, "")
	var o outline
	r.JSON(t, &o)
	return o
}

func putOutline(t *testing.T, token, novelID string, version int, nodes []outlineNode, edges []outlineEdge) *Response {
	t.Helper()
	if nodes == nil {
		nodes = []outlineNode{}
	}
	if edges == nil {
		edges = []outlineEdge{}
	}
	return Do(t, http.MethodPut, "/api/me/novels/"+novelID+"/outline", token, map[string]any{"version": version, "nodes": nodes, "edges": edges})
}

func novelInput(title string) map[string]any {
	return map[string]any{"title": title, "synopsis": "", "genres": []string{}, "tags": []string{}, "status": "draft"}
}

func TestNovelNeedsTheAuthorArea(t *testing.T) {
	reader := Register(t, UniqueName("reader"), "password")
	Expect(t, Do(t, http.MethodGet, "/api/me/novels", reader.Token, nil), http.StatusForbidden, "NOT_AUTHOR")
	Expect(t, Do(t, http.MethodPost, "/api/me/novels", reader.Token, map[string]string{"title": "x"}), http.StatusForbidden, "NOT_AUTHOR")
}

func TestNovelCreateWithJustATitle(t *testing.T) {
	author := newAuthor(t, "novelist")
	n := createNovel(t, author.Token, "  月光書閣  ")
	if n.Title != "月光書閣" || n.AuthorID != author.User.ID || n.Status != "draft" || n.Synopsis != "" ||
		n.Genres == nil || len(n.Genres) != 0 || n.Tags == nil || len(n.Tags) != 0 || n.CharacterCount != 0 {
		t.Fatalf("new novel %+v", n)
	}
	for _, title := range []string{"", "   ", strings.Repeat("字", 101)} {
		r := Do(t, http.MethodPost, "/api/me/novels", author.Token, map[string]string{"title": title})
		Expect(t, r, http.StatusBadRequest, "INVALID_NOVEL")
	}
	createNovel(t, author.Token, strings.Repeat("字", 100))
}

func TestNovelListIsMineAndMostRecentFirst(t *testing.T) {
	author := newAuthor(t, "lister")
	other := newAuthor(t, "other")
	first := createNovel(t, author.Token, "first")
	second := createNovel(t, author.Token, "second")
	createNovel(t, other.Token, "not mine")

	// touching the first one moves it to the top
	body := novelInput("first, edited")
	Expect(t, Do(t, http.MethodPut, "/api/me/novels/"+first.ID, author.Token, body), http.StatusOK, "")

	r := Do(t, http.MethodGet, "/api/me/novels", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var list []novel
	r.JSON(t, &list)
	if len(list) != 2 || list[0].ID != first.ID || list[1].ID != second.ID {
		t.Fatalf("list %+v", list)
	}
}

func TestNovelUpdateInfo(t *testing.T) {
	author := newAuthor(t, "editor")
	n := createNovel(t, author.Token, "draft title")

	body := map[string]any{
		"title": " 新書名 ", "synopsis": "第一段\n第二段", "genres": []string{"fantasy", "wuxia"},
		"tags": []string{" 穿越 ", "成長"}, "status": "serializing",
	}
	r := Do(t, http.MethodPut, "/api/me/novels/"+n.ID, author.Token, body)
	Expect(t, r, http.StatusOK, "")

	five := novelInput("五個分類")
	five["genres"] = []string{"fantasy", "scifi", "wuxia", "romance", "mystery"}
	Expect(t, Do(t, http.MethodPut, "/api/me/novels/"+n.ID, author.Token, five), http.StatusOK, "")
	r = Do(t, http.MethodPut, "/api/me/novels/"+n.ID, author.Token, body)
	Expect(t, r, http.StatusOK, "")
	var got novel
	r.JSON(t, &got)
	if got.Title != "新書名" || got.Synopsis != "第一段\n第二段" || len(got.Genres) != 2 ||
		strings.Join(got.Tags, ",") != "穿越,成長" || got.Status != "serializing" {
		t.Fatalf("saved %+v", got)
	}
	if got.CreatedAt != n.CreatedAt || got.UpdatedAt == n.UpdatedAt {
		t.Fatalf("timestamps: created %s->%s updated %s->%s", n.CreatedAt, got.CreatedAt, n.UpdatedAt, got.UpdatedAt)
	}

	cases := []struct {
		name  string
		edit  func(b map[string]any)
		field string
	}{
		{"empty title", func(b map[string]any) { b["title"] = " " }, "title"},
		{"long synopsis", func(b map[string]any) { b["synopsis"] = strings.Repeat("字", 2001) }, "synopsis"},
		{"six genres", func(b map[string]any) {
			b["genres"] = []string{"fantasy", "scifi", "wuxia", "romance", "horror", "other"}
		}, "genres"},
		{"unknown genre", func(b map[string]any) { b["genres"] = []string{"cooking"} }, "genres"},
		{"eleven tags", func(b map[string]any) {
			tags := []string{}
			for i := range 11 {
				tags = append(tags, fmt.Sprintf("t%d", i))
			}
			b["tags"] = tags
		}, "tags"},
		{"duplicate tag ignoring case", func(b map[string]any) { b["tags"] = []string{"Magic", "magic"} }, "tags"},
		{"long tag", func(b map[string]any) { b["tags"] = []string{strings.Repeat("字", 21)} }, "tags"},
		{"bad status", func(b map[string]any) { b["status"] = "published" }, "status"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := novelInput("ok")
			tc.edit(b)
			r := Do(t, http.MethodPut, "/api/me/novels/"+n.ID, author.Token, b)
			Expect(t, r, http.StatusBadRequest, "INVALID_NOVEL")
			var e struct {
				Field string `json:"field"`
			}
			r.JSON(t, &e)
			if e.Field != tc.field {
				t.Fatalf("field %q, want %q", e.Field, tc.field)
			}
		})
	}
}

func TestNovelOtherAuthorsCannotSeeIt(t *testing.T) {
	owner := newAuthor(t, "owner")
	intruder := newAuthor(t, "intruder")
	n := createNovel(t, owner.Token, "secret")
	c := createCharacter(t, owner.Token, n.ID, "主角")
	base := "/api/me/novels/" + n.ID

	for _, req := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, base, nil},
		{http.MethodPut, base, novelInput("hijacked")},
		{http.MethodDelete, base, nil},
		{http.MethodGet, base + "/characters", nil},
		{http.MethodPost, base + "/characters", characterInput("x")},
		{http.MethodPut, base + "/characters/" + c.ID, characterInput("x")},
		{http.MethodDelete, base + "/characters/" + c.ID, nil},
		{http.MethodGet, base + "/outline", nil},
		{http.MethodPut, base + "/outline", map[string]any{"version": 0, "nodes": []any{}, "edges": []any{}}},
	} {
		r := Do(t, req.method, req.path, intruder.Token, req.body)
		Expect(t, r, http.StatusNotFound, "NOVEL_NOT_FOUND")
	}
	// and it is untouched
	if got := getNovel(t, owner.Token, n.ID); got.Title != "secret" || got.CharacterCount != 1 {
		t.Fatalf("novel changed by another author: %+v", got)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me/novels/no-such-novel", owner.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelCharacterDatabase(t *testing.T) {
	author := newAuthor(t, "casting")
	n := createNovel(t, author.Token, "cast")
	base := "/api/me/novels/" + n.ID + "/characters"

	in := characterInput("  林月  ")
	in["aliases"] = []string{"月兒", "小林"}
	in["role"] = "protagonist"
	in["age"] = "外表十七歲"
	in["color"] = "violet"
	r := Do(t, http.MethodPost, base, author.Token, in)
	Expect(t, r, http.StatusCreated, "")
	var lin character
	r.JSON(t, &lin)
	if lin.Name != "林月" || lin.NovelID != n.ID || lin.Role != "protagonist" || lin.Color != "violet" || len(lin.Aliases) != 2 {
		t.Fatalf("created %+v", lin)
	}
	second := createCharacter(t, author.Token, n.ID, "第二位")

	r = Do(t, http.MethodGet, base, author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var list []character
	r.JSON(t, &list)
	if len(list) != 2 || list[0].ID != lin.ID || list[1].ID != second.ID {
		t.Fatalf("list not in creation order: %+v", list)
	}
	if got := getNovel(t, author.Token, n.ID); got.CharacterCount != 2 {
		t.Fatalf("characterCount %d", got.CharacterCount)
	}

	up := characterInput("林月（改）")
	up["role"] = "antagonist"
	r = Do(t, http.MethodPut, base+"/"+lin.ID, author.Token, up)
	Expect(t, r, http.StatusOK, "")
	var updated character
	r.JSON(t, &updated)
	if updated.Name != "林月（改）" || updated.Role != "antagonist" {
		t.Fatalf("updated %+v", updated)
	}

	cases := []struct {
		name  string
		edit  func(b map[string]any)
		field string
	}{
		{"empty name", func(b map[string]any) { b["name"] = "" }, "name"},
		{"long name", func(b map[string]any) { b["name"] = strings.Repeat("字", 51) }, "name"},
		{"duplicate alias", func(b map[string]any) { b["aliases"] = []string{"a", "a"} }, "aliases"},
		{"bad role", func(b map[string]any) { b["role"] = "hero" }, "role"},
		{"long gender", func(b map[string]any) { b["gender"] = strings.Repeat("字", 21) }, "gender"},
		{"long age", func(b map[string]any) { b["age"] = strings.Repeat("字", 21) }, "age"},
		{"long background", func(b map[string]any) { b["background"] = strings.Repeat("字", 2001) }, "background"},
		{"bad color", func(b map[string]any) { b["color"] = "#ff0000" }, "color"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := characterInput("ok")
			tc.edit(b)
			r := Do(t, http.MethodPost, base, author.Token, b)
			Expect(t, r, http.StatusBadRequest, "INVALID_CHARACTER")
			var e struct {
				Field string `json:"field"`
			}
			r.JSON(t, &e)
			if e.Field != tc.field {
				t.Fatalf("field %q, want %q", e.Field, tc.field)
			}
		})
	}

	Expect(t, Do(t, http.MethodPut, base+"/nope", author.Token, characterInput("x")), http.StatusNotFound, "CHARACTER_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, base+"/"+second.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, base+"/"+second.ID, author.Token, nil), http.StatusNotFound, "CHARACTER_NOT_FOUND")
	if got := getNovel(t, author.Token, n.ID); got.CharacterCount != 1 {
		t.Fatalf("characterCount after delete %d", got.CharacterCount)
	}
}

func TestNovelOutlineRoundTrip(t *testing.T) {
	author := newAuthor(t, "planner")
	n := createNovel(t, author.Token, "plan")
	hero := createCharacter(t, author.Token, n.ID, "主角")

	empty := getOutline(t, author.Token, n.ID)
	if empty.Version != 0 || empty.Nodes == nil || len(empty.Nodes) != 0 || empty.Edges == nil {
		t.Fatalf("empty outline %+v", empty)
	}

	nodes := []outlineNode{
		{ID: "e1", Kind: "event", X: 10.5, Y: -20, Title: "啟程", Summary: "離開村莊", TimeLabel: "第一年・春", CharacterIDs: []string{hero.ID}},
		{ID: "e2", Kind: "event", X: 300, Y: 0, Title: "相遇", Summary: "", CharacterIDs: []string{}},
		{ID: "w1", Kind: "world", X: 0, Y: 200, Title: "月之都", Summary: "王國首都", Category: "location"},
		{ID: "c1", Kind: "character", X: -200, Y: 0, CharacterID: hero.ID},
		{ID: "n1", Kind: "note", X: 500, Y: 300, Summary: "記得補伏筆"},
	}
	edges := []outlineEdge{
		{ID: "t1", Source: "e1", Target: "e2", Kind: "timeline"},
		{ID: "b1", Source: "e1", Target: "n1", Kind: "branch", Label: "如果失敗"},
		{ID: "ch1", Source: "c1", Target: "e1", Kind: "character", CharacterID: hero.ID},
		{ID: "r1", Source: "w1", Target: "e1", Kind: "relation", Label: "發生地"},
	}
	r := putOutline(t, author.Token, n.ID, 0, nodes, edges)
	Expect(t, r, http.StatusOK, "")
	var saved outline
	r.JSON(t, &saved)
	if saved.Version != 1 || len(saved.Nodes) != 5 || len(saved.Edges) != 4 {
		t.Fatalf("saved %+v", saved)
	}

	got := getOutline(t, author.Token, n.ID)
	byID := map[string]outlineNode{}
	for _, node := range got.Nodes {
		byID[node.ID] = node
	}
	if e1 := byID["e1"]; e1.X != 10.5 || e1.Y != -20 || e1.TimeLabel != "第一年・春" || len(e1.CharacterIDs) != 1 {
		t.Fatalf("event node %+v", e1)
	}
	if byID["w1"].Category != "location" || byID["c1"].CharacterID != hero.ID || byID["n1"].Summary != "記得補伏筆" {
		t.Fatalf("nodes %+v", got.Nodes)
	}

	// saving again needs the new version
	Expect(t, putOutline(t, author.Token, n.ID, 1, nodes[:1], nil), http.StatusOK, "")
	if o := getOutline(t, author.Token, n.ID); o.Version != 2 || len(o.Nodes) != 1 || len(o.Edges) != 0 {
		t.Fatalf("after second save %+v", o)
	}
}

func TestNovelOutlineVersionConflict(t *testing.T) {
	author := newAuthor(t, "conflict")
	n := createNovel(t, author.Token, "versions")
	node := []outlineNode{{ID: "a", Kind: "note", Summary: "x"}}

	Expect(t, putOutline(t, author.Token, n.ID, 0, node, nil), http.StatusOK, "")
	// a second tab still holding version 0
	Expect(t, putOutline(t, author.Token, n.ID, 0, nil, nil), http.StatusConflict, "OUTLINE_CONFLICT")
	if o := getOutline(t, author.Token, n.ID); o.Version != 1 || len(o.Nodes) != 1 {
		t.Fatalf("a conflicting save changed the outline: %+v", o)
	}

	// two saves based on the same version at once: exactly one wins
	results := make([]*Response, 4)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = putOutline(t, author.Token, n.ID, 1, node, nil) })
	}
	wg.Wait()
	ok := 0
	for _, r := range results {
		switch {
		case r.Status == http.StatusOK:
			ok++
		case r.Status == http.StatusConflict && r.ErrorCode() == "OUTLINE_CONFLICT":
		default:
			t.Fatalf("unexpected %d %s", r.Status, r.Body)
		}
	}
	if ok != 1 {
		t.Fatalf("%d concurrent saves of version 1 succeeded, want exactly 1", ok)
	}
}

func TestNovelOutlineValidation(t *testing.T) {
	author := newAuthor(t, "strict")
	n := createNovel(t, author.Token, "rules")
	other := createNovel(t, author.Token, "other book")
	stranger := createCharacter(t, author.Token, other.ID, "別本書的角色")
	mine := createCharacter(t, author.Token, n.ID, "本書角色")

	ev := func(id string) outlineNode {
		return outlineNode{ID: id, Kind: "event", Title: id, CharacterIDs: []string{}}
	}
	cases := []struct {
		name  string
		nodes []outlineNode
		edges []outlineEdge
	}{
		{"duplicate node id", []outlineNode{ev("a"), ev("a")}, nil},
		{"empty node id", []outlineNode{ev("")}, nil},
		{"unknown node kind", []outlineNode{{ID: "a", Kind: "chapter"}}, nil},
		{"long title", []outlineNode{{ID: "a", Kind: "note", Title: strings.Repeat("字", 101)}}, nil},
		{"world without category", []outlineNode{{ID: "a", Kind: "world", Title: "x"}}, nil},
		{"category on an event", []outlineNode{{ID: "a", Kind: "event", Category: "location"}}, nil},
		{"character node without character", []outlineNode{{ID: "a", Kind: "character"}}, nil},
		{"character of another novel", []outlineNode{{ID: "a", Kind: "character", CharacterID: stranger.ID}}, nil},
		{"event involving another novel's character", []outlineNode{{ID: "a", Kind: "event", CharacterIDs: []string{stranger.ID}}}, nil},
		{"characterIds on a note", []outlineNode{{ID: "a", Kind: "note", CharacterIDs: []string{mine.ID}}}, nil},
		{"edge to a missing node", []outlineNode{ev("a")}, []outlineEdge{{ID: "x", Source: "a", Target: "ghost", Kind: "timeline"}}},
		{"self loop", []outlineNode{ev("a")}, []outlineEdge{{ID: "x", Source: "a", Target: "a", Kind: "timeline"}}},
		{"unknown edge kind", []outlineNode{ev("a"), ev("b")}, []outlineEdge{{ID: "x", Source: "a", Target: "b", Kind: "magic"}}},
		{"character edge without character", []outlineNode{ev("a"), ev("b")}, []outlineEdge{{ID: "x", Source: "a", Target: "b", Kind: "character"}}},
		{"character on a timeline edge", []outlineNode{ev("a"), ev("b")}, []outlineEdge{{ID: "x", Source: "a", Target: "b", Kind: "timeline", CharacterID: mine.ID}}},
		{"duplicate edge id", []outlineNode{ev("a"), ev("b")}, []outlineEdge{{ID: "x", Source: "a", Target: "b", Kind: "timeline"}, {ID: "x", Source: "b", Target: "a", Kind: "branch"}}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			r := putOutline(t, author.Token, n.ID, 0, tc.nodes, tc.edges)
			Expect(t, r, http.StatusBadRequest, "INVALID_OUTLINE")
		})
	}
	if o := getOutline(t, author.Token, n.ID); o.Version != 0 {
		t.Fatalf("invalid saves changed the outline: %+v", o)
	}

	// limits: 500 nodes are fine, 501 are not
	many := make([]outlineNode, 501)
	for i := range many {
		many[i] = outlineNode{ID: fmt.Sprintf("n%d", i), Kind: "note"}
	}
	Expect(t, putOutline(t, author.Token, n.ID, 0, many, nil), http.StatusBadRequest, "INVALID_OUTLINE")
	Expect(t, putOutline(t, author.Token, n.ID, 0, many[:500], nil), http.StatusOK, "")
}

func TestNovelDeletingACharacterCleansTheOutline(t *testing.T) {
	author := newAuthor(t, "cleanup")
	n := createNovel(t, author.Token, "cleanup")
	gone := createCharacter(t, author.Token, n.ID, "要刪掉的")
	stays := createCharacter(t, author.Token, n.ID, "留下的")

	nodes := []outlineNode{
		{ID: "e1", Kind: "event", Title: "a", CharacterIDs: []string{gone.ID, stays.ID}},
		{ID: "e2", Kind: "event", Title: "b", CharacterIDs: []string{gone.ID}},
		{ID: "cg", Kind: "character", CharacterID: gone.ID},
		{ID: "cs", Kind: "character", CharacterID: stays.ID},
	}
	edges := []outlineEdge{
		{ID: "t", Source: "e1", Target: "e2", Kind: "timeline"},
		{ID: "line-gone", Source: "e1", Target: "e2", Kind: "character", CharacterID: gone.ID},
		{ID: "line-stays", Source: "e1", Target: "e2", Kind: "character", CharacterID: stays.ID},
		{ID: "to-gone-node", Source: "cg", Target: "e1", Kind: "relation"},
		{ID: "to-stays-node", Source: "cs", Target: "e1", Kind: "relation"},
	}
	Expect(t, putOutline(t, author.Token, n.ID, 0, nodes, edges), http.StatusOK, "")

	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+n.ID+"/characters/"+gone.ID, author.Token, nil), http.StatusNoContent, "")

	o := getOutline(t, author.Token, n.ID)
	if o.Version != 2 {
		t.Fatalf("version %d, want 2 (bumped by the cleanup)", o.Version)
	}
	nodeIDs := map[string]outlineNode{}
	for _, node := range o.Nodes {
		nodeIDs[node.ID] = node
	}
	if _, ok := nodeIDs["cg"]; ok || len(o.Nodes) != 3 {
		t.Fatalf("the deleted character's node is still there: %+v", o.Nodes)
	}
	if ids := nodeIDs["e1"].CharacterIDs; len(ids) != 1 || ids[0] != stays.ID {
		t.Fatalf("e1 characterIds %v", ids)
	}
	if ids := nodeIDs["e2"].CharacterIDs; len(ids) != 0 {
		t.Fatalf("e2 characterIds %v", ids)
	}
	edgeIDs := []string{}
	for _, e := range o.Edges {
		edgeIDs = append(edgeIDs, e.ID)
	}
	if strings.Join(edgeIDs, ",") != "t,line-stays,to-stays-node" {
		t.Fatalf("edges after cleanup %v", edgeIDs)
	}

	// an editor still holding version 1 must reload
	Expect(t, putOutline(t, author.Token, n.ID, 1, nodes, edges), http.StatusConflict, "OUTLINE_CONFLICT")
}

func TestNovelDeleteRemovesEverything(t *testing.T) {
	author := newAuthor(t, "deleter")
	n := createNovel(t, author.Token, "doomed")
	c := createCharacter(t, author.Token, n.ID, "角色")
	Expect(t, putOutline(t, author.Token, n.ID, 0, []outlineNode{{ID: "a", Kind: "character", CharacterID: c.ID}}, nil), http.StatusOK, "")

	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+n.ID, author.Token, nil), http.StatusNoContent, "")
	for _, path := range []string{"", "/characters", "/outline"} {
		Expect(t, Do(t, http.MethodGet, "/api/me/novels/"+n.ID+path, author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	}
	r := Do(t, http.MethodGet, "/api/me/novels", author.Token, nil)
	var list []novel
	r.JSON(t, &list)
	if len(list) != 0 {
		t.Fatalf("still listed: %+v", list)
	}
}

func TestNovelsAreBackedUpAndRestored(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "archived")
	n := createNovel(t, author.Token, "archived novel")
	c := createCharacter(t, author.Token, n.ID, "存檔角色")
	Expect(t, putOutline(t, author.Token, n.ID, 0, []outlineNode{{ID: "a", Kind: "character", CharacterID: c.ID}}, nil), http.StatusOK, "")

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body

	// lose everything after the backup
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+n.ID, author.Token, nil), http.StatusNoContent, "")

	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts map[string]int `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts["novels"] < 1 || resp.Counts["characters"] < 1 || resp.Counts["outlines"] < 1 {
		t.Fatalf("restore counts %v", resp.Counts)
	}

	if got := getNovel(t, author.Token, n.ID); got.Title != "archived novel" || got.CharacterCount != 1 {
		t.Fatalf("novel after restore %+v", got)
	}
	if o := getOutline(t, author.Token, n.ID); o.Version != 1 || len(o.Nodes) != 1 || o.Nodes[0].CharacterID != c.ID {
		t.Fatalf("outline after restore %+v", o)
	}
}
