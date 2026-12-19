package context

// The bbolt implementation of the reading statistics of DbIf: reading
// progress and daily activity (part of bboltDb, see dbBbolt.go).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"

	"go.etcd.io/bbolt"
)

var (
	// reading_progress: compositeKey(novelId, userId) -> ReadingProgressRecord
	// JSON; a novel's readers are a prefix scan
	bucketReadingProgress = []byte("reading_progress")
	// reading_by_user: compositeKey(userId, novelId) -> empty; the index of a
	// user's progress
	bucketReadingByUser = []byte("reading_by_user")
	// daily_activity: compositeKey(userId, date) -> DailyActivityRecord JSON;
	// YYYY-MM-DD dates sort as bytes, so a prefix scan is Date ascending
	bucketDailyActivity = []byte("daily_activity")
)

func getReadingProgressTx(tx *bbolt.Tx, novelID, userID string) (*ReadingProgressRecord, error) {
	data := tx.Bucket(bucketReadingProgress).Get(compositeKey(novelID, userID))
	if data == nil {
		return nil, nil
	}
	var r ReadingProgressRecord
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("failed to decode reading progress %s/%s: %v", novelID, userID, err)
	}
	if r.Chapters == nil {
		r.Chapters = map[string]ReadingChapterRecord{}
	}
	return &r, nil
}

func putReadingProgressTx(tx *bbolt.Tx, r *ReadingProgressRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to encode reading progress %s/%s: %v", r.NovelID, r.UserID, err)
	}
	if err := tx.Bucket(bucketReadingByUser).Put(compositeKey(r.UserID, r.NovelID), []byte{}); err != nil {
		return err
	}
	return tx.Bucket(bucketReadingProgress).Put(compositeKey(r.NovelID, r.UserID), data)
}

// deleteNovelReadingTx removes every member's progress of novelID and its
// index entries.
func deleteNovelReadingTx(tx *bbolt.Tx, novelID string) error {
	var users []string
	if err := scanPrefix(tx.Bucket(bucketReadingProgress), compositeKey(novelID, ""), func(_, v []byte) error {
		var r ReadingProgressRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode reading progress of %s: %v", novelID, err)
		}
		users = append(users, r.UserID)
		return nil
	}); err != nil {
		return err
	}
	byUser := tx.Bucket(bucketReadingByUser)
	for _, u := range users {
		if err := byUser.Delete(compositeKey(u, novelID)); err != nil {
			return err
		}
	}
	return deletePrefix(tx.Bucket(bucketReadingProgress), compositeKey(novelID, ""))
}

func getActivityTx(tx *bbolt.Tx, userID, date string) (*DailyActivityRecord, error) {
	data := tx.Bucket(bucketDailyActivity).Get(compositeKey(userID, date))
	if data == nil {
		return &DailyActivityRecord{UserID: userID, Date: date}, nil
	}
	var a DailyActivityRecord
	if err := json.Unmarshal(data, &a); err != nil {
		return nil, fmt.Errorf("failed to decode activity %s/%s: %v", userID, date, err)
	}
	return &a, nil
}

func putActivityTx(tx *bbolt.Tx, a *DailyActivityRecord) error {
	data, err := json.Marshal(a)
	if err != nil {
		return fmt.Errorf("failed to encode activity %s/%s: %v", a.UserID, a.Date, err)
	}
	return tx.Bucket(bucketDailyActivity).Put(compositeKey(a.UserID, a.Date), data)
}

// pruneActivityTx removes the oldest days of userID beyond
// MaxActivityDaysPerUser.
func pruneActivityTx(tx *bbolt.Tx, userID string) error {
	bucket := tx.Bucket(bucketDailyActivity)
	var keys [][]byte
	if err := scanPrefix(bucket, compositeKey(userID, ""), func(k, _ []byte) error {
		keys = append(keys, bytes.Clone(k))
		return nil
	}); err != nil {
		return err
	}
	for i := 0; i < len(keys)-MaxActivityDaysPerUser; i++ {
		if err := bucket.Delete(keys[i]); err != nil {
			return err
		}
	}
	return nil
}

func (b *bboltDb) RecordChapterRead(r ChapterRead) (bool, error) {
	first := false
	err := b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, r.UserID); err != nil {
			return err
		}
		if _, err := getNovelTx(tx, r.NovelID); err != nil {
			return err
		}
		p, err := getReadingProgressTx(tx, r.NovelID, r.UserID)
		if err != nil {
			return err
		}
		if p == nil {
			p = &ReadingProgressRecord{UserID: r.UserID, NovelID: r.NovelID, Chapters: map[string]ReadingChapterRecord{}}
		}
		if !p.HasReads() {
			// new, or only a position so far: this is the first read
			p.FirstReadAt = r.At
		}
		ch, seen := p.Chapters[r.ChapterID]
		first = !seen
		if first {
			ch.Words = r.Words
		}
		ch.ReadAt = r.At
		p.Chapters[r.ChapterID] = ch
		p.LastChapterID, p.LastReadAt = r.ChapterID, r.At
		if err := putReadingProgressTx(tx, p); err != nil {
			return err
		}
		day, err := getActivityTx(tx, r.UserID, r.Date)
		if err != nil {
			return err
		}
		day.ReadingDay = true
		if first {
			day.WordsRead += r.Words
			day.ChaptersRead++
		}
		if err := putActivityTx(tx, day); err != nil {
			return err
		}
		return pruneActivityTx(tx, r.UserID)
	})
	if err != nil {
		return false, err
	}
	return first, nil
}

func (b *bboltDb) AddWordsWritten(userID, date string, words int) error {
	if words <= 0 {
		return nil
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, userID); err != nil {
			return err
		}
		day, err := getActivityTx(tx, userID, date)
		if err != nil {
			return err
		}
		day.WordsWritten += words
		if err := putActivityTx(tx, day); err != nil {
			return err
		}
		return pruneActivityTx(tx, userID)
	})
}

func (b *bboltDb) SaveReadingPosition(r ReadingPosition) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, r.UserID); err != nil {
			return err
		}
		if _, err := getNovelTx(tx, r.NovelID); err != nil {
			return err
		}
		p, err := getReadingProgressTx(tx, r.NovelID, r.UserID)
		if err != nil {
			return err
		}
		if p == nil {
			p = &ReadingProgressRecord{UserID: r.UserID, NovelID: r.NovelID, Chapters: map[string]ReadingChapterRecord{}}
		}
		p.PositionChapterID, p.PositionProgress, p.PositionAt = r.ChapterID, r.Progress, r.At
		return putReadingProgressTx(tx, p)
	})
}

func (b *bboltDb) GetReadingProgress(userID, novelID string) (*ReadingProgressRecord, error) {
	var out *ReadingProgressRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		p, err := getReadingProgressTx(tx, novelID, userID)
		if err != nil {
			return err
		}
		if p == nil {
			return ErrReadingProgressNotFound
		}
		out = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) ListReadingProgressByUser(userID string) ([]*ReadingProgressRecord, error) {
	out := []*ReadingProgressRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		prefix := compositeKey(userID, "")
		return scanPrefix(tx.Bucket(bucketReadingByUser), prefix, func(k, _ []byte) error {
			p, err := getReadingProgressTx(tx, string(k[len(prefix):]), userID)
			if err != nil {
				return err
			}
			if p != nil {
				out = append(out, p)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return readingProgressLess(out[i], out[j]) })
	return out, nil
}

func (b *bboltDb) ListReadingProgressByNovel(novelID string) ([]*ReadingProgressRecord, error) {
	out := []*ReadingProgressRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return scanPrefix(tx.Bucket(bucketReadingProgress), compositeKey(novelID, ""), func(_, v []byte) error {
			var r ReadingProgressRecord
			if err := json.Unmarshal(v, &r); err != nil {
				return fmt.Errorf("failed to decode reading progress of %s: %v", novelID, err)
			}
			if r.Chapters == nil {
				r.Chapters = map[string]ReadingChapterRecord{}
			}
			out = append(out, &r)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	// the key suffix is the user id, so this is UserID order already; sort
	// anyway so the contract does not depend on the key layout
	sort.SliceStable(out, func(i, j int) bool { return out[i].UserID < out[j].UserID })
	return out, nil
}

func (b *bboltDb) CountNovelReaders(novelIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(novelIDs))
	err := b.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket(bucketReadingProgress)
		for _, id := range novelIDs {
			n := 0
			if err := scanPrefix(bucket, compositeKey(id, ""), func(_, v []byte) error {
				// only the chapters matter: a position alone is no reader
				var r struct {
					Chapters map[string]json.RawMessage `json:"chapters"`
				}
				if err := json.Unmarshal(v, &r); err != nil {
					return fmt.Errorf("failed to decode reading progress of %s: %v", id, err)
				}
				if len(r.Chapters) > 0 {
					n++
				}
				return nil
			}); err != nil {
				return err
			}
			counts[id] = n
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return counts, nil
}

func (b *bboltDb) ListDailyActivity(userID string) ([]*DailyActivityRecord, error) {
	out := []*DailyActivityRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return scanPrefix(tx.Bucket(bucketDailyActivity), compositeKey(userID, ""), func(_, v []byte) error {
			var a DailyActivityRecord
			if err := json.Unmarshal(v, &a); err != nil {
				return fmt.Errorf("failed to decode activity of %s: %v", userID, err)
			}
			out = append(out, &a)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return out[i].Date < out[j].Date })
	return out, nil
}

// ---- snapshot / restore ----

func snapshotReadingTx(tx *bbolt.Tx, progress *[]*ReadingProgressRecord, activity *[]*DailyActivityRecord) error {
	if err := tx.Bucket(bucketReadingProgress).ForEach(func(k, v []byte) error {
		var r ReadingProgressRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode reading progress %x: %v", k, err)
		}
		if r.Chapters == nil {
			r.Chapters = map[string]ReadingChapterRecord{}
		}
		*progress = append(*progress, &r)
		return nil
	}); err != nil {
		return err
	}
	if err := tx.Bucket(bucketDailyActivity).ForEach(func(k, v []byte) error {
		var a DailyActivityRecord
		if err := json.Unmarshal(v, &a); err != nil {
			return fmt.Errorf("failed to decode activity %x: %v", k, err)
		}
		*activity = append(*activity, &a)
		return nil
	}); err != nil {
		return err
	}
	// keys are length-prefixed, so their byte order is not the documented
	// order; sort explicitly
	sort.SliceStable(*progress, func(i, j int) bool {
		a, b := (*progress)[i], (*progress)[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		return a.NovelID < b.NovelID
	})
	sort.SliceStable(*activity, func(i, j int) bool {
		a, b := (*activity)[i], (*activity)[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		return a.Date < b.Date
	})
	return nil
}

func restoreReadingTx(tx *bbolt.Tx, s *Snapshot) error {
	for _, r := range s.ReadingProgress {
		if err := putReadingProgressTx(tx, r); err != nil {
			return err
		}
	}
	for _, a := range s.Activity {
		if err := putActivityTx(tx, a); err != nil {
			return err
		}
	}
	return nil
}
