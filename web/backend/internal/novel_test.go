package internal

import (
	sysctx "backend/internal/context"
	"backend/model"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const novelsPath = "/api/me/novels"

func novelPath(id string) string           { return novelsPath + "/" + id }
func charactersPath(novelID string) string { return novelPath(novelID) + "/characters" }
func characterPath(novelID, id string) string {
	return charactersPath(novelID) + "/" + id
}
func outlinePath(novelID string) string { return novelPath(novelID) + "/outline" }

func decode[T any](t *testing.T, w *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode %T: %v (%s)", v, err, w.Body.String())
	}
	return v
}

func createNovel(t *testing.T, b *backend, token, title string) model.Novel {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, novelsPath, token, map[string]string{"title": title})
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Novel](t, w)
}

func getNovel(t *testing.T, b *backend, token, id string) model.Novel {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, novelPath(id), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.Novel](t, w)
}

func validNovelInput() map[string]any {
	return map[string]any{"title": "Title", "synopsis": "", "genres": []string{}, "tags": []string{}, "status": "draft"}
}

func novelWith(key string, value any) map[string]any {
	in := validNovelInput()
	in[key] = value
	return in
}

func validCharacterInput() map[string]any {
	return map[string]any{
		"name": "Hero", "aliases": []string{}, "role": "protagonist", "gender": "", "age": "",
		"appearance": "", "personality": "", "background": "", "notes": "", "color": "teal",
	}
}

func characterWith(key string, value any) map[string]any {
	in := validCharacterInput()
	in[key] = value
	return in
}

func createCharacter(t *testing.T, b *backend, token, novelID, name string) model.Character {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, charactersPath(novelID), token, characterWith("name", name))
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Character](t, w)
}

func getOutline(t *testing.T, b *backend, token, novelID string) model.Outline {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, outlinePath(novelID), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.Outline](t, w)
}

func putOutline(t *testing.T, b *backend, token, novelID string, version int, nodes, edges []map[string]any) *httptest.ResponseRecorder {
	t.Helper()
	if nodes == nil {
		nodes = []map[string]any{}
	}
	if edges == nil {
		edges = []map[string]any{}
	}
	return doRequest(t, b, http.MethodPut, outlinePath(novelID), token, map[string]any{"version": version, "nodes": nodes, "edges": edges})
}

func expectInvalid(t *testing.T, w *httptest.ResponseRecorder, code model.ErrorCode, field string) {
	t.Helper()
	expectStatus(t, w, http.StatusBadRequest, code)
	var e model.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if e.Field != field {
		t.Fatalf("expected field %q, got %s", field, w.Body.String())
	}
}

// pause makes the next timestamp strictly later than the previous one
func pause() { time.Sleep(2 * time.Millisecond) }

func node(id, kind string, extra map[string]any) map[string]any {
	n := map[string]any{"id": id, "kind": kind, "x": 0, "y": 0, "title": "", "summary": ""}
	switch kind {
	case "world":
		n["category"] = "location"
	}
	for k, v := range extra {
		if v == nil {
			delete(n, k)
		} else {
			n[k] = v
		}
	}
	return n
}

func link(id, source, target, kind string, extra map[string]any) map[string]any {
	e := map[string]any{"id": id, "source": source, "target": target, "kind": kind, "label": ""}
	for k, v := range extra {
		e[k] = v
	}
	return e
}

func TestNovelRoutesRequireAuthor(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	n := createNovel(t, b, author.Token, "Mine")
	c := createCharacter(t, b, author.Token, n.ID, "c")

	requests := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, novelsPath, nil},
		{http.MethodPost, novelsPath, map[string]string{"title": "x"}},
		{http.MethodGet, novelPath(n.ID), nil},
		{http.MethodPut, novelPath(n.ID), validNovelInput()},
		{http.MethodDelete, novelPath(n.ID), nil},
		{http.MethodGet, charactersPath(n.ID), nil},
		{http.MethodPost, charactersPath(n.ID), validCharacterInput()},
		{http.MethodPut, characterPath(n.ID, c.ID), validCharacterInput()},
		{http.MethodDelete, characterPath(n.ID, c.ID), nil},
		{http.MethodGet, outlinePath(n.ID), nil},
		{http.MethodPut, outlinePath(n.ID), map[string]any{"version": 0, "nodes": []any{}, "edges": []any{}}},
	}
	for _, r := range requests {
		expectStatus(t, doRequest(t, b, r.method, r.path, "", r.body), http.StatusUnauthorized, model.ErrCodeUnauthorized)
		expectStatus(t, doRequest(t, b, r.method, r.path, reader.Token, r.body), http.StatusForbidden, model.ErrCodeNotAuthor)
	}

	// turning the author area off keeps the novels but closes the routes
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, novelPath(n.ID), author.Token, nil), http.StatusForbidden, model.ErrCodeNotAuthor)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/author", author.Token, nil), http.StatusOK, "")
	if got := getNovel(t, b, author.Token, n.ID); got.CharacterCount != 1 {
		t.Fatalf("novel after re-enabling: %+v", got)
	}
}

func TestNovelCRUD(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")

	w := doRequest(t, b, http.MethodGet, novelsPath, author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty list: %s", w.Body.String())
	}

	w = doRequest(t, b, http.MethodPost, novelsPath, author.Token, map[string]string{"title": "  月下獨酌  "})
	expectStatus(t, w, http.StatusCreated, "")
	for _, want := range []string{`"synopsis":""`, `"genres":[]`, `"tags":[]`, `"status":"draft"`, `"characterCount":0`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in %s", want, w.Body.String())
		}
	}
	first := decode[model.Novel](t, w)
	if first.Title != "月下獨酌" || first.AuthorID != author.User.ID || len(first.ID) != 32 ||
		first.CreatedAt.IsZero() || !first.UpdatedAt.Equal(first.CreatedAt) {
		t.Fatalf("created: %+v", first)
	}
	pause()
	second := createNovel(t, b, author.Token, "Second")

	list := decode[[]model.Novel](t, doRequest(t, b, http.MethodGet, novelsPath, author.Token, nil))
	if len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
		t.Fatalf("list order: %+v", list)
	}
	if got := getNovel(t, b, author.Token, first.ID); got.Title != first.Title || !got.UpdatedAt.Equal(first.UpdatedAt) {
		t.Fatalf("get: %+v", got)
	}

	pause()
	w = doRequest(t, b, http.MethodPut, novelPath(first.ID), author.Token, map[string]any{
		"title":    " New Title ",
		"synopsis": "  a story\n  ",
		"genres":   []string{"wuxia", "history"},
		"tags":     []string{" 江湖 ", "Revenge"},
		"status":   "serializing",
	})
	expectStatus(t, w, http.StatusOK, "")
	updated := decode[model.Novel](t, w)
	if updated.Title != "New Title" || updated.Synopsis != "a story" || len(updated.Genres) != 2 ||
		fmt.Sprint(updated.Tags) != "[江湖 Revenge]" || updated.Status != model.NovelStatusSerializing ||
		!updated.CreatedAt.Equal(first.CreatedAt) || !updated.UpdatedAt.After(first.UpdatedAt) {
		t.Fatalf("updated: %+v", updated)
	}
	list = decode[[]model.Novel](t, doRequest(t, b, http.MethodGet, novelsPath, author.Token, nil))
	if list[0].ID != first.ID {
		t.Fatalf("updated novel not first: %+v", list)
	}
	// null arrays are treated as empty
	w = doRequest(t, b, http.MethodPut, novelPath(first.ID), author.Token, map[string]any{"title": "T", "status": "hiatus", "genres": nil})
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"genres":[]`) || !strings.Contains(w.Body.String(), `"tags":[]`) {
		t.Fatalf("null arrays: %s", w.Body.String())
	}

	expectStatus(t, doRequest(t, b, http.MethodPost, novelsPath, author.Token, map[string]any{"title": 5}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPut, novelPath(first.ID), author.Token, map[string]any{"tags": "x"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	expectStatus(t, doRequest(t, b, http.MethodDelete, novelPath(first.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, novelPath(first.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	expectStatus(t, doRequest(t, b, http.MethodDelete, novelPath(first.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	list = decode[[]model.Novel](t, doRequest(t, b, http.MethodGet, novelsPath, author.Token, nil))
	if len(list) != 1 || list[0].ID != second.ID {
		t.Fatalf("list after delete: %+v", list)
	}
}

func TestNovelValidation(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")

	expectStatus(t, doRequest(t, b, http.MethodPost, novelsPath, author.Token, map[string]string{"title": strings.Repeat("書", 100)}), http.StatusCreated, "")
	for _, title := range []string{"", "   ", strings.Repeat("書", 101)} {
		expectInvalid(t, doRequest(t, b, http.MethodPost, novelsPath, author.Token, map[string]string{"title": title}), model.ErrCodeInvalidNovel, "title")
	}

	ok := []map[string]any{
		novelWith("title", strings.Repeat("書", 100)),
		novelWith("synopsis", strings.Repeat("字", 2000)),
		novelWith("genres", []string{"fantasy", "scifi", "other"}),
		novelWith("tags", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", strings.Repeat("標", 20)}),
		novelWith("status", "completed"),
	}
	for _, body := range ok {
		expectStatus(t, doRequest(t, b, http.MethodPut, novelPath(n.ID), author.Token, body), http.StatusOK, "")
	}

	bad := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"empty title", novelWith("title", " "), "title"},
		{"long title", novelWith("title", strings.Repeat("書", 101)), "title"},
		{"long synopsis", novelWith("synopsis", strings.Repeat("字", 2001)), "synopsis"},
		{"six genres", novelWith("genres", []string{"fantasy", "scifi", "wuxia", "romance", "horror", "other"}), "genres"},
		{"unknown genre", novelWith("genres", []string{"poetry"}), "genres"},
		{"duplicate genre", novelWith("genres", []string{"wuxia", "wuxia"}), "genres"},
		{"eleven tags", novelWith("tags", []string{"1", "2", "3", "4", "5", "6", "7", "8", "9", "10", "11"}), "tags"},
		{"empty tag", novelWith("tags", []string{" "}), "tags"},
		{"long tag", novelWith("tags", []string{strings.Repeat("標", 21)}), "tags"},
		{"duplicate tag ignoring case", novelWith("tags", []string{"Magic", " magic "}), "tags"},
		{"unknown status", novelWith("status", "published"), "status"},
		{"missing status", novelWith("status", ""), "status"},
		{"first bad field wins", map[string]any{"title": "", "synopsis": strings.Repeat("x", 2001), "status": "x"}, "title"},
		{"synopsis before genres", map[string]any{"title": "t", "synopsis": strings.Repeat("x", 2001), "genres": []string{"x"}}, "synopsis"},
	}
	before := getNovel(t, b, author.Token, n.ID)
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			expectInvalid(t, doRequest(t, b, http.MethodPut, novelPath(n.ID), author.Token, tc.body), model.ErrCodeInvalidNovel, tc.field)
		})
	}
	if after := getNovel(t, b, author.Token, n.ID); !after.UpdatedAt.Equal(before.UpdatedAt) || after.Status != before.Status {
		t.Fatalf("refused updates changed the novel: %+v", after)
	}
}

func TestNovelOwnership(t *testing.T) {
	b := newTestBackend(t)
	alice := newAuthorUser(t, b, "alice")
	bob := newAuthorUser(t, b, "bob")
	n := createNovel(t, b, alice.Token, "Alice's")
	c := createCharacter(t, b, alice.Token, n.ID, "c")
	expectStatus(t, putOutline(t, b, alice.Token, n.ID, 0, []map[string]any{node("a", "note", nil)}, nil), http.StatusOK, "")
	createNovel(t, b, bob.Token, "Bob's")
	before := getNovel(t, b, alice.Token, n.ID)

	outlineBody := map[string]any{"version": 1, "nodes": []any{}, "edges": []any{}}
	for _, id := range []string{n.ID, "missing"} {
		requests := []struct {
			method, path string
			body         any
		}{
			{http.MethodGet, novelPath(id), nil},
			{http.MethodPut, novelPath(id), validNovelInput()},
			// an invalid body still answers 404, not 400
			{http.MethodPut, novelPath(id), novelWith("title", "")},
			{http.MethodDelete, novelPath(id), nil},
			{http.MethodGet, charactersPath(id), nil},
			{http.MethodPost, charactersPath(id), validCharacterInput()},
			{http.MethodPut, characterPath(id, c.ID), validCharacterInput()},
			{http.MethodDelete, characterPath(id, c.ID), nil},
			{http.MethodGet, outlinePath(id), nil},
			{http.MethodPut, outlinePath(id), outlineBody},
		}
		for _, r := range requests {
			expectStatus(t, doRequest(t, b, r.method, r.path, bob.Token, r.body), http.StatusNotFound, model.ErrCodeNovelNotFound)
		}
	}
	list := decode[[]model.Novel](t, doRequest(t, b, http.MethodGet, novelsPath, bob.Token, nil))
	if len(list) != 1 || list[0].Title != "Bob's" {
		t.Fatalf("bob sees: %+v", list)
	}

	after := getNovel(t, b, alice.Token, n.ID)
	if after.Title != before.Title || after.CharacterCount != 1 || !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("alice's novel changed: %+v", after)
	}
	if o := getOutline(t, b, alice.Token, n.ID); o.Version != 1 || len(o.Nodes) != 1 {
		t.Fatalf("alice's outline changed: %+v", o)
	}
}

func TestCharacterCRUD(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	other := createNovel(t, b, author.Token, "Other")

	w := doRequest(t, b, http.MethodGet, charactersPath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.TrimSpace(w.Body.String()) != "[]" {
		t.Fatalf("empty list: %s", w.Body.String())
	}

	pause()
	w = doRequest(t, b, http.MethodPost, charactersPath(n.ID), author.Token, map[string]any{
		"name": "  李逍遙 ", "aliases": []string{" 逍遙 ", "Li"}, "role": "protagonist", "gender": " 男 ", "age": " 19 ",
		"appearance": " tall ", "personality": " bold ", "background": " village ", "notes": " n ", "color": "sky",
	})
	expectStatus(t, w, http.StatusCreated, "")
	hero := decode[model.Character](t, w)
	if hero.Name != "李逍遙" || fmt.Sprint(hero.Aliases) != "[逍遙 Li]" || hero.Gender != "男" || hero.Age != "19" ||
		hero.Appearance != "tall" || hero.Personality != "bold" || hero.Background != "village" || hero.Notes != "n" ||
		hero.Color != model.CharacterColorSky || hero.NovelID != n.ID || len(hero.ID) != 32 || !hero.UpdatedAt.Equal(hero.CreatedAt) {
		t.Fatalf("created: %+v", hero)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.CharacterCount != 1 || !got.UpdatedAt.Equal(hero.CreatedAt) {
		t.Fatalf("novel after create: %+v", got)
	}

	pause()
	w = doRequest(t, b, http.MethodPost, charactersPath(n.ID), author.Token, characterWith("aliases", nil))
	expectStatus(t, w, http.StatusCreated, "")
	if !strings.Contains(w.Body.String(), `"aliases":[]`) {
		t.Fatalf("null aliases: %s", w.Body.String())
	}
	second := decode[model.Character](t, w)
	createCharacter(t, b, author.Token, n.ID, "Hero") // names need not be unique

	list := decode[[]model.Character](t, doRequest(t, b, http.MethodGet, charactersPath(n.ID), author.Token, nil))
	if len(list) != 3 || list[0].ID != hero.ID || list[1].ID != second.ID {
		t.Fatalf("list order: %+v", list)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.CharacterCount != 3 {
		t.Fatalf("count: %+v", got)
	}

	pause()
	w = doRequest(t, b, http.MethodPut, characterPath(n.ID, hero.ID), author.Token, characterWith("name", " Renamed "))
	expectStatus(t, w, http.StatusOK, "")
	renamed := decode[model.Character](t, w)
	if renamed.Name != "Renamed" || renamed.ID != hero.ID || !renamed.CreatedAt.Equal(hero.CreatedAt) ||
		!renamed.UpdatedAt.After(hero.UpdatedAt) || len(renamed.Aliases) != 0 || renamed.Color != model.CharacterColorTeal {
		t.Fatalf("updated: %+v", renamed)
	}
	if got := getNovel(t, b, author.Token, n.ID); !got.UpdatedAt.Equal(renamed.UpdatedAt) {
		t.Fatalf("novel updatedAt not bumped by update: %+v", got)
	}

	// unknown ids, and a character of another novel of the same author
	for _, path := range []string{characterPath(n.ID, "missing"), characterPath(other.ID, hero.ID)} {
		expectStatus(t, doRequest(t, b, http.MethodPut, path, author.Token, validCharacterInput()), http.StatusNotFound, model.ErrCodeCharacterNotFound)
		expectStatus(t, doRequest(t, b, http.MethodDelete, path, author.Token, nil), http.StatusNotFound, model.ErrCodeCharacterNotFound)
	}
	expectStatus(t, doRequest(t, b, http.MethodPut, characterPath(n.ID, hero.ID), author.Token, map[string]any{"aliases": "x"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	pause()
	beforeDelete := getNovel(t, b, author.Token, n.ID)
	expectStatus(t, doRequest(t, b, http.MethodDelete, characterPath(n.ID, hero.ID), author.Token, nil), http.StatusNoContent, "")
	got := getNovel(t, b, author.Token, n.ID)
	if got.CharacterCount != 2 || !got.UpdatedAt.After(beforeDelete.UpdatedAt) {
		t.Fatalf("novel after delete: %+v", got)
	}
	list = decode[[]model.Character](t, doRequest(t, b, http.MethodGet, charactersPath(n.ID), author.Token, nil))
	if len(list) != 2 || list[0].ID != second.ID {
		t.Fatalf("list after delete: %+v", list)
	}
	if o := getNovel(t, b, author.Token, other.ID); o.CharacterCount != 0 {
		t.Fatalf("other novel: %+v", o)
	}
}

func TestCharacterValidation(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	c := createCharacter(t, b, author.Token, n.ID, "c")

	tenAliases := make([]string, 11)
	for i := range tenAliases {
		tenAliases[i] = fmt.Sprintf("a%d", i)
	}
	ok := []map[string]any{
		characterWith("name", strings.Repeat("名", 50)),
		characterWith("aliases", tenAliases[:10]),
		characterWith("aliases", []string{strings.Repeat("別", 50)}),
		characterWith("aliases", []string{"Li", "li"}),
		characterWith("gender", strings.Repeat("性", 20)),
		characterWith("age", strings.Repeat("歲", 20)),
		characterWith("appearance", strings.Repeat("貌", 2000)),
		characterWith("personality", strings.Repeat("性", 2000)),
		characterWith("background", strings.Repeat("景", 2000)),
		characterWith("notes", strings.Repeat("記", 2000)),
		characterWith("role", "minor"),
		characterWith("color", "slate"),
	}
	for _, body := range ok {
		expectStatus(t, doRequest(t, b, http.MethodPut, characterPath(n.ID, c.ID), author.Token, body), http.StatusOK, "")
	}

	bad := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"empty name", characterWith("name", "  "), "name"},
		{"long name", characterWith("name", strings.Repeat("名", 51)), "name"},
		{"eleven aliases", characterWith("aliases", tenAliases), "aliases"},
		{"empty alias", characterWith("aliases", []string{" "}), "aliases"},
		{"long alias", characterWith("aliases", []string{strings.Repeat("別", 51)}), "aliases"},
		{"duplicate alias", characterWith("aliases", []string{"Li", " Li "}), "aliases"},
		{"unknown role", characterWith("role", "hero"), "role"},
		{"missing role", characterWith("role", ""), "role"},
		{"long gender", characterWith("gender", strings.Repeat("性", 21)), "gender"},
		{"long age", characterWith("age", strings.Repeat("歲", 21)), "age"},
		{"long appearance", characterWith("appearance", strings.Repeat("x", 2001)), "appearance"},
		{"long personality", characterWith("personality", strings.Repeat("x", 2001)), "personality"},
		{"long background", characterWith("background", strings.Repeat("x", 2001)), "background"},
		{"long notes", characterWith("notes", strings.Repeat("x", 2001)), "notes"},
		{"unknown color", characterWith("color", "red"), "color"},
		{"missing color", characterWith("color", ""), "color"},
		{"first bad field wins", map[string]any{"name": "x", "role": "bad", "color": "bad"}, "role"},
	}
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			expectInvalid(t, doRequest(t, b, http.MethodPost, charactersPath(n.ID), author.Token, tc.body), model.ErrCodeInvalidCharacter, tc.field)
			expectInvalid(t, doRequest(t, b, http.MethodPut, characterPath(n.ID, c.ID), author.Token, tc.body), model.ErrCodeInvalidCharacter, tc.field)
		})
	}
	if got := getNovel(t, b, author.Token, n.ID); got.CharacterCount != 1 {
		t.Fatalf("refused creates stored: %+v", got)
	}
}

func TestCharacterLimit(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Crowded")

	// seed up to one below the limit directly through the storage
	snap, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now().UTC()
	for i := range sysctx.MaxCharactersPerNovel - 1 {
		snap.Characters = append(snap.Characters, &sysctx.CharacterRecord{
			ID: fmt.Sprintf("seed-%03d", i), NovelID: n.ID, Name: "c", Aliases: []string{},
			Role: model.CharacterRoleMinor, Color: model.CharacterColorLime, CreatedAt: now, UpdatedAt: now,
		})
	}
	if err := b.Restore(snap); err != nil {
		t.Fatal(err)
	}

	createCharacter(t, b, author.Token, n.ID, "last")
	expectInvalid(t, doRequest(t, b, http.MethodPost, charactersPath(n.ID), author.Token, validCharacterInput()), model.ErrCodeInvalidCharacter, "novel")
	// field validation comes first
	expectInvalid(t, doRequest(t, b, http.MethodPost, charactersPath(n.ID), author.Token, characterWith("name", "")), model.ErrCodeInvalidCharacter, "name")
	if got := getNovel(t, b, author.Token, n.ID); got.CharacterCount != sysctx.MaxCharactersPerNovel {
		t.Fatalf("count: %d", got.CharacterCount)
	}
}

func TestOutlineSave(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	hero := createCharacter(t, b, author.Token, n.ID, "Hero")
	villain := createCharacter(t, b, author.Token, n.ID, "Villain")

	w := doRequest(t, b, http.MethodGet, outlinePath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	want := fmt.Sprintf(`{"novelId":%q,"version":0,"aiPendingNodeIds":[],"nodes":[],"edges":[],"updatedAt":"0001-01-01T00:00:00Z"}`, n.ID)
	if strings.TrimSpace(w.Body.String()) != want {
		t.Fatalf("empty outline:\n got %s\nwant %s", w.Body.String(), want)
	}

	pause()
	nodes := []map[string]any{
		node("e1", "event", map[string]any{"x": 12.5, "y": -40.25, "title": " Opening ", "summary": " it begins ", "timeLabel": " 第一年・春 ", "characterIds": []string{hero.ID, villain.ID}}),
		node("e2", "event", map[string]any{"x": 300, "y": 0}),
		node("w1", "world", map[string]any{"category": "faction", "title": "Sect", "summary": "desc"}),
		node("c1", "character", map[string]any{"characterId": hero.ID, "x": -1e6, "y": 1e6}),
		node("c2", "character", map[string]any{"characterId": villain.ID, "title": "ignored but kept"}),
		node("n1", "note", map[string]any{"summary": "remember", "characterIds": []string{}}),
	}
	edges := []map[string]any{
		link("t1", "e1", "e2", "timeline", map[string]any{"label": " then "}),
		link("b1", "e1", "w1", "branch", nil),
		link("h1", "c1", "e1", "character", map[string]any{"characterId": hero.ID}),
		link("r1", "c1", "c2", "relation", map[string]any{"label": "rivals"}),
		link("r2", "c1", "c2", "relation", nil), // parallel edges are fine
	}
	w = putOutline(t, b, author.Token, n.ID, 0, nodes, edges)
	expectStatus(t, w, http.StatusOK, "")
	body := w.Body.String()
	saved := decode[model.Outline](t, w)
	if saved.Version != 1 || saved.NovelID != n.ID || saved.UpdatedAt.IsZero() || len(saved.Nodes) != 6 || len(saved.Edges) != 5 {
		t.Fatalf("saved: %s", body)
	}
	e1 := saved.Nodes[0]
	if e1.X != 12.5 || e1.Y != -40.25 || e1.Title != "Opening" || e1.Summary != "it begins" || e1.TimeLabel != "第一年・春" ||
		fmt.Sprint(e1.CharacterIDs) != fmt.Sprint([]string{hero.ID, villain.ID}) {
		t.Fatalf("event node: %+v", e1)
	}
	if saved.Nodes[3].X != -1e6 || saved.Nodes[3].CharacterID != hero.ID || saved.Nodes[2].Category != model.WorldCategoryFaction ||
		saved.Edges[0].Label != "then" || saved.Edges[2].CharacterID != hero.ID {
		t.Fatalf("saved values: %s", body)
	}
	// JSON shape: event nodes always carry characterIds, other optional fields are omitted
	var raw struct {
		Nodes []map[string]any `json:"nodes"`
		Edges []map[string]any `json:"edges"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &raw)
	if ids, ok := raw.Nodes[1]["characterIds"].([]any); !ok || len(ids) != 0 {
		t.Fatalf("event node without characters should have characterIds []: %v", raw.Nodes[1])
	}
	for _, key := range []string{"timeLabel", "category", "characterId"} {
		if _, ok := raw.Nodes[1][key]; ok {
			t.Fatalf("event node has %s: %v", key, raw.Nodes[1])
		}
	}
	for _, key := range []string{"timeLabel", "category", "characterId", "characterIds"} {
		if _, ok := raw.Nodes[5][key]; ok {
			t.Fatalf("note node has %s: %v", key, raw.Nodes[5])
		}
	}
	if _, ok := raw.Edges[0]["characterId"]; ok {
		t.Fatalf("timeline edge has characterId: %v", raw.Edges[0])
	}

	w = doRequest(t, b, http.MethodGet, outlinePath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if w.Body.String() != body {
		t.Fatalf("GET differs from PUT:\n got %s\nwant %s", w.Body.String(), body)
	}
	if got := getNovel(t, b, author.Token, n.ID); !got.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("novel updatedAt not bumped by the outline save: %+v vs %v", got, saved.UpdatedAt)
	}

	// a stale version is refused and changes nothing
	expectStatus(t, putOutline(t, b, author.Token, n.ID, 0, nil, nil), http.StatusConflict, model.ErrCodeOutlineConflict)
	expectStatus(t, putOutline(t, b, author.Token, n.ID, 2, nil, nil), http.StatusConflict, model.ErrCodeOutlineConflict)
	if got := doRequest(t, b, http.MethodGet, outlinePath(n.ID), author.Token, nil).Body.String(); got != body {
		t.Fatalf("conflict changed the outline: %s", got)
	}

	w = putOutline(t, b, author.Token, n.ID, 1, nil, nil)
	expectStatus(t, w, http.StatusOK, "")
	if o := decode[model.Outline](t, w); o.Version != 2 || len(o.Nodes) != 0 {
		t.Fatalf("second save: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodPut, outlinePath(n.ID), author.Token, map[string]any{"version": 2, "nodes": []map[string]any{{"id": "a", "x": "left"}}}),
		http.StatusBadRequest, model.ErrCodeInvalidRequest)
}

func TestOutlineValidation(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	other := createNovel(t, b, author.Token, "Other")
	c := createCharacter(t, b, author.Token, n.ID, "c")
	foreign := createCharacter(t, b, author.Token, other.ID, "f")

	many := func(count int, mk func(i int) map[string]any) []map[string]any {
		out := make([]map[string]any, count)
		for i := range out {
			out[i] = mk(i)
		}
		return out
	}
	twoNodes := []map[string]any{node("a", "event", nil), node("b", "event", nil)}

	ok := []struct {
		name         string
		nodes, edges []map[string]any
	}{
		{"500 nodes", many(500, func(i int) map[string]any { return node(fmt.Sprintf("n%d", i), "note", nil) }), nil},
		{"2000 edges", twoNodes, many(2000, func(i int) map[string]any { return link(fmt.Sprintf("e%d", i), "a", "b", "relation", nil) })},
		{"64-char id", []map[string]any{node(strings.Repeat("i", 64), "note", nil)}, nil},
		{"limits", []map[string]any{node("a", "event", map[string]any{
			"title": strings.Repeat("題", 100), "summary": strings.Repeat("字", 2000), "timeLabel": strings.Repeat("時", 50)})}, nil},
		{"50-rune label", twoNodes, []map[string]any{link("e", "a", "b", "timeline", map[string]any{"label": strings.Repeat("標", 50)})}},
		{"empty optional values on other kinds", []map[string]any{node("a", "note", map[string]any{"timeLabel": "", "category": "", "characterId": "", "characterIds": []string{}})}, nil},
	}
	version := 0
	for _, tc := range ok {
		w := putOutline(t, b, author.Token, n.ID, version, tc.nodes, tc.edges)
		expectStatus(t, w, http.StatusOK, "")
		version++
	}

	bad := []struct {
		name         string
		nodes, edges []map[string]any
		field        string
	}{
		{"501 nodes", many(501, func(i int) map[string]any { return node(fmt.Sprintf("n%d", i), "note", nil) }), nil, "nodes"},
		{"2001 edges", twoNodes, many(2001, func(i int) map[string]any { return link(fmt.Sprintf("e%d", i), "a", "b", "relation", nil) }), "edges"},
		{"empty node id", []map[string]any{node("", "note", nil)}, nil, "nodes"},
		{"65-char node id", []map[string]any{node(strings.Repeat("i", 65), "note", nil)}, nil, "nodes"},
		{"duplicate node id", []map[string]any{node("a", "note", nil), node("a", "event", nil)}, nil, "a"},
		{"unknown node kind", []map[string]any{node("a", "chapter", nil)}, nil, "a"},
		{"missing node kind", []map[string]any{node("a", "", nil)}, nil, "a"},
		{"long title", []map[string]any{node("a", "event", map[string]any{"title": strings.Repeat("題", 101)})}, nil, "a"},
		{"long summary", []map[string]any{node("a", "note", map[string]any{"summary": strings.Repeat("字", 2001)})}, nil, "a"},
		{"long timeLabel", []map[string]any{node("a", "event", map[string]any{"timeLabel": strings.Repeat("時", 51)})}, nil, "a"},
		{"timeLabel on a world node", []map[string]any{node("a", "world", map[string]any{"timeLabel": "x"})}, nil, "a"},
		{"world node without category", []map[string]any{node("a", "world", map[string]any{"category": nil})}, nil, "a"},
		{"unknown category", []map[string]any{node("a", "world", map[string]any{"category": "city"})}, nil, "a"},
		{"category on an event node", []map[string]any{node("a", "event", map[string]any{"category": "item"})}, nil, "a"},
		{"character node without characterId", []map[string]any{node("a", "character", nil)}, nil, "a"},
		{"character node of another novel", []map[string]any{node("a", "character", map[string]any{"characterId": foreign.ID})}, nil, "a"},
		{"characterId on a note", []map[string]any{node("a", "note", map[string]any{"characterId": c.ID})}, nil, "a"},
		{"unknown event character", []map[string]any{node("a", "event", map[string]any{"characterIds": []string{c.ID, "ghost"}})}, nil, "a"},
		{"duplicate event character", []map[string]any{node("a", "event", map[string]any{"characterIds": []string{c.ID, c.ID}})}, nil, "a"},
		{"characterIds on a character node", []map[string]any{node("a", "character", map[string]any{"characterId": c.ID, "characterIds": []string{c.ID}})}, nil, "a"},
		{"second node is the bad one", []map[string]any{node("ok", "note", nil), node("bad", "note", map[string]any{"category": "item"})}, nil, "bad"},
		{"empty edge id", twoNodes, []map[string]any{link("", "a", "b", "timeline", nil)}, "edges"},
		{"65-char edge id", twoNodes, []map[string]any{link(strings.Repeat("e", 65), "a", "b", "timeline", nil)}, "edges"},
		{"duplicate edge id", twoNodes, []map[string]any{link("e", "a", "b", "timeline", nil), link("e", "b", "a", "timeline", nil)}, "e"},
		{"missing source", twoNodes, []map[string]any{link("e", "zzz", "b", "timeline", nil)}, "e"},
		{"missing target", twoNodes, []map[string]any{link("e", "a", "zzz", "timeline", nil)}, "e"},
		{"self loop", twoNodes, []map[string]any{link("e", "a", "a", "timeline", nil)}, "e"},
		{"unknown edge kind", twoNodes, []map[string]any{link("e", "a", "b", "arrow", nil)}, "e"},
		{"long label", twoNodes, []map[string]any{link("e", "a", "b", "timeline", map[string]any{"label": strings.Repeat("標", 51)})}, "e"},
		{"character edge without characterId", twoNodes, []map[string]any{link("e", "a", "b", "character", nil)}, "e"},
		{"character edge of another novel", twoNodes, []map[string]any{link("e", "a", "b", "character", map[string]any{"characterId": foreign.ID})}, "e"},
		{"characterId on a timeline edge", twoNodes, []map[string]any{link("e", "a", "b", "timeline", map[string]any{"characterId": c.ID})}, "e"},
		{"node problems before edge problems", []map[string]any{node("a", "chapter", nil)}, []map[string]any{link("", "a", "a", "x", nil)}, "a"},
	}
	before := getOutline(t, b, author.Token, n.ID)
	for _, tc := range bad {
		t.Run(tc.name, func(t *testing.T) {
			expectInvalid(t, putOutline(t, b, author.Token, n.ID, version, tc.nodes, tc.edges), model.ErrCodeInvalidOutline, tc.field)
		})
	}
	if after := getOutline(t, b, author.Token, n.ID); after.Version != before.Version || !after.UpdatedAt.Equal(before.UpdatedAt) {
		t.Fatalf("refused saves changed the outline: %+v", after)
	}
}

func TestDeleteCharacterCleansOutline(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	hero := createCharacter(t, b, author.Token, n.ID, "Hero")
	friend := createCharacter(t, b, author.Token, n.ID, "Friend")
	unused := createCharacter(t, b, author.Token, n.ID, "Unused")

	nodes := []map[string]any{
		node("ch", "character", map[string]any{"characterId": hero.ID}),
		node("cf", "character", map[string]any{"characterId": friend.ID}),
		node("e1", "event", map[string]any{"characterIds": []string{hero.ID, friend.ID}}),
		node("e2", "event", map[string]any{"characterIds": []string{hero.ID}}),
		node("w", "world", nil),
	}
	edges := []map[string]any{
		link("x1", "ch", "e1", "relation", nil),                                     // touches hero's node
		link("x2", "e1", "e2", "character", map[string]any{"characterId": hero.ID}), // hero's line
		link("x3", "e1", "w", "timeline", nil),                                      // kept
		link("x4", "cf", "e2", "character", map[string]any{"characterId": friend.ID}),
	}
	expectStatus(t, putOutline(t, b, author.Token, n.ID, 0, nodes, edges), http.StatusOK, "")
	pause()

	expectStatus(t, doRequest(t, b, http.MethodDelete, characterPath(n.ID, hero.ID), author.Token, nil), http.StatusNoContent, "")
	o := getOutline(t, b, author.Token, n.ID)
	var nodeIDs, edgeIDs []string
	for _, nd := range o.Nodes {
		nodeIDs = append(nodeIDs, nd.ID)
	}
	for _, e := range o.Edges {
		edgeIDs = append(edgeIDs, e.ID)
	}
	if o.Version != 2 || fmt.Sprint(nodeIDs) != "[cf e1 e2 w]" || fmt.Sprint(edgeIDs) != "[x3 x4]" ||
		fmt.Sprint(o.Nodes[1].CharacterIDs) != fmt.Sprint([]string{friend.ID}) || o.Nodes[2].CharacterIDs == nil || len(o.Nodes[2].CharacterIDs) != 0 {
		t.Fatalf("outline after delete: %+v", o)
	}
	if got := getNovel(t, b, author.Token, n.ID); !got.UpdatedAt.Equal(o.UpdatedAt) || got.CharacterCount != 2 {
		t.Fatalf("novel: %+v (outline updatedAt %v)", got, o.UpdatedAt)
	}

	// an editor still holding version 1 gets a conflict
	expectStatus(t, putOutline(t, b, author.Token, n.ID, 1, nodes, edges), http.StatusConflict, model.ErrCodeOutlineConflict)
	// saving a reference to the deleted character is refused
	expectInvalid(t, putOutline(t, b, author.Token, n.ID, 2, nodes[:1], nil), model.ErrCodeInvalidOutline, "ch")

	// deleting a character the outline does not use leaves its version alone
	expectStatus(t, doRequest(t, b, http.MethodDelete, characterPath(n.ID, unused.ID), author.Token, nil), http.StatusNoContent, "")
	if again := getOutline(t, b, author.Token, n.ID); again.Version != 2 || !again.UpdatedAt.Equal(o.UpdatedAt) {
		t.Fatalf("unrelated delete changed the outline: %+v", again)
	}
}

func TestDeleteNovelRemovesEverything(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "Gone")
	kept := createNovel(t, b, author.Token, "Kept")
	c := createCharacter(t, b, author.Token, n.ID, "c")
	kc := createCharacter(t, b, author.Token, kept.ID, "k")
	expectStatus(t, putOutline(t, b, author.Token, n.ID, 0, []map[string]any{node("a", "character", map[string]any{"characterId": c.ID})}, nil), http.StatusOK, "")

	expectStatus(t, doRequest(t, b, http.MethodDelete, novelPath(n.ID), author.Token, nil), http.StatusNoContent, "")
	for _, path := range []string{novelPath(n.ID), charactersPath(n.ID), outlinePath(n.ID)} {
		expectStatus(t, doRequest(t, b, http.MethodGet, path, author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	}
	expectStatus(t, doRequest(t, b, http.MethodDelete, characterPath(n.ID, c.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)

	snap, err := b.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if len(snap.Novels) != 1 || len(snap.Characters) != 1 || snap.Characters[0].ID != kc.ID || len(snap.Outlines) != 0 {
		t.Fatalf("left over: %+v %+v %+v", snap.Novels, snap.Characters, snap.Outlines)
	}
}
