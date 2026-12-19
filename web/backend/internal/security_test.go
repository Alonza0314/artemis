package internal

import (
	"backend/config"
	"backend/internal/processor"
	"backend/logger"
	"backend/model"
	"crypto/tls"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/free-ran-ue/util"
)

// sendRaw sends a request with extra headers and a chosen TCP peer.
func sendRaw(t *testing.T, b *backend, method, path, remoteAddr string, headers map[string]string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *strings.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = strings.NewReader(string(data))
	} else {
		reader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	if remoteAddr != "" {
		req.RemoteAddr = remoteAddr
	}
	req.Header.Set(csrfHeader, "anonymous")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func expectSecurityHeaders(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	want := map[string]string{
		"X-Content-Type-Options":     "nosniff",
		"X-Frame-Options":            "DENY",
		"Referrer-Policy":            "strict-origin-when-cross-origin",
		"Permissions-Policy":         "camera=(), microphone=(), geolocation=()",
		"Cross-Origin-Opener-Policy": "same-origin",
	}
	for k, v := range want {
		if got := w.Header().Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	csp := w.Header().Get("Content-Security-Policy")
	for _, directive := range []string{"default-src 'self'", "script-src 'self'", "frame-ancestors 'none'", "object-src 'none'", "base-uri 'self'", "form-action 'self'", "img-src 'self' data: blob:"} {
		if !strings.Contains(csp, directive) {
			t.Errorf("CSP %q lacks %q", csp, directive)
		}
	}
	for _, directive := range strings.Split(csp, ";") {
		directive = strings.TrimSpace(directive)
		if strings.HasPrefix(directive, "script-src") && directive != "script-src 'self'" {
			t.Errorf("CSP script-src is %q, want only 'self'", directive)
		}
	}
	// fonts are self-hosted: no third-party style or font host
	if !strings.Contains(csp, "font-src 'self' data:;") || strings.Contains(csp, "http") {
		t.Errorf("CSP %q must allow fonts and styles from this site only", csp)
	}
	if strings.Contains(csp, "'unsafe-eval'") {
		t.Errorf("CSP allows eval: %q", csp)
	}
}

func TestSecurityHeadersEverywhere(t *testing.T) {
	b := newTestBackend(t)
	if err := os.WriteFile(filepath.Join(b.frontendFilePath, "index.html"), []byte("<!doctype html><title>x</title>"), 0o600); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ method, path string }{
		{http.MethodGet, "/api/me"},           // 401 from the auth middleware
		{http.MethodGet, "/api/maintenance"},  // public API
		{http.MethodGet, "/"},                 // index.html
		{http.MethodGet, "/novels/some/page"}, // SPA fallback
		{http.MethodPost, "/mcp"},             // MCP endpoint (401)
	} {
		t.Run(tc.method+" "+tc.path, func(t *testing.T) {
			w := sendRaw(t, b, tc.method, tc.path, "", nil, nil)
			expectSecurityHeaders(t, w)
			if hsts := w.Header().Get("Strict-Transport-Security"); hsts != "" {
				t.Fatalf("HSTS over plain http: %q", hsts)
			}
		})
	}
}

func TestHSTSOnlyOverHTTPS(t *testing.T) {
	// no trusted proxies: X-Forwarded-Proto is ignored
	b := newTestBackend(t)
	w := sendRaw(t, b, http.MethodGet, "/api/maintenance", "203.0.113.5:1234", map[string]string{"X-Forwarded-Proto": "https"}, nil)
	if hsts := w.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Fatalf("HSTS from an untrusted X-Forwarded-Proto: %q", hsts)
	}

	// TLS on the connection itself
	req := httptest.NewRequest(http.MethodGet, "/api/maintenance", nil)
	req.TLS = &tls.ConnectionState{}
	rec := httptest.NewRecorder()
	b.router.ServeHTTP(rec, req)
	if hsts := rec.Header().Get("Strict-Transport-Security"); hsts != hstsValue {
		t.Fatalf("HSTS over TLS = %q", hsts)
	}

	// a trusted proxy's X-Forwarded-Proto
	b = newTestBackendWith(t, func(cfg *config.Config) { cfg.Backend.TrustedProxies = []string{"10.0.0.0/8", "::1"} })
	w = sendRaw(t, b, http.MethodGet, "/api/maintenance", "10.1.2.3:4444", map[string]string{"X-Forwarded-Proto": "https"}, nil)
	if hsts := w.Header().Get("Strict-Transport-Security"); hsts != hstsValue {
		t.Fatalf("HSTS behind a trusted proxy = %q", hsts)
	}
	w = sendRaw(t, b, http.MethodGet, "/api/maintenance", "10.1.2.3:4444", map[string]string{"X-Forwarded-Proto": "http"}, nil)
	if hsts := w.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Fatalf("HSTS for X-Forwarded-Proto http: %q", hsts)
	}
	w = sendRaw(t, b, http.MethodGet, "/api/maintenance", "198.51.100.7:4444", map[string]string{"X-Forwarded-Proto": "https"}, nil)
	if hsts := w.Header().Get("Strict-Transport-Security"); hsts != "" {
		t.Fatalf("HSTS from a peer that is not a trusted proxy: %q", hsts)
	}
}

func TestParseTrustedProxies(t *testing.T) {
	p, err := parseTrustedProxies([]string{" 10.0.0.0/8 ", "192.168.1.10", "::1", ""})
	if err != nil {
		t.Fatal(err)
	}
	for addr, want := range map[string]bool{
		"10.9.9.9:1": true, "192.168.1.10:80": true, "192.168.1.11:80": false, "[::1]:8080": true,
		"[::ffff:10.0.0.1]:1": true, "8.8.8.8:53": false, "garbage": false,
	} {
		if got := p.trusts(addr); got != want {
			t.Errorf("trusts(%q) = %v, want %v", addr, got, want)
		}
	}
	if _, err := parseTrustedProxies([]string{"not-an-ip"}); err == nil {
		t.Fatal("expected an error for a bad entry")
	}
	if _, err := parseTrustedProxies([]string{"10.0.0.0/99"}); err == nil {
		t.Fatal("expected an error for a bad CIDR")
	}
	var none trustedProxies
	if none.trusts("127.0.0.1:1") || none.strings() != nil {
		t.Fatal("an empty list must trust nobody")
	}
}

func TestNewBackendRejectsBadTrustedProxies(t *testing.T) {
	cfg := &config.Config{
		Backend: config.BackendIE{
			Username: "admin", Password: "0000",
			JWT:              config.JWTIE{Secret: testSecret, ExpiresIn: time.Hour},
			Db:               config.DbIE{Type: "bbolt", Path: filepath.Join(t.TempDir(), "test.db")},
			FrontendFilePath: t.TempDir(),
			TrustedProxies:   []string{"nope"},
		},
		Logger: config.LoggerIE{Level: "error"},
	}
	if b := NewBackend(cfg, logger.NewBackendLogger("error", "", true)); b != nil {
		b.Processor.Release()
		t.Fatal("NewBackend accepted an invalid trusted proxy")
	}
}

// Tokens issued before the token version claim existed count as version 0,
// so existing sessions survive the upgrade; a malformed claim is refused.
func TestTokenVersionClaim(t *testing.T) {
	b := newTestBackend(t)
	reader := register(t, b, "reader", "password")

	legacy, _ := util.CreateJWT(testSecret, reader.User.ID, time.Hour, nil)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", legacy, nil), http.StatusOK, "")

	for _, bad := range []any{"1", -1, 1.5, true} {
		tok, _ := util.CreateJWT(testSecret, reader.User.ID, time.Hour, map[string]any{processor.TokenVersionClaim: bad})
		expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", tok, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	}

	// sign out everywhere: the legacy and the issued token both stop working
	w := doRequest(t, b, http.MethodPost, "/api/me/logout-all", reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	fresh := authResponse(t, w)
	if fresh.User.ID != reader.User.ID {
		t.Fatalf("logout-all response: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", legacy, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", fresh.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/logout-all", "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

func TestRetryAfterSeconds(t *testing.T) {
	for wait, want := range map[time.Duration]int{0: 1, time.Millisecond: 1, time.Second: 1, 1500 * time.Millisecond: 2, 15 * time.Minute: 900} {
		if got := retryAfterSeconds(wait); got != want {
			t.Errorf("retryAfterSeconds(%v) = %d, want %d", wait, got, want)
		}
	}
	if strconv.Itoa(retryAfterSeconds(-time.Second)) != "1" {
		t.Error("negative waits must still say 1")
	}
}

// The frontend is same-origin, so the API grants other sites nothing: no
// CORS header on any answer, preflights included.
func TestNoCorsHeaders(t *testing.T) {
	b := newTestBackend(t)
	reader := register(t, b, "reader", "password")
	cross := map[string]string{"Origin": "https://evil.example"}

	for _, w := range []*httptest.ResponseRecorder{
		sendRaw(t, b, http.MethodGet, "/api/maintenance", "", cross, nil),
		sendRaw(t, b, http.MethodPost, "/api/login", "", cross, model.RequestLogin{Username: "reader", Password: "password"}),
		doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil),
		sendRaw(t, b, http.MethodOptions, "/api/me", "", map[string]string{
			"Origin":                         "https://evil.example",
			"Access-Control-Request-Method":  "PATCH",
			"Access-Control-Request-Headers": "x-csrf-token, content-type",
		}, nil),
	} {
		for _, h := range []string{"Access-Control-Allow-Origin", "Access-Control-Allow-Credentials", "Access-Control-Allow-Headers", "Access-Control-Allow-Methods"} {
			if got := w.Header().Get(h); got != "" {
				t.Fatalf("%s = %q, want none (status %d)", h, got, w.Code)
			}
		}
	}
	w := sendRaw(t, b, http.MethodOptions, "/api/me", "", cross, nil)
	if w.Code == http.StatusNoContent || w.Code == http.StatusOK {
		t.Fatalf("a preflight must not succeed, got %d", w.Code)
	}
}
