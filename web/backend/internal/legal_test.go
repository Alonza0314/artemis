package internal

import (
	"backend/config"
	"backend/internal/processor"
	"backend/model"
	"encoding/json"
	"net/http"
	"testing"
)

func decodeJSON[T any](t *testing.T, body []byte) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(body, &v); err != nil {
		t.Fatalf("decode %s: %v", body, err)
	}
	return v
}

func TestLegalInfoIsPublic(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) {
		cfg.Backend.Legal = config.LegalIE{Operator: "Moon Ltd.", ContactEmail: "legal@example.com"}
	})

	w := doRequest(t, b, http.MethodGet, "/api/legal", "", nil)
	expectStatus(t, w, http.StatusOK, "")
	info := decodeJSON[model.LegalInfo](t, w.Body.Bytes())
	want := model.LegalInfo{Version: processor.TermsVersion, Operator: "Moon Ltd.", ContactEmail: "legal@example.com"}
	if info != want {
		t.Fatalf("legal info %+v, want %+v", info, want)
	}
}

func TestRegisterNeedsTerms(t *testing.T) {
	b := newTestBackend(t)

	w := doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: "reader", Password: "password"})
	expectStatus(t, w, http.StatusBadRequest, model.ErrCodeTermsNotAccepted)
	// nothing was created: the name is still free
	reg := register(t, b, "reader", "password")
	if reg.User.TermsVersion != processor.TermsVersion {
		t.Fatalf("termsVersion %q, want %q", reg.User.TermsVersion, processor.TermsVersion)
	}

	w = doRequest(t, b, http.MethodGet, "/api/me", reg.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if me := decodeJSON[model.User](t, w.Body.Bytes()); me.TermsVersion != processor.TermsVersion {
		t.Fatalf("GET /me termsVersion %q", me.TermsVersion)
	}
}

func TestAcceptTerms(t *testing.T) {
	b := newTestBackend(t)
	// the seeded manager never accepted anything
	admin := login(t, b, "admin", "0000")
	if admin.User.TermsVersion != "" {
		t.Fatalf("seeded manager termsVersion %q, want empty", admin.User.TermsVersion)
	}

	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/terms", "", model.RequestAcceptTerms{Version: processor.TermsVersion}), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/terms", admin.Token, model.RequestAcceptTerms{Version: "2000-01-01"}), http.StatusConflict, model.ErrCodeTermsOutdated)

	w := doRequest(t, b, http.MethodPost, "/api/me/terms", admin.Token, model.RequestAcceptTerms{Version: processor.TermsVersion})
	expectStatus(t, w, http.StatusOK, "")
	if u := decodeJSON[model.User](t, w.Body.Bytes()); u.TermsVersion != processor.TermsVersion {
		t.Fatalf("termsVersion %q after accepting", u.TermsVersion)
	}
	u, err := b.GetUserByUsername("admin")
	if err != nil || u.TermsAcceptedAt == nil {
		t.Fatalf("acceptance time not stored: %v %+v", err, u)
	}
}
