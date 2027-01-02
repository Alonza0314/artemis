// Package integrationtest holds the integration tests, run by
// integration-test/scripts/<area>.sh against the docker image. Every test is
// named Test<Area>..., so a script runs one area with go test -run '^Test<Area>'.
//
// This file is the shared client: it talks to a running Artemis stack at
// ARTEMIS_BASE_URL (set by scripts/lib.sh) through util.SendHttpRequest from
// github.com/free-ran-ue/util, and uses only the public API, like a real
// client would.
package integrationtest

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/free-ran-ue/util"
)

// Initial platform manager from integration-test/config.yaml.
const (
	AdminUsername = "admin"
	AdminPassword = "0000"
)

// BaseURL is the stack under test.
func BaseURL() string {
	if u := os.Getenv("ARTEMIS_BASE_URL"); u != "" {
		return u
	}
	return "http://localhost:18080"
}

// Response is a finished request.
type Response struct {
	Status int
	Header http.Header
	Body   []byte
}

// JSON decodes the body into v, failing the test on error.
func (r *Response) JSON(t *testing.T, v any) {
	t.Helper()
	if err := json.Unmarshal(r.Body, v); err != nil {
		t.Fatalf("decode %q: %v", r.Body, err)
	}
}

// ErrorCode is the `code` of an error body, "" if there is none.
func (r *Response) ErrorCode() string {
	var e struct {
		Code string `json:"code"`
	}
	_ = json.Unmarshal(r.Body, &e)
	return e.Code
}

// Session cookies and CSRF header, as the backend sets and expects them.
const (
	SessionCookie = "artemis_session"
	RefreshCookie = "artemis_refresh"
	CsrfCookie    = "artemis_csrf"
	CsrfHeader    = "X-CSRF-Token"
)

// Do sends a request. body is JSON-encoded unless it is nil; token is a
// session handle (see SessionOf) sent the way a browser sends its session,
// or "" for none.
func Do(t *testing.T, method, path, token string, body any) *Response {
	t.Helper()
	headers := map[string]string{}
	var data []byte
	if body != nil {
		var err error
		if data, err = json.Marshal(body); err != nil {
			t.Fatalf("encode body: %v", err)
		}
		headers["Content-Type"] = "application/json"
	}
	return send(t, method, path, token, headers, data)
}

// Upload sends file as the multipart field `field`.
func Upload(t *testing.T, path, token, field, filename string, file []byte) *Response {
	t.Helper()
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, err := w.CreateFormFile(field, filename)
	if err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if _, err := part.Write(file); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	if err := w.Close(); err != nil {
		t.Fatalf("multipart: %v", err)
	}
	headers := map[string]string{"Content-Type": w.FormDataContentType()}
	return send(t, http.MethodPost, path, token, headers, buf.Bytes())
}

// sessionHeaders adds a browser's session to headers for a request to
// path: token is a handle "<jwt>|<csrf>|<refresh>" from SessionOf, sent as
// the cookies a browser sends to path (the refresh cookie only to
// /api/auth/...) plus the CSRF header. A bare JWT (hand-made in a test) goes
// in the session cookie alone. Without a token only a CSRF header goes out,
// as the frontend sends before sign-in.
func sessionHeaders(headers map[string]string, path, token string) {
	parts := strings.SplitN(token, "|", 3)
	for len(parts) < 3 {
		parts = append(parts, "")
	}
	jwt, csrf, refresh := parts[0], parts[1], parts[2]
	var cookies []string
	if jwt != "" {
		cookies = append(cookies, SessionCookie+"="+jwt)
	}
	if refresh != "" && strings.HasPrefix(path, "/api/auth/") {
		cookies = append(cookies, RefreshCookie+"="+refresh)
	}
	if csrf != "" {
		cookies = append(cookies, CsrfCookie+"="+csrf)
		headers[CsrfHeader] = csrf
	} else {
		headers[CsrfHeader] = "anonymous"
	}
	if len(cookies) > 0 {
		headers["Cookie"] = strings.Join(cookies, "; ")
	}
}

// Cookie is the cookie name set by the response, nil if none.
func (r *Response) Cookie(name string) *http.Cookie {
	for _, c := range (&http.Response{Header: r.Header}).Cookies() {
		if c.Name == name {
			return c
		}
	}
	return nil
}

// SessionOf is the session handle ("<jwt>|<csrf>|<refresh>") of the
// cookies r set, failing the test if it set none.
func SessionOf(t *testing.T, r *Response) string {
	t.Helper()
	jwt, csrf, refresh := r.Cookie(SessionCookie), r.Cookie(CsrfCookie), r.Cookie(RefreshCookie)
	if jwt == nil || csrf == nil || refresh == nil || jwt.Value == "" || csrf.Value == "" || refresh.Value == "" {
		t.Fatalf("no session cookies in %v", r.Header.Values("Set-Cookie"))
	}
	return jwt.Value + "|" + csrf.Value + "|" + refresh.Value
}

// Auth decodes an AuthResponse body and puts the session handle of the
// cookies r set in its Token.
func (r *Response) Auth(t *testing.T) AuthResponse {
	t.Helper()
	var auth AuthResponse
	r.JSON(t, &auth)
	auth.Token = SessionOf(t, r)
	return auth
}

func send(t *testing.T, method, path, token string, headers map[string]string, data []byte) *Response {
	t.Helper()
	sessionHeaders(headers, path, token)
	resp, err := util.SendHttpRequest(BaseURL()+path, method, headers, data)
	if err != nil {
		t.Fatalf("%s %s: %v", method, path, err)
	}
	return &Response{Status: resp.StatusCode, Header: resp.Headers, Body: resp.Body}
}

// Expect fails the test unless r has the given status (and error code, if
// code is not "").
func Expect(t *testing.T, r *Response, status int, code string) {
	t.Helper()
	if r.Status != status {
		t.Fatalf("status %d, want %d; body %s", r.Status, status, r.Body)
	}
	if code != "" && r.ErrorCode() != code {
		t.Fatalf("code %q, want %q; body %s", r.ErrorCode(), code, r.Body)
	}
}

// User mirrors the API's User schema.
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	IsAuthor    bool      `json:"isAuthor"`
	AdminRole   string    `json:"adminRole"`
	Disabled    bool      `json:"disabled"`
	CreatedAt   time.Time `json:"createdAt"`
	// the version of the terms the user accepted, "" if none
	TermsVersion string `json:"termsVersion"`
}

// AuthResponse mirrors the API's AuthResponse schema. Token is not in the
// body: it is the session handle of the cookies (see SessionOf).
type AuthResponse struct {
	Message string `json:"message"`
	Token   string `json:"-"`
	User    User   `json:"user"`
}

var seq atomic.Int64

// UniqueName returns a username no other test in this run uses.
func UniqueName(prefix string) string {
	return fmt.Sprintf("%s%d_%d", prefix, time.Now().UnixNano()%1_000_000, seq.Add(1))
}

// Register creates an account and returns its session.
func Register(t *testing.T, username, password string) AuthResponse {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/register", "", map[string]any{"username": username, "password": password, "acceptTerms": true})
	Expect(t, r, http.StatusCreated, "")
	return r.Auth(t)
}

// Login signs in and returns the session.
func Login(t *testing.T, username, password string) AuthResponse {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": username, "password": password})
	Expect(t, r, http.StatusOK, "")
	return r.Auth(t)
}

// AdminToken signs in as the initial platform manager.
func AdminToken(t *testing.T) string {
	t.Helper()
	return Login(t, AdminUsername, AdminPassword).Token
}

// SetRole sets a user's admin role as the manager behind token.
func SetRole(t *testing.T, token, userID, role string) *Response {
	t.Helper()
	return Do(t, http.MethodPut, "/api/admin/users/"+userID+"/role", token, map[string]string{"adminRole": role})
}

// SetDisabled disables or re-enables a user as the manager behind token.
func SetDisabled(t *testing.T, token, userID string, disabled bool) *Response {
	t.Helper()
	return Do(t, http.MethodPut, "/api/admin/users/"+userID+"/status", token, map[string]bool{"disabled": disabled})
}

// ListUsers returns all users, as the manager behind token.
func ListUsers(t *testing.T, token string) []User {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/admin/users", token, nil)
	Expect(t, r, http.StatusOK, "")
	var users []User
	r.JSON(t, &users)
	return users
}
