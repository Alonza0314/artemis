package context

// The bbolt implementation of the platform analytics of DbIf (part of
// bboltDb, see dbBbolt.go).

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// analytics_minutes / analytics_hours: start time (UTC, RFC 3339) ->
	// AnalyticsPointRecord JSON; the fixed-length times sort as bytes.
	// Operational (see operationalBuckets): not in a Snapshot
	bucketAnalyticsMinutes = []byte("analytics_minutes")
	bucketAnalyticsHours   = []byte("analytics_hours")
	// analytics_days: YYYY-MM-DD -> AnalyticsDayRecord JSON
	bucketAnalyticsDays = []byte("analytics_days")
	// analytics_member_days: compositeKey(date, userId) ->
	// AnalyticsMemberDayRecord JSON; a day's members are a prefix scan and,
	// the dates being of one length, the keys sort by date
	bucketAnalyticsMemberDays = []byte("analytics_member_days")
)

const analyticsTimeLayout = "2006-01-02T15:04:05Z"

func analyticsPointBucket(g AnalyticsGranularity) ([]byte, time.Duration, error) {
	switch g {
	case AnalyticsMinute:
		return bucketAnalyticsMinutes, time.Minute, nil
	case AnalyticsHour:
		return bucketAnalyticsHours, time.Hour, nil
	}
	return nil, 0, fmt.Errorf("unknown analytics granularity %q", g)
}

func analyticsTimeKey(t time.Time, unit time.Duration) []byte {
	return []byte(t.UTC().Truncate(unit).Format(analyticsTimeLayout))
}

func (b *bboltDb) PutAnalyticsPoint(g AnalyticsGranularity, r *AnalyticsPointRecord) error {
	name, unit, err := analyticsPointBucket(g)
	if err != nil {
		return err
	}
	if r == nil || r.Time.IsZero() {
		return fmt.Errorf("analytics point without a time")
	}
	stored := *r
	stored.Time = r.Time.UTC().Truncate(unit)
	data, err := json.Marshal(&stored)
	if err != nil {
		return fmt.Errorf("failed to encode analytics point: %v", err)
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		return tx.Bucket(name).Put(analyticsTimeKey(stored.Time, unit), data)
	})
}

func (b *bboltDb) ListAnalyticsPoints(g AnalyticsGranularity, from, to time.Time) ([]*AnalyticsPointRecord, error) {
	name, _, err := analyticsPointBucket(g)
	if err != nil {
		return nil, err
	}
	out := []*AnalyticsPointRecord{}
	start := []byte(from.UTC().Format(analyticsTimeLayout))
	end := []byte(to.UTC().Format(analyticsTimeLayout))
	err = b.db.View(func(tx *bbolt.Tx) error {
		c := tx.Bucket(name).Cursor()
		for k, v := c.Seek(start); k != nil && bytes.Compare(k, end) < 0; k, v = c.Next() {
			var r AnalyticsPointRecord
			if err := json.Unmarshal(v, &r); err != nil {
				return fmt.Errorf("failed to decode analytics point %s: %v", k, err)
			}
			// a from inside a minute or hour skips the point it starts in
			if r.Time.Before(from) {
				continue
			}
			out = append(out, &r)
		}
		return nil
	})
	return out, err
}

func (b *bboltDb) PruneAnalyticsPoints(g AnalyticsGranularity, before time.Time) error {
	name, _, err := analyticsPointBucket(g)
	if err != nil {
		return err
	}
	end := []byte(before.UTC().Format(analyticsTimeLayout))
	return b.db.Update(func(tx *bbolt.Tx) error {
		return deleteBefore(tx.Bucket(name), end)
	})
}

// deleteBefore removes every key of bucket that sorts before end.
func deleteBefore(bucket *bbolt.Bucket, end []byte) error {
	var keys [][]byte
	c := bucket.Cursor()
	for k, _ := c.First(); k != nil && bytes.Compare(k, end) < 0; k, _ = c.Next() {
		keys = append(keys, bytes.Clone(k))
	}
	for _, k := range keys {
		if err := bucket.Delete(k); err != nil {
			return err
		}
	}
	return nil
}

func putAnalyticsDayTx(tx *bbolt.Tx, r *AnalyticsDayRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to encode analytics day %s: %v", r.Date, err)
	}
	return tx.Bucket(bucketAnalyticsDays).Put([]byte(r.Date), data)
}

func (b *bboltDb) PutAnalyticsDay(r *AnalyticsDayRecord) error {
	if r == nil || !validAnalyticsDate(r.Date) {
		date := ""
		if r != nil {
			date = r.Date
		}
		return fmt.Errorf("%w: %q", ErrInvalidAnalyticsDay, date)
	}
	return b.db.Update(func(tx *bbolt.Tx) error { return putAnalyticsDayTx(tx, r) })
}

func (b *bboltDb) ListAnalyticsDays(from, to string) ([]*AnalyticsDayRecord, error) {
	out := []*AnalyticsDayRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		c := tx.Bucket(bucketAnalyticsDays).Cursor()
		for k, v := c.Seek([]byte(from)); k != nil && string(k) <= to; k, v = c.Next() {
			var r AnalyticsDayRecord
			if err := json.Unmarshal(v, &r); err != nil {
				return fmt.Errorf("failed to decode analytics day %s: %v", k, err)
			}
			out = append(out, &r)
		}
		return nil
	})
	return out, err
}

func memberDayDate(k []byte) string {
	if len(k) < 4 {
		return ""
	}
	n := int(binary.BigEndian.Uint32(k[:4]))
	if len(k) < 4+n {
		return ""
	}
	return string(k[4 : 4+n])
}

func putAnalyticsMemberDayTx(tx *bbolt.Tx, r *AnalyticsMemberDayRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to encode analytics member day %s/%s: %v", r.Date, r.UserID, err)
	}
	return tx.Bucket(bucketAnalyticsMemberDays).Put(compositeKey(r.Date, r.UserID), data)
}

func (b *bboltDb) PutAnalyticsMemberDay(r *AnalyticsMemberDayRecord) error {
	if r == nil || !validAnalyticsDate(r.Date) {
		return fmt.Errorf("%w: invalid member day", ErrInvalidAnalyticsDay)
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, r.UserID); err != nil {
			return err
		}
		merged := *r
		if data := tx.Bucket(bucketAnalyticsMemberDays).Get(compositeKey(r.Date, r.UserID)); data != nil {
			var old AnalyticsMemberDayRecord
			if err := json.Unmarshal(data, &old); err != nil {
				return fmt.Errorf("failed to decode analytics member day %s/%s: %v", r.Date, r.UserID, err)
			}
			merged.Visited = merged.Visited || old.Visited
			merged.Read = merged.Read || old.Read
			merged.Wrote = merged.Wrote || old.Wrote
		}
		return putAnalyticsMemberDayTx(tx, &merged)
	})
}

func listAnalyticsMemberDaysTx(tx *bbolt.Tx, from, to string) ([]*AnalyticsMemberDayRecord, error) {
	out := []*AnalyticsMemberDayRecord{}
	c := tx.Bucket(bucketAnalyticsMemberDays).Cursor()
	for k, v := c.Seek(compositeKey(from, "")); k != nil; k, v = c.Next() {
		if date := memberDayDate(k); date > to {
			break
		}
		var r AnalyticsMemberDayRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return nil, fmt.Errorf("failed to decode analytics member day %x: %v", k, err)
		}
		out = append(out, &r)
	}
	return out, nil
}

func (b *bboltDb) ListAnalyticsMemberDays(from, to string) ([]*AnalyticsMemberDayRecord, error) {
	var out []*AnalyticsMemberDayRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = listAnalyticsMemberDaysTx(tx, from, to)
		return err
	})
	return out, err
}

func (b *bboltDb) PruneAnalyticsMemberDays(before string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		return deleteBefore(tx.Bucket(bucketAnalyticsMemberDays), compositeKey(before, ""))
	})
}

// ---- snapshot / restore ----

func snapshotAnalyticsTx(tx *bbolt.Tx, days *[]*AnalyticsDayRecord, members *[]*AnalyticsMemberDayRecord) error {
	if err := tx.Bucket(bucketAnalyticsDays).ForEach(func(k, v []byte) error {
		var r AnalyticsDayRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode analytics day %s: %v", k, err)
		}
		*days = append(*days, &r)
		return nil
	}); err != nil {
		return err
	}
	all, err := listAnalyticsMemberDaysTx(tx, "", "9999-99-99")
	if err != nil {
		return err
	}
	*members = append(*members, all...)
	return nil
}

func restoreAnalyticsTx(tx *bbolt.Tx, s *Snapshot) error {
	for _, d := range s.AnalyticsDays {
		if err := putAnalyticsDayTx(tx, d); err != nil {
			return err
		}
	}
	for _, m := range s.AnalyticsMemberDays {
		if err := putAnalyticsMemberDayTx(tx, m); err != nil {
			return err
		}
	}
	return nil
}
