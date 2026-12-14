// Account tests: registration, sign-in and the signed-in user's own settings.
package integrationtest

import (
	"net/http"
	"strings"
	"testing"
)

func TestAccountRegisterCreatesAReader(t *testing.T) {
	name := UniqueName("reader")
	auth := Register(t, name, "password")

	if auth.Token == "" {
		t.Fatal("no token")
	}
	u := auth.User
	if u.Username != name || u.DisplayName != name || u.IsAuthor || u.AdminRole != "none" || u.Disabled {
		t.Fatalf("new account is not a plain reader: %+v", u)
	}

	// the token works right away
	r := Do(t, http.MethodGet, "/api/me", auth.Token, nil)
	Expect(t, r, http.StatusOK, "")
}

func TestAccountRegisterWithDisplayName(t *testing.T) {
	r := Do(t, http.MethodPost, "/api/register", "", map[string]string{
		"username": UniqueName("named"), "password": "password", "displayName": "小明",
	})
	Expect(t, r, http.StatusCreated, "")
	var auth AuthResponse
	r.JSON(t, &auth)
	if auth.User.DisplayName != "小明" {
		t.Fatalf("displayName %q", auth.User.DisplayName)
	}
}

func TestAccountRegisterRejectsDuplicateUsernamesIgnoringCase(t *testing.T) {
	name := UniqueName("Dup")
	Register(t, name, "password")
	r := Do(t, http.MethodPost, "/api/register", "", map[string]string{"username": strings.ToLower(name), "password": "password"})
	Expect(t, r, http.StatusConflict, "USERNAME_TAKEN")
}

func TestAccountRegisterRejectsEmptyFields(t *testing.T) {
	for _, body := range []map[string]string{
		{"username": "", "password": "password"},
		{"username": "   ", "password": "password"},
	} {
		r := Do(t, http.MethodPost, "/api/register", "", body)
		Expect(t, r, http.StatusBadRequest, "INVALID_REQUEST")
	}
	// an empty password breaks the password rule (see auth_test.go)
	r := Do(t, http.MethodPost, "/api/register", "", map[string]string{"username": UniqueName("x"), "password": ""})
	Expect(t, r, http.StatusBadRequest, "WEAK_PASSWORD")
}

func TestAccountLogin(t *testing.T) {
	name := UniqueName("login")
	Register(t, name, "secret-password")

	// usernames are case-insensitive at sign-in too
	auth := Login(t, strings.ToUpper(name), "secret-password")
	if auth.User.Username != name {
		t.Fatalf("signed in as %q", auth.User.Username)
	}

	r := Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": name, "password": "wrong"})
	Expect(t, r, http.StatusUnauthorized, "INVALID_CREDENTIALS")

	r = Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": "nobody-" + name, "password": "secret-password"})
	Expect(t, r, http.StatusUnauthorized, "INVALID_CREDENTIALS")
}

func TestAccountBadTokensAreRejected(t *testing.T) {
	for _, header := range []string{"garbage", "eyJhbGciOiJIUzI1NiJ9.eyJzdWIiOiJ4In0.forged"} {
		r := Do(t, http.MethodGet, "/api/me", header, nil)
		Expect(t, r, http.StatusUnauthorized, "UNAUTHORIZED")
	}
}

func TestAccountLogout(t *testing.T) {
	auth := Register(t, UniqueName("logout"), "password")
	// stateless: logout always answers 204, with or without a token
	Expect(t, Do(t, http.MethodPost, "/api/logout", auth.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPost, "/api/logout", "", nil), http.StatusNoContent, "")
}

func TestAccountUpdateDisplayName(t *testing.T) {
	auth := Register(t, UniqueName("profile"), "password")

	r := Do(t, http.MethodPatch, "/api/me", auth.Token, map[string]string{"displayName": "  新名字  "})
	Expect(t, r, http.StatusOK, "")
	var u User
	r.JSON(t, &u)
	if u.DisplayName != "新名字" {
		t.Fatalf("displayName %q, want it trimmed", u.DisplayName)
	}

	r = Do(t, http.MethodPatch, "/api/me", auth.Token, map[string]string{"displayName": "   "})
	Expect(t, r, http.StatusBadRequest, "INVALID_REQUEST")
}

func TestAccountAuthorAreaIsOptIn(t *testing.T) {
	auth := Register(t, UniqueName("author"), "password")

	for _, step := range []struct {
		method string
		want   bool
	}{
		{http.MethodPost, true},
		{http.MethodPost, true}, // idempotent
		{http.MethodDelete, false},
		{http.MethodDelete, false},
	} {
		r := Do(t, step.method, "/api/me/author", auth.Token, nil)
		Expect(t, r, http.StatusOK, "")
		var u User
		r.JSON(t, &u)
		if u.IsAuthor != step.want {
			t.Fatalf("%s: isAuthor %v, want %v", step.method, u.IsAuthor, step.want)
		}
	}
}

func TestAccountChangePassword(t *testing.T) {
	name := UniqueName("password")
	auth := Register(t, name, "old-password")

	// a wrong current password is 400, never 401 (401 would sign the user out)
	r := Do(t, http.MethodPut, "/api/me/password", auth.Token, map[string]string{"currentPassword": "nope", "newPassword": "new-password"})
	Expect(t, r, http.StatusBadRequest, "WRONG_PASSWORD")

	r = Do(t, http.MethodPut, "/api/me/password", auth.Token, map[string]string{"currentPassword": "old-password", "newPassword": ""})
	Expect(t, r, http.StatusBadRequest, "WEAK_PASSWORD")

	// a fresh token for this device comes back (see auth_test.go)
	r = Do(t, http.MethodPut, "/api/me/password", auth.Token, map[string]string{"currentPassword": "old-password", "newPassword": "new-password"})
	Expect(t, r, http.StatusOK, "")
	var fresh AuthResponse
	r.JSON(t, &fresh)
	if fresh.Token == "" || fresh.User.ID != auth.User.ID {
		t.Fatalf("change password response %s", r.Body)
	}

	r = Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": name, "password": "old-password"})
	Expect(t, r, http.StatusUnauthorized, "INVALID_CREDENTIALS")
	Login(t, name, "new-password")
}

func TestAccountReadersCannotUseAdminAPIs(t *testing.T) {
	auth := Register(t, UniqueName("plain"), "password")
	for _, path := range []string{"/api/admin/review/queue", "/api/admin/users", "/api/admin/backup"} {
		r := Do(t, http.MethodGet, path, auth.Token, nil)
		Expect(t, r, http.StatusForbidden, "FORBIDDEN")
	}
	// nor promote themselves
	r := SetRole(t, auth.Token, auth.User.ID, "manager")
	Expect(t, r, http.StatusForbidden, "FORBIDDEN")
}
