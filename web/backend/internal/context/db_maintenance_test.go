package context

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the maintenance lock. They run for every implementation
// through TestDbContract.

var maintenanceBase = time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)

func newMaintenance(startsAt time.Time, message string) *MaintenanceRecord {
	return &MaintenanceRecord{
		StartsAt:        startsAt,
		Message:         message,
		ScheduledByID:   "id-manager",
		ScheduledByName: "Manager",
		UpdatedAt:       maintenanceBase,
	}
}

var maintenanceContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"maintenance: none at first, put, replace, clear (idempotent)", func(t *testing.T, db DbIf) {
		if m, err := db.GetMaintenance(); !errors.Is(err, ErrMaintenanceNotFound) || m != nil {
			t.Fatalf("empty: %+v %v", m, err)
		}
		if err := db.ClearMaintenance(); err != nil {
			t.Fatalf("clear when none: %v", err)
		}

		first := newMaintenance(maintenanceBase.Add(time.Hour), "upgrade")
		if err := db.PutMaintenance(first); err != nil {
			t.Fatal(err)
		}
		got, err := db.GetMaintenance()
		if err != nil || !got.StartsAt.Equal(first.StartsAt) || got.Message != "upgrade" ||
			got.ScheduledByID != "id-manager" || got.ScheduledByName != "Manager" || !got.UpdatedAt.Equal(maintenanceBase) {
			t.Fatalf("get: %+v %v", got, err)
		}

		second := newMaintenance(maintenanceBase.Add(2*time.Hour), "")
		if err := db.PutMaintenance(second); err != nil {
			t.Fatal(err)
		}
		if got, err := db.GetMaintenance(); err != nil || !got.StartsAt.Equal(second.StartsAt) || got.Message != "" {
			t.Fatalf("replaced: %+v %v", got, err)
		}

		if err := db.ClearMaintenance(); err != nil {
			t.Fatal(err)
		}
		if _, err := db.GetMaintenance(); !errors.Is(err, ErrMaintenanceNotFound) {
			t.Fatalf("after clear: %v", err)
		}
		if err := db.ClearMaintenance(); err != nil {
			t.Fatalf("second clear: %v", err)
		}
	}},
	{"maintenance: nil or zero start time is refused", func(t *testing.T, db DbIf) {
		if err := db.PutMaintenance(nil); err == nil {
			t.Fatal("nil record accepted")
		}
		if err := db.PutMaintenance(newMaintenance(time.Time{}, "x")); err == nil {
			t.Fatal("zero start time accepted")
		}
		if _, err := db.GetMaintenance(); !errors.Is(err, ErrMaintenanceNotFound) {
			t.Fatalf("a refused put stored something: %v", err)
		}
	}},
	{"maintenance: not in Snapshot, untouched by Restore", func(t *testing.T, db DbIf) {
		mustCreate(t, db, newRecord("mt-manager", model.AdminRoleManager))
		lock := newMaintenance(maintenanceBase, "deploying")
		if err := db.PutMaintenance(lock); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		// restoring a snapshot (taken while locked) keeps the lock
		if err := db.Restore(snap); err != nil {
			t.Fatalf("restore: %v", err)
		}
		got, err := db.GetMaintenance()
		if err != nil || !got.StartsAt.Equal(lock.StartsAt) || got.Message != "deploying" {
			t.Fatalf("lock after restore: %+v %v", got, err)
		}

		// and restoring while unlocked does not lock
		if err := db.ClearMaintenance(); err != nil {
			t.Fatal(err)
		}
		if err := db.Restore(snap); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if _, err := db.GetMaintenance(); !errors.Is(err, ErrMaintenanceNotFound) {
			t.Fatalf("restore set a lock: %v", err)
		}

		// Snapshot has no field for it
		if _, ok := reflect.TypeOf(Snapshot{}).FieldByName("Maintenance"); ok {
			t.Fatal("Snapshot must not carry the maintenance lock")
		}
	}},
}
