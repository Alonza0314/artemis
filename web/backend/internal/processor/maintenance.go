package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"net/http"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"
)

// maintenance is the in-memory copy of the maintenance lock (so the
// middleware never reads the DB per request) and the in-flight counter of
// the requests the lock refuses. The process is a single instance; the copy
// is reloaded from the DB after every change.
type maintenance struct {
	mu     sync.RWMutex
	record *context.MaintenanceRecord // nil: none

	// requests that are not exempt from the lock and are still running
	inFlight atomic.Int64

	// the clock; a field so tests can move it
	now func() time.Time
}

func newMaintenance() *maintenance {
	return &maintenance{now: time.Now}
}

func (m *maintenance) current() *context.MaintenanceRecord {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return m.record
}

// stateAt computes the state of record at now: none without a record,
// scheduled before StartsAt, then locking while requests that started
// before the lock are still running, else locked.
func (m *maintenance) stateAt(record *context.MaintenanceRecord, now time.Time) model.MaintenanceState {
	switch {
	case record == nil:
		return model.MaintenanceNone
	case now.Before(record.StartsAt):
		return model.MaintenanceScheduled
	case m.inFlight.Load() > 0:
		return model.MaintenanceLocking
	default:
		return model.MaintenanceLocked
	}
}

// LoadMaintenance reads the stored maintenance lock into memory. The backend
// calls it on start, so a lock set before a restart (a new image) is still
// in force.
func (p *Processor) LoadMaintenance() error {
	record, err := p.GetMaintenance()
	if errors.Is(err, context.ErrMaintenanceNotFound) {
		record, err = nil, nil
	}
	if err != nil {
		return err
	}
	p.maint.mu.Lock()
	p.maint.record = record
	p.maint.mu.Unlock()
	return nil
}

// MaintenanceActive reports whether the lock refuses new requests now
// (locking or locked).
func (p *Processor) MaintenanceActive() bool {
	record := p.maint.current()
	return record != nil && !p.maint.now().Before(record.StartsAt)
}

// EnterRequest is called by the maintenance middleware for every request the
// lock applies to. It counts the request in first and checks the lock
// second, so once the lock is active and the counter reads 0 no such request
// can still be running. ok is false when the lock refuses it; otherwise call
// done when the request is finished.
func (p *Processor) EnterRequest() (done func(), ok bool) {
	p.maint.inFlight.Add(1)
	if p.MaintenanceActive() {
		p.maint.inFlight.Add(-1)
		return nil, false
	}
	return func() { p.maint.inFlight.Add(-1) }, true
}

// MaintenanceStatus is the status as viewer sees it: InFlight and
// ScheduledBy only for a manager (viewer may be nil: signed out).
func (p *Processor) MaintenanceStatus(viewer *model.User) *model.MaintenanceStatus {
	now := p.maint.now()
	record := p.maint.current()
	status := &model.MaintenanceStatus{
		State:      p.maint.stateAt(record, now),
		ServerTime: now.UTC(),
	}
	if record == nil {
		return status
	}
	startsAt, updatedAt := record.StartsAt.UTC(), record.UpdatedAt.UTC()
	status.StartsAt = &startsAt
	status.UpdatedAt = &updatedAt
	status.Message = record.Message
	if status.State.Active() {
		status.LockedAt = &startsAt
	}
	if viewer != nil && viewer.AdminRole == model.AdminRoleManager {
		status.ScheduledBy = record.ScheduledByName
		if status.State.Active() {
			status.InFlight = p.maint.inFlight.Load()
		}
	}
	return status
}

func errInvalidMaintenance(field, detail string) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidMaintenance, detail)
	e.Field = field
	return e
}

func validateMaintenanceMessage(message string) (string, *model.ErrorDetail) {
	message = strings.TrimSpace(message)
	if utf8.RuneCountInString(message) > model.MaxMaintenanceMessageRunes {
		return "", errInvalidMaintenance("message", "The message is longer than 300 characters")
	}
	return message, nil
}

// putMaintenance stores record and reloads the in-memory copy from the DB.
func (p *Processor) putMaintenance(record *context.MaintenanceRecord) *model.ErrorDetail {
	if err := p.PutMaintenance(record); err != nil {
		p.MntLog.Errorf("Failed to store the maintenance lock: %v", err)
		return errInternal("Failed to store the maintenance lock")
	}
	if err := p.LoadMaintenance(); err != nil {
		p.MntLog.Errorf("Failed to reload the maintenance lock: %v", err)
		return errInternal("Failed to reload the maintenance lock")
	}
	return nil
}

// ScheduleMaintenance sets the lock time (or replaces the schedule). A time
// in the past or within 30 seconds locks now; more than 30 days ahead is
// refused. While the lock is active it answers MAINTENANCE_ACTIVE: unlock
// first.
func (p *Processor) ScheduleMaintenance(actor *model.User, req *model.ScheduleMaintenanceRequest) (*model.MaintenanceStatus, *model.ErrorDetail) {
	if req == nil || req.StartsAt.IsZero() {
		return nil, errInvalidMaintenance("startsAt", "startsAt is required (RFC 3339)")
	}
	message, errDetail := validateMaintenanceMessage(req.Message)
	if errDetail != nil {
		return nil, errDetail
	}
	now := p.maint.now()
	if req.StartsAt.After(now.Add(model.MaxMaintenanceLead)) {
		return nil, errInvalidMaintenance("startsAt", "startsAt is more than 30 days ahead")
	}
	if p.MaintenanceActive() {
		return nil, newError(http.StatusConflict, model.ErrCodeMaintenanceActive, "The platform is locked; unlock it first")
	}
	startsAt := req.StartsAt.UTC()
	lockNow := startsAt.Before(now.Add(model.MaintenanceLockNowWithin))
	if lockNow {
		startsAt = now.UTC()
	}
	if errDetail := p.putMaintenance(&context.MaintenanceRecord{
		StartsAt:        startsAt,
		Message:         message,
		ScheduledByID:   actor.ID,
		ScheduledByName: actor.DisplayName,
		UpdatedAt:       now.UTC(),
	}); errDetail != nil {
		return nil, errDetail
	}
	if lockNow {
		p.MntLog.Warnf("Manager %s locked the platform for maintenance now", actor.Username)
	} else {
		p.MntLog.Infof("Manager %s scheduled the maintenance lock for %s", actor.Username, startsAt.Format(time.RFC3339))
	}
	return p.MaintenanceStatus(actor), nil
}

// LockMaintenanceNow locks the platform now. An active lock keeps its start
// time; a non-nil message replaces the stored one.
func (p *Processor) LockMaintenanceNow(actor *model.User, message *string) (*model.MaintenanceStatus, *model.ErrorDetail) {
	now := p.maint.now().UTC()
	record := &context.MaintenanceRecord{StartsAt: now}
	if current := p.maint.current(); current != nil {
		copied := *current
		record = &copied
		if now.Before(record.StartsAt) {
			record.StartsAt = now
		}
	}
	if message != nil {
		cleaned, errDetail := validateMaintenanceMessage(*message)
		if errDetail != nil {
			return nil, errDetail
		}
		record.Message = cleaned
	}
	record.ScheduledByID = actor.ID
	record.ScheduledByName = actor.DisplayName
	record.UpdatedAt = now
	if errDetail := p.putMaintenance(record); errDetail != nil {
		return nil, errDetail
	}
	p.MntLog.Warnf("Manager %s locked the platform for maintenance now", actor.Username)
	return p.MaintenanceStatus(actor), nil
}

// CancelMaintenance cancels a schedule or lifts the lock; idempotent.
func (p *Processor) CancelMaintenance(actor *model.User) (*model.MaintenanceStatus, *model.ErrorDetail) {
	previous := p.maint.current()
	wasActive := p.MaintenanceActive()
	if err := p.ClearMaintenance(); err != nil {
		p.MntLog.Errorf("Failed to clear the maintenance lock: %v", err)
		return nil, errInternal("Failed to clear the maintenance lock")
	}
	if err := p.LoadMaintenance(); err != nil {
		p.MntLog.Errorf("Failed to reload the maintenance lock: %v", err)
		return nil, errInternal("Failed to reload the maintenance lock")
	}
	switch {
	case wasActive:
		p.MntLog.Warnf("Manager %s unlocked the platform", actor.Username)
	case previous != nil:
		p.MntLog.Infof("Manager %s cancelled the maintenance lock scheduled for %s", actor.Username, previous.StartsAt.UTC().Format(time.RFC3339))
	}
	return p.MaintenanceStatus(actor), nil
}
