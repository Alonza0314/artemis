package processor

import (
	"backend/model"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// fakeClock moves the maintenance clock of p by hand.
type fakeClock struct{ t time.Time }

func (c *fakeClock) now() time.Time { return c.t }

func withFakeClock(p *Processor) *fakeClock {
	clock := &fakeClock{t: time.Date(2026, 12, 14, 9, 0, 0, 0, time.UTC)}
	p.maint.now = clock.now
	return clock
}

func TestMaintenanceScheduledBecomesLockedByTheClock(t *testing.T) {
	p := newTestProcessor(t)
	clock := withFakeClock(p)
	admin := adminUser(t, p)
	reader := mustRegister(t, p, "reader", "password")

	if s := p.MaintenanceStatus(nil); s.State != model.MaintenanceNone || s.StartsAt != nil || s.UpdatedAt != nil {
		t.Fatalf("initial %+v", s)
	}

	startsAt := clock.t.Add(10 * time.Minute)
	s, errDetail := p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: startsAt, Message: "  v2  "})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if s.State != model.MaintenanceScheduled || !s.StartsAt.Equal(startsAt) || s.LockedAt != nil || s.Message != "v2" || s.ScheduledBy == "" {
		t.Fatalf("scheduled %+v", s)
	}
	if done, ok := p.EnterRequest(); !ok {
		t.Fatal("a scheduled lock refused a request")
	} else {
		done()
	}

	// members see no in-flight count and no name
	if s := p.MaintenanceStatus(reader); s.ScheduledBy != "" || s.InFlight != 0 {
		t.Fatalf("member view %+v", s)
	}

	clock.t = startsAt
	if !p.MaintenanceActive() {
		t.Fatal("not active at startsAt")
	}
	s = p.MaintenanceStatus(admin)
	if s.State != model.MaintenanceLocked || s.LockedAt == nil || !s.LockedAt.Equal(startsAt) {
		t.Fatalf("locked %+v", s)
	}
	if _, ok := p.EnterRequest(); ok {
		t.Fatal("an active lock let a request in")
	}
	if got := p.maint.inFlight.Load(); got != 0 {
		t.Fatalf("a refused request stayed counted: %d", got)
	}
}

func TestMaintenanceInFlightDrainsToLocked(t *testing.T) {
	p := newTestProcessor(t)
	clock := withFakeClock(p)
	admin := adminUser(t, p)
	reader := mustRegister(t, p, "reader", "password")

	if _, errDetail := p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(time.Minute)}); errDetail != nil {
		t.Fatal(errDetail)
	}
	// two requests start before the lock
	done1, ok1 := p.EnterRequest()
	done2, ok2 := p.EnterRequest()
	if !ok1 || !ok2 {
		t.Fatal("refused before the lock")
	}
	clock.t = clock.t.Add(time.Minute)
	if s := p.MaintenanceStatus(admin); s.State != model.MaintenanceLocking || s.InFlight != 2 {
		t.Fatalf("locking %+v", s)
	}
	if s := p.MaintenanceStatus(reader); s.State != model.MaintenanceLocking || s.InFlight != 0 {
		t.Fatalf("member view %+v", s)
	}
	done1()
	if s := p.MaintenanceStatus(admin); s.State != model.MaintenanceLocking || s.InFlight != 1 {
		t.Fatalf("one left %+v", s)
	}
	done2()
	if s := p.MaintenanceStatus(admin); s.State != model.MaintenanceLocked || s.InFlight != 0 {
		t.Fatalf("drained %+v", s)
	}
}

func TestMaintenanceScheduleValidation(t *testing.T) {
	p := newTestProcessor(t)
	clock := withFakeClock(p)
	admin := adminUser(t, p)

	cases := []struct {
		name  string
		req   *model.ScheduleMaintenanceRequest
		field string
	}{
		{"missing time", &model.ScheduleMaintenanceRequest{}, "startsAt"},
		{"too far ahead", &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(31 * 24 * time.Hour)}, "startsAt"},
		{"long message", &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(time.Hour), Message: strings.Repeat("字", 301)}, "message"},
	}
	for _, tc := range cases {
		_, errDetail := p.ScheduleMaintenance(admin, tc.req)
		if errDetail == nil || errDetail.HttpStatus != http.StatusBadRequest || errDetail.Code != model.ErrCodeInvalidMaintenance || errDetail.Field != tc.field {
			t.Fatalf("%s: %+v", tc.name, errDetail)
		}
	}
	// 300 runes and exactly 30 days are fine
	if _, errDetail := p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(30 * 24 * time.Hour), Message: strings.Repeat("字", 300)}); errDetail != nil {
		t.Fatal(errDetail)
	}

	// within 30 seconds (or past) locks now
	if _, errDetail := p.CancelMaintenance(admin); errDetail != nil {
		t.Fatal(errDetail)
	}
	s, errDetail := p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(20 * time.Second)})
	if errDetail != nil || s.State != model.MaintenanceLocked || !s.StartsAt.Equal(clock.t) {
		t.Fatalf("near future: %+v %+v", s, errDetail)
	}
	// rescheduling an active lock is refused
	_, errDetail = p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(time.Hour)})
	if errDetail == nil || errDetail.HttpStatus != http.StatusConflict || errDetail.Code != model.ErrCodeMaintenanceActive {
		t.Fatalf("reschedule while locked: %+v", errDetail)
	}
}

func TestMaintenanceLockNowAndCancel(t *testing.T) {
	p := newTestProcessor(t)
	clock := withFakeClock(p)
	admin := adminUser(t, p)

	// a schedule's message is kept by lock-now without a message
	if _, errDetail := p.ScheduleMaintenance(admin, &model.ScheduleMaintenanceRequest{StartsAt: clock.t.Add(time.Hour), Message: "upgrade"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	s, errDetail := p.LockMaintenanceNow(admin, nil)
	if errDetail != nil || s.State != model.MaintenanceLocked || !s.StartsAt.Equal(clock.t) || s.Message != "upgrade" {
		t.Fatalf("lock now: %+v %+v", s, errDetail)
	}
	// locking again later keeps the start time; a message replaces it
	lockedAt := clock.t
	clock.t = clock.t.Add(5 * time.Minute)
	message := "new"
	s, errDetail = p.LockMaintenanceNow(admin, &message)
	if errDetail != nil || !s.LockedAt.Equal(lockedAt) || s.Message != "new" {
		t.Fatalf("lock again: %+v %+v", s, errDetail)
	}

	s, errDetail = p.CancelMaintenance(admin)
	if errDetail != nil || s.State != model.MaintenanceNone || s.StartsAt != nil {
		t.Fatalf("unlock: %+v %+v", s, errDetail)
	}
	// idempotent
	if s, errDetail = p.CancelMaintenance(admin); errDetail != nil || s.State != model.MaintenanceNone {
		t.Fatalf("second unlock: %+v %+v", s, errDetail)
	}
	if !p.MaintenanceStatus(nil).ServerTime.Equal(clock.t) {
		t.Fatal("server time is not the clock")
	}
}

func TestMaintenanceSurvivesReopen(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "test.db")
	p := newTestProcessorAt(t, dbPath)
	admin := adminUser(t, p)
	if _, errDetail := p.LockMaintenanceNow(admin, nil); errDetail != nil {
		t.Fatal(errDetail)
	}
	p.Release()

	// a new process (docker compose up with a new image) on the same file
	reopened := newTestProcessorAt(t, dbPath)
	t.Cleanup(reopened.Release)
	if err := reopened.LoadMaintenance(); err != nil {
		t.Fatal(err)
	}
	if s := reopened.MaintenanceStatus(nil); s.State != model.MaintenanceLocked {
		t.Fatalf("after reopen: %+v", s)
	}
	if _, ok := reopened.EnterRequest(); ok {
		t.Fatal("the reopened processor let a request in")
	}
	if _, errDetail := reopened.CancelMaintenance(adminUser(t, reopened)); errDetail != nil {
		t.Fatal(errDetail)
	}
	if reopened.MaintenanceActive() {
		t.Fatal("still active after unlock")
	}
}
