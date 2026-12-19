package integrationtest

import (
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"
)

// The maintenance lock for version updates (docs/maintenance.md). Every test
// leaves the platform unlocked, whatever happens (t.Cleanup), so a failure
// cannot lock out the other tests of this run.

type maintenanceStatus struct {
	State       string `json:"state"`
	StartsAt    string `json:"startsAt"`
	LockedAt    string `json:"lockedAt"`
	Message     string `json:"message"`
	InFlight    int    `json:"inFlight"`
	ScheduledBy string `json:"scheduledBy"`
	UpdatedAt   string `json:"updatedAt"`
	ServerTime  string `json:"serverTime"`
}

type versionInfo struct {
	Version   string `json:"version"`
	Commit    string `json:"commit"`
	BuildTime string `json:"buildTime"`
	StartedAt string `json:"startedAt"`
}

func getMaintenance(t *testing.T, token string) maintenanceStatus {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/maintenance", token, nil)
	Expect(t, r, http.StatusOK, "")
	var s maintenanceStatus
	r.JSON(t, &s)
	return s
}

func decodeMaintenance(t *testing.T, r *Response) maintenanceStatus {
	t.Helper()
	Expect(t, r, http.StatusOK, "")
	var s maintenanceStatus
	r.JSON(t, &s)
	return s
}

// unlockAfter lifts the lock when the test ends, pass or fail.
func unlockAfter(t *testing.T) {
	t.Cleanup(func() {
		r := Do(t, http.MethodDelete, "/api/admin/maintenance", AdminToken(t), nil)
		if r.Status != http.StatusOK {
			t.Errorf("cleanup unlock: %d %s", r.Status, r.Body)
		}
	})
}

func expectLocked(t *testing.T, r *Response) {
	t.Helper()
	Expect(t, r, http.StatusServiceUnavailable, "MAINTENANCE")
	if r.Header.Get("Retry-After") == "" {
		t.Fatalf("503 without Retry-After")
	}
}

func scheduleIn(t *testing.T, token string, d time.Duration, message string) *Response {
	t.Helper()
	return Do(t, http.MethodPut, "/api/admin/maintenance", token, map[string]string{
		"startsAt": time.Now().Add(d).UTC().Format(time.RFC3339),
		"message":  message,
	})
}

func TestMaintenanceManagersOnly(t *testing.T) {
	unlockAfter(t)
	admin := AdminToken(t)
	member := Register(t, UniqueName("mt_member"), "password")
	reviewer := Register(t, UniqueName("mt_reviewer"), "password")
	Expect(t, SetRole(t, admin, reviewer.User.ID, "reviewer"), http.StatusOK, "")

	for _, who := range []struct {
		name, token string
		status      int
		code        string
	}{
		{"signed out", "", http.StatusUnauthorized, "UNAUTHORIZED"},
		{"member", member.Token, http.StatusForbidden, "FORBIDDEN"},
		{"reviewer", reviewer.Token, http.StatusForbidden, "FORBIDDEN"},
	} {
		t.Run(who.name, func(t *testing.T) {
			Expect(t, scheduleIn(t, who.token, time.Hour, ""), who.status, who.code)
			Expect(t, Do(t, http.MethodPost, "/api/admin/maintenance/lock", who.token, nil), who.status, who.code)
			Expect(t, Do(t, http.MethodDelete, "/api/admin/maintenance", who.token, nil), who.status, who.code)
			Expect(t, Do(t, http.MethodGet, "/api/version", who.token, nil), who.status, who.code)
		})
	}
	if s := getMaintenance(t, ""); s.State != "none" {
		t.Fatalf("someone changed the lock: %+v", s)
	}

	r := Do(t, http.MethodGet, "/api/version", admin, nil)
	Expect(t, r, http.StatusOK, "")
	var v versionInfo
	r.JSON(t, &v)
	if v.Version == "" || v.Commit == "" || v.BuildTime == "" || v.StartedAt == "" {
		t.Fatalf("version %+v", v)
	}
}

func TestMaintenanceScheduledStillWorks(t *testing.T) {
	unlockAfter(t)
	admin := AdminToken(t)
	author := newAuthor(t, "mt_sched")

	s := decodeMaintenance(t, scheduleIn(t, admin, time.Hour, "升級到 v2"))
	if s.State != "scheduled" || s.StartsAt == "" || s.LockedAt != "" || s.Message != "升級到 v2" || s.ScheduledBy == "" {
		t.Fatalf("scheduled %+v", s)
	}
	// everything works, reads and writes
	createNovel(t, author.Token, "Still open")
	Expect(t, Do(t, http.MethodGet, "/api/novels", author.Token, nil), http.StatusOK, "")
	Register(t, UniqueName("mt_late"), "password")

	// members see the schedule, without the manager-only fields
	if s := getMaintenance(t, author.Token); s.State != "scheduled" || s.Message != "升級到 v2" || s.ScheduledBy != "" || s.InFlight != 0 {
		t.Fatalf("member view %+v", s)
	}
	if s := getMaintenance(t, ""); s.State != "scheduled" || s.ScheduledBy != "" {
		t.Fatalf("public view %+v", s)
	}

	// rescheduling replaces the time
	later := decodeMaintenance(t, scheduleIn(t, admin, 2*time.Hour, ""))
	if later.State != "scheduled" || later.StartsAt == s.StartsAt || later.Message != "" {
		t.Fatalf("rescheduled %+v (was %+v)", later, s)
	}

	// cancel
	if s := decodeMaintenance(t, Do(t, http.MethodDelete, "/api/admin/maintenance", admin, nil)); s.State != "none" || s.StartsAt != "" {
		t.Fatalf("cancelled %+v", s)
	}
	if s := getMaintenance(t, ""); s.State != "none" {
		t.Fatalf("after cancel %+v", s)
	}
	// idempotent
	decodeMaintenance(t, Do(t, http.MethodDelete, "/api/admin/maintenance", admin, nil))
}

func TestMaintenanceInvalidTimes(t *testing.T) {
	unlockAfter(t)
	admin := AdminToken(t)

	Expect(t, Do(t, http.MethodPut, "/api/admin/maintenance", admin, map[string]string{"startsAt": "next tuesday"}), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, Do(t, http.MethodPut, "/api/admin/maintenance", admin, map[string]string{"message": "no time"}), http.StatusBadRequest, "INVALID_MAINTENANCE")

	r := scheduleIn(t, admin, 31*24*time.Hour, "")
	Expect(t, r, http.StatusBadRequest, "INVALID_MAINTENANCE")
	if !strings.Contains(string(r.Body), `"field":"startsAt"`) {
		t.Fatalf("field: %s", r.Body)
	}
	r = scheduleIn(t, admin, time.Hour, strings.Repeat("長", 301))
	Expect(t, r, http.StatusBadRequest, "INVALID_MAINTENANCE")
	if !strings.Contains(string(r.Body), `"field":"message"`) {
		t.Fatalf("field: %s", r.Body)
	}
	if s := getMaintenance(t, ""); s.State != "none" {
		t.Fatalf("an invalid schedule was stored: %+v", s)
	}

	// a time in the past locks now
	if s := decodeMaintenance(t, scheduleIn(t, admin, -time.Hour, "")); s.State != "locked" {
		t.Fatalf("past time: %+v", s)
	}
	// and a locked platform cannot be rescheduled: unlock first
	Expect(t, scheduleIn(t, admin, time.Hour, ""), http.StatusConflict, "MAINTENANCE_ACTIVE")
}

func TestMaintenanceLockNow(t *testing.T) {
	unlockAfter(t)
	admin := AdminToken(t)
	author := newAuthor(t, "mt_lock")
	n := createNovel(t, author.Token, "Before the lock")
	secret := createAiToken(t, author.Token, "agent", nil).Secret
	if status := mcpStatus(t, secret); status != http.StatusOK {
		t.Fatalf("MCP before the lock: %d", status)
	}

	s := decodeMaintenance(t, Do(t, http.MethodPost, "/api/admin/maintenance/lock", admin, map[string]string{"message": "部署中"}))
	if s.State != "locked" || s.LockedAt == "" || s.Message != "部署中" || s.InFlight != 0 {
		t.Fatalf("locked %+v", s)
	}

	// members: reads and writes are refused
	expectLocked(t, Do(t, http.MethodGet, "/api/novels", author.Token, nil))
	expectLocked(t, Do(t, http.MethodGet, "/api/me/novels/"+n.ID, author.Token, nil))
	expectLocked(t, Do(t, http.MethodPut, "/api/me/novels/"+n.ID, author.Token, map[string]string{"title": "During"}))
	expectLocked(t, Do(t, http.MethodPost, "/api/me/novels", author.Token, map[string]string{"title": "New"}))
	expectLocked(t, Do(t, http.MethodGet, "/api/me/shelf", author.Token, nil))
	// register is a write
	expectLocked(t, Do(t, http.MethodPost, "/api/register", "", map[string]string{"username": UniqueName("mt_new"), "password": "password"}))
	// MCP: 503 with the same JSON, before the token check
	if status := mcpStatus(t, secret); status != http.StatusServiceUnavailable {
		t.Fatalf("MCP while locked: %d", status)
	}
	expectLocked(t, Do(t, http.MethodPost, "/mcp", "", map[string]any{"jsonrpc": "2.0", "id": 1, "method": "ping"}))

	// sign-in and "who am I" still work
	again := Login(t, author.User.Username, "password")
	Expect(t, Do(t, http.MethodGet, "/api/me", again.Token, nil), http.StatusOK, "")
	// and the session can be renewed, so nobody is signed out by the lock
	Expect(t, Do(t, http.MethodPost, "/api/auth/refresh", again.Token, nil), http.StatusOK, "")

	// the manager: status, backup and version work; anything else is refused
	admin = AdminToken(t)
	if s := getMaintenance(t, admin); s.State != "locked" || s.InFlight != 0 || s.ScheduledBy == "" {
		t.Fatalf("manager status %+v", s)
	}
	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	if r.Header.Get("Content-Type") != "application/zip" || len(r.Body) == 0 {
		t.Fatalf("backup: %s %d bytes", r.Header.Get("Content-Type"), len(r.Body))
	}
	Expect(t, Do(t, http.MethodGet, "/api/version", admin, nil), http.StatusOK, "")
	expectLocked(t, Do(t, http.MethodGet, "/api/admin/users", admin, nil))
	expectLocked(t, Do(t, http.MethodGet, "/api/admin/review/queue", admin, nil))
	expectLocked(t, Upload(t, "/api/admin/backup/restore", admin, "file", "b.zip", r.Body))
	// exempt manager routes keep their role check
	Expect(t, Do(t, http.MethodGet, "/api/admin/backup", author.Token, nil), http.StatusForbidden, "FORBIDDEN")
	// the frontend is still served
	page := Do(t, http.MethodGet, "/", "", nil)
	Expect(t, page, http.StatusOK, "")

	// unlock: everything works again
	if s := decodeMaintenance(t, Do(t, http.MethodDelete, "/api/admin/maintenance", admin, nil)); s.State != "none" {
		t.Fatalf("unlocked %+v", s)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me/novels/"+n.ID, author.Token, nil), http.StatusOK, "")
	createNovel(t, author.Token, "After the lock")
	if status := mcpStatus(t, secret); status != http.StatusOK {
		t.Fatalf("MCP after the unlock: %d", status)
	}
	Register(t, UniqueName("mt_after"), "password")
}

func TestMaintenanceLocksItselfAtTheTime(t *testing.T) {
	unlockAfter(t)
	admin := AdminToken(t)
	member := Register(t, UniqueName("mt_clock"), "password")

	// 35 s: just outside the "within 30 seconds locks now" window
	if s := decodeMaintenance(t, scheduleIn(t, admin, 35*time.Second, "")); s.State != "scheduled" {
		t.Fatalf("scheduled %+v", s)
	}
	Expect(t, Do(t, http.MethodGet, "/api/novels", member.Token, nil), http.StatusOK, "")

	deadline := time.Now().Add(50 * time.Second)
	for {
		if s := getMaintenance(t, ""); s.State == "locked" {
			break
		} else if time.Now().After(deadline) {
			t.Fatalf("still %s after the lock time", s.State)
		}
		time.Sleep(time.Second)
	}
	expectLocked(t, Do(t, http.MethodGet, "/api/novels", member.Token, nil))
}

// The lock is stored in the database, so it survives a restart of the
// container (docker compose up with a new image) and must be lifted by hand.
func TestMaintenanceSurvivesARestart(t *testing.T) {
	composeFile := os.Getenv("ARTEMIS_COMPOSE_FILE")
	if composeFile == "" {
		t.Skip("ARTEMIS_COMPOSE_FILE is not set (run through scripts/maintenance.sh)")
	}
	unlockAfter(t)
	admin := AdminToken(t)
	member := Register(t, UniqueName("mt_restart"), "password")
	decodeMaintenance(t, Do(t, http.MethodPost, "/api/admin/maintenance/lock", admin, nil))

	if out, err := exec.Command("docker", "compose", "-f", composeFile, "restart", "artemis").CombinedOutput(); err != nil {
		t.Fatalf("docker compose restart: %v\n%s", err, out)
	}
	deadline := time.Now().Add(60 * time.Second)
	for {
		r, err := http.Get(BaseURL() + "/api/maintenance")
		if err == nil {
			_ = r.Body.Close()
			if r.StatusCode == http.StatusOK {
				break
			}
		}
		if time.Now().After(deadline) {
			t.Fatalf("backend not back after the restart: %v", err)
		}
		time.Sleep(time.Second)
	}

	if s := getMaintenance(t, ""); s.State != "locked" {
		t.Fatalf("after the restart: %+v", s)
	}
	expectLocked(t, Do(t, http.MethodGet, "/api/novels", member.Token, nil))
	decodeMaintenance(t, Do(t, http.MethodDelete, "/api/admin/maintenance", AdminToken(t), nil))
	Expect(t, Do(t, http.MethodGet, "/api/novels", member.Token, nil), http.StatusOK, "")
}
