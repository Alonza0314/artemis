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
	w := doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: "reader", Password: "password", AcceptTerms: true})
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
	if csrf.HttpOnly || csrf.SameSite != http.SameSiteStrictMode || csrf.Path != "/" || csrf.Secure || csrf.MaxAge <= session.MaxAge {
		t.Fatalf("csrf cookie: %+v", csrf)
	}
	refresh := cookieOf(w, refreshCookie)
	if refresh == nil || !refresh.HttpOnly || refresh.SameSite != http.SameSiteStrictMode || refresh.Path != "/api/auth" || refresh.MaxAge <= session.MaxAge {
		t.Fatalf("refresh cookie: %+v", refresh)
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
	for _, name := range []string{sessionCookie, csrfCookie, refreshCookie} {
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
	parts := strings.Split(alice.Token, "|")
	jwt, csrf := parts[0], parts[1]
	bobCsrf := strings.Split(bob.Token, "|")[1]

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

func refresh(t *testing.T, b *backend, token string) *httptest.ResponseRecorder {
	t.Helper()
	return doRequest(t, b, http.MethodPost, "/api/auth/refresh", token, nil)
}

func TestRefreshSession(t *testing.T) {
	b := newTestBackend(t)
	reader := register(t, b, "reader", "password")
	parts := strings.Split(reader.Token, "|")
	access, csrf, refreshToken := parts[0], parts[1], parts[2]

	// a new pair (rotated) for a valid refresh token
	w := refresh(t, b, reader.Token)
	expectStatus(t, w, http.StatusOK, "")
	renewed := authResponse(t, w)
	if renewed.User.ID != reader.User.ID {
		t.Fatalf("refresh response: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", renewed.Token, nil), http.StatusOK, "")

	// the two kinds of token can't stand in for each other
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", refreshToken, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, refresh(t, b, access+"|"+csrf+"|"+access), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// no refresh cookie, or no CSRF token of this account
	expectStatus(t, refresh(t, b, access+"|"+csrf), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	other := register(t, b, "other", "password")
	expectStatus(t, refresh(t, b, access+"|"+strings.Split(other.Token, "|")[1]+"|"+refreshToken), http.StatusForbidden, model.ErrCodeCsrfFailed)

	// revoked with the token version: signed out everywhere, or disabled
	w = doRequest(t, b, http.MethodPost, "/api/me/logout-all", renewed.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	fresh := authResponse(t, w)
	w = refresh(t, b, reader.Token)
	expectStatus(t, w, http.StatusUnauthorized, model.ErrCodeUnauthorized)
	if c := cookieOf(w, refreshCookie); c == nil || c.MaxAge >= 0 {
		t.Fatalf("a dead refresh token must be deleted: %+v", c)
	}
	expectStatus(t, refresh(t, b, fresh.Token), http.StatusOK, "")

	admin := login(t, b, "admin", "0000")
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+reader.User.ID+"/status", admin.Token, map[string]bool{"disabled": true}), http.StatusOK, "")
	expectStatus(t, refresh(t, b, fresh.Token), http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

func TestRefreshWorksDuringMaintenance(t *testing.T) {
	b := newTestBackend(t)
	reader := register(t, b, "reader", "password")
	if !maintenanceExempt(http.MethodPost, "/api/auth/refresh") {
		t.Fatal("refreshing must stay possible while the platform is locked")
	}
	expectStatus(t, refresh(t, b, reader.Token), http.StatusOK, "")
}
