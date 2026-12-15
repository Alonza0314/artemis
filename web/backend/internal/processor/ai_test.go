package processor

import (
	"backend/internal/context"
	"backend/model"
	"bytes"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"
)

// ---- helpers ----

func mustAuthor(t *testing.T, p *Processor, username string) *model.User {
	t.Helper()
	u := mustRegister(t, p, username, "password")
	if _, errDetail := p.SetAuthor(u.ID, true); errDetail != nil {
		t.Fatalf("set author: %+v", errDetail)
	}
	u.IsAuthor = true
	return u
}

func mustToken(t *testing.T, p *Processor, userID string, req *model.RequestCreateAiToken) (*context.ApiTokenRecord, string) {
	t.Helper()
	created, errDetail := p.CreateMyAiToken(userID, req)
	if errDetail != nil {
		t.Fatalf("create token: %+v", errDetail)
	}
	_, rec, errDetail := p.AuthenticateAiToken(created.Secret)
	if errDetail != nil {
		t.Fatalf("authenticate: %+v", errDetail)
	}
	return rec, created.Secret
}

func aiActor(t *testing.T, p *Processor, userID, name string) Actor {
	t.Helper()
	rec, _ := mustToken(t, p, userID, &model.RequestCreateAiToken{Name: name, AllNovels: true})
	return AIActor(rec)
}

func mustNovel(t *testing.T, p *Processor, actor Actor, title string) *model.Novel {
	t.Helper()
	n, errDetail := p.CreateMyNovel(actor, &model.RequestCreateNovel{Title: title})
	if errDetail != nil {
		t.Fatalf("create novel: %+v", errDetail)
	}
	return n
}

func mustNote(t *testing.T, p *Processor, actor Actor, novelID, title, content string) *model.Note {
	t.Helper()
	n, errDetail := p.CreateMyNote(actor, novelID, &model.RequestCreateNote{Title: title, Content: content})
	if errDetail != nil {
		t.Fatalf("create note: %+v", errDetail)
	}
	return n
}

func mustUpdateNote(t *testing.T, p *Processor, actor Actor, novelID, noteID string, version int, title, content string) *model.Note {
	t.Helper()
	n, errDetail := p.UpdateMyNote(actor, novelID, noteID, &model.RequestNote{Version: version, Title: title, Content: content})
	if errDetail != nil {
		t.Fatalf("update note: %+v", errDetail)
	}
	return n
}

func charReq(name string) *model.RequestCharacter {
	return &model.RequestCharacter{Name: name, Aliases: []string{}, Role: model.CharacterRoleSupporting, Color: model.CharacterColorTeal}
}

func mustCharacter(t *testing.T, p *Processor, actor Actor, novelID, name string) *model.Character {
	t.Helper()
	c, errDetail := p.CreateMyCharacter(actor, novelID, charReq(name))
	if errDetail != nil {
		t.Fatalf("create character: %+v", errDetail)
	}
	return c
}

func mustOutline(t *testing.T, p *Processor, actor Actor, novelID string, version int, nodes []model.OutlineNode, edges []model.OutlineEdge) *model.Outline {
	t.Helper()
	o, errDetail := p.SaveMyOutline(actor, novelID, &model.RequestOutline{Version: version, Nodes: nodes, Edges: edges})
	if errDetail != nil {
		t.Fatalf("save outline: %+v", errDetail)
	}
	return o
}

func revisions(t *testing.T, p *Processor, userID, novelID string, q context.RevisionQuery) []model.RevisionSummary {
	t.Helper()
	page, errDetail := p.ListMyRevisions(userID, novelID, q)
	if errDetail != nil {
		t.Fatalf("list revisions: %+v", errDetail)
	}
	return page.Items
}

func revisionOf(t *testing.T, items []model.RevisionSummary, target model.RevisionTarget, targetID string, action model.RevisionAction) model.RevisionSummary {
	t.Helper()
	for _, r := range items {
		if r.Target == target && r.TargetID == targetID && r.Action == action {
			return r
		}
	}
	t.Fatalf("no %s revision of %s %s in %+v", action, target, targetID, items)
	return model.RevisionSummary{}
}

func event(id string, chars ...string) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: model.OutlineNodeEvent, Title: id, CharacterIDs: append([]string{}, chars...)}
}

func charNodeOf(id, charID string) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: model.OutlineNodeCharacter, CharacterID: charID}
}

// ---- AI tokens ----

func TestAiTokenCreateValidation(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	bob := mustAuthor(t, p, "bob")
	mine := mustNovel(t, p, AuthorActor(alice.ID), "Mine")
	theirs := mustNovel(t, p, AuthorActor(bob.ID), "Theirs")

	cases := []struct {
		name  string
		req   model.RequestCreateAiToken
		field string
	}{
		{"blank name", model.RequestCreateAiToken{Name: "  ", AllNovels: true}, "name"},
		{"long name", model.RequestCreateAiToken{Name: strings.Repeat("字", 51), AllNovels: true}, "name"},
		{"negative expiry", model.RequestCreateAiToken{Name: "x", AllNovels: true, ExpiresInDays: -1}, "expiresInDays"},
		{"long expiry", model.RequestCreateAiToken{Name: "x", AllNovels: true, ExpiresInDays: 366}, "expiresInDays"},
		{"no novels", model.RequestCreateAiToken{Name: "x", NovelIDs: []string{}}, "novelIds"},
		{"too many novels", model.RequestCreateAiToken{Name: "x", NovelIDs: func() []string {
			ids := make([]string, 51)
			for i := range ids {
				ids[i] = strings.Repeat("a", i+1)
			}
			return ids
		}()}, "novelIds"},
		{"someone else's novel", model.RequestCreateAiToken{Name: "x", NovelIDs: []string{mine.ID, theirs.ID}}, "novelIds"},
		{"missing novel", model.RequestCreateAiToken{Name: "x", NovelIDs: []string{"ghost"}}, "novelIds"},
	}
	for _, tc := range cases {
		_, errDetail := p.CreateMyAiToken(alice.ID, &tc.req)
		expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidAiToken)
		if errDetail.Field != tc.field {
			t.Fatalf("%s: field %q", tc.name, errDetail.Field)
		}
	}

	created, errDetail := p.CreateMyAiToken(alice.ID, &model.RequestCreateAiToken{
		Name: " Claude ", NovelIDs: []string{mine.ID, mine.ID}, ExpiresInDays: 30,
	})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	tok := created.Token
	if !strings.HasPrefix(created.Secret, "artm_") || len(created.Secret) != 5+43 || tok.Prefix != created.Secret[:9] ||
		tok.Name != "Claude" || tok.AllNovels || !slices.Equal(tok.NovelIDs, []string{mine.ID}) ||
		tok.ExpiresAt == nil || tok.ExpiresAt.Sub(tok.CreatedAt) != 30*24*time.Hour || tok.LastUsedAt != nil {
		t.Fatalf("created: %+v %s", tok, created.Secret)
	}
	// only the hash is stored
	snap, _ := p.Snapshot()
	if len(snap.ApiTokens) != 1 || snap.ApiTokens[0].TokenHash != hashAiTokenSecret(created.Secret) ||
		strings.Contains(snap.ApiTokens[0].TokenHash, created.Secret) {
		t.Fatalf("stored: %+v", snap.ApiTokens)
	}

	all, errDetail := p.CreateMyAiToken(alice.ID, &model.RequestCreateAiToken{Name: "all", AllNovels: true, NovelIDs: []string{"ignored"}})
	if errDetail != nil || !all.Token.AllNovels || len(all.Token.NovelIDs) != 0 || all.Token.ExpiresAt != nil {
		t.Fatalf("all novels: %+v %+v", all, errDetail)
	}

	list, errDetail := p.ListMyAiTokens(alice.ID)
	if errDetail != nil || len(list) != 2 || list[0].ID != tok.ID || list[1].ID != all.Token.ID {
		t.Fatalf("list: %+v", list)
	}
	if list, _ := p.ListMyAiTokens(bob.ID); len(list) != 0 {
		t.Fatalf("bob sees: %+v", list)
	}

	// limit
	for range context.MaxApiTokensPerUser - 2 {
		if _, errDetail := p.CreateMyAiToken(alice.ID, &model.RequestCreateAiToken{Name: "x", AllNovels: true}); errDetail != nil {
			t.Fatal(errDetail)
		}
	}
	_, errDetail = p.CreateMyAiToken(alice.ID, &model.RequestCreateAiToken{Name: "x", AllNovels: true})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeAiTokenLimit)

	// delete: another user's token is not found
	expectErr(t, p.DeleteMyAiToken(bob.ID, tok.ID), http.StatusNotFound, model.ErrCodeAiTokenNotFound)
	if errDetail := p.DeleteMyAiToken(alice.ID, tok.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	expectErr(t, p.DeleteMyAiToken(alice.ID, tok.ID), http.StatusNotFound, model.ErrCodeAiTokenNotFound)
	_, _, errDetail = p.AuthenticateAiToken(created.Secret)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

func TestAuthenticateAiToken(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	alice := mustAuthor(t, p, "alice")
	n := mustNovel(t, p, AuthorActor(alice.ID), "N")
	created, errDetail := p.CreateMyAiToken(alice.ID, &model.RequestCreateAiToken{Name: "c", NovelIDs: []string{n.ID}})
	if errDetail != nil {
		t.Fatal(errDetail)
	}

	user, tok, errDetail := p.AuthenticateAiToken(created.Secret)
	if errDetail != nil || user.ID != alice.ID || tok.ID != created.Token.ID || tok.LastUsedAt == nil {
		t.Fatalf("auth: %+v %+v %+v", user, tok, errDetail)
	}
	firstUse := *tok.LastUsedAt
	// touched at most once a minute
	_, tok, _ = p.AuthenticateAiToken(created.Secret)
	if !tok.LastUsedAt.Equal(firstUse) {
		t.Fatalf("touched again: %v %v", tok.LastUsedAt, firstUse)
	}
	if list, _ := p.ListMyAiTokens(alice.ID); list[0].LastUsedAt == nil || !list[0].LastUsedAt.Equal(firstUse) {
		t.Fatalf("lastUsedAt not stored: %+v", list[0])
	}
	if !TokenAllowsNovel(tok, n.ID) || TokenAllowsNovel(tok, "other") || TokenAllowsNovel(nil, n.ID) {
		t.Fatal("scope")
	}
	// a token whose only novel was deleted grants nothing else (its empty
	// remainder is never "all novels")
	if errDetail := p.DeleteMyNovel(alice.ID, n.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	other := mustNovel(t, p, AuthorActor(alice.ID), "Other")
	_, tok, _ = p.AuthenticateAiToken(created.Secret)
	if TokenAllowsNovel(tok, other.ID) || TokenAllowsNovel(tok, "") || tok.AllowsNovel("anything") {
		t.Fatal("scope widened after its novel was deleted")
	}

	for _, bad := range []string{"", "artm_", "artm_nope", "garbage", strings.ToUpper(created.Secret)} {
		_, _, errDetail := p.AuthenticateAiToken(bad)
		expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
	}

	// expired
	past := time.Now().UTC().Add(-time.Minute)
	expired := &context.ApiTokenRecord{ID: "exp", UserID: alice.ID, Name: "old", Prefix: "artm_xxxx",
		TokenHash: hashAiTokenSecret("artm_expired"), AllNovels: true, CreatedAt: past.Add(-time.Hour), ExpiresAt: &past}
	if err := p.CreateApiToken(expired); err != nil {
		t.Fatal(err)
	}
	_, _, errDetail = p.AuthenticateAiToken("artm_expired")
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// the owner turns the author area off: 403; disabled: 401
	if _, errDetail := p.SetAuthor(alice.ID, false); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, _, errDetail = p.AuthenticateAiToken(created.Secret)
	expectErr(t, errDetail, http.StatusForbidden, model.ErrCodeNotAuthor)
	if _, errDetail := p.SetAuthor(alice.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserStatus(admin.ID, alice.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, _, errDetail = p.AuthenticateAiToken(created.Secret)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

// ---- revisions ----

func TestRevisionRecording(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	ai := aiActor(t, p, alice.ID, "Claude")
	ai2 := aiActor(t, p, alice.ID, "Other")

	n := mustNovel(t, p, author, "N")
	note := mustNote(t, p, author, n.ID, "", "# First line\n\nbody")
	note = mustUpdateNote(t, p, author, n.ID, note.ID, 1, "", "second")
	note = mustUpdateNote(t, p, author, n.ID, note.ID, 2, "Titled", "third")

	items := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{})
	// create novel, create note, one merged update
	if len(items) != 3 {
		t.Fatalf("items: %+v", items)
	}
	upd := items[0]
	if upd.Action != model.RevisionActionUpdate || upd.Target != model.RevisionTargetNote || upd.Summary != "Titled" ||
		upd.Actor.Kind != model.RevisionActorAuthor || upd.Actor.TokenID != "" || upd.SessionID != "" || upd.Seq != 3 {
		t.Fatalf("update: %+v", upd)
	}
	if items[1].Summary != "# First line" || items[1].Action != model.RevisionActionCreate {
		t.Fatalf("create summary: %+v", items[1])
	}
	full, errDetail := p.GetMyRevision(alice.ID, n.ID, upd.ID)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	var before, after model.Note
	if err := json.Unmarshal(full.Before, &before); err != nil || before.Content != "# First line\n\nbody" || before.Version != 1 {
		t.Fatalf("merged revision keeps the first before: %s", full.Before)
	}
	if err := json.Unmarshal(full.After, &after); err != nil || after.Content != "third" || after.Version != 3 {
		t.Fatalf("merged revision has the last after: %s", full.After)
	}
	created, _ := p.GetMyRevision(alice.ID, n.ID, items[1].ID)
	if created.Before != nil || created.After == nil {
		t.Fatalf("create has no before: %+v", created)
	}

	// AI updates never merge and share a session per token
	note = mustUpdateNote(t, p, ai, n.ID, note.ID, note.Version, "AI 1", "x")
	note = mustUpdateNote(t, p, ai, n.ID, note.ID, note.Version, "AI 2", "y")
	mustUpdateNote(t, p, ai2, n.ID, note.ID, note.Version, "AI 3", "z")
	aiItems := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{ActorKind: ActorAI})
	if len(aiItems) != 3 {
		t.Fatalf("ai items: %+v", aiItems)
	}
	if aiItems[1].SessionID == "" || aiItems[1].SessionID != aiItems[2].SessionID || aiItems[0].SessionID == aiItems[1].SessionID ||
		aiItems[1].Actor.TokenID != ai.TokenID || aiItems[1].Actor.TokenName != "Claude" || aiItems[0].Actor.TokenName != "Other" {
		t.Fatalf("sessions: %+v", aiItems)
	}
	// an author update right after an AI one is a new revision
	mustUpdateNote(t, p, author, n.ID, note.ID, note.Version+1, "mine", "")
	page, _ := p.ListMyRevisions(alice.ID, n.ID, context.RevisionQuery{})
	if page.LatestSeq != 7 || len(page.Items) != 7 || page.HasMore {
		t.Fatalf("page: %+v", page)
	}

	// delete, character, outline (first save is an update with an empty before), novel info
	hero := mustCharacter(t, p, author, n.ID, "Hero")
	mustOutline(t, p, author, n.ID, 0, []model.OutlineNode{event("e", hero.ID), charNodeOf("h", hero.ID)}, nil)
	if errDetail := p.DeleteMyCharacter(author, n.ID, hero.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	if errDetail := p.DeleteMyNote(author, n.ID, note.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.UpdateMyNovel(author, n.ID, &model.RequestNovel{Title: "Renamed", Status: model.NovelStatusDraft}); errDetail != nil {
		t.Fatal(errDetail)
	}
	items = revisions(t, p, alice.ID, n.ID, context.RevisionQuery{AfterSeq: 7})
	kinds := []string{}
	for _, r := range items {
		kinds = append(kinds, string(r.Target)+":"+string(r.Action))
	}
	// the outline change of the cascade merges into the author's outline save
	// (same item, author, both updates, within 10 minutes)
	want := []string{"novel:update", "note:delete", "character:delete", "outline:update", "character:create"}
	if !slices.Equal(kinds, want) {
		t.Fatalf("kinds %v, want %v", kinds, want)
	}
	if items[0].Summary != "Renamed" || items[2].Summary != "Hero" || items[3].Summary != "" || items[3].TargetID != n.ID {
		t.Fatalf("summaries: %+v", items)
	}
	firstOutline, _ := p.GetMyRevision(alice.ID, n.ID, items[3].ID)
	var empty, cascaded model.Outline
	if err := json.Unmarshal(firstOutline.Before, &empty); err != nil || empty.Version != 0 || len(empty.Nodes) != 0 {
		t.Fatalf("first outline before: %s", firstOutline.Before)
	}
	if err := json.Unmarshal(firstOutline.After, &cascaded); err != nil || cascaded.Version != 2 || len(cascaded.Nodes) != 1 {
		t.Fatalf("merged outline after: %s", firstOutline.After)
	}
	delRev, _ := p.GetMyRevision(alice.ID, n.ID, items[1].ID)
	if delRev.After != nil || delRev.Before == nil {
		t.Fatalf("delete revision: %+v", delRev)
	}

	// validation and ownership
	bob := mustAuthor(t, p, "bob")
	for _, q := range []context.RevisionQuery{{Limit: -1}, {Limit: 101}, {AfterSeq: -1}, {BeforeSeq: -2}, {ActorKind: "robot"}} {
		_, errDetail := p.ListMyRevisions(alice.ID, n.ID, q)
		expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	_, errDetail = p.ListMyRevisions(bob.ID, n.ID, context.RevisionQuery{})
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeNovelNotFound)
	_, errDetail = p.GetMyRevision(bob.ID, n.ID, upd.ID)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeNovelNotFound)
	_, errDetail = p.GetMyRevision(alice.ID, n.ID, "nope")
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeRevisionNotFound)
	_, errDetail = p.RestoreMyRevision(bob.ID, n.ID, upd.ID)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeNovelNotFound)
}

func TestRestoreNote(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	ai := aiActor(t, p, alice.ID, "Claude")
	n := mustNovel(t, p, author, "N")
	note := mustNote(t, p, author, n.ID, "orig", "original")
	pinned, errDetail := p.UpdateMyNote(author, n.ID, note.ID, &model.RequestNote{Version: 1, Title: "orig", Content: "original", Pinned: true})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	edited := mustUpdateNote(t, p, ai, n.ID, note.ID, pinned.Version, "ai", "rewritten")
	if !edited.AiPending {
		t.Fatal("ai edit not marked")
	}
	aiRev := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{ActorKind: ActorAI}), model.RevisionTargetNote, note.ID, model.RevisionActionUpdate)

	restored, errDetail := p.RestoreMyRevision(alice.ID, n.ID, aiRev.ID)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if restored.Action != model.RevisionActionRestore || restored.Actor.Kind != model.RevisionActorAuthor || restored.Summary != "orig" {
		t.Fatalf("restore revision: %+v", restored)
	}
	got, _ := p.GetMyNote(alice.ID, n.ID, note.ID)
	if got.Title != "orig" || got.Content != "original" || !got.Pinned || got.Version != edited.Version+1 || got.AiPending {
		t.Fatalf("restored note: %+v", got)
	}
	full, _ := p.GetMyRevision(alice.ID, n.ID, restored.ID)
	var b, a model.Note
	_ = json.Unmarshal(full.Before, &b)
	_ = json.Unmarshal(full.After, &a)
	if b.Content != "rewritten" || a.Content != "original" {
		t.Fatalf("restore before/after: %s %s", full.Before, full.After)
	}
	// a restore is never merged into, even by an author update right after
	mustUpdateNote(t, p, author, n.ID, note.ID, got.Version, "orig", "more")
	if latest := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 1})[0]; latest.Action != model.RevisionActionUpdate || latest.Seq != restored.Seq+1 {
		t.Fatalf("merged into a restore: %+v", latest)
	}

	// recreate after delete, with the same id and version 1
	if errDetail := p.DeleteMyNote(author, n.ID, note.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	delRev := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{}), model.RevisionTargetNote, note.ID, model.RevisionActionDelete)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, delRev.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	got, errDetail = p.GetMyNote(alice.ID, n.ID, note.ID)
	if errDetail != nil || got.Version != 1 || got.Content != "more" || !got.CreatedAt.Equal(note.CreatedAt) {
		t.Fatalf("recreated: %+v %+v", got, errDetail)
	}

	// restoring the creation deletes the note
	createRev := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{}), model.RevisionTargetNote, note.ID, model.RevisionActionCreate)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, createRev.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, errDetail = p.GetMyNote(alice.ID, n.ID, note.ID)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeNoteNotFound)
	// and again: nothing to delete, still fine
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, createRev.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
}

func TestRestoreCharacterAndOutline(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	n := mustNovel(t, p, author, "N")
	hero := mustCharacter(t, p, author, n.ID, "Hero")
	villain := mustCharacter(t, p, author, n.ID, "Villain")
	o := mustOutline(t, p, author, n.ID, 0, []model.OutlineNode{
		event("e", hero.ID, villain.ID), charNodeOf("h", hero.ID), charNodeOf("v", villain.ID), event("f"),
	}, []model.OutlineEdge{
		{ID: "l1", Source: "e", Target: "h", Kind: model.OutlineEdgeCharacter, CharacterID: hero.ID},
		{ID: "l2", Source: "e", Target: "f", Kind: model.OutlineEdgeTimeline},
		{ID: "l3", Source: "v", Target: "f", Kind: model.OutlineEdgeRelation},
		{ID: "l4", Source: "e", Target: "f", Kind: model.OutlineEdgeCharacter, CharacterID: villain.ID},
	})
	outlineSave := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 1}), model.RevisionTargetOutline, n.ID, model.RevisionActionUpdate)

	// update and restore a character
	if _, errDetail := p.UpdateMyCharacter(author, n.ID, hero.ID, charReq("Renamed")); errDetail != nil {
		t.Fatal(errDetail)
	}
	upd := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 1}), model.RevisionTargetCharacter, hero.ID, model.RevisionActionUpdate)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, upd.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	chars, _ := p.ListMyCharacters(alice.ID, n.ID)
	if chars[0].Name != "Hero" {
		t.Fatalf("character: %+v", chars)
	}

	// delete the villain: the outline loses its references (recorded as an
	// outline revision); restoring the delete recreates it with the same id
	if errDetail := p.DeleteMyCharacter(author, n.ID, villain.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	items := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 2})
	del := revisionOf(t, items, model.RevisionTargetCharacter, villain.ID, model.RevisionActionDelete)
	revisionOf(t, items, model.RevisionTargetOutline, n.ID, model.RevisionActionUpdate)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, del.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	chars, _ = p.ListMyCharacters(alice.ID, n.ID)
	if len(chars) != 2 || chars[1].ID != villain.ID || chars[1].Name != "Villain" || !chars[1].CreatedAt.Equal(villain.CreatedAt) {
		t.Fatalf("recreated: %+v", chars)
	}

	// restoring the outline to before a later change
	cur, _ := p.GetMyOutline(alice.ID, n.ID)
	mustOutline(t, p, author, n.ID, cur.Version, []model.OutlineNode{event("x")}, nil)
	clear := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 1})[0]
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, clear.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	got, _ := p.GetMyOutline(alice.ID, n.ID)
	if len(got.Nodes) != 3 { // the state after the villain's deletion: e, h, f
		t.Fatalf("restored outline: %+v", got)
	}

	// delete the hero, then restore the outline to the full original (the
	// before of the outline revision of the villain's deletion): every
	// reference to the hero is dropped, the villain's are kept
	if errDetail := p.DeleteMyCharacter(author, n.ID, hero.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	replaced := revisionOf(t, revisions(t, p, alice.ID, n.ID, context.RevisionQuery{AfterSeq: outlineSave.Seq, BeforeSeq: del.Seq + 1}), model.RevisionTargetOutline, n.ID, model.RevisionActionUpdate)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, replaced.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	got, _ = p.GetMyOutline(alice.ID, n.ID)
	ids := []string{}
	for _, node := range got.Nodes {
		ids = append(ids, node.ID)
		if slices.Contains(node.CharacterIDs, hero.ID) || node.CharacterID == hero.ID {
			t.Fatalf("hero still referenced: %+v", node)
		}
	}
	edgeIDs := []string{}
	for _, e := range got.Edges {
		edgeIDs = append(edgeIDs, e.ID)
	}
	if !slices.Equal(ids, []string{"e", "v", "f"}) || !slices.Equal(edgeIDs, []string{"l2", "l3", "l4"}) {
		t.Fatalf("sanitized outline: %v %v (from %+v)", ids, edgeIDs, o)
	}
	if !slices.Equal(got.Nodes[0].CharacterIDs, []string{villain.ID}) {
		t.Fatalf("event characters: %+v", got.Nodes[0])
	}

	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, outlineSave.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	if got, _ := p.GetMyOutline(alice.ID, n.ID); len(got.Nodes) != 0 || len(got.Edges) != 0 {
		t.Fatalf("emptied outline: %+v", got)
	}
}

func TestRestoreNovel(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	ai := aiActor(t, p, alice.ID, "Claude")
	n := mustNovel(t, p, author, "Orig")
	updated, errDetail := p.UpdateMyNovel(ai, n.ID, &model.RequestNovel{Title: "AI title", Synopsis: "s", Tags: []string{"t"}, Status: model.NovelStatusSerializing})
	if errDetail != nil || !updated.AiPending || updated.AiPendingCount != 1 {
		t.Fatalf("ai update: %+v %+v", updated, errDetail)
	}
	items := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{})
	upd := revisionOf(t, items, model.RevisionTargetNovel, n.ID, model.RevisionActionUpdate)
	create := revisionOf(t, items, model.RevisionTargetNovel, n.ID, model.RevisionActionCreate)
	if _, errDetail := p.RestoreMyRevision(alice.ID, n.ID, upd.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	got, _ := p.GetMyNovel(alice.ID, n.ID)
	if got.Title != "Orig" || got.Synopsis != "" || len(got.Tags) != 0 || got.Status != model.NovelStatusDraft || got.AiPending || got.AiPendingCount != 0 {
		t.Fatalf("restored novel: %+v", got)
	}
	_, errDetail = p.RestoreMyRevision(alice.ID, n.ID, create.ID)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeRevisionNotRestorable)
}

func TestUndoAiSession(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	ai := aiActor(t, p, alice.ID, "Claude")
	n := mustNovel(t, p, author, "N")
	keep := mustNote(t, p, author, n.ID, "keep", "original")
	hero := mustCharacter(t, p, author, n.ID, "Hero")
	mustOutline(t, p, author, n.ID, 0, []model.OutlineNode{event("e", hero.ID)}, nil)

	// the AI session: edits a note twice, creates a note, deletes the hero
	// (which also changes the outline), creates a character used in the
	// outline, renames the novel
	v2 := mustUpdateNote(t, p, ai, n.ID, keep.ID, 1, "ai", "one")
	mustUpdateNote(t, p, ai, n.ID, keep.ID, v2.Version, "ai", "two")
	created := mustNote(t, p, ai, n.ID, "new", "by ai")
	if errDetail := p.DeleteMyCharacter(ai, n.ID, hero.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	sidekick := mustCharacter(t, p, ai, n.ID, "Sidekick")
	cur, _ := p.GetMyOutline(alice.ID, n.ID)
	mustOutline(t, p, ai, n.ID, cur.Version, []model.OutlineNode{event("e", sidekick.ID), event("ai")}, nil)
	if _, errDetail := p.UpdateMyNovel(ai, n.ID, &model.RequestNovel{Title: "AI", Status: model.NovelStatusDraft}); errDetail != nil {
		t.Fatal(errDetail)
	}

	aiItems := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{ActorKind: ActorAI})
	session := aiItems[0].SessionID
	for _, r := range aiItems {
		if r.SessionID != session {
			t.Fatalf("not one session: %+v", aiItems)
		}
	}
	if novel, _ := p.GetMyNovel(alice.ID, n.ID); novel.AiPendingCount == 0 {
		t.Fatalf("no marks: %+v", novel)
	}

	_, errDetail := p.UndoMyAiSession(alice.ID, n.ID, "")
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
	_, errDetail = p.UndoMyAiSession(alice.ID, n.ID, "nope")
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeRevisionNotFound)

	resp, errDetail := p.UndoMyAiSession(alice.ID, n.ID, session)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	// keep, created, hero, sidekick, outline, novel
	if resp.Restored != 6 || resp.Skipped != 0 {
		t.Fatalf("resp: %+v", resp)
	}
	if got, _ := p.GetMyNote(alice.ID, n.ID, keep.ID); got.Content != "original" || got.Title != "keep" {
		t.Fatalf("note: %+v", got)
	}
	_, errDetail = p.GetMyNote(alice.ID, n.ID, created.ID)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeNoteNotFound)
	chars, _ := p.ListMyCharacters(alice.ID, n.ID)
	if len(chars) != 1 || chars[0].ID != hero.ID {
		t.Fatalf("characters: %+v", chars)
	}
	o, _ := p.GetMyOutline(alice.ID, n.ID)
	if len(o.Nodes) != 1 || !slices.Equal(o.Nodes[0].CharacterIDs, []string{hero.ID}) || len(o.AiPendingNodeIDs) != 0 {
		t.Fatalf("outline: %+v", o)
	}
	novel, _ := p.GetMyNovel(alice.ID, n.ID)
	if novel.Title != "N" || novel.AiPendingCount != 0 {
		t.Fatalf("novel: %+v", novel)
	}
	// the undo is recorded as author restores (plus the outline change of
	// deleting the sidekick again)
	restores := 0
	for _, r := range revisions(t, p, alice.ID, n.ID, context.RevisionQuery{AfterSeq: aiItems[0].Seq}) {
		if r.Actor.Kind != model.RevisionActorAuthor {
			t.Fatalf("undo revisions: %+v", r)
		}
		if r.Action == model.RevisionActionRestore {
			restores++
		}
	}
	if restores != 6 {
		t.Fatalf("%d restores", restores)
	}

	// a session whose novel creation cannot be undone skips it
	m := mustNovel(t, p, ai, "AI novel")
	mustNote(t, p, ai, m.ID, "x", "")
	s := revisions(t, p, alice.ID, m.ID, context.RevisionQuery{Limit: 1})[0].SessionID
	resp, errDetail = p.UndoMyAiSession(alice.ID, m.ID, s)
	if errDetail != nil || resp.Restored != 1 || resp.Skipped != 1 {
		t.Fatalf("partial undo: %+v %+v", resp, errDetail)
	}
}

// ---- AI marks ----

func TestAiMarks(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	author := AuthorActor(alice.ID)
	ai := aiActor(t, p, alice.ID, "Claude")
	n := mustNovel(t, p, author, "N")
	if n.AiPending || n.AiPendingCount != 0 {
		t.Fatalf("new novel: %+v", n)
	}

	note := mustNote(t, p, ai, n.ID, "ai", "x")
	other := mustNote(t, p, author, n.ID, "mine", "x")
	if !note.AiPending || other.AiPending {
		t.Fatalf("notes: %+v %+v", note, other)
	}
	list, _ := p.ListMyNotes(alice.ID, n.ID)
	for _, s := range list {
		if s.AiPending != (s.ID == note.ID) {
			t.Fatalf("list: %+v", list)
		}
	}
	if got, _ := p.GetMyNote(alice.ID, n.ID, note.ID); !got.AiPending || got.Version != 1 {
		t.Fatalf("get: %+v", got)
	}
	c := mustCharacter(t, p, ai, n.ID, "C")
	if chars, _ := p.ListMyCharacters(alice.ID, n.ID); !c.AiPending || !chars[0].AiPending {
		t.Fatalf("character: %+v", chars)
	}

	// outline: the AI marks new and changed nodes (position included)
	o := mustOutline(t, p, author, n.ID, 0, []model.OutlineNode{event("a"), event("b"), event("c")}, nil)
	if len(o.AiPendingNodeIDs) != 0 {
		t.Fatalf("author save marked: %+v", o)
	}
	moved := event("b")
	moved.X = 10
	o = mustOutline(t, p, ai, n.ID, o.Version, []model.OutlineNode{event("a"), moved, event("c"), event("d")}, nil)
	if !slices.Equal(o.AiPendingNodeIDs, []string{"b", "d"}) {
		t.Fatalf("ai save: %+v", o.AiPendingNodeIDs)
	}
	novel, _ := p.GetMyNovel(alice.ID, n.ID)
	if novel.AiPending || novel.AiPendingCount != 4 {
		t.Fatalf("novel counts: %+v", novel)
	}
	// the author changes d and removes b's mark by removing b; c untouched
	changedD := event("d")
	changedD.Title = "mine"
	o = mustOutline(t, p, author, n.ID, o.Version, []model.OutlineNode{event("a"), moved, event("c"), changedD}, nil)
	if !slices.Equal(o.AiPendingNodeIDs, []string{"b"}) {
		t.Fatalf("author change: %+v", o.AiPendingNodeIDs)
	}
	o = mustOutline(t, p, ai, n.ID, o.Version, []model.OutlineNode{event("a"), event("c"), changedD}, nil)
	if len(o.AiPendingNodeIDs) != 0 {
		t.Fatalf("removed node keeps its mark: %+v", o.AiPendingNodeIDs)
	}

	// author edits clear; deletes clear
	upd := mustUpdateNote(t, p, author, n.ID, note.ID, 1, "seen", "x")
	if upd.AiPending {
		t.Fatal("author edit kept the mark")
	}
	note2 := mustNote(t, p, ai, n.ID, "ai2", "")
	if errDetail := p.DeleteMyNote(author, n.ID, note2.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	if errDetail := p.DeleteMyCharacter(author, n.ID, c.ID); errDetail != nil {
		t.Fatal(errDetail)
	}
	if novel, _ := p.GetMyNovel(alice.ID, n.ID); novel.AiPendingCount != 0 {
		t.Fatalf("marks left: %+v", novel)
	}

	// review
	ai2 := mustNote(t, p, ai, n.ID, "ai3", "")
	c2 := mustCharacter(t, p, ai, n.ID, "C2")
	o = mustOutline(t, p, ai, n.ID, o.Version, []model.OutlineNode{event("a"), event("c"), changedD, event("z")}, nil)
	if _, errDetail := p.UpdateMyNovel(ai, n.ID, &model.RequestNovel{Title: "AI", Status: model.NovelStatusDraft}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if novel, _ := p.GetMyNovel(alice.ID, n.ID); !novel.AiPending || novel.AiPendingCount != 4 {
		t.Fatalf("before review: %+v", novel)
	}
	for _, bad := range []model.RequestAiReview{{Target: model.RevisionTargetNote}, {Target: model.RevisionTargetOutline}, {Target: "robot"}} {
		expectErr(t, p.ReviewMyAiChanges(alice.ID, n.ID, &bad), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	bob := mustAuthor(t, p, "bob")
	expectErr(t, p.ReviewMyAiChanges(bob.ID, n.ID, &model.RequestAiReview{}), http.StatusNotFound, model.ErrCodeNovelNotFound)

	steps := []struct {
		req  model.RequestAiReview
		left int
	}{
		{model.RequestAiReview{Target: model.RevisionTargetNote, TargetID: ai2.ID}, 3},
		{model.RequestAiReview{Target: model.RevisionTargetOutline, TargetID: "z"}, 2},
		{model.RequestAiReview{Target: model.RevisionTargetNovel}, 1},
		{model.RequestAiReview{Target: model.RevisionTargetCharacter, TargetID: "unknown"}, 1},
		{model.RequestAiReview{}, 0},
	}
	for _, s := range steps {
		if errDetail := p.ReviewMyAiChanges(alice.ID, n.ID, &s.req); errDetail != nil {
			t.Fatal(errDetail)
		}
		if novel, _ := p.GetMyNovel(alice.ID, n.ID); novel.AiPendingCount != s.left {
			t.Fatalf("after %+v: %+v", s.req, novel)
		}
	}
	_ = c2
	// marks never bump versions
	if got, _ := p.GetMyNote(alice.ID, n.ID, ai2.ID); got.Version != 1 {
		t.Fatalf("version bumped: %+v", got)
	}
	if got, _ := p.GetMyOutline(alice.ID, n.ID); got.Version != o.Version {
		t.Fatalf("outline bumped: %+v", got)
	}
	// list of novels carries the marks too
	mustNote(t, p, ai, n.ID, "again", "")
	novels, _ := p.ListMyNovels(alice.ID)
	if len(novels) != 1 || novels[0].AiPendingCount != 1 || novels[0].AiPending {
		t.Fatalf("list: %+v", novels)
	}
}

// ---- backup ----

func TestBackupRoundTripWithAiData(t *testing.T) {
	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	ai := aiActor(t, p, alice.ID, "Claude")
	n := mustNovel(t, p, ai, "N")
	mustNote(t, p, ai, n.ID, "t", "c")

	var buf bytes.Buffer
	_, counts, errDetail := p.ExportBackup(&buf)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	data := buf.Bytes()
	if counts.AiTokens != 1 || counts.Revisions != 2 || counts.AiPending != 2 {
		t.Fatalf("counts: %+v", counts)
	}
	before, _ := p.Snapshot()
	resp, errDetail := p.RestoreBackup(bytes.NewReader(data), int64(len(data)))
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if resp.Counts.AiTokens != 1 || resp.Counts.Revisions != 2 || resp.Counts.AiPending != 2 {
		t.Fatalf("restore counts: %+v", resp.Counts)
	}
	after, _ := p.Snapshot()
	if len(after.Revisions) != 2 || string(after.Revisions[1].After) != string(before.Revisions[1].After) ||
		after.ApiTokens[0].TokenHash != before.ApiTokens[0].TokenHash || len(after.AIPending) != 2 {
		t.Fatalf("round trip:\n%+v\n%+v", before, after)
	}
	// the token keeps working, the history continues
	mustNote(t, p, ai, n.ID, "t2", "")
	if items := revisions(t, p, alice.ID, n.ID, context.RevisionQuery{Limit: 1}); items[0].Seq != 3 || items[0].SessionID != before.Revisions[1].SessionID {
		t.Fatalf("after restore: %+v", items)
	}
}
