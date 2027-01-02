package context

// The bbolt implementation of the ratings of DbIf (part of bboltDb, see
// dbBbolt.go).

import (
	"encoding/json"
	"errors"
	"fmt"
	"sort"

	"go.etcd.io/bbolt"
)

// ratings: compositeKey(novelId, userId) -> RatingRecord JSON; the ratings of
// a novel are a prefix scan
var bucketRatings = []byte("ratings")

func ratingKey(novelID, userID string) []byte { return compositeKey(novelID, userID) }

func putRatingTx(tx *bbolt.Tx, r *RatingRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to encode the rating of %s for %s: %v", r.UserID, r.NovelID, err)
	}
	return tx.Bucket(bucketRatings).Put(ratingKey(r.NovelID, r.UserID), data)
}

func getRatingTx(tx *bbolt.Tx, novelID, userID string) (*RatingRecord, error) {
	data := tx.Bucket(bucketRatings).Get(ratingKey(novelID, userID))
	if data == nil {
		return nil, ErrRatingNotFound
	}
	var r RatingRecord
	if err := json.Unmarshal(data, &r); err != nil {
		return nil, fmt.Errorf("failed to decode the rating of %s for %s: %v", userID, novelID, err)
	}
	return &r, nil
}

func (b *bboltDb) PutRating(r *RatingRecord) (*RatingRecord, bool, error) {
	if r == nil || r.Stars < MinRatingStars || r.Stars > MaxRatingStars {
		return nil, false, ErrInvalidRating
	}
	var out *RatingRecord
	added := false
	err := b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, r.UserID); err != nil {
			return err
		}
		if _, err := getNovelTx(tx, r.NovelID); err != nil {
			return err
		}
		stored, err := getRatingTx(tx, r.NovelID, r.UserID)
		switch {
		case err == nil:
			stored.Stars, stored.UpdatedAt = r.Stars, r.UpdatedAt
		case errors.Is(err, ErrRatingNotFound):
			stored = &RatingRecord{NovelID: r.NovelID, UserID: r.UserID, Stars: r.Stars, CreatedAt: r.UpdatedAt, UpdatedAt: r.UpdatedAt}
			added = true
		default:
			return err
		}
		out = stored
		return putRatingTx(tx, stored)
	})
	if err != nil {
		return nil, false, err
	}
	return out, added, nil
}

func (b *bboltDb) GetRating(novelID, userID string) (*RatingRecord, error) {
	var out *RatingRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		r, err := getRatingTx(tx, novelID, userID)
		out = r
		return err
	})
	return out, err
}

func (b *bboltDb) DeleteRating(novelID, userID string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		key := ratingKey(novelID, userID)
		bucket := tx.Bucket(bucketRatings)
		if bucket.Get(key) == nil {
			return ErrRatingNotFound
		}
		return bucket.Delete(key)
	})
}

func (b *bboltDb) SummarizeRatings(novelIDs []string) (map[string]RatingSummary, error) {
	out := map[string]RatingSummary{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket(bucketRatings)
		for _, id := range novelIDs {
			if _, done := out[id]; done {
				continue
			}
			var sum RatingSummary
			if err := scanPrefix(bucket, compositeKey(id, ""), func(k, v []byte) error {
				var r RatingRecord
				if err := json.Unmarshal(v, &r); err != nil {
					return fmt.Errorf("failed to decode rating %x: %v", k, err)
				}
				if r.Stars >= MinRatingStars && r.Stars <= MaxRatingStars {
					sum = sum.add(r.Stars)
				}
				return nil
			}); err != nil {
				return err
			}
			if sum.Count > 0 {
				out[id] = sum
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

// snapshotRatingsTx appends every rating to out, ordered by ratingLess.
func snapshotRatingsTx(tx *bbolt.Tx, out *[]*RatingRecord) error {
	err := tx.Bucket(bucketRatings).ForEach(func(k, v []byte) error {
		var r RatingRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode rating %x: %v", k, err)
		}
		*out = append(*out, &r)
		return nil
	})
	sort.Slice(*out, func(i, j int) bool { return ratingLess((*out)[i], (*out)[j]) })
	return err
}
