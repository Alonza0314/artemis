package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"
	"strings"
	"testing"
)

const aiTokensPath = "/api/me/ai-tokens"

func revisionsPath(novelID string) string { return novelPath(novelID) + "/revisions" }
func aiReviewPath(novelID string) string  { return novelPath(novelID) + "/ai-review" }

func TestAiTokenRoutes(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	n := createNovel(t, b, author.Token, "Mine")

	// author only
	for _, r := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, aiTokensPath, nil},
		{http.MethodPost, aiTokensPath, map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}},
		{http.MethodDelete, aiTokensPath + "/x", nil},
	} {
		expectStatus(t, doRequest(t, b, r.method, r.path, "", r.body), http.StatusUnauthorized, model.ErrCodeUnauthorized)
		expectStatus(t, doRequest(t, b, r.method, r.path, reader.Token, r.body), http.StatusForbidden, model.ErrCodeNotAuthor)
	}

	expectStatus(t, doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, "garbage"), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	w := doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, map[string]any{"name": "", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0})
	expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidAiToken)
	if e := decode[model.ErrorResponse](t, w); e.Field != "name" {
		t.Fatalf("field: %+v", e)
	}
	w = doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, map[string]any{"name": "x", "allNovels": false, "novelIds": []string{"ghost"}, "expiresInDays": 0})
	expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidAiToken)
	if e := decode[model.ErrorResponse](t, w); e.Field != "novelIds" {
		t.Fatalf("field: %+v", e)
	}

	w = doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, map[string]any{"name": "Claude", "allNovels": false, "novelIds": []string{n.ID}, "expiresInDays": 7})
	expectStatus(t, w, http.StatusCreated, "")
	created := decode[model.CreatedAiToken](t, w)
	if !strings.HasPrefix(created.Secret, "artm_") || created.Token.Prefix != created.Secret[:9] || created.Token.ExpiresAt == nil {
		t.Fatalf("created: %s", w.Body.String())
	}

	w = doRequest(t, b, http.MethodGet, aiTokensPath, author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.Contains(w.Body.String(), created.Secret) || strings.Contains(w.Body.String(), "tokenHash") || strings.Contains(w.Body.String(), "lastUsedAt") {
		t.Fatalf("list leaks: %s", w.Body.String())
	}
	if list := decode[[]model.AiToken](t, w); len(list) != 1 || list[0].ID != created.Token.ID || list[0].NovelIDs[0] != n.ID {
		t.Fatalf("list: %s", w.Body.String())
	}

	// the secret is not a JWT: it does not open the web API
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", created.Secret, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	other := newAuthorUser(t, b, "other")
	expectStatus(t, doRequest(t, b, http.MethodDelete, aiTokensPath+"/"+created.Token.ID, other.Token, nil), http.StatusNotFound, model.ErrCodeAiTokenNotFound)
	expectStatus(t, doRequest(t, b, http.MethodDelete, aiTokensPath+"/"+created.Token.ID, author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, aiTokensPath+"/"+created.Token.ID, author.Token, nil), http.StatusNotFound, model.ErrCodeAiTokenNotFound)
	_, _, errDetail := b.Processor.AuthenticateAiToken(created.Secret)
	if errDetail == nil {
		t.Fatal("revoked token still works")
	}

	for range 20 {
		expectStatus(t, doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}), http.StatusCreated, "")
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, aiTokensPath, author.Token, map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}), http.StatusBadRequest, model.ErrCodeAiTokenLimit)
}

func TestRevisionRoutes(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	bob := newAuthorUser(t, b, "bob")
	n := createNovel(t, b, author.Token, "N")
	note := createNote(t, b, author.Token, n.ID, "t", "c")
	expectStatus(t, putNote(t, b, author.Token, n.ID, note.ID, 1, "t2", "c2", false), http.StatusOK, "")

	w := doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	page := decode[model.RevisionPage](t, w)
	if len(page.Items) != 3 || page.LatestSeq != 3 || page.HasMore || page.Items[0].Action != model.RevisionActionUpdate ||
		page.Items[0].Actor.Kind != model.RevisionActorAuthor || page.Items[0].Summary != "t2" {
		t.Fatalf("page: %s", w.Body.String())
	}
	if strings.Contains(w.Body.String(), `"before"`) || strings.Contains(w.Body.String(), `"sessionId"`) {
		t.Fatalf("summaries carry snapshots or empty fields: %s", w.Body.String())
	}
	w = doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?limit=1&after=1&actor=author", author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if page := decode[model.RevisionPage](t, w); len(page.Items) != 1 || !page.HasMore || page.LatestSeq != 3 {
		t.Fatalf("filtered: %s", w.Body.String())
	}
	w = doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?actor=ai", author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"items":[]`) || !strings.Contains(w.Body.String(), `"latestSeq":3`) {
		t.Fatalf("ai filter: %s", w.Body.String())
	}
	for _, q := range []string{"limit=0", "limit=101", "limit=x", "actor=robot", "actor=", "after=-1", "before=x", "after=1.5"} {
		expectStatus(t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?"+q, author.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}

	upd := page.Items[0]
	w = doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"/"+upd.ID, author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	full := decode[model.Revision](t, w)
	if full.ID != upd.ID || !strings.Contains(string(full.Before), `"title":"t"`) || !strings.Contains(string(full.After), `"title":"t2"`) {
		t.Fatalf("revision: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"/nope", author.Token, nil), http.StatusNotFound, model.ErrCodeRevisionNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/nope/restore", author.Token, map[string]any{}), http.StatusNotFound, model.ErrCodeRevisionNotFound)

	// restore accepts {} or no body
	w = doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/"+upd.ID+"/restore", author.Token, map[string]any{})
	expectStatus(t, w, http.StatusOK, "")
	restored := decode[model.RevisionSummary](t, w)
	if restored.Action != model.RevisionActionRestore || restored.Seq != 4 || restored.Target != model.RevisionTargetNote {
		t.Fatalf("restore: %s", w.Body.String())
	}
	if got := getNote(t, b, author.Token, n.ID, note.ID); got.Title != "t" || got.Content != "c" || got.Version != 3 {
		t.Fatalf("restored note: %+v", got)
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/"+upd.ID+"/restore", author.Token, nil), http.StatusOK, "")
	create := page.Items[2]
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/"+create.ID+"/restore", author.Token, map[string]any{}), http.StatusBadRequest, model.ErrCodeRevisionNotRestorable)

	// undo-session
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, map[string]any{}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, map[string]any{"sessionId": ""}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, map[string]any{"sessionId": "nope"}), http.StatusNotFound, model.ErrCodeRevisionNotFound)

	// ai-review
	for _, body := range []any{map[string]any{"target": "note"}, map[string]any{"target": "outline"}, map[string]any{"target": "character", "targetId": ""}, map[string]any{"target": "robot"}, nil} {
		expectStatus(t, doRequest(t, b, http.MethodPost, aiReviewPath(n.ID), author.Token, body), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	for _, body := range []any{map[string]any{}, map[string]any{"target": "novel"}, map[string]any{"target": "note", "targetId": note.ID}} {
		expectStatus(t, doRequest(t, b, http.MethodPost, aiReviewPath(n.ID), author.Token, body), http.StatusNoContent, "")
	}

	// author only, ownership
	requests := []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, revisionsPath(n.ID), nil},
		{http.MethodGet, revisionsPath(n.ID) + "/" + upd.ID, nil},
		{http.MethodPost, revisionsPath(n.ID) + "/" + upd.ID + "/restore", map[string]any{}},
		{http.MethodPost, revisionsPath(n.ID) + "/undo-session", map[string]any{"sessionId": "x"}},
		{http.MethodPost, aiReviewPath(n.ID), map[string]any{}},
	}
	for _, r := range requests {
		expectStatus(t, doRequest(t, b, r.method, r.path, "", r.body), http.StatusUnauthorized, model.ErrCodeUnauthorized)
		expectStatus(t, doRequest(t, b, r.method, r.path, reader.Token, r.body), http.StatusForbidden, model.ErrCodeNotAuthor)
		expectStatus(t, doRequest(t, b, r.method, r.path, bob.Token, r.body), http.StatusNotFound, model.ErrCodeNovelNotFound)
	}
	missing := strings.Replace(revisionsPath(n.ID), n.ID, "missing", 1)
	expectStatus(t, doRequest(t, b, http.MethodGet, missing, author.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
}

func TestAiPendingFieldsInResponses(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")

	for _, path := range []string{novelsPath, novelPath(n.ID)} {
		w := doRequest(t, b, http.MethodGet, path, author.Token, nil)
		expectStatus(t, w, http.StatusOK, "")
		if !strings.Contains(w.Body.String(), `"aiPending":false`) || !strings.Contains(w.Body.String(), `"aiPendingCount":0`) {
			t.Fatalf("%s: %s", path, w.Body.String())
		}
	}
	note := createNote(t, b, author.Token, n.ID, "t", "c")
	w := doRequest(t, b, http.MethodGet, notesPath(n.ID), author.Token, nil)
	if !strings.Contains(w.Body.String(), `"aiPending":false`) {
		t.Fatalf("notes: %s", w.Body.String())
	}
	if w := doRequest(t, b, http.MethodGet, notePath(n.ID, note.ID), author.Token, nil); !strings.Contains(w.Body.String(), `"aiPending":false`) {
		t.Fatalf("note: %s", w.Body.String())
	}
	createCharacter(t, b, author.Token, n.ID, "Hero")
	if w := doRequest(t, b, http.MethodGet, charactersPath(n.ID), author.Token, nil); !strings.Contains(w.Body.String(), `"aiPending":false`) {
		t.Fatalf("characters: %s", w.Body.String())
	}
	if w := doRequest(t, b, http.MethodGet, outlinePath(n.ID), author.Token, nil); !strings.Contains(w.Body.String(), `"aiPendingNodeIds":[]`) {
		t.Fatalf("outline: %s", w.Body.String())
	}

	// an AI change (through the processor, as the MCP layer will) shows up
	// in the web API
	created, errDetail := b.Processor.CreateMyAiToken(author.User.ID, &model.RequestCreateAiToken{Name: "c", AllNovels: true})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	_, tok, errDetail := b.Processor.AuthenticateAiToken(created.Secret)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	aiNote, errDetail := b.Processor.CreateMyNote(processor.AIActor(tok), n.ID, &model.RequestCreateNote{Title: "by ai", Content: ""})
	if errDetail != nil || !aiNote.AiPending {
		t.Fatalf("ai note: %+v %+v", aiNote, errDetail)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 1 || got.AiPending {
		t.Fatalf("novel: %+v", got)
	}
	if got := getNote(t, b, author.Token, n.ID, aiNote.ID); !got.AiPending {
		t.Fatalf("note: %+v", got)
	}
	w = doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?actor=ai", author.Token, nil)
	page := decode[model.RevisionPage](t, w)
	if len(page.Items) != 1 || page.Items[0].Actor.TokenName != "c" || page.Items[0].Actor.TokenID != tok.ID || page.Items[0].SessionID == "" {
		t.Fatalf("ai revisions: %s", w.Body.String())
	}
	// the author's edit clears the mark
	expectStatus(t, putNote(t, b, author.Token, n.ID, aiNote.ID, 1, "mine", "", false), http.StatusOK, "")
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 0 {
		t.Fatalf("after author edit: %+v", got)
	}
	// undo the AI session over HTTP: the note is deleted again
	w = doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, map[string]any{"sessionId": page.Items[0].SessionID})
	expectStatus(t, w, http.StatusOK, "")
	if resp := decode[model.UndoSessionResponse](t, w); resp.Restored != 1 || resp.Skipped != 0 {
		t.Fatalf("undo: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, notePath(n.ID, aiNote.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeNoteNotFound)
}
