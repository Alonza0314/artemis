// mockgoogle stands in for Google in the integration tests: a minimal
// OpenID Connect provider (discovery, authorize, token, keys). The authorize
// endpoint signs in whoever login_hint names, without a page:
// "<subject>" or "<subject>|<email>"; "deny" answers access_denied;
// "<subject>|<email>|badnonce" signs an ID token with a wrong nonce. The
// token endpoint checks the client secret and PKCE.
//
// Without login_hint (a browser), it shows a small page to pick the account.
//
// The same stand-in, in-process, serves the backend's unit tests
// (web/backend/internal/google_mock_test.go): keep them alike.
//
// Environment: MOCK_ISSUER (the URL the backend reaches it at, e.g.
// http://google:9000), MOCK_CLIENT_ID, MOCK_CLIENT_SECRET, MOCK_ADDR
// (default :9000).
package main

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"log"
	"math/big"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

func main() {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		log.Fatal(err)
	}
	m := &mockGoogle{
		iss:          strings.TrimRight(os.Getenv("MOCK_ISSUER"), "/"),
		key:          key,
		clientID:     os.Getenv("MOCK_CLIENT_ID"),
		clientSecret: os.Getenv("MOCK_CLIENT_SECRET"),
		codes:        map[string]mockGrant{},
	}
	if m.iss == "" || m.clientID == "" || m.clientSecret == "" {
		log.Fatal("set MOCK_ISSUER, MOCK_CLIENT_ID and MOCK_CLIENT_SECRET")
	}
	addr := os.Getenv("MOCK_ADDR")
	if addr == "" {
		addr = ":9000"
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/.well-known/openid-configuration", m.discovery)
	mux.HandleFunc("/authorize", m.authorize)
	mux.HandleFunc("/token", m.token)
	mux.HandleFunc("/jwks", m.jwks)
	log.Printf("mock Google %s listening on %s", m.iss, addr)
	srv := &http.Server{Addr: addr, Handler: mux, ReadHeaderTimeout: 10 * time.Second}
	log.Fatal(srv.ListenAndServe())
}

// pickPage asks a browser which account to sign in as (the tests send
// login_hint and never see it).
var pickPage = template.Must(template.New("pick").Parse(`<!doctype html>
<html><head><meta charset="utf-8"><title>Mock Google</title></head><body>
<h1>Mock Google</h1>
<form method="get" action="/authorize">
{{range $k, $v := .}}{{range $v}}<input type="hidden" name="{{$k}}" value="{{.}}">{{end}}{{end}}
<label>Account (subject|email, or deny) <input name="login_hint" value="mock-user|mock-user@example.com" size="40"></label>
<button type="submit">Sign in</button>
</form>
</body></html>`))

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

type mockGoogle struct {
	iss          string
	key          *rsa.PrivateKey
	clientID     string
	clientSecret string

	mu    sync.Mutex
	codes map[string]mockGrant
}

type mockGrant struct {
	subject, email, nonce, challenge, redirect string
}

func (m *mockGoogle) issuer() string { return m.iss }

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func (m *mockGoogle) discovery(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"issuer":                                m.issuer(),
		"authorization_endpoint":                m.issuer() + "/authorize",
		"token_endpoint":                        m.issuer() + "/token",
		"jwks_uri":                              m.issuer() + "/jwks",
		"response_types_supported":              []string{"code"},
		"subject_types_supported":               []string{"public"},
		"id_token_signing_alg_values_supported": []string{"RS256"},
	})
}

func (m *mockGoogle) authorize(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	redirect, err := url.Parse(q.Get("redirect_uri"))
	if err != nil || q.Get("client_id") != m.clientID || q.Get("response_type") != "code" ||
		q.Get("code_challenge_method") != "S256" || q.Get("code_challenge") == "" || q.Get("nonce") == "" {
		http.Error(w, "bad authorize request", http.StatusBadRequest)
		return
	}
	back := redirect.Query()
	back.Set("state", q.Get("state"))
	hint := q.Get("login_hint")
	if hint == "" {
		// a browser without a hint: a tiny "pick an account" page that
		// sends the same request again with one
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = pickPage.Execute(w, q)
		return
	}
	if hint == "deny" {
		back.Set("error", "access_denied")
	} else {
		parts := strings.Split(hint, "|")
		g := mockGrant{subject: parts[0], nonce: q.Get("nonce"), challenge: q.Get("code_challenge"), redirect: q.Get("redirect_uri")}
		if len(parts) > 1 {
			g.email = parts[1]
		}
		if len(parts) > 2 && parts[2] == "badnonce" {
			g.nonce = "not-the-nonce"
		}
		code := randomToken(16)
		m.mu.Lock()
		m.codes[code] = g
		m.mu.Unlock()
		back.Set("code", code)
	}
	redirect.RawQuery = back.Encode()
	http.Redirect(w, r, redirect.String(), http.StatusFound)
}

func (m *mockGoogle) token(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, "bad form", http.StatusBadRequest)
		return
	}
	id, secret, ok := r.BasicAuth()
	if !ok {
		id, secret = r.PostForm.Get("client_id"), r.PostForm.Get("client_secret")
	}
	if id != m.clientID || secret != m.clientSecret {
		writeJSON(w, http.StatusUnauthorized, map[string]string{"error": "invalid_client"})
		return
	}
	m.mu.Lock()
	g, found := m.codes[r.PostForm.Get("code")]
	delete(m.codes, r.PostForm.Get("code"))
	m.mu.Unlock()
	sum := sha256.Sum256([]byte(r.PostForm.Get("code_verifier")))
	if !found || r.PostForm.Get("grant_type") != "authorization_code" || r.PostForm.Get("redirect_uri") != g.redirect ||
		base64.RawURLEncoding.EncodeToString(sum[:]) != g.challenge {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid_grant"})
		return
	}
	now := time.Now()
	claims := map[string]any{
		"iss": m.issuer(), "sub": g.subject, "aud": m.clientID,
		"iat": now.Unix(), "exp": now.Add(time.Hour).Unix(), "nonce": g.nonce,
	}
	if g.email != "" {
		claims["email"], claims["email_verified"] = g.email, true
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"access_token": randomToken(16), "token_type": "Bearer", "expires_in": 3600,
		"id_token": m.sign(claims),
	})
}

func (m *mockGoogle) sign(claims map[string]any) string {
	enc := func(v any) string {
		data, _ := json.Marshal(v)
		return base64.RawURLEncoding.EncodeToString(data)
	}
	input := enc(map[string]string{"alg": "RS256", "kid": "k1", "typ": "JWT"}) + "." + enc(claims)
	sum := sha256.Sum256([]byte(input))
	sig, err := rsa.SignPKCS1v15(rand.Reader, m.key, crypto.SHA256, sum[:])
	if err != nil {
		panic(err)
	}
	return input + "." + base64.RawURLEncoding.EncodeToString(sig)
}

func (m *mockGoogle) jwks(w http.ResponseWriter, _ *http.Request) {
	pub := m.key.PublicKey
	writeJSON(w, http.StatusOK, map[string]any{"keys": []map[string]string{{
		"kty": "RSA", "kid": "k1", "use": "sig", "alg": "RS256",
		"n": base64.RawURLEncoding.EncodeToString(pub.N.Bytes()),
		"e": base64.RawURLEncoding.EncodeToString(big.NewInt(int64(pub.E)).Bytes()),
	}}})
}
