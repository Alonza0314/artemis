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

// Do sends a request. body is JSON-encoded unless it is nil; token is sent
// as a bearer token unless it is "".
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

func send(t *testing.T, method, path, token string, headers map[string]string, data []byte) *Response {
	t.Helper()
	if token != "" {
		headers["Authorization"] = "Bearer " + token
	}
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
}

// AuthResponse mirrors the API's AuthResponse schema.
type AuthResponse struct {
	Message string `json:"message"`
	Token   string `json:"token"`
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
	r := Do(t, http.MethodPost, "/api/register", "", map[string]string{"username": username, "password": password})
	Expect(t, r, http.StatusCreated, "")
	var auth AuthResponse
	r.JSON(t, &auth)
	return auth
}

// Login signs in and returns the session.
func Login(t *testing.T, username, password string) AuthResponse {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": username, "password": password})
	Expect(t, r, http.StatusOK, "")
	var auth AuthResponse
	r.JSON(t, &auth)
	return auth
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
