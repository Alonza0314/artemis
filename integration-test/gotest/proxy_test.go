package integrationtest

// The HTTPS reverse proxy: Caddy with the production Caddyfile
// (docker/Caddyfile) in front of the backend, serving `localhost` with its
// own local CA (see docker-compose.yaml). The backend trusts Caddy's fixed
// address (config.yaml trustedProxies), so it sees the HTTPS scheme Caddy
// reports and sends HSTS; the tests that call the backend directly stay
// untrusted (auth_test.go checks that a spoofed X-Forwarded-Proto is ignored).

import (
	"bytes"
	"crypto/tls"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

func httpsURL() string {
	if u := os.Getenv("ARTEMIS_HTTPS_URL"); u != "" {
		return u
	}
	return "https://localhost:18443"
}

// proxyClient trusts any certificate: Caddy's local CA signs it.
var proxyClient = &http.Client{
	Timeout: 15 * time.Second,
	Transport: &http.Transport{
		TLSClientConfig:    &tls.Config{InsecureSkipVerify: true}, //nolint:gosec // Caddy's local test CA
		DisableCompression: true,
	},
}

func proxySend(t *testing.T, method, path, token string, header map[string]string, body any) *Response {
	t.Helper()
	var reader io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, httpsURL()+path, reader)
	if err != nil {
		t.Fatal(err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	session := map[string]string{}
	sessionHeaders(session, path, token)
	for k, v := range session {
		req.Header.Set(k, v)
	}
	for k, v := range header {
		req.Header.Set(k, v)
	}
	res, err := proxyClient.Do(req)
	if err != nil {
		t.Fatalf("%s %s through the proxy: %v", method, path, err)
	}
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	if err != nil {
		t.Fatal(err)
	}
	return &Response{Status: res.StatusCode, Header: res.Header, Body: data}
}

// waitForProxy waits until Caddy answers (it starts after the backend and
// issues its local certificate first).
func waitForProxy(t *testing.T) {
	t.Helper()
	deadline := time.Now().Add(60 * time.Second)
	for {
		res, err := proxyClient.Get(httpsURL() + "/api/maintenance")
		if err == nil {
			res.Body.Close()
			if res.StatusCode == http.StatusOK {
				return
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("the proxy at %s did not answer: %v", httpsURL(), err)
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func TestProxyHTTPS(t *testing.T) {
	waitForProxy(t)

	t.Run("HSTS over HTTPS through the trusted proxy", func(t *testing.T) {
		r := proxySend(t, http.MethodGet, "/api/maintenance", "", nil, nil)
		Expect(t, r, http.StatusOK, "")
		if got := r.Header.Get("Strict-Transport-Security"); got != "max-age=31536000" {
			t.Fatalf("Strict-Transport-Security = %q, want max-age=31536000", got)
		}
		if r.Header.Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("security headers missing through the proxy: %v", r.Header)
		}
	})

	t.Run("no HSTS when calling the backend directly", func(t *testing.T) {
		r := Do(t, http.MethodGet, "/api/maintenance", "", nil)
		Expect(t, r, http.StatusOK, "")
		if got := r.Header.Get("Strict-Transport-Security"); got != "" {
			t.Fatalf("Strict-Transport-Security over plain http = %q, want none", got)
		}
	})

	t.Run("sign in and call the API through the proxy", func(t *testing.T) {
		r := proxySend(t, http.MethodPost, "/api/login", "", nil, map[string]string{"username": AdminUsername, "password": AdminPassword})
		Expect(t, r, http.StatusOK, "")
		// over HTTPS the session cookies are Secure
		for _, name := range []string{SessionCookie, CsrfCookie} {
			if c := r.Cookie(name); c == nil || !c.Secure {
				t.Fatalf("%s through the HTTPS proxy is not Secure: %+v", name, c)
			}
		}
		auth := r.Auth(t)
		me := proxySend(t, http.MethodGet, "/api/me", auth.Token, nil, nil)
		Expect(t, me, http.StatusOK, "")
	})

	t.Run("the frontend is served and compressed", func(t *testing.T) {
		r := proxySend(t, http.MethodGet, "/", "", map[string]string{"Accept-Encoding": "gzip"}, nil)
		Expect(t, r, http.StatusOK, "")
		if got := r.Header.Get("Content-Encoding"); got != "gzip" {
			t.Fatalf("Content-Encoding of the page = %q, want gzip", got)
		}
	})

	t.Run("MCP goes through uncompressed", func(t *testing.T) {
		r := proxySend(t, http.MethodPost, "/mcp", "", map[string]string{"Accept-Encoding": "gzip", "Accept": "application/json, text/event-stream"},
			map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"})
		if r.Status != http.StatusUnauthorized {
			t.Fatalf("POST /mcp without a token = %d %s, want 401", r.Status, r.Body)
		}
		if got := r.Header.Get("Content-Encoding"); got != "" {
			t.Fatalf("Content-Encoding of /mcp = %q, want none", got)
		}
	})

	t.Run("plain HTTP on the HTTPS port is refused", func(t *testing.T) {
		res, err := http.Get(strings.Replace(httpsURL(), "https://", "http://", 1) + "/api/maintenance")
		if err == nil {
			defer res.Body.Close()
			if res.StatusCode == http.StatusOK {
				t.Fatalf("plain HTTP to the HTTPS port answered 200")
			}
		}
	})
}
