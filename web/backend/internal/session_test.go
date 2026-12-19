package internal

import (
	"backend/config"
	"backend/model"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func cookieOf(w *httptest.ResponseRecorder, name string) *http.Cookie {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

func TestSessionCookies(t *testing.T) {
	b := newTestBackend(t)
	w := doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: "reader", Password: "password"})
	expectStatus(t, w, http.StatusCreated, "")

	if strings.Contains(w.Body.String(), "token") {
		t.Fatalf("the JWT must not be in the body: %s", w.Body.String())
	}
	session, csrf := cookieOf(w, sessionCookie), cookieOf(w, csrfCookie)
	if session == nil || csrf == nil {
		t.Fatalf("missing cookies: %v", w.Result().Header["Set-Cookie"])
	}
	if !session.HttpOnly || session.SameSite != http.SameSiteStrictMode || session.Path != "/" || session.Secure || session.MaxAge <= 0 {
		t.Fatalf("session cookie: %+v", session)
	}
	if csrf.HttpOnly || csrf.SameSite != http.SameSiteStrictMode || csrf.Path != "/" || csrf.Secure {
		t.Fatalf("csrf cookie: %+v", csrf)
	}

	// a bearer header is not a session any more
	req := httptest.NewRequest(http.MethodGet, "/api/me", nil)
	req.Header.Set("Authorization", "Bearer "+session.Value)
	rec := httptest.NewRecorder()
	b.router.ServeHTTP(rec, req)
	expectStatus(t, rec, http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// sign out deletes both cookies
	w = doRequest(t, b, http.MethodPost, "/api/logout", session.Value+"|"+csrf.Value, nil)
	expectStatus(t, w, http.StatusNoContent, "")
	for _, name := range []string{sessionCookie, csrfCookie} {
		if c := cookieOf(w, name); c == nil || c.MaxAge >= 0 || c.Value != "" {
			t.Fatalf("%s not deleted: %+v", name, c)
		}
	}
}

func TestSessionCookiesSecureOverHTTPS(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) { cfg.Backend.TrustedProxies = []string{"10.0.0.1"} })
	register(t, b, "reader", "password")
	body := map[string]string{"username": "reader", "password": "password"}

	// through the trusted proxy over https: Secure
	w := sendRaw(t, b, http.MethodPost, "/api/login", "10.0.0.1:1", map[string]string{"X-Forwarded-Proto": "https"}, body)
	expectStatus(t, w, http.StatusOK, "")
	if !cookieOf(w, sessionCookie).Secure || !cookieOf(w, csrfCookie).Secure {
		t.Fatal("cookies over https must be Secure")
	}
	// anyone else claiming https: not believed
	w = sendRaw(t, b, http.MethodPost, "/api/login", "10.0.0.2:1", map[string]string{"X-Forwarded-Proto": "https"}, body)
	expectStatus(t, w, http.StatusOK, "")
	if cookieOf(w, sessionCookie).Secure {
		t.Fatal("an untrusted X-Forwarded-Proto must not make the cookie Secure")
	}
}

func TestCsrf(t *testing.T) {
	b := newTestBackend(t)
	alice := register(t, b, "alice", "password")
	bob := register(t, b, "bob", "password")
	jwt, csrf, _ := strings.Cut(alice.Token, "|")
	_, bobCsrf, _ := strings.Cut(bob.Token, "|")

	send := func(method, path string, cookieCsrf, headerCsrf string) *httptest.ResponseRecorder {
		req := httptest.NewRequest(method, path, strings.NewReader(`{"displayName":"Alice"}`))
		req.Header.Set("Content-Type", "application/json")
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: jwt})
		if cookieCsrf != "" {
			req.AddCookie(&http.Cookie{Name: csrfCookie, Value: cookieCsrf})
		}
		if headerCsrf != "" {
			req.Header.Set(csrfHeader, headerCsrf)
		}
		w := httptest.NewRecorder()
		b.router.ServeHTTP(w, req)
		return w
	}

	expectStatus(t, send(http.MethodPatch, "/api/me", csrf, csrf), http.StatusOK, "")
	// reads need no CSRF token
	expectStatus(t, send(http.MethodGet, "/api/me", "", ""), http.StatusOK, "")

	for name, pair := range map[string][2]string{
		"no header":            {csrf, ""},
		"no cookie":            {"", csrf},
		"header differs":       {csrf, csrf + "x"},
		"another user's token": {bobCsrf, bobCsrf},
		"made up":              {"abc.def", "abc.def"},
		"not signed":           {"abc", "abc"},
	} {
		if w := send(http.MethodPatch, "/api/me", pair[0], pair[1]); w.Code != http.StatusForbidden || !strings.Contains(w.Body.String(), string(model.ErrCodeCsrfFailed)) {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
	}

	// before sign-in any header value will do, but a header there must be
	req := httptest.NewRequest(http.MethodPost, "/api/login", strings.NewReader(`{"username":"alice","password":"password"}`))
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	expectStatus(t, w, http.StatusForbidden, model.ErrCodeCsrfFailed)
}
