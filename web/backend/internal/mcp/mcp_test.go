package mcp

import (
	"backend/internal/context"
	"backend/internal/processor"
	"backend/logger"
	"backend/model"
	gocontext "context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

// ---- test environment ----

type testEnv struct {
	t    *testing.T
	proc *processor.Processor
	srv  *httptest.Server
}

func newTestEnv(t *testing.T) *testEnv {
	t.Helper()
	lg := logger.NewBackendLogger("error", "", true)
	sysCtx := context.NewSystemContext(&context.SystemContextIE{
		DbType:        "bbolt",
		DbPath:        filepath.Join(t.TempDir(), "mcp.db"),
		BackendLogger: lg,
	})
	if sysCtx == nil {
		t.Fatal("failed to create SystemContext")
	}
	p := processor.NewProcessor(&processor.ProcessorIE{
		Username:      "admin",
		Password:      "0000",
		JwtSecret:     "test-secret",
		JwtExpiresIn:  time.Hour,
		SystemContext: sysCtx,
		BackendLogger: lg,
	})
	t.Cleanup(p.Release)
	srv := httptest.NewServer(NewServer(p, lg.McpLog).Handler())
	t.Cleanup(srv.Close)
	return &testEnv{t: t, proc: p, srv: srv}
}

// user registers someone; author turns their author area on.
func (e *testEnv) user(name string, author bool) (*model.User, string) {
	e.t.Helper()
	resp, errDetail := e.proc.Register(&model.RequestRegister{Username: name, Password: "password", AcceptTerms: true})
	if errDetail != nil {
		e.t.Fatalf("register %s: %+v", name, errDetail)
	}
	if author {
		if _, errDetail := e.proc.SetAuthor(resp.User.ID, true); errDetail != nil {
			e.t.Fatalf("set author: %+v", errDetail)
		}
	}
	return &resp.User, resp.Token
}

// token creates an AI token of userID (all novels when novelIDs is nil) and
// returns its secret.
func (e *testEnv) token(userID string, novelIDs []string) string {
	e.t.Helper()
	created, errDetail := e.proc.CreateMyAiToken(userID, &model.RequestCreateAiToken{
		Name: "test agent", AllNovels: novelIDs == nil, NovelIDs: novelIDs,
	})
	if errDetail != nil {
		e.t.Fatalf("create token: %+v", errDetail)
	}
	return created.Secret
}

func (e *testEnv) novel(userID, title string) *model.Novel {
	e.t.Helper()
	n, errDetail := e.proc.CreateMyNovel(processor.AuthorActor(userID), &model.RequestCreateNovel{Title: title})
	if errDetail != nil {
		e.t.Fatalf("create novel: %+v", errDetail)
	}
	return n
}

type bearerTransport struct{ secret string }

func (b bearerTransport) RoundTrip(r *http.Request) (*http.Response, error) {
	r = r.Clone(r.Context())
	r.Header.Set("Authorization", "Bearer "+b.secret)
	return http.DefaultTransport.RoundTrip(r)
}

// connect opens an MCP session with the official SDK client.
func (e *testEnv) connect(secret string) *testClient {
	e.t.Helper()
	client := sdk.NewClient(&sdk.Implementation{Name: "artemis-test", Version: "1"}, nil)
	session, err := client.Connect(gocontext.Background(), &sdk.StreamableClientTransport{
		Endpoint:             e.srv.URL,
		HTTPClient:           &http.Client{Transport: bearerTransport{secret}},
		MaxRetries:           -1,
		DisableStandaloneSSE: true,
	}, nil)
	if err != nil {
		e.t.Fatalf("connect: %v", err)
	}
	e.t.Cleanup(func() { _ = session.Close() })
	return &testClient{t: e.t, session: session}
}

type testClient struct {
	t       *testing.T
	session *sdk.ClientSession
}

type callResult struct {
	isError bool
	text    string
	data    json.RawMessage
}

func (c *testClient) call(tool string, args map[string]any) callResult {
	c.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	res, err := c.session.CallTool(gocontext.Background(), &sdk.CallToolParams{Name: tool, Arguments: args})
	if err != nil {
		c.t.Fatalf("%s: protocol error %v", tool, err)
	}
	out := callResult{isError: res.IsError}
	for _, part := range res.Content {
		if text, ok := part.(*sdk.TextContent); ok {
			out.text += text.Text
		}
	}
	if res.StructuredContent != nil {
		data, err := json.Marshal(res.StructuredContent)
		if err != nil {
			c.t.Fatal(err)
		}
		out.data = data
	}
	return out
}

// ok calls a tool that must succeed and decodes its structured result.
func (c *testClient) ok(tool string, args map[string]any, v any) callResult {
	c.t.Helper()
	r := c.call(tool, args)
	if r.isError {
		c.t.Fatalf("%s failed: %s", tool, r.text)
	}
	if r.data == nil {
		c.t.Fatalf("%s: no structured content", tool)
	}
	// the text content carries the same JSON
	if !jsonEqual(r.data, []byte(r.text)) {
		c.t.Fatalf("%s: text %s differs from structured content %s", tool, r.text, r.data)
	}
	if v != nil {
		if err := json.Unmarshal(r.data, v); err != nil {
			c.t.Fatalf("%s: decode %s: %v", tool, r.data, err)
		}
	}
	return r
}

// fails calls a tool that must fail with a tool error starting with code.
func (c *testClient) fails(tool string, args map[string]any, code model.ErrorCode) callResult {
	c.t.Helper()
	r := c.call(tool, args)
	if !r.isError {
		c.t.Fatalf("%s succeeded, want %s: %s", tool, code, r.text)
	}
	if !strings.HasPrefix(r.text, string(code)+": ") {
		c.t.Fatalf("%s: error %q does not start with %s", tool, r.text, code)
	}
	return r
}

func jsonEqual(a, b []byte) bool {
	var x, y any
	if json.Unmarshal(a, &x) != nil || json.Unmarshal(b, &y) != nil {
		return false
	}
	ja, _ := json.Marshal(x)
	jb, _ := json.Marshal(y)
	return string(ja) == string(jb)
}

// post sends a raw initialize with the given Authorization header.
func (e *testEnv) post(authorization string) *http.Response {
	e.t.Helper()
	body := `{"jsonrpc":"2.0","id":0,"method":"initialize","params":{"protocolVersion":"2025-06-18","capabilities":{},"clientInfo":{"name":"t","version":"1"}}}`
	req, err := http.NewRequest(http.MethodPost, e.srv.URL, strings.NewReader(body))
	if err != nil {
		e.t.Fatal(err)
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, text/event-stream")
	if authorization != "" {
		req.Header.Set("Authorization", authorization)
	}
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		e.t.Fatal(err)
	}
	_ = resp.Body.Close()
	return resp
}

// ---- authentication ----

func TestAuthentication(t *testing.T) {
	env := newTestEnv(t)
	author, jwt := env.user("writer", true)
	secret := env.token(author.ID, nil)

	if resp := env.post("Bearer " + secret); resp.StatusCode != http.StatusOK {
		t.Fatalf("valid token: %d", resp.StatusCode)
	}
	for name, header := range map[string]string{
		"missing":    "",
		"not bearer": "Basic " + secret,
		"login JWT":  "Bearer " + jwt,
		"unknown":    "Bearer artm_nope",
		"mangled":    "Bearer " + secret + "x",
	} {
		resp := env.post(header)
		if resp.StatusCode != http.StatusUnauthorized || !strings.HasPrefix(resp.Header.Get("WWW-Authenticate"), "Bearer") {
			t.Errorf("%s: status %d, WWW-Authenticate %q", name, resp.StatusCode, resp.Header.Get("WWW-Authenticate"))
		}
	}

	// the author area off: 403 NOT_AUTHOR
	if _, errDetail := env.proc.SetAuthor(author.ID, false); errDetail != nil {
		t.Fatal(errDetail)
	}
	if resp := env.post("Bearer " + secret); resp.StatusCode != http.StatusForbidden {
		t.Fatalf("not an author: %d", resp.StatusCode)
	}
}

func TestServerDescribesTheAssistant(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	c := env.connect(env.token(author.ID, nil))

	init := c.session.InitializeResult()
	if init.ServerInfo.Name != "artemis" || !strings.Contains(init.Instructions, "assistant") {
		t.Fatalf("initialize %+v", init)
	}
	tools, err := c.session.ListTools(gocontext.Background(), nil)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, tool := range tools.Tools {
		names = append(names, tool.Name)
		if tool.Description == "" || tool.InputSchema == nil || tool.OutputSchema == nil {
			t.Errorf("tool %s lacks a description or schema", tool.Name)
		}
	}
	want := []string{"list_novels", "get_novel_overview", "create_novel", "update_novel", "list_notes", "get_note", "create_note",
		"update_note", "delete_note", "list_characters", "get_character", "create_characters", "update_character",
		"delete_character", "get_outline", "apply_outline_changes", "get_manuscript", "get_chapter", "create_volume", "update_volume",
		"delete_volume", "create_chapter", "update_chapter", "delete_chapter", "reorder_manuscript"}
	slices.Sort(names)
	slices.Sort(want)
	if !slices.Equal(names, want) {
		t.Fatalf("tools %v", names)
	}

	nv := env.novel(author.ID, "prompted")
	for _, name := range []string{"plan_outline_from_notes", "build_characters_from_notes", "check_consistency"} {
		res, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: name, Arguments: map[string]string{"novelId": nv.ID}})
		if err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		text := res.Messages[0].Content.(*sdk.TextContent).Text
		if len(res.Messages) != 1 || res.Messages[0].Role != "user" || !strings.Contains(text, nv.ID) || !strings.Contains(text, "language of my notes") {
			t.Fatalf("%s: %+v", name, res.Messages)
		}
	}
	if _, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: "check_consistency", Arguments: map[string]string{}}); err == nil {
		t.Fatal("a prompt without novelId must fail")
	}
}

// ---- scope and ownership ----

func TestTokenScope(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	other, _ := env.user("other", true)
	a, b := env.novel(author.ID, "A"), env.novel(author.ID, "B")
	theirs := env.novel(other.ID, "theirs")

	scoped := env.connect(env.token(author.ID, []string{a.ID}))
	var list novelsOut
	scoped.ok("list_novels", nil, &list)
	if len(list.Novels) != 1 || list.Novels[0].ID != a.ID {
		t.Fatalf("scoped list %+v", list.Novels)
	}
	scoped.ok("get_novel_overview", map[string]any{"novelId": a.ID}, nil)
	for _, id := range []string{b.ID, theirs.ID, ""} {
		scoped.fails("get_novel_overview", map[string]any{"novelId": id}, model.ErrCodeNovelNotFound)
		scoped.fails("create_note", map[string]any{"novelId": id, "content": "x"}, model.ErrCodeNovelNotFound)
	}
	scoped.fails("create_novel", map[string]any{"title": "new"}, model.ErrCodeForbidden)

	full := env.connect(env.token(author.ID, nil))
	full.ok("list_novels", nil, &list)
	if len(list.Novels) != 2 {
		t.Fatalf("list %+v", list.Novels)
	}
	for _, tool := range []string{"get_novel_overview", "list_notes", "list_characters", "get_outline"} {
		full.fails(tool, map[string]any{"novelId": theirs.ID}, model.ErrCodeNovelNotFound)
	}
	full.fails("update_novel", map[string]any{"novelId": theirs.ID, "synopsis": "x"}, model.ErrCodeNovelNotFound)
	if n, _ := env.proc.GetMyNovel(other.ID, theirs.ID); n.Synopsis != "" {
		t.Fatal("another author's novel was changed")
	}
}

// ---- errors ----

func TestToolErrorText(t *testing.T) {
	e := fromDetail(&model.ErrorDetail{Code: model.ErrCodeInvalidNote, Detail: "Invalid note: title must be at most 100 characters", Field: "title"})
	if got := e.Text(); !strings.HasPrefix(got, "INVALID_NOTE: Invalid note: title must be at most 100 characters (field: title). Nothing was saved") {
		t.Fatalf("text %q", got)
	}
	e = fromDetail(&model.ErrorDetail{Code: model.ErrCodeNoteConflict, Detail: "This note was changed elsewhere"})
	if got := e.Text(); !strings.HasPrefix(got, "NOTE_CONFLICT: This note was changed elsewhere. ") || !strings.Contains(got, "get_note") {
		t.Fatalf("text %q", got)
	}
}

func TestInvalidArgumentsAreToolErrorsWithACode(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "args")
	c := env.connect(env.token(author.ID, nil))

	c.fails("create_note", map[string]any{"novelId": nv.ID}, model.ErrCodeInvalidNote)                                // content missing
	c.fails("update_note", map[string]any{"novelId": nv.ID, "noteId": "x", "content": "y"}, model.ErrCodeInvalidNote) // version missing
	c.fails("update_character", map[string]any{"novelId": nv.ID, "characterId": "x", "role": "hero"}, model.ErrCodeInvalidCharacter)
	c.fails("update_novel", map[string]any{"novelId": nv.ID, "status": "published"}, model.ErrCodeInvalidNovel)
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{{"op": "explode"}}}, model.ErrCodeInvalidOutline)
	c.fails("get_note", map[string]any{"novelId": nv.ID}, model.ErrCodeInvalidRequest)
	c.fails("list_notes", map[string]any{"novelId": nv.ID, "extra": 1}, model.ErrCodeInvalidRequest)
}

// ---- partial updates ----

func TestPartialUpdates(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "partial")
	c := env.connect(env.token(author.ID, nil))

	var created noteOut
	c.ok("create_note", map[string]any{"novelId": nv.ID, "title": "idea", "content": "one"}, &created)
	var updated noteOut
	c.ok("update_note", map[string]any{"novelId": nv.ID, "noteId": created.Note.ID, "version": 1, "pinned": true}, &updated)
	if updated.Note.Title != "idea" || updated.Note.Content != "one" || !updated.Note.Pinned || updated.Note.Version != 2 {
		t.Fatalf("update_note %+v", updated.Note)
	}
	c.fails("update_note", map[string]any{"novelId": nv.ID, "noteId": created.Note.ID, "version": 1, "content": "stale"}, model.ErrCodeNoteConflict)
	c.fails("update_note", map[string]any{"novelId": nv.ID, "noteId": "missing", "version": 1}, model.ErrCodeNoteNotFound)

	var chars charactersOut
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{
		{"name": "Lin", "aliases": []string{"Moon"}, "role": "protagonist", "personality": "curious"},
	}}, &chars)
	var ch characterOut
	c.ok("update_character", map[string]any{"novelId": nv.ID, "characterId": chars.Characters[0].ID, "age": "17"}, &ch)
	if ch.Character.Name != "Lin" || ch.Character.Role != model.CharacterRoleProtagonist || ch.Character.Personality != "curious" ||
		!slices.Equal(ch.Character.Aliases, []string{"Moon"}) || ch.Character.Age != "17" || !ch.Character.AiPending {
		t.Fatalf("update_character %+v", ch.Character)
	}
	c.ok("update_character", map[string]any{"novelId": nv.ID, "characterId": chars.Characters[0].ID, "aliases": []string{}}, &ch)
	if len(ch.Character.Aliases) != 0 || ch.Character.Name != "Lin" {
		t.Fatalf("clearing aliases %+v", ch.Character)
	}
	c.fails("update_character", map[string]any{"novelId": nv.ID, "characterId": "missing", "age": "1"}, model.ErrCodeCharacterNotFound)

	var info novelOut
	c.ok("update_novel", map[string]any{"novelId": nv.ID, "tags": []string{"moon"}}, &info)
	if info.Novel.Title != "partial" || !slices.Equal(info.Novel.Tags, []string{"moon"}) || info.Novel.Status != model.NovelStatusDraft {
		t.Fatalf("update_novel %+v", info.Novel)
	}
	c.ok("update_novel", map[string]any{"novelId": nv.ID, "status": "serializing"}, &info)
	if !slices.Equal(info.Novel.Tags, []string{"moon"}) || info.Novel.Status != model.NovelStatusSerializing {
		t.Fatalf("update_novel %+v", info.Novel)
	}

	// every change is the AI's, through its token
	page, errDetail := env.proc.ListMyRevisions(author.ID, nv.ID, context.RevisionQuery{ActorKind: processor.ActorAI})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if len(page.Items) != 7 {
		t.Fatalf("%d AI revisions, want 7", len(page.Items))
	}
	for _, r := range page.Items {
		if r.Actor.Kind != model.RevisionActorAI || r.Actor.TokenName != "test agent" {
			t.Fatalf("revision %+v", r)
		}
	}
}

// ---- novels and characters ----

func TestCreateNovel(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	c := env.connect(env.token(author.ID, nil))

	var made novelOut
	c.ok("create_novel", map[string]any{"title": " New ", "synopsis": "s", "genres": []string{"fantasy"}, "tags": []string{"t"}}, &made)
	if made.Novel.Title != "New" || made.Novel.Synopsis != "s" || made.Novel.Status != model.NovelStatusDraft ||
		!slices.Equal(made.Novel.Genres, []string{"fantasy"}) || made.Novel.AuthorID != author.ID {
		t.Fatalf("created %+v", made.Novel)
	}
	before, _ := env.proc.ListMyNovels(author.ID)
	c.fails("create_novel", map[string]any{"title": "bad", "genres": []string{"nope"}}, model.ErrCodeInvalidNovel)
	c.fails("create_novel", map[string]any{"title": " "}, model.ErrCodeInvalidNovel)
	if after, _ := env.proc.ListMyNovels(author.ID); len(after) != len(before) {
		t.Fatal("a refused create_novel left a novel behind")
	}
}

func TestCreateCharacters(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "cast")
	if _, errDetail := env.proc.CreateMyCharacter(processor.AuthorActor(author.ID), nv.ID, &model.RequestCharacter{
		Name: "Existing", Aliases: []string{}, Role: model.CharacterRoleOther, Color: model.CharacterColorTeal,
	}); errDetail != nil {
		t.Fatal(errDetail)
	}
	c := env.connect(env.token(author.ID, nil))

	// an invalid character anywhere: none is created
	r := c.fails("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{
		{"name": "fine"}, {"name": "bad", "age": strings.Repeat("9", 21)},
	}}, model.ErrCodeInvalidCharacter)
	if !strings.Contains(r.text, "character 2") || !strings.Contains(r.text, "(field: characters[1].age)") {
		t.Fatalf("error %q", r.text)
	}
	c.fails("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{}}, model.ErrCodeInvalidCharacter)
	if chars, _ := env.proc.ListMyCharacters(author.ID, nv.ID); len(chars) != 1 {
		t.Fatalf("%d characters after refused batches", len(chars))
	}

	var out charactersOut
	batch := []map[string]any{}
	for _, name := range []string{"a", "b", "c", "d", "e", "f", "g", "h"} {
		batch = append(batch, map[string]any{"name": name})
	}
	batch[2]["color"] = "sky"
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": batch}, &out)
	if len(out.Characters) != 8 {
		t.Fatalf("created %d", len(out.Characters))
	}
	colors := map[model.CharacterColor]int{model.CharacterColorTeal: 1}
	for i, ch := range out.Characters {
		if ch.Name != batch[i]["name"] || ch.Role != model.CharacterRoleOther || !ch.Color.Valid() {
			t.Fatalf("character %d %+v", i, ch)
		}
		colors[ch.Color]++
	}
	// teal is taken, so the first automatic color is sky (the least used
	// colors come first, in palette order); together the nine characters
	// use every palette color
	if out.Characters[0].Color != model.CharacterColorSky || out.Characters[2].Color != model.CharacterColorSky {
		t.Fatalf("colors %v", out.Characters)
	}
	if len(colors) != len(palette) {
		t.Fatalf("colors used %v, want every palette color", colors)
	}
}

func TestDeleteAndGetCharacter(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "cast")
	c := env.connect(env.token(author.ID, nil))
	var out charactersOut
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{{"name": "Fox"}}}, &out)
	fox := out.Characters[0]
	var applied appliedOut
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{
		{"op": "add_node", "ref": "f", "kind": "character", "characterId": fox.ID},
	}}, &applied)
	var got characterOut
	c.ok("get_character", map[string]any{"novelId": nv.ID, "characterId": fox.ID}, &got)
	if got.Character.Name != "Fox" {
		t.Fatalf("get_character %+v", got.Character)
	}
	var del deletedOut
	c.ok("delete_character", map[string]any{"novelId": nv.ID, "characterId": fox.ID}, &del)
	if !del.Deleted {
		t.Fatal("deleted is false")
	}
	c.fails("get_character", map[string]any{"novelId": nv.ID, "characterId": fox.ID}, model.ErrCodeCharacterNotFound)
	if o, _ := env.proc.GetMyOutline(author.ID, nv.ID); len(o.Nodes) != 0 {
		t.Fatalf("the character node stayed: %+v", o.Nodes)
	}
}

// ---- the outline batch ----

func TestApplyOutlineChanges(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "outline")
	c := env.connect(env.token(author.ID, nil))
	var chars charactersOut
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{{"name": "Lin"}, {"name": "Fox"}}}, &chars)
	lin, fox := chars.Characters[0].ID, chars.Characters[1].ID

	var applied appliedOut
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{
		{"op": "add_node", "ref": "e1", "kind": "event", "title": "start", "characterIds": []string{lin}},
		{"op": "add_node", "ref": "e2", "kind": "event", "title": "middle"},
		{"op": "add_node", "ref": "w", "kind": "world", "title": "tower"},
		{"op": "add_node", "ref": "c", "kind": "character", "characterId": fox, "x": 1000, "y": 1000},
		{"op": "add_edge", "ref": "t1", "source": "e1", "target": "e2", "edgeKind": "timeline"},
		{"op": "add_edge", "ref": "cl", "source": "c", "target": "e2", "edgeKind": "character"},
		{"op": "add_edge", "source": "w", "target": "e1", "edgeKind": "relation", "label": "at"},
	}}, &applied)
	o := applied.Outline
	if o.Version != 1 || len(o.Nodes) != 4 || len(o.Edges) != 3 || len(applied.Refs) != 6 {
		t.Fatalf("outline v%d, %d nodes, %d edges, refs %v", o.Version, len(o.Nodes), len(o.Edges), applied.Refs)
	}
	node := func(o model.Outline, ref string) model.OutlineNode {
		for _, n := range o.Nodes {
			if n.ID == applied.Refs[ref] {
				return n
			}
		}
		t.Fatalf("no node for ref %s", ref)
		return model.OutlineNode{}
	}
	edge := func(o model.Outline, ref string) model.OutlineEdge {
		for _, e := range o.Edges {
			if e.ID == applied.Refs[ref] {
				return e
			}
		}
		t.Fatalf("no edge for ref %s", ref)
		return model.OutlineEdge{}
	}
	if w := node(o, "w"); w.Category != model.WorldCategoryOther || w.Y >= node(o, "e1").Y {
		t.Fatalf("world node %+v (default category, above the events)", w)
	}
	if cn := node(o, "c"); cn.X != 1000 || cn.Y != 1000 {
		t.Fatalf("a given position must be kept: %+v", cn)
	}
	if e := edge(o, "cl"); e.CharacterID != fox {
		t.Fatalf("character line without its character: %+v", e)
	}
	if len(o.AiPendingNodeIDs) != 4 {
		t.Fatalf("AI marks %v", o.AiPendingNodeIDs)
	}

	// errors in the batch: nothing is saved
	for _, tc := range []struct {
		ops  []map[string]any
		want string
	}{
		{[]map[string]any{{"op": "add_node", "ref": "x", "kind": "event"}, {"op": "add_edge", "source": "x", "target": "nowhere", "edgeKind": "timeline"}},
			`operation 2 (add_edge): unknown target "nowhere"`},
		{[]map[string]any{{"op": "update_node", "id": applied.Refs["e1"], "kind": "world"}}, "operation 1 (update_node): the kind of a node cannot change"},
		{[]map[string]any{{"op": "add_node", "kind": "character"}}, "characterId is required"},
		{[]map[string]any{{"op": "add_node", "ref": "a", "kind": "note"}, {"op": "add_node", "ref": "a", "kind": "note"}}, `ref "a" is used twice`},
		{[]map[string]any{{"op": "add_edge", "source": applied.Refs["e1"], "target": applied.Refs["e2"], "edgeKind": "character"}}, "characterId is required for a character line"},
		{[]map[string]any{{"op": "remove_edge", "id": "missing"}}, `unknown line "missing"`},
		{[]map[string]any{{"op": "add_node", "kind": "event", "x": 5}}, "give both x and y"},
		{[]map[string]any{}, "operations must not be empty"},
	} {
		r := c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": tc.ops}, model.ErrCodeInvalidOutline)
		if !strings.Contains(r.text, tc.want) {
			t.Errorf("error %q does not contain %q", r.text, tc.want)
		}
	}
	// the processor's validation: an unknown character, a too long title
	r := c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": []map[string]any{
		{"op": "add_node", "ref": "ghost", "kind": "character", "characterId": "nobody"},
	}}, model.ErrCodeInvalidOutline)
	if !strings.Contains(r.text, "(ref ghost)") {
		t.Fatalf("the field should name the ref: %q", r.text)
	}
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": []map[string]any{
		{"op": "update_node", "id": applied.Refs["e1"], "title": strings.Repeat("x", 101)},
	}}, model.ErrCodeInvalidOutline)
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{
		{"op": "remove_node", "id": applied.Refs["e1"]},
	}}, model.ErrCodeOutlineConflict)
	if cur, _ := env.proc.GetMyOutline(author.ID, nv.ID); cur.Version != 1 || len(cur.Nodes) != 4 {
		t.Fatalf("a refused batch changed the outline: v%d", cur.Version)
	}

	// update, remove (with its lines) and edge changes by id
	e1Before := node(o, "e1")
	var applied2 appliedOut
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": []map[string]any{
		{"op": "update_node", "id": applied.Refs["e1"], "summary": "it begins", "timeLabel": "day 1"},
		{"op": "remove_node", "id": applied.Refs["w"]},
		{"op": "update_edge", "id": applied.Refs["t1"], "label": "then"},
		{"op": "update_edge", "id": applied.Refs["cl"], "edgeKind": "relation"},
	}}, &applied2)
	o2 := applied2.Outline
	e1 := node(o2, "e1")
	if e1.Title != "start" || e1.Summary != "it begins" || e1.TimeLabel != "day 1" || e1.X != e1Before.X || e1.Y != e1Before.Y ||
		!slices.Equal(e1.CharacterIDs, []string{lin}) {
		t.Fatalf("update_node %+v", e1)
	}
	if len(o2.Nodes) != 3 || len(o2.Edges) != 2 {
		t.Fatalf("after remove_node: %d nodes, %d edges", len(o2.Nodes), len(o2.Edges))
	}
	if e := edge(o2, "t1"); e.Label != "then" {
		t.Fatalf("update_edge %+v", e)
	}
	if e := edge(o2, "cl"); e.Kind != model.OutlineEdgeRelation || e.CharacterID != "" {
		t.Fatalf("update_edge kind %+v", e)
	}

	// get_outline names the characters
	var got outlineOut
	c.ok("get_outline", map[string]any{"novelId": nv.ID}, &got)
	if got.Outline.Version != 2 || got.CharacterNames[lin] != "Lin" || got.CharacterNames[fox] != "Fox" {
		t.Fatalf("get_outline %+v", got)
	}
	var overview overviewOut
	c.ok("get_novel_overview", map[string]any{"novelId": nv.ID}, &overview)
	if overview.Outline.Version != 2 || overview.Outline.NodeCount != 3 || overview.Outline.EdgeCount != 2 ||
		overview.Outline.NodesByKind != (nodesByKind{Event: 2, Character: 1}) || len(overview.Characters) != 2 {
		t.Fatalf("overview %+v", overview)
	}
}
