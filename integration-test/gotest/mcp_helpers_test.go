// MCP helpers: AI access tokens (REST) and a minimal MCP client that speaks
// JSON-RPC over the Streamable HTTP transport at /mcp, like an AI agent would.
package integrationtest

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type aiToken struct {
	ID         string   `json:"id"`
	Name       string   `json:"name"`
	Prefix     string   `json:"prefix"`
	AllNovels  bool     `json:"allNovels"`
	NovelIDs   []string `json:"novelIds"`
	CreatedAt  string   `json:"createdAt"`
	ExpiresAt  string   `json:"expiresAt"`
	LastUsedAt string   `json:"lastUsedAt"`
}

type createdAiToken struct {
	Token  aiToken `json:"token"`
	Secret string  `json:"secret"`
}

// createAiToken makes a token of the author; novelIDs nil means all novels.
func createAiToken(t *testing.T, authorToken, name string, novelIDs []string) createdAiToken {
	t.Helper()
	body := map[string]any{"name": name, "allNovels": novelIDs == nil, "novelIds": novelIDs, "expiresInDays": 0}
	if novelIDs == nil {
		body["novelIds"] = []string{}
	}
	r := Do(t, http.MethodPost, "/api/me/ai-tokens", authorToken, body)
	Expect(t, r, http.StatusCreated, "")
	var c createdAiToken
	r.JSON(t, &c)
	return c
}

// mcpClient is one MCP session of an AI agent.
type mcpClient struct {
	t        *testing.T
	secret   string
	session  string
	protocol string
	nextID   int
	// from initialize
	ServerName   string
	Instructions string
}

type rpcError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

// mcpPost sends one JSON-RPC message to /mcp and returns the HTTP status and
// the JSON-RPC response (nil for a notification or an HTTP error). Both JSON
// and SSE (text/event-stream) answers are understood.
func mcpPost(t *testing.T, secret, session, protocol string, msg map[string]any) (int, http.Header, map[string]json.RawMessage) {
	t.Helper()
	data, err := json.Marshal(msg)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	headers := map[string]string{
		"Content-Type": "application/json",
		"Accept":       "application/json, text/event-stream",
	}
	if secret != "" {
		headers["Authorization"] = "Bearer " + secret
	}
	if session != "" {
		headers["Mcp-Session-Id"] = session
	}
	if protocol != "" {
		headers["Mcp-Protocol-Version"] = protocol
	}
	resp := send(t, http.MethodPost, "/mcp", "", headers, data)
	if resp.Status >= 300 || len(bytes.TrimSpace(resp.Body)) == 0 {
		return resp.Status, resp.Header, nil
	}
	body := resp.Body
	if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/event-stream") {
		body = nil
		sc := bufio.NewScanner(bytes.NewReader(resp.Body))
		sc.Buffer(make([]byte, 1<<20), 16<<20)
		for sc.Scan() {
			if line, ok := strings.CutPrefix(sc.Text(), "data:"); ok {
				body = append(body, strings.TrimSpace(line)...)
			}
		}
	}
	var out map[string]json.RawMessage
	if err := json.Unmarshal(body, &out); err != nil {
		t.Fatalf("decode MCP answer %q: %v", resp.Body, err)
	}
	return resp.Status, resp.Header, out
}

// newMcp connects (initialize + notifications/initialized) with the token.
func newMcp(t *testing.T, secret string) *mcpClient {
	t.Helper()
	c := &mcpClient{t: t, secret: secret}
	status, header, out := mcpPost(t, secret, "", "", map[string]any{
		"jsonrpc": "2.0", "id": 0, "method": "initialize",
		"params": map[string]any{
			"protocolVersion": "2025-06-18",
			"capabilities":    map[string]any{},
			"clientInfo":      map[string]any{"name": "artemis-it", "version": "1.0.0"},
		},
	})
	if status != http.StatusOK || out == nil {
		t.Fatalf("initialize: status %d", status)
	}
	if out["error"] != nil {
		t.Fatalf("initialize error: %s", out["error"])
	}
	var res struct {
		ProtocolVersion string `json:"protocolVersion"`
		ServerInfo      struct {
			Name string `json:"name"`
		} `json:"serverInfo"`
		Instructions string `json:"instructions"`
	}
	if err := json.Unmarshal(out["result"], &res); err != nil {
		t.Fatalf("initialize result %s: %v", out["result"], err)
	}
	c.session = header.Get("Mcp-Session-Id")
	c.protocol = res.ProtocolVersion
	c.ServerName = res.ServerInfo.Name
	c.Instructions = res.Instructions
	c.nextID = 1
	if s, _, _ := mcpPost(t, secret, c.session, c.protocol, map[string]any{"jsonrpc": "2.0", "method": "notifications/initialized"}); s >= 300 {
		t.Fatalf("notifications/initialized: status %d", s)
	}
	return c
}

// rpc sends a request and returns its result, failing on a JSON-RPC error.
func (c *mcpClient) rpc(method string, params any) json.RawMessage {
	c.t.Helper()
	c.nextID++
	msg := map[string]any{"jsonrpc": "2.0", "id": c.nextID, "method": method}
	if params != nil {
		msg["params"] = params
	}
	status, _, out := mcpPost(c.t, c.secret, c.session, c.protocol, msg)
	if status != http.StatusOK || out == nil {
		c.t.Fatalf("%s: status %d", method, status)
	}
	if out["error"] != nil {
		var e rpcError
		_ = json.Unmarshal(out["error"], &e)
		c.t.Fatalf("%s: JSON-RPC error %d %s", method, e.Code, e.Message)
	}
	return out["result"]
}

// toolResult is the outcome of tools/call: Data is the structured content
// (or the JSON in the text content), Text the text content.
type toolResult struct {
	IsError bool
	Text    string
	Data    json.RawMessage
}

func (r toolResult) decode(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Data, v); err != nil {
		t.Fatalf("decode tool result %s: %v", r.Data, err)
	}
}

// call runs a tool; it does not fail on a tool error (IsError).
func (c *mcpClient) call(tool string, args map[string]any) toolResult {
	c.t.Helper()
	if args == nil {
		args = map[string]any{}
	}
	raw := c.rpc("tools/call", map[string]any{"name": tool, "arguments": args})
	var res struct {
		IsError bool `json:"isError"`
		Content []struct {
			Type string `json:"type"`
			Text string `json:"text"`
		} `json:"content"`
		StructuredContent json.RawMessage `json:"structuredContent"`
	}
	if err := json.Unmarshal(raw, &res); err != nil {
		c.t.Fatalf("tools/call %s result %s: %v", tool, raw, err)
	}
	out := toolResult{IsError: res.IsError}
	for _, part := range res.Content {
		if part.Type == "text" {
			out.Text += part.Text
		}
	}
	out.Data = res.StructuredContent
	if len(out.Data) == 0 || string(out.Data) == "null" {
		out.Data = json.RawMessage(out.Text)
	}
	return out
}

// ok runs a tool that must succeed and decodes its result into v (if v is
// not nil).
func (c *mcpClient) ok(tool string, args map[string]any, v any) toolResult {
	c.t.Helper()
	r := c.call(tool, args)
	if r.IsError {
		c.t.Fatalf("%s failed: %s", tool, r.Text)
	}
	if v != nil {
		r.decode(c.t, v)
	}
	return r
}

// fails runs a tool that must fail with an error mentioning code.
func (c *mcpClient) fails(tool string, args map[string]any, code string) toolResult {
	c.t.Helper()
	r := c.call(tool, args)
	if !r.IsError {
		c.t.Fatalf("%s succeeded, want an error with %s: %s", tool, code, r.Text)
	}
	if !strings.Contains(r.Text, code) {
		c.t.Fatalf("%s error %q does not mention %s", tool, r.Text, code)
	}
	return r
}

// mcpStatus is the HTTP status of an initialize with the given secret.
func mcpStatus(t *testing.T, secret string) int {
	t.Helper()
	status, _, _ := mcpPost(t, secret, "", "", map[string]any{
		"jsonrpc": "2.0", "id": 0, "method": "initialize",
		"params": map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{}, "clientInfo": map[string]any{"name": "it", "version": "1"}},
	})
	return status
}

func names(items []map[string]any) []string {
	out := make([]string, 0, len(items))
	for _, it := range items {
		out = append(out, fmt.Sprint(it["name"]))
	}
	return out
}
