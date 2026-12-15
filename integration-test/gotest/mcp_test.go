// MCP tests: AI access tokens and the MCP endpoint (/mcp), through which an
// author's AI agent works on their novels as an assistant. Run by
// scripts/mcp.sh.
package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
)

// ---- tokens ----

func TestMcpTokenLifecycle(t *testing.T) {
	author := newAuthor(t, "tokenowner")
	nv := createNovel(t, author.Token, "scoped")

	all := createAiToken(t, author.Token, "  Claude Code  ", nil)
	if !strings.HasPrefix(all.Secret, "artm_") || len(all.Secret) < 40 {
		t.Fatalf("secret %q", all.Secret)
	}
	if all.Token.Name != "Claude Code" || !all.Token.AllNovels || !strings.HasPrefix(all.Secret, all.Token.Prefix) || len(all.Token.Prefix) < 6 {
		t.Fatalf("token %+v", all.Token)
	}
	if all.Token.ExpiresAt != "" || all.Token.LastUsedAt != "" {
		t.Fatalf("new never-expiring token %+v", all.Token)
	}
	one := createAiToken(t, author.Token, "only one", []string{nv.ID})
	if one.Token.AllNovels || !slices.Equal(one.Token.NovelIDs, []string{nv.ID}) {
		t.Fatalf("scoped token %+v", one.Token)
	}
	r := Do(t, http.MethodPost, "/api/me/ai-tokens", author.Token, map[string]any{"name": "week", "allNovels": true, "novelIds": []string{}, "expiresInDays": 7})
	Expect(t, r, http.StatusCreated, "")
	var week createdAiToken
	r.JSON(t, &week)
	if week.Token.ExpiresAt == "" {
		t.Fatalf("7-day token without expiresAt: %+v", week.Token)
	}

	r = Do(t, http.MethodGet, "/api/me/ai-tokens", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	if strings.Contains(string(r.Body), all.Secret) || strings.Contains(string(r.Body), "secret") {
		t.Fatalf("the list leaks secrets: %s", r.Body)
	}
	var list []aiToken
	r.JSON(t, &list)
	if len(list) != 3 || list[0].ID != all.Token.ID {
		t.Fatalf("list %+v", list)
	}

	// using a token shows up as lastUsedAt
	newMcp(t, all.Secret)
	r = Do(t, http.MethodGet, "/api/me/ai-tokens", author.Token, nil)
	r.JSON(t, &list)
	if list[0].LastUsedAt == "" {
		t.Fatalf("lastUsedAt not set after use: %+v", list[0])
	}

	Expect(t, Do(t, http.MethodDelete, "/api/me/ai-tokens/"+one.Token.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, "/api/me/ai-tokens/"+one.Token.ID, author.Token, nil), http.StatusNotFound, "AI_TOKEN_NOT_FOUND")
	if s := mcpStatus(t, one.Secret); s != http.StatusUnauthorized {
		t.Fatalf("revoked token: status %d, want 401", s)
	}
}

func TestMcpTokenValidation(t *testing.T) {
	author := newAuthor(t, "tokenval")
	other := newAuthor(t, "tokenvalother")
	theirs := createNovel(t, other.Token, "not mine")
	mine := createNovel(t, author.Token, "mine")

	for _, tc := range []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"empty name", map[string]any{"name": "  ", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}, "name"},
		{"long name", map[string]any{"name": strings.Repeat("名", 51), "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}, "name"},
		{"negative expiry", map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": -1}, "expiresInDays"},
		{"expiry over a year", map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": 366}, "expiresInDays"},
		{"no novels", map[string]any{"name": "x", "allNovels": false, "novelIds": []string{}, "expiresInDays": 0}, "novelIds"},
		{"another author's novel", map[string]any{"name": "x", "allNovels": false, "novelIds": []string{mine.ID, theirs.ID}, "expiresInDays": 0}, "novelIds"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := Do(t, http.MethodPost, "/api/me/ai-tokens", author.Token, tc.body)
			Expect(t, r, http.StatusBadRequest, "INVALID_AI_TOKEN")
			var e struct {
				Field string `json:"field"`
			}
			r.JSON(t, &e)
			if e.Field != tc.field {
				t.Fatalf("field %q, want %q", e.Field, tc.field)
			}
		})
	}

	// at most 20 tokens
	for i := range 20 {
		createAiToken(t, author.Token, fmt.Sprintf("t%d", i), nil)
	}
	Expect(t, Do(t, http.MethodPost, "/api/me/ai-tokens", author.Token, map[string]any{"name": "one too many", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}), http.StatusBadRequest, "AI_TOKEN_LIMIT")

	// tokens are the owner's business
	theirToken := createAiToken(t, other.Token, "theirs", nil)
	Expect(t, Do(t, http.MethodDelete, "/api/me/ai-tokens/"+theirToken.Token.ID, author.Token, nil), http.StatusNotFound, "AI_TOKEN_NOT_FOUND")
	reader := Register(t, UniqueName("tokenreader"), "password")
	Expect(t, Do(t, http.MethodGet, "/api/me/ai-tokens", reader.Token, nil), http.StatusForbidden, "NOT_AUTHOR")
	Expect(t, Do(t, http.MethodPost, "/api/me/ai-tokens", reader.Token, map[string]any{"name": "x", "allNovels": true, "novelIds": []string{}, "expiresInDays": 0}), http.StatusForbidden, "NOT_AUTHOR")
}

func TestMcpRequiresAValidToken(t *testing.T) {
	author := newAuthor(t, "mcpauth")
	tok := createAiToken(t, author.Token, "agent", nil)

	if s := mcpStatus(t, tok.Secret); s != http.StatusOK {
		t.Fatalf("valid token: status %d", s)
	}
	for name, secret := range map[string]string{
		"no token":       "",
		"garbage":        "artm_not-a-real-token",
		"login JWT":      author.Token,
		"secret mangled": tok.Secret + "x",
		"wrong prefix":   strings.Replace(tok.Secret, "artm_", "xxxx_", 1),
	} {
		if s := mcpStatus(t, secret); s != http.StatusUnauthorized {
			t.Errorf("%s: status %d, want 401", name, s)
		}
	}

	// the token works only while the author area is on
	Expect(t, Do(t, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	if s := mcpStatus(t, tok.Secret); s < 400 {
		t.Fatalf("author area off: status %d, want an error", s)
	}
	Expect(t, Do(t, http.MethodPost, "/api/me/author", author.Token, nil), http.StatusOK, "")
	if s := mcpStatus(t, tok.Secret); s != http.StatusOK {
		t.Fatalf("author area back on: status %d", s)
	}

	// and only while the account is enabled
	admin := AdminToken(t)
	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	if s := mcpStatus(t, tok.Secret); s != http.StatusUnauthorized {
		t.Fatalf("disabled account: status %d, want 401", s)
	}
	Expect(t, SetDisabled(t, admin, author.User.ID, false), http.StatusOK, "")
}

// ---- the MCP server ----

var mcpTools = []string{
	"list_novels", "get_novel_overview", "create_novel", "update_novel",
	"list_notes", "get_note", "create_note", "update_note", "delete_note",
	"list_characters", "get_character", "create_characters", "update_character", "delete_character",
	"get_outline", "apply_outline_changes",
}

func TestMcpServerOffersTheAssistantTools(t *testing.T) {
	author := newAuthor(t, "mcplist")
	c := newMcp(t, createAiToken(t, author.Token, "agent", nil).Secret)
	if c.ServerName != "artemis" {
		t.Fatalf("server name %q", c.ServerName)
	}
	if !strings.Contains(strings.ToLower(c.Instructions), "assistant") {
		t.Fatalf("instructions do not describe the assistant role: %q", c.Instructions)
	}

	var tools struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(c.rpc("tools/list", map[string]any{}), &tools); err != nil {
		t.Fatal(err)
	}
	got := names(tools.Tools)
	for _, want := range mcpTools {
		if !slices.Contains(got, want) {
			t.Errorf("tool %s missing; have %v", want, got)
		}
	}
	for _, name := range got {
		for _, forbidden := range []string{"delete_novel", "token", "password", "account", "backup", "profile", "admin"} {
			if strings.Contains(name, forbidden) {
				t.Errorf("tool %s must not exist (assistants cannot %s)", name, forbidden)
			}
		}
	}
	for _, tool := range tools.Tools {
		if tool["description"] == "" || tool["inputSchema"] == nil {
			t.Errorf("tool %v needs a description and an input schema", tool["name"])
		}
	}

	var prompts struct {
		Prompts []map[string]any `json:"prompts"`
	}
	if err := json.Unmarshal(c.rpc("prompts/list", map[string]any{}), &prompts); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"plan_outline_from_notes", "build_characters_from_notes", "check_consistency", "draft_chapter", "revise_from_review"} {
		if !slices.Contains(names(prompts.Prompts), want) {
			t.Errorf("prompt %s missing", want)
		}
	}
	nv := createNovel(t, author.Token, "prompted")
	var prompt struct {
		Messages []map[string]any `json:"messages"`
	}
	raw := c.rpc("prompts/get", map[string]any{"name": "plan_outline_from_notes", "arguments": map[string]any{"novelId": nv.ID}})
	if err := json.Unmarshal(raw, &prompt); err != nil || len(prompt.Messages) == 0 || !strings.Contains(string(raw), nv.ID) {
		t.Fatalf("prompt %s", raw)
	}
}

func TestMcpPlansAnOutlineFromNotes(t *testing.T) {
	author := newAuthor(t, "planner")
	nv := createNovel(t, author.Token, "月光書閣")
	createNote(t, author.Token, nv.ID, "靈感", "林月在滿月夜發現書閣。白狐是守門人。")
	c := newMcp(t, createAiToken(t, author.Token, "planner AI", nil).Secret)

	var overview struct {
		Novel      novel         `json:"novel"`
		Notes      []noteSummary `json:"notes"`
		Characters []character   `json:"characters"`
		Outline    struct {
			Version   int `json:"version"`
			NodeCount int `json:"nodeCount"`
		} `json:"outline"`
	}
	c.ok("get_novel_overview", map[string]any{"novelId": nv.ID}, &overview)
	if overview.Novel.Title != "月光書閣" || len(overview.Notes) != 1 || overview.Outline.NodeCount != 0 {
		t.Fatalf("overview %+v", overview)
	}
	var n struct {
		Note note `json:"note"`
	}
	c.ok("get_note", map[string]any{"novelId": nv.ID, "noteId": overview.Notes[0].ID}, &n)
	if !strings.Contains(n.Note.Content, "白狐") {
		t.Fatalf("note %+v", n.Note)
	}

	var created struct {
		Characters []character `json:"characters"`
	}
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{
		{"name": "林月", "role": "protagonist", "personality": "好奇"},
		{"name": "白狐", "role": "supporting"},
	}}, &created)
	if len(created.Characters) != 2 || created.Characters[0].Name != "林月" || created.Characters[0].Color == "" || created.Characters[1].Role != "supporting" {
		t.Fatalf("created %+v", created.Characters)
	}
	lin, fox := created.Characters[0], created.Characters[1]

	var applied struct {
		Outline outline           `json:"outline"`
		Refs    map[string]string `json:"refs"`
	}
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{
		{"op": "add_node", "ref": "e1", "kind": "event", "title": "滿月夜", "summary": "林月發現書閣", "timeLabel": "第一夜", "characterIds": []string{lin.ID}},
		{"op": "add_node", "ref": "e2", "kind": "event", "title": "遇見白狐", "characterIds": []string{lin.ID, fox.ID}},
		{"op": "add_node", "ref": "e3", "kind": "event", "title": "書閣的秘密"},
		{"op": "add_node", "ref": "side", "kind": "event", "title": "白狐的過去"},
		{"op": "add_node", "ref": "w1", "kind": "world", "title": "書月閣", "category": "location", "summary": "只在滿月出現"},
		{"op": "add_node", "ref": "cf", "kind": "character", "characterId": fox.ID},
		{"op": "add_edge", "source": "e1", "target": "e2", "edgeKind": "timeline"},
		{"op": "add_edge", "source": "e2", "target": "e3", "edgeKind": "timeline"},
		{"op": "add_edge", "source": "e2", "target": "side", "edgeKind": "branch", "label": "支線"},
		{"op": "add_edge", "source": "e1", "target": "e3", "edgeKind": "character", "characterId": lin.ID},
		{"op": "add_edge", "source": "w1", "target": "e1", "edgeKind": "relation"},
		{"op": "add_edge", "source": "cf", "target": "side", "edgeKind": "relation"},
	}}, &applied)

	o := getOutline(t, author.Token, nv.ID)
	if o.Version != 1 || len(o.Nodes) != 6 || len(o.Edges) != 6 {
		t.Fatalf("outline v%d with %d nodes, %d edges", o.Version, len(o.Nodes), len(o.Edges))
	}
	if len(applied.Refs) < 6 || applied.Refs["e1"] == "" || applied.Refs["e1"] == "e1" {
		t.Fatalf("refs %v: every ref gets a real id", applied.Refs)
	}
	// automatic layout: no two cards on the same spot, the timeline left to right
	pos := map[string]outlineNode{}
	seen := map[string]bool{}
	for _, node := range o.Nodes {
		pos[node.ID] = node
		key := fmt.Sprintf("%.0f,%.0f", node.X, node.Y)
		if seen[key] {
			t.Fatalf("two cards at %s: %+v", key, o.Nodes)
		}
		seen[key] = true
	}
	e1, e2, e3 := pos[applied.Refs["e1"]], pos[applied.Refs["e2"]], pos[applied.Refs["e3"]]
	if !(e1.X < e2.X && e2.X < e3.X) {
		t.Fatalf("timeline not laid out left to right: %v %v %v", e1.X, e2.X, e3.X)
	}
	for _, node := range o.Nodes {
		for _, other := range o.Nodes {
			if node.ID != other.ID && abs(node.X-other.X) < 200 && abs(node.Y-other.Y) < 100 {
				t.Fatalf("cards overlap: %+v and %+v", node, other)
			}
		}
	}

	// everything the AI made is marked for the author
	if len(o.AIPendingNodeIDs) != 6 {
		t.Fatalf("aiPendingNodeIds %v, want all 6 nodes", o.AIPendingNodeIDs)
	}
	if got := getNovel(t, author.Token, nv.ID); got.AIPendingCount < 8 {
		t.Fatalf("aiPendingCount %d, want at least 6 nodes + 2 characters", got.AIPendingCount)
	}

	// an update of one node through the batch tool, by id
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": []map[string]any{
		{"op": "update_node", "id": applied.Refs["e3"], "title": "書閣的真相", "timeLabel": "第三夜"},
	}}, nil)
	if o := getOutline(t, author.Token, nv.ID); o.Version != 2 || pos[applied.Refs["e3"]].X != nodeByID(o, applied.Refs["e3"]).X || nodeByID(o, applied.Refs["e3"]).Title != "書閣的真相" {
		t.Fatalf("update_node: %+v", nodeByID(o, applied.Refs["e3"]))
	}

	// stale version: refused, nothing changes
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 1, "operations": []map[string]any{
		{"op": "remove_node", "id": applied.Refs["e1"]},
	}}, "OUTLINE_CONFLICT")
	// an invalid batch is all or nothing
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 2, "operations": []map[string]any{
		{"op": "add_node", "ref": "ok", "kind": "event", "title": "fine"},
		{"op": "add_edge", "source": "ok", "target": "nowhere", "edgeKind": "timeline"},
	}}, "INVALID_OUTLINE")
	c.fails("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 2, "operations": []map[string]any{
		{"op": "add_node", "kind": "character", "characterId": "no-such-character"},
	}}, "INVALID_OUTLINE")
	if o := getOutline(t, author.Token, nv.ID); o.Version != 2 || len(o.Nodes) != 6 {
		t.Fatalf("a failed batch changed the outline: v%d, %d nodes", o.Version, len(o.Nodes))
	}

	// the author edits a node: its mark goes away, the others stay
	o = getOutline(t, author.Token, nv.ID)
	for i := range o.Nodes {
		if o.Nodes[i].ID == applied.Refs["e1"] {
			o.Nodes[i].Title = "滿月之夜"
		}
	}
	Expect(t, putOutline(t, author.Token, nv.ID, o.Version, o.Nodes, o.Edges), http.StatusOK, "")
	o = getOutline(t, author.Token, nv.ID)
	if slices.Contains(o.AIPendingNodeIDs, applied.Refs["e1"]) || len(o.AIPendingNodeIDs) != 5 {
		t.Fatalf("after the author's edit: aiPendingNodeIds %v", o.AIPendingNodeIDs)
	}
}

func nodeByID(o outline, id string) outlineNode {
	for _, n := range o.Nodes {
		if n.ID == id {
			return n
		}
	}
	return outlineNode{}
}

func abs(f float64) float64 {
	if f < 0 {
		return -f
	}
	return f
}

func TestMcpWorksOnNotesCharactersAndInfo(t *testing.T) {
	author := newAuthor(t, "assisted")
	nv := createNovel(t, author.Token, "assisted novel")
	c := newMcp(t, createAiToken(t, author.Token, "helper", nil).Secret)

	// notes
	var created struct {
		Note note `json:"note"`
	}
	c.ok("create_note", map[string]any{"novelId": nv.ID, "title": "AI 的建議", "content": "# 建議\n\n- 加一個反派"}, &created)
	if created.Note.Version != 1 || !created.Note.AIPending {
		t.Fatalf("created note %+v", created.Note)
	}
	var updated struct {
		Note note `json:"note"`
	}
	c.ok("update_note", map[string]any{"novelId": nv.ID, "noteId": created.Note.ID, "version": 1, "content": "# 建議\n\n- 加兩個反派"}, &updated)
	if updated.Note.Version != 2 || updated.Note.Title != "AI 的建議" || !strings.Contains(updated.Note.Content, "兩個") {
		t.Fatalf("partial update_note %+v (title must be kept)", updated.Note)
	}
	c.fails("update_note", map[string]any{"novelId": nv.ID, "noteId": created.Note.ID, "version": 1, "content": "stale"}, "NOTE_CONFLICT")
	c.fails("create_note", map[string]any{"novelId": nv.ID, "title": strings.Repeat("字", 101), "content": ""}, "INVALID_NOTE")
	var list struct {
		Notes []noteSummary `json:"notes"`
	}
	c.ok("list_notes", map[string]any{"novelId": nv.ID}, &list)
	if len(list.Notes) != 1 || !list.Notes[0].AIPending {
		t.Fatalf("list_notes %+v", list.Notes)
	}
	// the author's own edit clears the mark
	Expect(t, updateNote(t, author.Token, updated.Note, "AI 的建議", "我改過了", false), http.StatusOK, "")
	if l := listNotes(t, author.Token, nv.ID); l[0].AIPending {
		t.Fatal("the author's save must clear the AI mark")
	}
	ownNote := createNote(t, author.Token, nv.ID, "mine", "作者自己的")
	c.ok("delete_note", map[string]any{"novelId": nv.ID, "noteId": ownNote.ID}, nil)
	Expect(t, Do(t, http.MethodGet, notesPath(nv.ID)+"/"+ownNote.ID, author.Token, nil), http.StatusNotFound, "NOTE_NOT_FOUND")
	c.fails("get_note", map[string]any{"novelId": nv.ID, "noteId": ownNote.ID}, "NOTE_NOT_FOUND")

	// characters: partial update keeps the other fields
	var chars struct {
		Characters []character `json:"characters"`
	}
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{{"name": "反派", "aliases": []string{"黑影"}, "role": "antagonist"}}}, &chars)
	villain := chars.Characters[0]
	var one struct {
		Character map[string]any `json:"character"`
	}
	c.ok("update_character", map[string]any{"novelId": nv.ID, "characterId": villain.ID, "background": "曾是書閣的守護者"}, &one)
	if one.Character["name"] != "反派" || one.Character["role"] != "antagonist" || one.Character["background"] != "曾是書閣的守護者" {
		t.Fatalf("update_character %v", one.Character)
	}
	c.fails("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{{"name": ""}}}, "INVALID_CHARACTER")
	c.fails("get_character", map[string]any{"novelId": nv.ID, "characterId": "missing"}, "CHARACTER_NOT_FOUND")
	c.ok("get_character", map[string]any{"novelId": nv.ID, "characterId": villain.ID}, nil)
	c.ok("list_characters", map[string]any{"novelId": nv.ID}, &chars)
	if len(chars.Characters) != 1 || !chars.Characters[0].AIPending {
		t.Fatalf("list_characters %+v", chars.Characters)
	}

	// novel info: partial update
	var info struct {
		Novel novel `json:"novel"`
	}
	c.ok("update_novel", map[string]any{"novelId": nv.ID, "synopsis": "一座只在滿月出現的書閣。", "genres": []string{"fantasy"}}, &info)
	if info.Novel.Title != "assisted novel" || info.Novel.Synopsis != "一座只在滿月出現的書閣。" || !slices.Equal(info.Novel.Genres, []string{"fantasy"}) {
		t.Fatalf("update_novel %+v", info.Novel)
	}
	c.fails("update_novel", map[string]any{"novelId": nv.ID, "genres": []string{"fantasy", "scifi", "wuxia", "xianxia", "romance", "mystery"}}, "INVALID_NOVEL")
	if got := getNovel(t, author.Token, nv.ID); !got.AIPending {
		t.Fatal("novel info changed by the AI is not marked")
	}

	// mark everything seen
	Expect(t, Do(t, http.MethodPost, "/api/me/novels/"+nv.ID+"/ai-review", author.Token, map[string]any{"target": "character", "targetId": villain.ID}), http.StatusNoContent, "")
	if got := getNovel(t, author.Token, nv.ID); got.AIPendingCount != 1 {
		t.Fatalf("after marking the character seen: aiPendingCount %d, want 1 (the info)", got.AIPendingCount)
	}
	Expect(t, Do(t, http.MethodPost, "/api/me/novels/"+nv.ID+"/ai-review", author.Token, map[string]any{}), http.StatusNoContent, "")
	if got := getNovel(t, author.Token, nv.ID); got.AIPendingCount != 0 || got.AIPending {
		t.Fatalf("after marking all seen: %+v", got)
	}

	// deleting a character through MCP
	c.ok("delete_character", map[string]any{"novelId": nv.ID, "characterId": villain.ID}, nil)
	c.fails("delete_character", map[string]any{"novelId": nv.ID, "characterId": villain.ID}, "CHARACTER_NOT_FOUND")
}

func TestMcpTokenScopeAndOwnership(t *testing.T) {
	author := newAuthor(t, "scope")
	other := newAuthor(t, "scopeother")
	a := createNovel(t, author.Token, "A")
	b := createNovel(t, author.Token, "B")
	theirs := createNovel(t, other.Token, "theirs")

	scoped := newMcp(t, createAiToken(t, author.Token, "only A", []string{a.ID}).Secret)
	var list struct {
		Novels []novel `json:"novels"`
	}
	scoped.ok("list_novels", nil, &list)
	if len(list.Novels) != 1 || list.Novels[0].ID != a.ID {
		t.Fatalf("scoped list_novels %+v", list.Novels)
	}
	scoped.ok("get_novel_overview", map[string]any{"novelId": a.ID}, nil)
	for _, tool := range []struct {
		name string
		args map[string]any
	}{
		{"get_novel_overview", map[string]any{"novelId": b.ID}},
		{"list_notes", map[string]any{"novelId": b.ID}},
		{"create_note", map[string]any{"novelId": b.ID, "title": "x", "content": "x"}},
		{"get_outline", map[string]any{"novelId": b.ID}},
		{"update_novel", map[string]any{"novelId": b.ID, "synopsis": "x"}},
		{"get_novel_overview", map[string]any{"novelId": theirs.ID}},
	} {
		scoped.fails(tool.name, tool.args, "NOVEL_NOT_FOUND")
	}
	scoped.fails("create_novel", map[string]any{"title": "new"}, "FORBIDDEN")

	full := newMcp(t, createAiToken(t, author.Token, "everything", nil).Secret)
	full.ok("list_novels", nil, &list)
	if len(list.Novels) != 2 {
		t.Fatalf("list_novels %+v", list.Novels)
	}
	// another author's novels do not exist for this token
	for _, tool := range []string{"get_novel_overview", "list_notes", "list_characters", "get_outline"} {
		full.fails(tool, map[string]any{"novelId": theirs.ID}, "NOVEL_NOT_FOUND")
	}
	var made struct {
		Novel novel `json:"novel"`
	}
	full.ok("create_novel", map[string]any{"title": "AI 開的新書", "synopsis": "草稿"}, &made)
	if got := getNovel(t, author.Token, made.Novel.ID); got.Title != "AI 開的新書" || got.AuthorID != author.User.ID {
		t.Fatalf("created novel %+v", got)
	}
	full.fails("create_novel", map[string]any{"title": ""}, "INVALID_NOVEL")
}

// ---- history of AI changes ----

func TestMcpChangesAreRecordedAndUndoable(t *testing.T) {
	author := newAuthor(t, "undoer")
	nv := createNovel(t, author.Token, "undo")
	keep := createNote(t, author.Token, nv.ID, "作者的隨筆", "原本的內容")
	tok := createAiToken(t, author.Token, "eager AI", nil)
	c := newMcp(t, tok.Secret)
	start := listRevisions(t, author.Token, nv.ID, "").LatestSeq

	// one AI session: rewrite the author's note, add a note, a character and an outline
	c.ok("update_note", map[string]any{"novelId": nv.ID, "noteId": keep.ID, "version": keep.Version, "content": "AI 改寫的內容"}, nil)
	var n struct {
		Note note `json:"note"`
	}
	c.ok("create_note", map[string]any{"novelId": nv.ID, "title": "AI 筆記", "content": "..."}, &n)
	var chars struct {
		Characters []character `json:"characters"`
	}
	c.ok("create_characters", map[string]any{"novelId": nv.ID, "characters": []map[string]any{{"name": "新角色"}}}, &chars)
	c.ok("apply_outline_changes", map[string]any{"novelId": nv.ID, "version": 0, "operations": []map[string]any{
		{"op": "add_node", "ref": "x", "kind": "character", "characterId": chars.Characters[0].ID},
		{"op": "add_node", "ref": "e", "kind": "event", "title": "事件"},
		{"op": "add_edge", "source": "x", "target": "e", "edgeKind": "relation"},
	}}, nil)

	page := listRevisions(t, author.Token, nv.ID, fmt.Sprintf("after=%d&actor=ai", start))
	if len(page.Items) != 4 {
		t.Fatalf("%d AI revisions, want 4 (each tool call is one): %+v", len(page.Items), page.Items)
	}
	session := page.Items[0].SessionID
	for _, r := range page.Items {
		if r.Actor.Kind != "ai" || r.Actor.TokenID != tok.Token.ID || r.Actor.TokenName != "eager AI" || r.SessionID == "" || r.SessionID != session {
			t.Fatalf("AI revision %+v", r)
		}
	}

	// undo a single change: the author's note comes back
	upd := findRevision(t, page, "note", keep.ID, "update")
	Expect(t, restoreRevision(t, author.Token, nv.ID, upd.ID), http.StatusOK, "")
	r := Do(t, http.MethodGet, notesPath(nv.ID)+"/"+keep.ID, author.Token, nil)
	var back note
	r.JSON(t, &back)
	if back.Content != "原本的內容" || back.AIPending {
		t.Fatalf("restored note %+v", back)
	}

	// undo the whole session: the rest goes too
	r = Do(t, http.MethodPost, revisionsPath(nv.ID)+"/undo-session", author.Token, map[string]any{"sessionId": session})
	Expect(t, r, http.StatusOK, "")
	var res struct {
		Restored int `json:"restored"`
		Skipped  int `json:"skipped"`
	}
	r.JSON(t, &res)
	if res.Restored < 3 || res.Skipped != 0 {
		t.Fatalf("undo-session %+v", res)
	}
	Expect(t, Do(t, http.MethodGet, notesPath(nv.ID)+"/"+n.Note.ID, author.Token, nil), http.StatusNotFound, "NOTE_NOT_FOUND")
	if got := getNovel(t, author.Token, nv.ID); got.CharacterCount != 0 || got.AIPendingCount != 0 {
		t.Fatalf("after undo: %+v", got)
	}
	if o := getOutline(t, author.Token, nv.ID); len(o.Nodes) != 0 || len(o.Edges) != 0 {
		t.Fatalf("outline after undo %+v", o)
	}
	r = Do(t, http.MethodGet, notesPath(nv.ID)+"/"+keep.ID, author.Token, nil)
	r.JSON(t, &back)
	if back.Content != "原本的內容" {
		t.Fatalf("the author's note after undoing the session: %+v", back)
	}

	// undoing the AI's creation of a novel is not possible (delete it instead)
	var made struct {
		Novel novel `json:"novel"`
	}
	c.ok("create_novel", map[string]any{"title": "AI 新書"}, &made)
	created := findRevision(t, listRevisions(t, author.Token, made.Novel.ID, ""), "novel", made.Novel.ID, "create")
	Expect(t, restoreRevision(t, author.Token, made.Novel.ID, created.ID), http.StatusBadRequest, "REVISION_NOT_RESTORABLE")
}

func TestMcpTokensAreBackedUp(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "tokenbackup")
	nv := createNovel(t, author.Token, "backed up")
	tok := createAiToken(t, author.Token, "survives restore", nil)
	newMcp(t, tok.Secret).ok("create_note", map[string]any{"novelId": nv.ID, "title": "AI", "content": "x"}, nil)

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body

	Expect(t, Do(t, http.MethodDelete, "/api/me/ai-tokens/"+tok.Token.ID, author.Token, nil), http.StatusNoContent, "")
	if s := mcpStatus(t, tok.Secret); s != http.StatusUnauthorized {
		t.Fatalf("revoked: %d", s)
	}

	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts map[string]int `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts["aiTokens"] < 1 || resp.Counts["revisions"] < 1 || resp.Counts["aiPending"] < 1 {
		t.Fatalf("restore counts %v", resp.Counts)
	}
	if s := mcpStatus(t, tok.Secret); s != http.StatusOK {
		t.Fatalf("token after restore: status %d", s)
	}
	if p := listRevisions(t, author.Token, nv.ID, "actor=ai"); len(p.Items) != 1 {
		t.Fatalf("AI history after restore %+v", p.Items)
	}
	if got := getNovel(t, author.Token, nv.ID); got.AIPendingCount != 1 {
		t.Fatalf("AI marks after restore: %d", got.AIPendingCount)
	}
}

// ---- the manuscript through MCP ----

func TestMcpWritesTheManuscript(t *testing.T) {
	author := newAuthor(t, "mcpwriter")
	nv := createNovel(t, author.Token, "AI 協助的正文")
	c := newMcp(t, createAiToken(t, author.Token, "writer AI", nil).Secret)

	var tools struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(c.rpc("tools/list", map[string]any{}), &tools); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"get_manuscript", "get_chapter", "create_volume", "update_volume", "delete_volume", "create_chapter", "update_chapter", "delete_chapter", "reorder_manuscript"} {
		if !slices.Contains(names(tools.Tools), want) {
			t.Errorf("tool %s missing", want)
		}
	}
	var prompts struct {
		Prompts []map[string]any `json:"prompts"`
	}
	_ = json.Unmarshal(c.rpc("prompts/list", map[string]any{}), &prompts)
	if !slices.Contains(names(prompts.Prompts), "draft_chapter") {
		t.Error("prompt draft_chapter missing")
	}

	var v struct {
		Volume volume `json:"volume"`
	}
	c.ok("create_volume", map[string]any{"novelId": nv.ID, "title": "第一卷"}, &v)
	var ch struct {
		Chapter chapter `json:"chapter"`
	}
	c.ok("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v.Volume.ID, "title": "第一章", "content": "　　月光下，書閣的門開了。"}, &ch)
	if ch.Chapter.Version != 1 || !ch.Chapter.AIPending || ch.Chapter.WordCount == 0 {
		t.Fatalf("created chapter %+v", ch.Chapter)
	}
	var second struct {
		Chapter chapter `json:"chapter"`
	}
	c.ok("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v.Volume.ID, "title": "第二章"}, &second)

	// partial update keeps the title; a stale version is refused
	var upd struct {
		Chapter chapter `json:"chapter"`
	}
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch.Chapter.ID, "version": 1, "content": "　　月光下，書閣的門緩緩打開。"}, &upd)
	if upd.Chapter.Title != "第一章" || upd.Chapter.Version != 2 || upd.Chapter.Status != "draft" {
		t.Fatalf("update_chapter %+v", upd.Chapter)
	}
	c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch.Chapter.ID, "version": 1, "content": "stale"}, "CHAPTER_CONFLICT")
	c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch.Chapter.ID, "version": 2, "status": "published"}, "INVALID_CHAPTER")
	c.fails("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": "nope", "title": "x"}, "INVALID_CHAPTER")
	c.fails("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": "nope"}, "CHAPTER_NOT_FOUND")

	var got struct {
		Chapter chapter `json:"chapter"`
	}
	c.ok("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch.Chapter.ID}, &got)
	if !strings.Contains(got.Chapter.Content, "緩緩") {
		t.Fatalf("get_chapter %+v", got.Chapter)
	}

	// reorder and read the table of contents
	var m struct {
		Manuscript manuscript `json:"manuscript"`
	}
	c.ok("reorder_manuscript", map[string]any{"novelId": nv.ID, "volumes": []map[string]any{{"id": v.Volume.ID, "chapterIds": []string{second.Chapter.ID, ch.Chapter.ID}}}}, &m)
	if toc(m.Manuscript) != "第一卷:第二章,第一章" {
		t.Fatalf("reorder_manuscript %q", toc(m.Manuscript))
	}
	c.fails("reorder_manuscript", map[string]any{"novelId": nv.ID, "volumes": []map[string]any{{"id": v.Volume.ID, "chapterIds": []string{ch.Chapter.ID}}}}, "MANUSCRIPT_ORDER_MISMATCH")
	c.ok("get_manuscript", map[string]any{"novelId": nv.ID}, &m)
	if m.Manuscript.ChapterCount != 2 {
		t.Fatalf("get_manuscript %+v", m.Manuscript)
	}
	var overview struct {
		Manuscript struct {
			VolumeCount  int `json:"volumeCount"`
			ChapterCount int `json:"chapterCount"`
			WordCount    int `json:"wordCount"`
		} `json:"manuscript"`
	}
	c.ok("get_novel_overview", map[string]any{"novelId": nv.ID}, &overview)
	if overview.Manuscript.VolumeCount != 1 || overview.Manuscript.ChapterCount != 2 || overview.Manuscript.WordCount == 0 {
		t.Fatalf("overview manuscript %+v", overview.Manuscript)
	}

	// the author sees AI marks and the history
	if ms := getManuscript(t, author.Token, nv.ID); !ms.Volumes[0].AIPending || !ms.Volumes[0].Chapters[0].AIPending {
		t.Fatalf("AI marks missing: %+v", ms.Volumes[0])
	}
	page := listRevisions(t, author.Token, nv.ID, "actor=ai")
	findRevision(t, page, "chapter", ch.Chapter.ID, "update")
	findRevision(t, page, "manuscript", nv.ID, "update")

	// volumes with chapters cannot be deleted; chapters can
	c.fails("delete_volume", map[string]any{"novelId": nv.ID, "volumeId": v.Volume.ID}, "VOLUME_NOT_EMPTY")
	c.ok("delete_chapter", map[string]any{"novelId": nv.ID, "chapterId": second.Chapter.ID}, nil)

	// undoing the AI session removes everything it wrote
	r := Do(t, http.MethodPost, revisionsPath(nv.ID)+"/undo-session", author.Token, map[string]any{"sessionId": page.Items[0].SessionID})
	Expect(t, r, http.StatusOK, "")
	if ms := getManuscript(t, author.Token, nv.ID); len(ms.Volumes) != 0 {
		t.Fatalf("manuscript after undoing the AI session: %q", toc(ms))
	}
}

func TestMcpRespectsTheReviewWorkflow(t *testing.T) {
	author := newAuthor(t, "mcpreview")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "AI 與審核", 10)
	ids := chapterIDs(chapters)
	s := mustSubmit(t, author.Token, nv.ID, ids)
	c := newMcp(t, createAiToken(t, author.Token, "review AI", nil).Secret)

	// no workflow tools for the AI
	var tools struct {
		Tools []map[string]any `json:"tools"`
	}
	if err := json.Unmarshal(c.rpc("tools/list", map[string]any{}), &tools); err != nil {
		t.Fatal(err)
	}
	for _, name := range names(tools.Tools) {
		if strings.Contains(name, "submit") || strings.Contains(name, "publish") || strings.Contains(name, "review") || strings.Contains(name, "withdraw") {
			t.Errorf("workflow tool %s offered to the AI", name)
		}
	}

	// a pending chapter is locked for the AI too, with a hint
	r := c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[0], "version": 1, "content": "AI 改寫"}, "CHAPTER_IN_REVIEW")
	if !strings.Contains(r.Text, "withdraw") {
		t.Fatalf("no hint: %s", r.Text)
	}
	c.fails("delete_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[0]}, "CHAPTER_IN_REVIEW")

	// the AI reads the reviewer's feedback and revises the rejected chapter;
	// it stays rejected for the author to resubmit
	decisions := approvals(ids)
	decisions[1] = decision{ChapterID: ids[1], Decision: "rejected", Feedback: "對話太少"}
	Expect(t, decide(t, reviewer.Token, s.ID, decisions...), http.StatusOK, "")
	var got struct {
		Chapter chapter `json:"chapter"`
	}
	c.ok("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[1]}, &got)
	if got.Chapter.Status != "rejected" || got.Chapter.Review == nil || got.Chapter.Review.Feedback != "對話太少" {
		t.Fatalf("get_chapter %+v", got.Chapter)
	}
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[1], "version": got.Chapter.Version, "content": "「你好。」她說。"}, &got)
	if got.Chapter.Status != "rejected" || !got.Chapter.AIPending {
		t.Fatalf("revised %+v", got.Chapter)
	}
	// changing an approved chapter sends it back to draft
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[2], "version": 1, "title": "AI 標題"}, &got)
	if got.Chapter.Status != "draft" {
		t.Fatalf("approved chapter after AI edit %+v", got.Chapter)
	}

	var prompt struct {
		Messages []map[string]any `json:"messages"`
	}
	if err := json.Unmarshal(c.rpc("prompts/get", map[string]any{"name": "revise_from_review", "arguments": map[string]string{"novelId": nv.ID}}), &prompt); err != nil {
		t.Fatal(err)
	}
	if len(prompt.Messages) != 1 || !strings.Contains(fmt.Sprint(prompt.Messages[0]), "review.feedback") {
		t.Fatalf("revise_from_review %+v", prompt)
	}
}

// ---- isolation between authors ----

// TestMcpAuthorsAreIsolated runs two authors' AI assistants at the same time
// and then has one of them try every way of reaching the other's data: the
// other's novel id with every write tool, and its own novel id combined with
// the other's volume, chapter, note and character ids. Nothing may change.
func TestMcpAuthorsAreIsolated(t *testing.T) {
	alice := newAuthor(t, "isoalice")
	bob := newAuthor(t, "isobob")
	aNovel := createNovel(t, alice.Token, "Alice 的書")
	bNovel := createNovel(t, bob.Token, "Bob 的書")
	aAI := newMcp(t, createAiToken(t, alice.Token, "alice AI", nil).Secret)
	bAI := newMcp(t, createAiToken(t, bob.Token, "bob AI", nil).Secret)

	// Bob's assistant builds his novel
	var bVol struct {
		Volume volume `json:"volume"`
	}
	bAI.ok("create_volume", map[string]any{"novelId": bNovel.ID, "title": "Bob 卷"}, &bVol)
	var bCh struct {
		Chapter chapter `json:"chapter"`
	}
	bAI.ok("create_chapter", map[string]any{"novelId": bNovel.ID, "volumeId": bVol.Volume.ID, "title": "Bob 章", "content": "Bob 的內容"}, &bCh)
	var bNote struct {
		Note note `json:"note"`
	}
	bAI.ok("create_note", map[string]any{"novelId": bNovel.ID, "title": "Bob 筆記", "content": "Bob 的筆記"}, &bNote)
	var bChars struct {
		Characters []character `json:"characters"`
	}
	bAI.ok("create_characters", map[string]any{"novelId": bNovel.ID, "characters": []map[string]any{{"name": "Bob 的角色"}}}, &bChars)
	bChar := bChars.Characters[0]

	// both assistants write at the same time, each through its own token
	var wg sync.WaitGroup
	errs := make(chan string, 40)
	for i := range 10 {
		for _, w := range []struct {
			secret, novelID, who string
		}{{createAiToken(t, alice.Token, fmt.Sprintf("a%d", i), nil).Secret, aNovel.ID, "alice"}, {createAiToken(t, bob.Token, fmt.Sprintf("b%d", i), nil).Secret, bNovel.ID, "bob"}} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				status, _, out := mcpPost(t, w.secret, "", "2025-06-18", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "tools/call",
					"params": map[string]any{"name": "create_note", "arguments": map[string]any{"novelId": w.novelID, "title": w.who, "content": w.who}}})
				if status != http.StatusOK || out["error"] != nil || strings.Contains(string(out["result"]), `"isError":true`) {
					errs <- fmt.Sprintf("%s: %d %s %s", w.who, status, out["error"], out["result"])
				}
			}()
		}
	}
	wg.Wait()
	close(errs)
	for e := range errs {
		t.Error(e)
	}

	// Alice's assistant on Bob's novel: it does not exist for her
	for tool, args := range map[string]map[string]any{
		"get_novel_overview":    {},
		"update_novel":          {"title": "被改了"},
		"get_manuscript":        {},
		"get_chapter":           {"chapterId": bCh.Chapter.ID},
		"create_volume":         {"title": "x"},
		"update_volume":         {"volumeId": bVol.Volume.ID, "title": "x"},
		"delete_volume":         {"volumeId": bVol.Volume.ID},
		"create_chapter":        {"volumeId": bVol.Volume.ID, "title": "x"},
		"update_chapter":        {"chapterId": bCh.Chapter.ID, "version": bCh.Chapter.Version, "content": "被改了"},
		"delete_chapter":        {"chapterId": bCh.Chapter.ID},
		"reorder_manuscript":    {"volumes": []map[string]any{{"id": bVol.Volume.ID, "chapterIds": []string{bCh.Chapter.ID}}}},
		"list_notes":            {},
		"get_note":              {"noteId": bNote.Note.ID},
		"create_note":           {"title": "x", "content": "x"},
		"update_note":           {"noteId": bNote.Note.ID, "version": bNote.Note.Version, "content": "被改了"},
		"delete_note":           {"noteId": bNote.Note.ID},
		"list_characters":       {},
		"get_character":         {"characterId": bChar.ID},
		"create_characters":     {"characters": []map[string]any{{"name": "x"}}},
		"update_character":      {"characterId": bChar.ID, "name": "被改了"},
		"delete_character":      {"characterId": bChar.ID},
		"get_outline":           {},
		"apply_outline_changes": {"version": 0, "operations": []map[string]any{{"op": "add_node", "kind": "event", "title": "x"}}},
	} {
		args["novelId"] = bNovel.ID
		if r := aAI.call(tool, args); !r.IsError || !strings.HasPrefix(r.Text, "NOVEL_NOT_FOUND") {
			t.Errorf("%s on another author's novel: %+v", tool, r)
		}
	}

	// Alice's own novel with Bob's ids: they are not in her novel
	var aVol struct {
		Volume volume `json:"volume"`
	}
	aAI.ok("create_volume", map[string]any{"novelId": aNovel.ID, "title": "Alice 卷"}, &aVol)
	for tool, c := range map[string]struct {
		args map[string]any
		code string
	}{
		"get_chapter":        {map[string]any{"chapterId": bCh.Chapter.ID}, "CHAPTER_NOT_FOUND"},
		"update_chapter":     {map[string]any{"chapterId": bCh.Chapter.ID, "version": bCh.Chapter.Version, "content": "被改了"}, "CHAPTER_NOT_FOUND"},
		"delete_chapter":     {map[string]any{"chapterId": bCh.Chapter.ID}, "CHAPTER_NOT_FOUND"},
		"update_volume":      {map[string]any{"volumeId": bVol.Volume.ID, "title": "x"}, "VOLUME_NOT_FOUND"},
		"delete_volume":      {map[string]any{"volumeId": bVol.Volume.ID}, "VOLUME_NOT_FOUND"},
		"create_chapter":     {map[string]any{"volumeId": bVol.Volume.ID, "title": "x"}, "INVALID_CHAPTER"},
		"get_note":           {map[string]any{"noteId": bNote.Note.ID}, "NOTE_NOT_FOUND"},
		"update_note":        {map[string]any{"noteId": bNote.Note.ID, "version": bNote.Note.Version, "content": "被改了"}, "NOTE_NOT_FOUND"},
		"delete_note":        {map[string]any{"noteId": bNote.Note.ID}, "NOTE_NOT_FOUND"},
		"get_character":      {map[string]any{"characterId": bChar.ID}, "CHARACTER_NOT_FOUND"},
		"update_character":   {map[string]any{"characterId": bChar.ID, "name": "被改了"}, "CHARACTER_NOT_FOUND"},
		"delete_character":   {map[string]any{"characterId": bChar.ID}, "CHARACTER_NOT_FOUND"},
		"reorder_manuscript": {map[string]any{"volumes": []map[string]any{{"id": aVol.Volume.ID, "chapterIds": []string{bCh.Chapter.ID}}}}, "MANUSCRIPT_ORDER_MISMATCH"},
	} {
		c.args["novelId"] = aNovel.ID
		if r := aAI.call(tool, c.args); !r.IsError || !strings.HasPrefix(r.Text, c.code) {
			t.Errorf("%s with another author's id: want %s, got %+v", tool, c.code, r)
		}
	}
	// a character node pointing at Bob's character is refused
	if r := aAI.call("apply_outline_changes", map[string]any{"novelId": aNovel.ID, "version": 0, "operations": []map[string]any{{"op": "add_node", "kind": "character", "characterId": bChar.ID}}}); !r.IsError {
		t.Errorf("outline node with another author's character: %+v", r)
	}

	// Bob's novel is exactly as his assistant left it
	if got := getNovel(t, bob.Token, bNovel.ID); got.Title != "Bob 的書" {
		t.Fatalf("Bob's novel %+v", got)
	}
	if got := getChapter(t, bob.Token, bNovel.ID, bCh.Chapter.ID); got.Content != "Bob 的內容" || got.Title != "Bob 章" {
		t.Fatalf("Bob's chapter %+v", got)
	}
	var notes struct {
		Notes []note `json:"notes"`
	}
	bAI.ok("list_notes", map[string]any{"novelId": bNovel.ID}, &notes)
	if len(notes.Notes) != 11 {
		t.Fatalf("Bob has %d notes, want 11", len(notes.Notes))
	}
	for _, n := range notes.Notes {
		if n.Title == "alice" || n.Title == "x" {
			t.Fatalf("a note of Alice's landed in Bob's novel: %+v", n)
		}
	}
	var chars struct {
		Characters []character `json:"characters"`
	}
	bAI.ok("list_characters", map[string]any{"novelId": bNovel.ID}, &chars)
	if len(chars.Characters) != 1 || chars.Characters[0].Name != "Bob 的角色" {
		t.Fatalf("Bob's characters %+v", chars.Characters)
	}
	if o := getOutline(t, bob.Token, bNovel.ID); len(o.Nodes) != 0 {
		t.Fatalf("Bob's outline %+v", o)
	}
	// and every change in Bob's history is by Bob's own tokens
	for _, rev := range listRevisions(t, bob.Token, bNovel.ID, "").Items {
		if name := rev.Actor.TokenName; name != "" && name != "bob AI" && !strings.HasPrefix(name, "b") {
			t.Fatalf("Bob's history has a change by %+v", rev.Actor)
		}
	}
}
