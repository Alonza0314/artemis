// Smoke tests: the image serves the frontend and the API.
package integrationtest

import (
	"net/http"
	"strings"
	"testing"
)

func TestSmokeFrontendIsServed(t *testing.T) {
	r := Do(t, http.MethodGet, "/", "", nil)
	Expect(t, r, http.StatusOK, "")
	if !strings.Contains(string(r.Body), `<div id="root">`) {
		t.Fatalf("index.html not served: %.200s", r.Body)
	}
}

func TestSmokeStaticAssetIsServed(t *testing.T) {
	r := Do(t, http.MethodGet, "/favicon-32.png", "", nil)
	Expect(t, r, http.StatusOK, "")
	if ct := r.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type %q, want image/png", ct)
	}
}

func TestSmokeClientRoutesFallBackToIndex(t *testing.T) {
	// react-router pages are served by index.html on a hard reload
	for _, path := range []string{"/settings", "/admin/users", "/does/not/exist"} {
		r := Do(t, http.MethodGet, path, "", nil)
		Expect(t, r, http.StatusOK, "")
		if !strings.Contains(string(r.Body), `<div id="root">`) {
			t.Fatalf("%s: index.html not served", path)
		}
	}
}

func TestSmokeAPIRequiresAToken(t *testing.T) {
	r := Do(t, http.MethodGet, "/api/me", "", nil)
	Expect(t, r, http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestSmokeBootstrapManagerCanSignIn(t *testing.T) {
	auth := Login(t, AdminUsername, AdminPassword)
	if auth.Token == "" || auth.User.AdminRole != "manager" {
		t.Fatalf("unexpected session: %+v", auth)
	}
}
