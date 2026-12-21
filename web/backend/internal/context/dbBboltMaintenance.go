package context

// The bbolt implementation of the maintenance lock of DbIf (part of bboltDb,
// see dbBbolt.go).

import (
	"encoding/json"
	"fmt"

	"go.etcd.io/bbolt"
)

var (
	// maintenance: "current" -> MaintenanceRecord JSON. Operational state:
	// not in allBuckets, so Restore leaves it alone
	bucketMaintenance = []byte("maintenance")

	maintenanceKey = []byte("current")
)

// operationalBuckets are created on open like allBuckets, but are not
// platform data: Snapshot does not read them and Restore does not clear them.
var operationalBuckets = [][]byte{bucketMaintenance, bucketAnalyticsMinutes, bucketAnalyticsHours}

func (b *bboltDb) GetMaintenance() (*MaintenanceRecord, error) {
	var out *MaintenanceRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		data := tx.Bucket(bucketMaintenance).Get(maintenanceKey)
		if data == nil {
			return ErrMaintenanceNotFound
		}
		var m MaintenanceRecord
		if err := json.Unmarshal(data, &m); err != nil {
			return fmt.Errorf("failed to decode the maintenance lock: %v", err)
		}
		out = &m
		return nil
	})
	return out, err
}

func (b *bboltDb) PutMaintenance(m *MaintenanceRecord) error {
	if m == nil {
		return fmt.Errorf("nil maintenance record")
	}
	if m.StartsAt.IsZero() {
		return fmt.Errorf("maintenance record without a start time")
	}
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to encode the maintenance lock: %v", err)
	}
	// bbolt commits (and fsyncs) every Update transaction, so the lock is on
	// disk when this returns
	return b.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketMaintenance).Put(maintenanceKey, data)
	})
}

func (b *bboltDb) ClearMaintenance() error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketMaintenance).Delete(maintenanceKey)
	})
}
