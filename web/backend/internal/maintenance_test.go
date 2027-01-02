package internal

import (
	"backend/model"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestMaintenanceExemptTable(t *testing.T) {
	cases := []struct {
		method, path string
		exempt       bool
	}{
		{http.MethodGet, "/api/maintenance", true},
		{http.MethodGet, "/api/legal", true},
		{http.MethodPost, "/api/me/terms", false},
		{http.MethodPost, "/api/login", true},
		{http.MethodPost, "/api/logout", true},
		{http.MethodGet, "/api/me", true},
		{http.MethodGet, "/api/admin/maintenance", true},
		{http.MethodPut, "/api/admin/maintenance", true},
		{http.MethodDelete, "/api/admin/maintenance", true},
		{http.MethodPost, "/api/admin/maintenance/lock", true},
		{http.MethodGet, "/api/admin/backup", true},
		{http.MethodGet, "/api/version", true},

		{http.MethodPost, "/api/maintenance", false},
		{http.MethodPost, "/api/register", false},
		{http.MethodPatch, "/api/me", false},
		{http.MethodPut, "/api/me/password", false},
		{http.MethodGet, "/api/me/novels", false},
		{http.MethodGet, "/api/novels", false},
		{http.MethodPost, "/api/admin/backup/restore", false},
		{http.MethodGet, "/api/admin/users", false},
		{http.MethodGet, "/api/admin/maintenancex", false},
		{http.MethodPost, "/mcp", false},
	}
	for _, tc := range cases {
		if got := maintenanceExempt(tc.method, tc.path); got != tc.exempt {
			t.Errorf("%s %s: exempt %v, want %v", tc.method, tc.path, got, tc.exempt)
		}
	}
	for path, locked := range map[string]bool{"/api": true, "/api/novels": true, "/mcp": true, "/": false, "/index.html": false, "/apix": false, "/assets/app.js": false} {
		if got := lockedPath(path); got != locked {
			t.Errorf("lockedPath(%s) = %v", path, got)
		}
	}
}

func maintenanceStatusOf(t *testing.T, w *httptest.ResponseRecorder) model.MaintenanceStatus {
	t.Helper()
	var s model.MaintenanceStatus
	if err := json.Unmarshal(w.Body.Bytes(), &s); err != nil {
		t.Fatalf("decode status: %v: %s", err, w.Body.String())
	}
	return s
}

func expectMaintenance(t *testing.T, w *httptest.ResponseRecorder) {
	t.Helper()
	expectStatus(t, w, http.StatusServiceUnavailable, model.ErrCodeMaintenance)
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("503 without Retry-After")
	}
}

func TestMaintenanceLockOverHTTP(t *testing.T) {
	b := newTestBackend(t)
	if err := os.WriteFile(filepath.Join(b.frontendFilePath, "index.html"), []byte("<html></html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	admin := login(t, b, "admin", "0000")
	reader := register(t, b, "reader", "password")

	// only managers
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/admin/maintenance/lock", "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/admin/maintenance/lock", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/version", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)

	// malformed bodies
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/maintenance", admin.Token, map[string]string{"startsAt": "tomorrow"}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/maintenance", admin.Token, map[string]string{"startsAt": time.Now().Add(40 * 24 * time.Hour).Format(time.RFC3339)}), http.StatusBadRequest, model.ErrCodeInvalidMaintenance)

	// scheduled: everything works
	w := doRequest(t, b, http.MethodPut, "/api/admin/maintenance", admin.Token, model.ScheduleMaintenanceRequest{StartsAt: time.Now().Add(time.Hour), Message: "v2"})
	expectStatus(t, w, http.StatusOK, "")
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceScheduled || s.ScheduledBy == "" {
		t.Fatalf("scheduled: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/novels", reader.Token, nil), http.StatusOK, "")
	// the public status hides the manager-only fields, even with a bad token
	for _, token := range []string{"", reader.Token, "garbage"} {
		w = doRequest(t, b, http.MethodGet, "/api/maintenance", token, nil)
		expectStatus(t, w, http.StatusOK, "")
		if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceScheduled || s.Message != "v2" || s.ScheduledBy != "" {
			t.Fatalf("public status with %q: %s", token, w.Body.String())
		}
	}

	// lock now
	w = doRequest(t, b, http.MethodPost, "/api/admin/maintenance/lock", admin.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceLocked || s.LockedAt == nil || s.Message != "v2" {
		t.Fatalf("locked: %s", w.Body.String())
	}

	// refused, managers included
	expectMaintenance(t, doRequest(t, b, http.MethodGet, "/api/novels", reader.Token, nil))
	expectMaintenance(t, doRequest(t, b, http.MethodPatch, "/api/me", reader.Token, map[string]string{"displayName": "x"}))
	expectMaintenance(t, doRequest(t, b, http.MethodGet, "/api/admin/users", admin.Token, nil))
	expectMaintenance(t, doRequest(t, b, http.MethodPost, "/api/register", "", model.RequestRegister{Username: "late", Password: "password", AcceptTerms: true}))
	expectMaintenance(t, doRequest(t, b, http.MethodPost, "/api/admin/backup/restore", admin.Token, nil))
	// MCP: 503 before the token check (no token at all)
	expectMaintenance(t, doRequest(t, b, http.MethodPost, "/mcp", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}))
	// a signed-out request to a locked route is 503 too, not 401
	expectMaintenance(t, doRequest(t, b, http.MethodGet, "/api/me/novels", "", nil))

	// exempt
	login(t, b, "reader", "password")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", reader.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/logout", reader.Token, nil), http.StatusNoContent, "")
	w = doRequest(t, b, http.MethodGet, "/api/maintenance", admin.Token, nil)
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceLocked || s.InFlight != 0 || s.ScheduledBy == "" {
		t.Fatalf("manager status: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/backup", admin.Token, nil), http.StatusOK, "")
	w = doRequest(t, b, http.MethodGet, "/api/version", admin.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	var v model.VersionInfo
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil || v.Version == "" || v.Commit == "" || v.BuildTime == "" || v.StartedAt.IsZero() {
		t.Fatalf("version: %s", w.Body.String())
	}
	// exempt manager routes keep their role checks
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/backup", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/admin/maintenance", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	// rescheduling while locked
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/maintenance", admin.Token, model.ScheduleMaintenanceRequest{StartsAt: time.Now().Add(time.Hour)}), http.StatusConflict, model.ErrCodeMaintenanceActive)
	// static files are always served
	w = doRequest(t, b, http.MethodGet, "/works", "", nil)
	if w.Code != http.StatusOK || !strings.Contains(w.Body.String(), "<html>") {
		t.Fatalf("static page while locked: %d %s", w.Code, w.Body.String())
	}

	// unlock
	w = doRequest(t, b, http.MethodDelete, "/api/admin/maintenance", admin.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceNone {
		t.Fatalf("unlocked: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/novels", reader.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/admin/maintenance", admin.Token, nil), http.StatusOK, "")
}

// A request that started before the lock keeps the state at "locking"
// until it is done.
func TestMaintenanceWaitsForInFlightRequests(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")

	started, release := make(chan struct{}), make(chan struct{})
	// a slow route behind the global middleware, like a backup restore
	b.router.GET("/api/test-slow", func(c *gin.Context) {
		close(started)
		<-release
		c.Status(http.StatusNoContent)
	})

	var wg sync.WaitGroup
	wg.Add(1)
	var slowCode int
	go func() {
		defer wg.Done()
		slowCode = doRequest(t, b, http.MethodGet, "/api/test-slow", "", nil).Code
	}()
	<-started

	w := doRequest(t, b, http.MethodPost, "/api/admin/maintenance/lock", admin.Token, nil)
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceLocking || s.InFlight != 1 {
		t.Fatalf("locking: %s", w.Body.String())
	}
	close(release)
	wg.Wait()
	if slowCode != http.StatusNoContent {
		t.Fatalf("the request in flight was cut off: %d", slowCode)
	}
	w = doRequest(t, b, http.MethodGet, "/api/maintenance", admin.Token, nil)
	if s := maintenanceStatusOf(t, w); s.State != model.MaintenanceLocked || s.InFlight != 0 {
		t.Fatalf("drained: %s", w.Body.String())
	}
	expectMaintenance(t, doRequest(t, b, http.MethodGet, "/api/test-slow", "", nil))
}
