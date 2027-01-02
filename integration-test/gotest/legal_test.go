// Legal tests: the terms version, agreeing on registration and accepting new terms.
package integrationtest

import (
	"net/http"
	"regexp"
	"testing"
)

// legalInfo mirrors the API's LegalInfo schema.
type legalInfo struct {
	Version      string `json:"version"`
	Operator     string `json:"operator"`
	ContactEmail string `json:"contactEmail"`
}

func currentTerms(t *testing.T) legalInfo {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/legal", "", nil)
	Expect(t, r, http.StatusOK, "")
	var info legalInfo
	r.JSON(t, &info)
	return info
}

func TestLegalInfoIsPublic(t *testing.T) {
	info := currentTerms(t)
	if !regexp.MustCompile(`^\d{4}-\d{2}-\d{2}$`).MatchString(info.Version) {
		t.Fatalf("version %q is not a date", info.Version)
	}
	// integration-test/config.yaml leaves the operator and contact empty
	if info.Operator != "" || info.ContactEmail != "" {
		t.Fatalf("operator %q, contact %q: want both empty", info.Operator, info.ContactEmail)
	}
}

func TestLegalRegisterNeedsTerms(t *testing.T) {
	name := UniqueName("terms")
	for _, body := range []map[string]any{
		{"username": name, "password": "password"},
		{"username": name, "password": "password", "acceptTerms": false},
	} {
		Expect(t, Do(t, http.MethodPost, "/api/register", "", body), http.StatusBadRequest, "TERMS_NOT_ACCEPTED")
	}

	// nothing was created, so the name is still free; accepting records
	// the current version
	auth := Register(t, name, "password")
	want := currentTerms(t).Version
	if auth.User.TermsVersion != want {
		t.Fatalf("termsVersion %q, want %q", auth.User.TermsVersion, want)
	}
	r := Do(t, http.MethodGet, "/api/me", auth.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var me User
	r.JSON(t, &me)
	if me.TermsVersion != want {
		t.Fatalf("GET /api/me termsVersion %q, want %q", me.TermsVersion, want)
	}
}

func TestLegalAcceptTerms(t *testing.T) {
	version := currentTerms(t).Version
	admin := Login(t, AdminUsername, AdminPassword)

	Expect(t, Do(t, http.MethodPost, "/api/me/terms", "", map[string]string{"version": version}), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodPost, "/api/me/terms", admin.Token, map[string]string{"version": "2000-01-01"}), http.StatusConflict, "TERMS_OUTDATED")
	Expect(t, Do(t, http.MethodPost, "/api/me/terms", admin.Token, map[string]string{}), http.StatusConflict, "TERMS_OUTDATED")

	r := Do(t, http.MethodPost, "/api/me/terms", admin.Token, map[string]string{"version": version})
	Expect(t, r, http.StatusOK, "")
	var u User
	r.JSON(t, &u)
	if u.TermsVersion != version {
		t.Fatalf("termsVersion %q after accepting, want %q", u.TermsVersion, version)
	}
	// accepting again is fine
	Expect(t, Do(t, http.MethodPost, "/api/me/terms", admin.Token, map[string]string{"version": version}), http.StatusOK, "")
}
