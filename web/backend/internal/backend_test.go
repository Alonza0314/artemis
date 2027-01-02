package internal

import (
	"backend/config"
	"backend/logger"
	"backend/model"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

const testSecret = "test-secret"

func newTestBackend(t *testing.T) *backend {
	t.Helper()
	return newTestBackendWith(t, nil)
}

// newTestBackendWith is newTestBackend with edit applied to the config first.
func newTestBackendWith(t *testing.T, edit func(cfg *config.Config)) *backend {
	t.Helper()
	gin.SetMode(gin.TestMode)
	cfg := &config.Config{
		Backend: config.BackendIE{
			Username:         "admin",
			Password:         "0000",
			Port:             0,
			JWT:              config.JWTIE{Secret: testSecret, ExpiresIn: time.Hour},
			Db:               config.DbIE{Type: "bbolt", Path: filepath.Join(t.TempDir(), "test.db")},
			FrontendFilePath: t.TempDir(),
		},
		Logger: config.LoggerIE{Level: "error"},
	}
	if edit != nil {
		edit(cfg)
	}
	b := NewBackend(cfg, logger.NewBackendLogger("error", "", true))
	if b == nil {
		t.Fatal("NewBackend returned nil")
	}
	gin.SetMode(gin.TestMode)
	t.Cleanup(b.Processor.Release)
	return b
}

func doRequest(t *testing.T, b *backend, method, path, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	var reader *bytes.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			t.Fatal(err)
		}
		reader = bytes.NewReader(data)
	} else {
		reader = bytes.NewReader(nil)
	}
	req := httptest.NewRequest(method, path, reader)
	req.Header.Set("Content-Type", "application/json")
	setAuth(req, token)
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func expectStatus(t *testing.T, w *httptest.ResponseRecorder, status int, code model.ErrorCode) {
	t.Helper()
	if w.Code != status {
		t.Fatalf("expected status %d, got %d: %s", status, w.Code, w.Body.String())
	}
	if code != "" {
		var e model.ErrorResponse
		if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || e.Code != code || e.Message == "" {
			t.Fatalf("expected code %s, got %s", code, w.Body.String())
		}
	}
}

// setAuth makes req a browser request of the session token, a handle from
// sessionOf ("<jwt>|<csrf>|<refresh>"): the cookies a browser would send to
// req's path plus the CSRF header. A bare JWT (a forged or hand-made token)
// goes in the session cookie alone. Without a token only a CSRF header is
// sent, as the frontend does before sign-in.
func setAuth(req *http.Request, token string) {
	parts := strings.SplitN(token, "|", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	jwt, csrf, refresh := parts[0], parts[1], parts[2]
	if jwt != "" {
		req.AddCookie(&http.Cookie{Name: sessionCookie, Value: jwt})
	}
	if refresh != "" && strings.HasPrefix(req.URL.Path, refreshCookiePath+"/") {
		req.AddCookie(&http.Cookie{Name: refreshCookie, Value: refresh})
	}
	if csrf != "" {
		req.AddCookie(&http.Cookie{Name: csrfCookie, Value: csrf})
		req.Header.Set(csrfHeader, csrf)
	} else {
		req.Header.Set(csrfHeader, "anonymous")
	}
}

// cookieValue is the value of the cookie name set by w ("" if none).
func cookieValue(w *httptest.ResponseRecorder, name string) string {
	for _, c := range w.Result().Cookies() {
		if c.Name == name {
			return c.Value
		}
	}
	return ""
}

// sessionOf is the session handle ("<jwt>|<csrf>|<refresh>") of the
// cookies w set.
func sessionOf(t *testing.T, w *httptest.ResponseRecorder) string {
	t.Helper()
	jwt, csrf, refresh := cookieValue(w, sessionCookie), cookieValue(w, csrfCookie), cookieValue(w, refreshCookie)
	if jwt == "" || csrf == "" || refresh == "" {
		t.Fatalf("no session cookies in %v", w.Result().Header["Set-Cookie"])
	}
	return jwt + "|" + csrf + "|" + refresh
}

// authResponse decodes an AuthResponse and puts the session handle of its
// cookies in Token.
func authResponse(t *testing.T, w *httptest.ResponseRecorder) model.AuthResponse {
	t.Helper()
	var resp model.AuthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	resp.Token = sessionOf(t, w)
	return resp
}

func login(t *testing.T, b *backend, username, password string) model.AuthResponse {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, "/api/login", "", model.RequestLogin{Username: username, Password: password})
	expectStatus(t, w, http.StatusOK, "")
	return authResponse(t, w)
}

func register(t *testing.T, b *backend, username, password string) model.AuthResponse {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: username, Password: password, AcceptTerms: true})
	expectStatus(t, w, http.StatusCreated, "")
	return authResponse(t, w)
}

func TestAuthMiddlewareRejectsBadTokens(t *testing.T) {
	b := newTestBackend(t)

	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", "garbage", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	other, _ := util.CreateJWT("other-secret", "x", time.Hour, nil)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", other, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// valid signature, but no such user
	ghost, _ := util.CreateJWT(testSecret, "no-such-user", time.Hour, nil)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", ghost, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

func TestMeEndpoints(t *testing.T) {
	b := newTestBackend(t)
	reg := register(t, b, "Reader", "password")

	w := doRequest(t, b, http.MethodGet, "/api/me", reg.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.Contains(strings.ToLower(w.Body.String()), "hash") {
		t.Fatalf("password hash leaked: %s", w.Body.String())
	}
	var me model.User
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	if me.ID != reg.User.ID || me.Username != "Reader" {
		t.Fatalf("unexpected me: %+v", me)
	}

	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: "reader", Password: "password", AcceptTerms: true}), http.StatusConflict, model.ErrCodeUsernameTaken)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/login", "", model.RequestLogin{Username: "reader", Password: "bad"}), http.StatusUnauthorized, model.ErrCodeInvalidCredentials)

	expectStatus(t, doRequest(t, b, http.MethodPatch, "/api/me", reg.Token, map[string]string{"displayName": " "}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPatch, "/api/me", reg.Token, map[string]string{"displayName": "R"}), http.StatusOK, "")

	// wrong current password is 400, never 401
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/me/password", reg.Token, model.RequestChangePassword{CurrentPassword: "bad", NewPassword: "new-password"}), http.StatusBadRequest, model.ErrCodeWrongPassword)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/me/password", reg.Token, model.RequestChangePassword{CurrentPassword: "password", NewPassword: "n"}), http.StatusBadRequest, model.ErrCodeWeakPassword)
	w = doRequest(t, b, http.MethodPut, "/api/me/password", reg.Token, model.RequestChangePassword{CurrentPassword: "password", NewPassword: "new-password"})
	expectStatus(t, w, http.StatusOK, "")
	// the old token is revoked; the returned one keeps this device signed in
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reg.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	reg = authResponse(t, w)

	w = doRequest(t, b, http.MethodPost, "/api/me/author", reg.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	if !me.IsAuthor {
		t.Fatal("expected isAuthor true")
	}
	w = doRequest(t, b, http.MethodDelete, "/api/me/author", reg.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	_ = json.Unmarshal(w.Body.Bytes(), &me)
	if me.IsAuthor {
		t.Fatal("expected isAuthor false")
	}

	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/logout", "", nil), http.StatusNoContent, "")
}

func TestRoleGuardsAndImmediateRoleChange(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	reader := register(t, b, "reader", "password")

	// plain member: no admin area at all
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/review/queue", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/users", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)

	// manager lists users
	w := doRequest(t, b, http.MethodGet, "/api/admin/users", admin.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	var users []model.User
	_ = json.Unmarshal(w.Body.Bytes(), &users)
	if len(users) != 2 || users[0].Username != "admin" {
		t.Fatalf("unexpected users: %s", w.Body.String())
	}

	// promote to reviewer: the reader's existing token picks it up at once
	path := "/api/admin/users/" + reader.User.ID + "/role"
	expectStatus(t, doRequest(t, b, http.MethodPut, path, admin.Token, map[string]string{"adminRole": "bogus"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPut, path, admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleReviewer}), http.StatusOK, "")

	w = doRequest(t, b, http.MethodGet, "/api/admin/review/queue", reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if strings.TrimSpace(w.Body.String()) != `{"items":[]}` {
		t.Fatalf("unexpected queue: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/users", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+admin.User.ID+"/status", reader.Token, map[string]bool{"disabled": true}), http.StatusForbidden, model.ErrCodeForbidden)

	// manager guards
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+admin.User.ID+"/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleNone}), http.StatusBadRequest, model.ErrCodeCannotModifySelf)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+admin.User.ID+"/status", admin.Token, map[string]bool{"disabled": true}), http.StatusBadRequest, model.ErrCodeCannotModifySelf)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/nope/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleNone}), http.StatusNotFound, model.ErrCodeUserNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+reader.User.ID+"/status", admin.Token, map[string]string{}), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	// demote back: the same token loses access immediately
	expectStatus(t, doRequest(t, b, http.MethodPut, path, admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleNone}), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/review/queue", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
}

func TestDisabledUserTokenRejected(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	reader := register(t, b, "reader", "password")

	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusOK, "")

	w := doRequest(t, b, http.MethodPut, "/api/admin/users/"+reader.User.ID+"/status", admin.Token, map[string]bool{"disabled": true})
	expectStatus(t, w, http.StatusOK, "")
	var u model.User
	_ = json.Unmarshal(w.Body.Bytes(), &u)
	if !u.Disabled {
		t.Fatal("expected disabled")
	}

	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/login", "", model.RequestLogin{Username: "reader", Password: "password"}), http.StatusForbidden, model.ErrCodeAccountDisabled)

	// re-enabled: the old token stays revoked (disabling bumped the token
	// version); signing in again works
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+reader.User.ID+"/status", admin.Token, map[string]bool{"disabled": false}), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", login(t, b, "reader", "password").Token, nil), http.StatusOK, "")
}
