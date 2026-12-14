package model

import "time"

// MaintenanceState is the state of the maintenance lock, computed from the
// stored lock and the clock on every check.
type MaintenanceState string

const (
	// normal
	MaintenanceNone MaintenanceState = "none"
	// a lock time is set in the future; everything still works
	MaintenanceScheduled MaintenanceState = "scheduled"
	// locked; requests that started before the lock are still running
	MaintenanceLocking MaintenanceState = "locking"
	// locked and nothing is running any more: safe to deploy
	MaintenanceLocked MaintenanceState = "locked"
)

// Active reports whether new requests are refused.
func (s MaintenanceState) Active() bool {
	return s == MaintenanceLocking || s == MaintenanceLocked
}

const (
	// MaxMaintenanceMessageRunes is the longest message of a lock
	MaxMaintenanceMessageRunes = 300
	// MaxMaintenanceLead is how far ahead a lock can be scheduled
	MaxMaintenanceLead = 30 * 24 * time.Hour
	// MaintenanceLockNowWithin: a lock time closer than this (or past)
	// locks now
	MaintenanceLockNowWithin = 30 * time.Second
)

// MaintenanceStatus answers GET /api/maintenance and the admin routes.
// InFlight and ScheduledBy are filled for managers only.
type MaintenanceStatus struct {
	State       MaintenanceState `json:"state"`
	StartsAt    *time.Time       `json:"startsAt,omitempty"`
	LockedAt    *time.Time       `json:"lockedAt,omitempty"`
	Message     string           `json:"message"`
	InFlight    int64            `json:"inFlight"`
	ScheduledBy string           `json:"scheduledBy,omitempty"`
	UpdatedAt   *time.Time       `json:"updatedAt,omitempty"`
	ServerTime  time.Time        `json:"serverTime"`
}

// ScheduleMaintenanceRequest is the body of PUT /api/admin/maintenance.
type ScheduleMaintenanceRequest struct {
	StartsAt time.Time `json:"startsAt"`
	Message  string    `json:"message"`
}

// LockMaintenanceRequest is the optional body of POST
// /api/admin/maintenance/lock; a non-nil Message replaces the stored one.
type LockMaintenanceRequest struct {
	Message *string `json:"message"`
}

// VersionInfo answers GET /api/version.
type VersionInfo struct {
	Version   string    `json:"version"`
	Commit    string    `json:"commit"`
	BuildTime string    `json:"buildTime"`
	StartedAt time.Time `json:"startedAt"`
}
