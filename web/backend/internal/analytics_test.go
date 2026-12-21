package internal

import (
	"backend/model"
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

const testBrowserUA = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

// sendBeacon posts a beacon from a browser (userAgent "" sends none).
func sendBeacon(t *testing.T, b *backend, token, userAgent string, beacon any) *httptest.ResponseRecorder {
	t.Helper()
	data, err := json.Marshal(beacon)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/analytics/beacon", bytes.NewReader(data))
	req.Header.Set("Content-Type", "application/json")
	if userAgent != "" {
		req.Header.Set("User-Agent", userAgent)
	}
	setAuth(req, token)
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func TestPlatformAnalytics(t *testing.T) {
	b := newTestBackend(t)
	member := register(t, b, "an-member", "password")
	reviewer := newReviewer(t, b, "an-reviewer")
	manager := login(t, b, "admin", "0000")

	view := map[string]any{"kind": "view", "page": "home"}
	expectStatus(t, sendBeacon(t, b, member.Token, testBrowserUA, view), http.StatusNoContent, "")
	expectStatus(t, sendBeacon(t, b, member.Token, testBrowserUA, map[string]any{"kind": "ping", "page": "read"}), http.StatusNoContent, "")
	// not counted, still 204: staff and bots
	expectStatus(t, sendBeacon(t, b, reviewer.Token, testBrowserUA, view), http.StatusNoContent, "")
	expectStatus(t, sendBeacon(t, b, member.Token, "Googlebot/2.1", view), http.StatusNoContent, "")
	expectStatus(t, sendBeacon(t, b, member.Token, "", view), http.StatusNoContent, "")
	// errors
	expectStatus(t, sendBeacon(t, b, member.Token, testBrowserUA, map[string]any{"kind": "click", "page": "home"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, sendBeacon(t, b, member.Token, testBrowserUA, map[string]any{"kind": "view", "page": "nowhere"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, sendBeacon(t, b, member.Token, testBrowserUA, "not an object"), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, sendBeacon(t, b, "", testBrowserUA, view), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// managers only
	for _, path := range []string{"/api/admin/analytics", "/api/admin/analytics/live"} {
		expectStatus(t, doRequest(t, b, http.MethodGet, path, member.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
		expectStatus(t, doRequest(t, b, http.MethodGet, path, reviewer.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
		expectStatus(t, doRequest(t, b, http.MethodGet, path, "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	}
	for _, q := range []string{"6", "366", "x"} {
		expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/analytics?days="+q, manager.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}

	// both registered as members (the reviewer was promoted later): two
	// new members, but only one member now
	w := doRequest(t, b, http.MethodGet, "/api/admin/analytics?days=7", manager.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	r := decode[model.PlatformAnalytics](t, w)
	if r.Days != 7 || len(r.Daily) != 7 || r.Totals.PageViews != 1 || r.Totals.Visitors != 1 || r.Totals.Sessions != 1 || r.Totals.NewMembers != 2 {
		t.Fatalf("report %+v", r.Totals)
	}
	if r.Now.Online != 1 || r.Now.DailyActive != 1 || r.Now.Members != 1 {
		t.Fatalf("now %+v", r.Now)
	}
	if def := decode[model.PlatformAnalytics](t, doRequest(t, b, http.MethodGet, "/api/admin/analytics", manager.Token, nil)); def.Days != 30 || len(def.Daily) != 30 {
		t.Fatalf("default days %d", def.Days)
	}

	w = doRequest(t, b, http.MethodGet, "/api/admin/analytics/live", manager.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	live := decode[model.AnalyticsLive](t, w)
	if live.Online != 1 || len(live.Minutes) != 24*60 || live.Minutes[len(live.Minutes)-1].PageViews != 1 {
		t.Fatalf("live %d %d %+v", live.Online, len(live.Minutes), live.Minutes[len(live.Minutes)-1])
	}
}
