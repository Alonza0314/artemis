package context

// The bbolt implementation of the levels of DbIf: level credits, their
// per-(user, track) totals and a newest-first index (part of bboltDb, see
// dbBbolt.go).

import (
	"backend/model"
	"bytes"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// level_credits: compositeKey(userId, track + "\x00" + key) ->
	// LevelCreditRecord JSON
	bucketLevelCredits = []byte("level_credits")
	// level_totals: compositeKey(userId, track) -> 8-byte big-endian points
	bucketLevelTotals = []byte("level_totals")
	// level_recent: compositeKey(userId, track + "\x00" + inverted UpdatedAt +
	// key) -> empty; a forward prefix scan is UpdatedAt descending, then Key
	bucketLevelRecent = []byte("level_recent")
)

func levelCreditKey(userID string, track model.LevelTrack, key string) []byte {
	return compositeKey(userID, string(track)+"\x00"+key)
}

func levelRecentPrefix(userID string, track model.LevelTrack) []byte {
	return compositeKey(userID, string(track)+"\x00")
}

// levelRecentKey sorts newer UpdatedAt first: the seconds with the sign bit
// flipped (so signed order is byte order), then the nanoseconds, all
// inverted.
func levelRecentKey(c *LevelCreditRecord) []byte {
	k := levelRecentPrefix(c.UserID, c.Track)
	var ts [12]byte
	binary.BigEndian.PutUint64(ts[:8], ^(uint64(c.UpdatedAt.Unix()) ^ (1 << 63)))
	binary.BigEndian.PutUint32(ts[8:], ^uint32(c.UpdatedAt.Nanosecond()))
	k = append(k, ts[:]...)
	return append(k, c.Key...)
}

func getLevelCreditTx(tx *bbolt.Tx, userID string, track model.LevelTrack, key string) (*LevelCreditRecord, error) {
	data := tx.Bucket(bucketLevelCredits).Get(levelCreditKey(userID, track, key))
	if data == nil {
		return nil, nil
	}
	var c LevelCreditRecord
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("failed to decode level credit %s/%s/%s: %v", userID, track, key, err)
	}
	return &c, nil
}

// putLevelCreditTx stores c and its index entry; old is the stored version
// (nil when new), whose index entry is replaced.
func putLevelCreditTx(tx *bbolt.Tx, c, old *LevelCreditRecord) error {
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to encode level credit %s/%s/%s: %v", c.UserID, c.Track, c.Key, err)
	}
	recent := tx.Bucket(bucketLevelRecent)
	if old != nil {
		if err := recent.Delete(levelRecentKey(old)); err != nil {
			return err
		}
	}
	if err := recent.Put(levelRecentKey(c), []byte{}); err != nil {
		return err
	}
	return tx.Bucket(bucketLevelCredits).Put(levelCreditKey(c.UserID, c.Track, c.Key), data)
}

func getLevelTotalTx(tx *bbolt.Tx, userID string, track model.LevelTrack) int64 {
	data := tx.Bucket(bucketLevelTotals).Get(compositeKey(userID, string(track)))
	if len(data) != 8 {
		return 0
	}
	return int64(binary.BigEndian.Uint64(data))
}

func addLevelTotalTx(tx *bbolt.Tx, userID string, track model.LevelTrack, delta int64) error {
	var v [8]byte
	binary.BigEndian.PutUint64(v[:], uint64(getLevelTotalTx(tx, userID, track)+delta))
	return tx.Bucket(bucketLevelTotals).Put(compositeKey(userID, string(track)), v[:])
}

func (b *bboltDb) RaiseLevelCredits(raises []LevelRaise) ([]int64, error) {
	deltas := make([]int64, len(raises))
	for _, r := range raises {
		if !r.Track.Valid() {
			return nil, fmt.Errorf("%w: %q", ErrInvalidLevelTrack, r.Track)
		}
	}
	err := b.db.Update(func(tx *bbolt.Tx) error {
		known := map[string]bool{}
		for i, r := range raises {
			if r.Points <= 0 {
				continue
			}
			if !known[r.UserID] {
				if _, err := getUserTx(tx, r.UserID); err != nil {
					return err
				}
				known[r.UserID] = true
			}
			old, err := getLevelCreditTx(tx, r.UserID, r.Track, r.Key)
			if err != nil {
				return err
			}
			var c LevelCreditRecord
			if old == nil {
				c = LevelCreditRecord{UserID: r.UserID, Track: r.Track, Key: r.Key, NovelID: r.NovelID, Points: r.Points, CreatedAt: r.At, UpdatedAt: r.At}
				deltas[i] = r.Points
			} else {
				if old.Points >= r.Points {
					continue
				}
				c = *old
				deltas[i] = r.Points - old.Points
				c.Points, c.UpdatedAt = r.Points, r.At
				if r.NovelID != "" {
					c.NovelID = r.NovelID
				}
			}
			if err := putLevelCreditTx(tx, &c, old); err != nil {
				return err
			}
			if err := addLevelTotalTx(tx, r.UserID, r.Track, deltas[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return deltas, nil
}

func (b *bboltDb) GetLevelTotals(userID string) (map[model.LevelTrack]int64, error) {
	out := map[model.LevelTrack]int64{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		for _, track := range []model.LevelTrack{model.LevelTrackReader, model.LevelTrackAuthor} {
			if tx.Bucket(bucketLevelTotals).Get(compositeKey(userID, string(track))) != nil {
				out[track] = getLevelTotalTx(tx, userID, track)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) ListRecentLevelCredits(userID string, track model.LevelTrack, limit int) ([]*LevelCreditRecord, error) {
	out := []*LevelCreditRecord{}
	if limit <= 0 {
		return out, nil
	}
	err := b.db.View(func(tx *bbolt.Tx) error {
		prefix := levelRecentPrefix(userID, track)
		c := tx.Bucket(bucketLevelRecent).Cursor()
		for k, _ := c.Seek(prefix); k != nil && len(out) < limit; k, _ = c.Next() {
			if len(k) < len(prefix)+12 || !bytes.HasPrefix(k, prefix) {
				break
			}
			credit, err := getLevelCreditTx(tx, userID, track, string(k[len(prefix)+12:]))
			if err != nil {
				return err
			}
			if credit != nil {
				out = append(out, credit)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) ListLevelTotals(track model.LevelTrack) ([]LevelTotal, error) {
	if !track.Valid() {
		return nil, fmt.Errorf("%w: %q", ErrInvalidLevelTrack, track)
	}
	out := []LevelTotal{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		recent := tx.Bucket(bucketLevelRecent).Cursor()
		return tx.Bucket(bucketLevelTotals).ForEach(func(k, v []byte) error {
			// compositeKey(userId, track)
			if len(k) < 4 || len(v) != 8 {
				return nil
			}
			n := int(binary.BigEndian.Uint32(k[:4]))
			if len(k) != 4+n+len(track) || string(k[4+n:]) != string(track) {
				return nil
			}
			points := int64(binary.BigEndian.Uint64(v))
			if points <= 0 {
				return nil
			}
			userID := string(k[4 : 4+n])
			t := LevelTotal{UserID: userID, Points: points}
			// the newest credit comes first in level_recent
			prefix := levelRecentPrefix(userID, track)
			if rk, _ := recent.Seek(prefix); rk != nil && bytes.HasPrefix(rk, prefix) && len(rk) >= len(prefix)+12 {
				ts := rk[len(prefix):]
				secs := int64(^binary.BigEndian.Uint64(ts[:8]) ^ (1 << 63))
				nanos := int64(^binary.BigEndian.Uint32(ts[8:12]))
				t.ReachedAt = time.Unix(secs, nanos).UTC()
			}
			out = append(out, t)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out, nil
}

// ---- snapshot / restore ----

func snapshotLevelsTx(tx *bbolt.Tx, credits *[]*LevelCreditRecord) error {
	if err := tx.Bucket(bucketLevelCredits).ForEach(func(k, v []byte) error {
		var c LevelCreditRecord
		if err := json.Unmarshal(v, &c); err != nil {
			return fmt.Errorf("failed to decode level credit %x: %v", k, err)
		}
		*credits = append(*credits, &c)
		return nil
	}); err != nil {
		return err
	}
	// keys are length-prefixed, so their byte order is not the documented
	// order; sort explicitly
	sort.SliceStable(*credits, func(i, j int) bool { return levelCreditSnapshotLess((*credits)[i], (*credits)[j]) })
	return nil
}

// restoreLevelsTx stores the credits of s and rebuilds the index and the
// totals from them.
func restoreLevelsTx(tx *bbolt.Tx, s *Snapshot) error {
	type total struct {
		user  string
		track model.LevelTrack
	}
	totals := map[total]int64{}
	for _, c := range s.LevelCredits {
		if err := putLevelCreditTx(tx, c, nil); err != nil {
			return err
		}
		totals[total{c.UserID, c.Track}] += c.Points
	}
	for t, points := range totals {
		if err := addLevelTotalTx(tx, t.user, t.track, points); err != nil {
			return err
		}
	}
	return nil
}
