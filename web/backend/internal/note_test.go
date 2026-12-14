package internal

import (
	sysctx "backend/internal/context"
	"backend/model"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func notesPath(novelID string) string    { return novelPath(novelID) + "/notes" }
func notePath(novelID, id string) string { return notesPath(novelID) + "/" + id }

func createNote(t *testing.T, b *backend, token, novelID, title, content string) model.Note {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, notesPath(novelID), token, map[string]string{"title": title, "content": content})
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Note](t, w)
}

func getNote(t *testing.T, b *backend, token, novelID, id string) model.Note {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, notePath(novelID, id), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.Note](t, w)
}

func listNotes(t *testing.T, b *backend, token, novelID string) []model.NoteSummary {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, notesPath(novelID), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[[]model.NoteSummary](t, w)
}

func putNote(t *testing.T, b *backend, token, novelID, id string, version int, title, content string, pinned bool) *httptest.ResponseRecorder {
	t.Helper()
	return doRequest(t, b, http.MethodPut, notePath(novelID, id), token, map[string]any{
		"version": version, "title": title, "content": content, "pinned": pinned,
	})
}

func summaryIDs(notes []model.NoteSummary) []string {
	ids := make([]string, len(notes))
	for i, n := range notes {
		ids[i] = n.ID
	}
	return ids
}

func TestNoteRoutesRequireAuthor(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	n := createNovel(t, b, author.Token, "Mine")
	note := createNote(t, b, author.Token, n.ID, "t", "c")

	requests := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, notesPath(n.ID), nil},
		{http.MethodPost, notesPath(n.ID), map[string]string{"title": "x", "content": ""}},
		{http.MethodGet, notePath(n.ID, note.ID), nil},
		{http.MethodPut, notePath(n.ID, note.ID), map[string]any{"version": 1, "title": "", "content": "", "pinned": false}},
		{http.MethodDelete, notePath(n.ID, note.ID), nil},
	}
	for _, r := range requests {
		expectStatus(t, doRequest(t, b, r.method, r.path, "", r.body), http.StatusUnauthorized, model.ErrCodeUnauthorized)
		expectStatus(t, doRequest(t, b, r.method, r.path, reader.Token, r.body), http.StatusForbidden, model.ErrCodeNotAuthor)
	}
	if got := getNote(t, b, author.Token, n.ID, note.ID); got.Version != 1 || got.Title != "t" {
		t.Fatalf("note changed: %+v", got)
	}
}

func TestNoteOwnership(t *testing.T) {
	b := newTestBackend(t)
	alice := newAuthorUser(t, b, "alice")
	bob := newAuthorUser(t, b, "bob")
	n := createNovel(t, b, alice.Token, "Alice's")
	note := createNote(t, b, alice.Token, n.ID, "secret", "content")
	bobsNovel := createNovel(t, b, bob.Token, "Bob's")
	before := getNovel(t, b, alice.Token, n.ID)

	for _, id := range []string{n.ID, "missing"} {
		requests := []struct {
			method, path string
			body         any
		}{
			{http.MethodGet, notesPath(id), nil},
			{http.MethodPost, notesPath(id), map[string]string{"title": "x", "content": ""}},
			// an invalid body still answers 404, not 400
			{http.MethodPost, notesPath(id), map[string]string{"title": strings.Repeat("x", 101), "content": ""}},
			{http.MethodGet, notePath(id, note.ID), nil},
			{http.MethodPut, notePath(id, note.ID), map[string]any{"version": 1, "title": "x", "content": "", "pinned": true}},
			// a stale version still answers 404, not 409
			{http.MethodPut, notePath(id, note.ID), map[string]any{"version": 7, "title": "x", "content": "", "pinned": true}},
			{http.MethodDelete, notePath(id, note.ID), nil},
		}
		for _, r := range requests {
			expectStatus(t, doRequest(t, b, r.method, r.path, bob.Token, r.body), http.StatusNotFound, model.ErrCodeNovelNotFound)
		}
	}
	// alice's note id under bob's own novel is just an unknown note
	expectStatus(t, doRequest(t, b, http.MethodGet, notePath(bobsNovel.ID, note.ID), bob.Token, nil), http.StatusNotFound, model.ErrCodeNoteNotFound)

	if got := getNote(t, b, alice.Token, n.ID, note.ID); got.Title != "secret" || got.Version != 1 || got.Pinned {
		t.Fatalf("alice's note changed: %+v", got)
	}
	if list := listNotes(t, b, alice.Token, n.ID); len(list) != 1 {
		t.Fatalf("alice's notes: %+v", list)
	}
	if after := getNovel(t, b, alice.Token, n.ID); !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("alice's novel bumped: %+v", after)
	}
}

func TestNoteCRUD(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Novel")
	other := createNovel(t, b, author.Token, "Other")

	w := doRequest(t, b, http.MethodGet, notesPath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty list: %s", w.Body.String())
	}

	// create: title trimmed, content stored exactly as sent
	content := "\n  # 開場\n\n- 月下  \n\t縮排\n\n"
	pause()
	w = doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, map[string]string{"title": "  第一篇  ", "content": content})
	expectStatus(t, w, http.StatusCreated, "")
	for _, want := range []string{`"pinned":false`, `"version":1`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in %s", want, w.Body.String())
		}
	}
	first := decode[model.Note](t, w)
	if first.Title != "第一篇" || first.Content != content || first.NovelID != n.ID || len(first.ID) != 32 ||
		first.CreatedAt.IsZero() || !first.UpdatedAt.Equal(first.CreatedAt) {
		t.Fatalf("created: %+v", first)
	}
	if got := getNote(t, b, author.Token, n.ID, first.ID); got != first {
		t.Fatalf("get:\n got %+v\nwant %+v", got, first)
	}
	// create bumps the novel
	if nv := getNovel(t, b, author.Token, n.ID); !nv.UpdatedAt.Equal(first.CreatedAt) {
		t.Fatalf("novel updatedAt after create: %+v vs %+v", nv.UpdatedAt, first.CreatedAt)
	}
	// an empty title and empty content are fine
	pause()
	empty := createNote(t, b, author.Token, n.ID, "   ", "")
	if empty.Title != "" || empty.Content != "" {
		t.Fatalf("empty note: %+v", empty)
	}

	// list: no content, excerpt collapsed
	w = doRequest(t, b, http.MethodGet, notesPath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.Contains(w.Body.String(), `"content"`) {
		t.Fatalf("list carries content: %s", w.Body.String())
	}
	list := decode[[]model.NoteSummary](t, w)
	if len(list) != 2 || list[0].ID != empty.ID || list[1].ID != first.ID {
		t.Fatalf("list: %+v", list)
	}
	if list[1].Excerpt != "# 開場 - 月下 縮排" || list[1].Title != "第一篇" || list[1].Version != 1 || list[0].Excerpt != "" {
		t.Fatalf("summaries: %+v", list)
	}

	// update: replaces title, content and pin, version increments
	pause()
	newContent := "  kept  \n"
	w = putNote(t, b, author.Token, n.ID, first.ID, 1, " renamed ", newContent, true)
	expectStatus(t, w, http.StatusOK, "")
	updated := decode[model.Note](t, w)
	if updated.Version != 2 || updated.Title != "renamed" || updated.Content != newContent || !updated.Pinned ||
		!updated.CreatedAt.Equal(first.CreatedAt) || !updated.UpdatedAt.After(first.UpdatedAt) {
		t.Fatalf("updated: %+v", updated)
	}
	if got := getNote(t, b, author.Token, n.ID, first.ID); got != updated {
		t.Fatalf("stored:\n got %+v\nwant %+v", got, updated)
	}
	if nv := getNovel(t, b, author.Token, n.ID); !nv.UpdatedAt.Equal(updated.UpdatedAt) {
		t.Fatalf("novel updatedAt after update: %+v", nv)
	}

	// conflict: a stale version changes nothing, even with an invalid body
	expectStatus(t, putNote(t, b, author.Token, n.ID, first.ID, 1, "stale", "", false), http.StatusConflict, model.ErrCodeNoteConflict)
	expectStatus(t, putNote(t, b, author.Token, n.ID, first.ID, 3, "future", "", false), http.StatusConflict, model.ErrCodeNoteConflict)
	expectStatus(t, putNote(t, b, author.Token, n.ID, first.ID, 1, strings.Repeat("x", 101), "", false), http.StatusConflict, model.ErrCodeNoteConflict)
	if got := getNote(t, b, author.Token, n.ID, first.ID); got != updated {
		t.Fatalf("conflict changed the note: %+v", got)
	}
	// unpinning on the current version works
	w = putNote(t, b, author.Token, n.ID, first.ID, 2, "renamed", newContent, false)
	expectStatus(t, w, http.StatusOK, "")
	if got := decode[model.Note](t, w); got.Version != 3 || got.Pinned {
		t.Fatalf("unpinned: %+v", got)
	}

	// unknown notes
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, notePath(n.ID, "missing"), nil},
		{http.MethodPut, notePath(n.ID, "missing"), map[string]any{"version": 1, "title": "", "content": "", "pinned": false}},
		{http.MethodDelete, notePath(n.ID, "missing"), nil},
		// a note of another novel of the same author
		{http.MethodGet, notePath(other.ID, first.ID), nil},
		{http.MethodPut, notePath(other.ID, first.ID), map[string]any{"version": 3, "title": "", "content": "", "pinned": false}},
		{http.MethodDelete, notePath(other.ID, first.ID), nil},
	} {
		expectStatus(t, doRequest(t, b, r.method, r.path, author.Token, r.body), http.StatusNotFound, model.ErrCodeNoteNotFound)
	}

	// malformed body
	expectStatus(t, doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, "not an object"), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPut, notePath(n.ID, first.ID), author.Token, map[string]any{"version": "3"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	// delete bumps the novel
	pause()
	beforeDelete := getNovel(t, b, author.Token, n.ID)
	pause()
	expectStatus(t, doRequest(t, b, http.MethodDelete, notePath(n.ID, empty.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, notePath(n.ID, empty.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNoteNotFound)
	if nv := getNovel(t, b, author.Token, n.ID); !nv.UpdatedAt.After(beforeDelete.UpdatedAt) {
		t.Fatalf("novel updatedAt after delete: %+v", nv)
	}
	if list := listNotes(t, b, author.Token, n.ID); len(list) != 1 || list[0].ID != first.ID {
		t.Fatalf("after delete: %+v", list)
	}
	expectStatus(t, doRequest(t, b, http.MethodDelete, notePath(n.ID, empty.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNoteNotFound)
}

func TestNoteExcerpt(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Novel")

	chinese := strings.Repeat("月下獨酌花間一壺酒", 30) // 270 runes
	cases := []struct {
		content, want string
	}{
		{"", ""},
		{" \n\t \r\n ", ""},
		{"\n\n  line one\n\n\n  line   two \t three\r\n\n", "line one line two three"},
		{"  **bold**  [link](x)  ", "**bold** [link](x)"},
		{chinese, string([]rune(chinese)[:160])},
		{"\n" + strings.Join(strings.Split(chinese, ""), "\n"), strings.Join(strings.Split(string([]rune(chinese)[:80]), ""), " ")},
		// a cut right after a space drops it
		{strings.Repeat("字", 159) + "   \n  後", strings.Repeat("字", 159)},
		{strings.Repeat("字", 158) + "\n後面", strings.Repeat("字", 158) + " 後"},
		{"一　二", "一 二"},
	}
	for i, tc := range cases {
		note := createNote(t, b, author.Token, n.ID, fmt.Sprintf("case %d", i), tc.content)
		var got *model.NoteSummary
		for _, s := range listNotes(t, b, author.Token, n.ID) {
			if s.ID == note.ID {
				got = &s
			}
		}
		if got == nil {
			t.Fatalf("case %d: not listed", i)
		}
		if got.Excerpt != tc.want {
			t.Fatalf("case %d: excerpt\n got %q (%d runes)\nwant %q (%d runes)", i, got.Excerpt, len([]rune(got.Excerpt)), tc.want, len([]rune(tc.want)))
		}
		if full := getNote(t, b, author.Token, n.ID, note.ID); full.Content != tc.content {
			t.Fatalf("case %d: content not stored as sent: %q", i, full.Content)
		}
	}
}

func TestNoteListOrder(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Novel")

	var notes []model.Note
	for i := range 4 {
		pause()
		notes = append(notes, createNote(t, b, author.Token, n.ID, fmt.Sprintf("n%d", i), ""))
	}
	// newest first
	if got := summaryIDs(listNotes(t, b, author.Token, n.ID)); fmt.Sprint(got) != fmt.Sprint([]string{notes[3].ID, notes[2].ID, notes[1].ID, notes[0].ID}) {
		t.Fatalf("by updatedAt: %v", got)
	}
	// pinning the oldest puts it first; editing n1 moves it ahead of the unpinned rest
	pause()
	expectStatus(t, putNote(t, b, author.Token, n.ID, notes[0].ID, 1, "n0", "", true), http.StatusOK, "")
	pause()
	expectStatus(t, putNote(t, b, author.Token, n.ID, notes[1].ID, 1, "n1", "edited", false), http.StatusOK, "")
	want := []string{notes[0].ID, notes[1].ID, notes[3].ID, notes[2].ID}
	if got := summaryIDs(listNotes(t, b, author.Token, n.ID)); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("with pin: got %v, want %v", got, want)
	}
	// two pinned notes are ordered by updatedAt too
	pause()
	expectStatus(t, putNote(t, b, author.Token, n.ID, notes[2].ID, 1, "n2", "", true), http.StatusOK, "")
	want = []string{notes[2].ID, notes[0].ID, notes[1].ID, notes[3].ID}
	list := listNotes(t, b, author.Token, n.ID)
	if got := summaryIDs(list); fmt.Sprint(got) != fmt.Sprint(want) {
		t.Fatalf("two pinned: got %v, want %v", got, want)
	}
	if !list[0].Pinned || !list[1].Pinned || list[2].Pinned || list[3].Pinned {
		t.Fatalf("pinned flags: %+v", list)
	}
}

func TestNoteValidation(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Novel")
	note := createNote(t, b, author.Token, n.ID, "t", "c")

	ok := []struct{ title, content string }{
		{strings.Repeat("題", 100), ""},
		{"  " + strings.Repeat("題", 100) + "  ", ""}, // trimmed first
		{"", strings.Repeat("文", 50000)},
	}
	for i, tc := range ok {
		w := doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, map[string]string{"title": tc.title, "content": tc.content})
		expectStatus(t, w, http.StatusCreated, "")
		if got := decode[model.Note](t, w); got.Content != tc.content {
			t.Fatalf("ok case %d: content changed", i)
		}
	}

	bad := []struct {
		title, content, field string
	}{
		{strings.Repeat("題", 101), "", "title"},
		{strings.Repeat("題", 101), strings.Repeat("文", 50001), "title"}, // the first bad field
		{"", strings.Repeat("文", 50001), "content"},
		// whitespace counts in content, which is not trimmed
		{"", strings.Repeat("文", 49999) + "\n\n", "content"},
	}
	for _, tc := range bad {
		expectInvalid(t, doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, map[string]string{"title": tc.title, "content": tc.content}), model.ErrCodeInvalidNote, tc.field)
		expectInvalid(t, putNote(t, b, author.Token, n.ID, note.ID, 1, tc.title, tc.content, true), model.ErrCodeInvalidNote, tc.field)
	}
	if got := getNote(t, b, author.Token, n.ID, note.ID); got.Version != 1 || got.Title != "t" || got.Pinned {
		t.Fatalf("invalid updates changed the note: %+v", got)
	}
	if list := listNotes(t, b, author.Token, n.ID); len(list) != 1+len(ok) {
		t.Fatalf("invalid creates stored notes: %d", len(list))
	}
}

func TestNoteLimit(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Crowded")

	// seed up to one below the limit directly through the storage
	snap, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := range sysctx.MaxNotesPerNovel - 1 {
		snap.Notes = append(snap.Notes, &sysctx.NoteRecord{
			ID: fmt.Sprintf("seed-%04d", i), NovelID: n.ID, Version: 1, CreatedAt: now, UpdatedAt: now,
		})
	}
	if err := b.Restore(snap); err != nil {
		t.Fatal(err)
	}

	createNote(t, b, author.Token, n.ID, "last", "")
	expectInvalid(t, doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, map[string]string{"title": "", "content": ""}), model.ErrCodeInvalidNote, "novel")
	// field validation comes first
	expectInvalid(t, doRequest(t, b, http.MethodPost, notesPath(n.ID), author.Token, map[string]string{"title": strings.Repeat("x", 101), "content": ""}), model.ErrCodeInvalidNote, "title")
	if list := listNotes(t, b, author.Token, n.ID); len(list) != sysctx.MaxNotesPerNovel {
		t.Fatalf("count: %d", len(list))
	}
	// updating and deleting still work at the limit
	expectStatus(t, putNote(t, b, author.Token, n.ID, "seed-0000", 1, "x", "", true), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, notePath(n.ID, "seed-0001"), author.Token, nil), http.StatusNoContent, "")
	createNote(t, b, author.Token, n.ID, "fits again", "")
}

func TestDeleteNovelRemovesNotes(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Gone")
	kept := createNovel(t, b, author.Token, "Kept")
	gone := createNote(t, b, author.Token, n.ID, "gone", "x")
	keptNote := createNote(t, b, author.Token, kept.ID, "kept", "y")

	expectStatus(t, doRequest(t, b, http.MethodDelete, novelPath(n.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, notesPath(n.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	expectStatus(t, doRequest(t, b, http.MethodGet, notePath(n.ID, gone.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)

	snap, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Notes) != 1 || snap.Notes[0].ID != keptNote.ID {
		t.Fatalf("left over: %+v", snap.Notes)
	}
}
