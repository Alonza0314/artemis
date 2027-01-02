package context

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the ratings. They run for every implementation through
// TestDbContract.

var ratingSeq int

type ratingFixture struct {
	author, a, b *UserRecord
	novel, other *NovelRecord
}

func newRatingFixture(t *testing.T, db DbIf) *ratingFixture {
	t.Helper()
	ratingSeq++
	f := &ratingFixture{
		author: newAuthor(t, db, fmt.Sprintf("rt-author%d", ratingSeq)),
		a:      mustCreate(t, db, newRecord(fmt.Sprintf("rt-a%d", ratingSeq), model.AdminRoleNone)),
		b:      mustCreate(t, db, newRecord(fmt.Sprintf("rt-b%d", ratingSeq), model.AdminRoleNone)),
	}
	f.novel = mustCreateNovel(t, db, newNovelRec(f.author.ID, "n"))
	f.other = mustCreateNovel(t, db, newNovelRec(f.author.ID, "o"))
	return f
}

var ratingBase = time.Date(2026, 8, 1, 8, 0, 0, 0, time.UTC)

func mustRate(t *testing.T, db DbIf, novelID, userID string, stars int, at time.Time) (*RatingRecord, bool) {
	t.Helper()
	r, added, err := db.PutRating(&RatingRecord{NovelID: novelID, UserID: userID, Stars: stars, UpdatedAt: at})
	if err != nil {
		t.Fatalf("rate %s %s: %v", novelID, userID, err)
	}
	return r, added
}

var ratingContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"ratings: put, replace, get, delete, summarize", func(t *testing.T, db DbIf) {
		f := newRatingFixture(t, db)
		if s, err := db.SummarizeRatings([]string{f.novel.ID, "ghost"}); err != nil || s == nil || len(s) != 0 {
			t.Fatalf("empty summary %+v %v", s, err)
		}
		if _, err := db.GetRating(f.novel.ID, f.a.ID); !errors.Is(err, ErrRatingNotFound) {
			t.Fatalf("get none: %v", err)
		}
		r, added := mustRate(t, db, f.novel.ID, f.a.ID, 4, ratingBase)
		if !added || r.Stars != 4 || !r.CreatedAt.Equal(ratingBase) || !r.UpdatedAt.Equal(ratingBase) {
			t.Fatalf("first rating %+v %v", r, added)
		}
		later := ratingBase.Add(time.Hour)
		r, added = mustRate(t, db, f.novel.ID, f.a.ID, 2, later)
		if added || r.Stars != 2 || !r.CreatedAt.Equal(ratingBase) || !r.UpdatedAt.Equal(later) {
			t.Fatalf("replaced rating %+v %v", r, added)
		}
		if got, err := db.GetRating(f.novel.ID, f.a.ID); err != nil || got.Stars != 2 {
			t.Fatalf("get %+v %v", got, err)
		}
		mustRate(t, db, f.novel.ID, f.b.ID, 5, ratingBase)
		mustRate(t, db, f.other.ID, f.b.ID, 1, ratingBase)
		s, err := db.SummarizeRatings([]string{f.novel.ID, f.other.ID, f.novel.ID})
		if err != nil || len(s) != 2 {
			t.Fatalf("summary %+v %v", s, err)
		}
		if n := s[f.novel.ID]; n.Count != 2 || n.Stars != [5]int{0, 1, 0, 0, 1} || n.Sum() != 7 {
			t.Fatalf("novel summary %+v", n)
		}
		if o := s[f.other.ID]; o.Count != 1 || o.Sum() != 1 {
			t.Fatalf("other summary %+v", o)
		}
		if err := db.DeleteRating(f.novel.ID, f.a.ID); err != nil {
			t.Fatal(err)
		}
		if err := db.DeleteRating(f.novel.ID, f.a.ID); !errors.Is(err, ErrRatingNotFound) {
			t.Fatalf("delete twice: %v", err)
		}
		if s, _ := db.SummarizeRatings([]string{f.novel.ID}); s[f.novel.ID].Count != 1 {
			t.Fatalf("after delete %+v", s)
		}
	}},
	{"ratings: checks", func(t *testing.T, db DbIf) {
		f := newRatingFixture(t, db)
		for _, stars := range []int{0, 6, -1} {
			if _, _, err := db.PutRating(&RatingRecord{NovelID: f.novel.ID, UserID: f.a.ID, Stars: stars, UpdatedAt: ratingBase}); !errors.Is(err, ErrInvalidRating) {
				t.Fatalf("%d stars: %v", stars, err)
			}
		}
		if _, _, err := db.PutRating(nil); !errors.Is(err, ErrInvalidRating) {
			t.Fatalf("nil: %v", err)
		}
		if _, _, err := db.PutRating(&RatingRecord{NovelID: f.novel.ID, UserID: "ghost", Stars: 3, UpdatedAt: ratingBase}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if _, _, err := db.PutRating(&RatingRecord{NovelID: "ghost", UserID: f.a.ID, Stars: 3, UpdatedAt: ratingBase}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("unknown novel: %v", err)
		}
	}},
	{"ratings: deleted with their novel", func(t *testing.T, db DbIf) {
		f := newRatingFixture(t, db)
		mustRate(t, db, f.novel.ID, f.a.ID, 3, ratingBase)
		mustRate(t, db, f.other.ID, f.a.ID, 4, ratingBase)
		if err := db.DeleteNovel(f.novel.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.GetRating(f.novel.ID, f.a.ID); !errors.Is(err, ErrRatingNotFound) {
			t.Fatalf("rating kept: %v", err)
		}
		if r, err := db.GetRating(f.other.ID, f.a.ID); err != nil || r.Stars != 4 {
			t.Fatalf("other novel touched: %+v %v", r, err)
		}
	}},
	{"snapshot and restore of ratings", func(t *testing.T, db DbIf) {
		f := newRatingFixture(t, db)
		mustRate(t, db, f.novel.ID, f.a.ID, 3, ratingBase)
		mustRate(t, db, f.novel.ID, f.a.ID, 5, ratingBase.Add(time.Minute))
		mustRate(t, db, f.novel.ID, f.b.ID, 1, ratingBase)
		mustRate(t, db, f.other.ID, f.a.ID, 4, ratingBase)
		snap, err := db.Snapshot()
		if err != nil || len(snap.Ratings) != 3 {
			t.Fatalf("snapshot: %+v %v", snap.Ratings, err)
		}
		for i := 1; i < len(snap.Ratings); i++ {
			if ratingLess(snap.Ratings[i], snap.Ratings[i-1]) {
				t.Fatal("ratings not ordered")
			}
		}
		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, err := fresh.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(again.Ratings, snap.Ratings) {
				t.Fatalf("%s: round trip:\n got %+v\nwant %+v", name, again.Ratings, snap.Ratings)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"unknown user":  {func(s *Snapshot) { s.Ratings[0].UserID = "ghost" }, ErrOrphanRating},
			"unknown novel": {func(s *Snapshot) { s.Ratings[0].NovelID = "ghost" }, ErrOrphanRating},
			"nil":           {func(s *Snapshot) { s.Ratings[0] = nil }, ErrOrphanRating},
			"no stars":      {func(s *Snapshot) { s.Ratings[0].Stars = 0 }, ErrInvalidRating},
			"six stars":     {func(s *Snapshot) { s.Ratings[0].Stars = 6 }, ErrInvalidRating},
			"no time":       {func(s *Snapshot) { s.Ratings[0].CreatedAt = time.Time{} }, ErrInvalidRating},
			"updated before created": {func(s *Snapshot) {
				s.Ratings[0].UpdatedAt = s.Ratings[0].CreatedAt.Add(-time.Second)
			}, ErrInvalidRating},
			"duplicate": {func(s *Snapshot) {
				r := *s.Ratings[0]
				s.Ratings = append(s.Ratings, &r)
			}, ErrDuplicateRating},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if again, _ := db.Snapshot(); !reflect.DeepEqual(again.Ratings, snap.Ratings) {
			t.Fatal("refused restore changed data")
		}
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatal(err)
		}
		if again, _ := db.Snapshot(); len(again.Ratings) != 0 {
			t.Fatalf("restore without ratings kept some: %+v", again.Ratings)
		}
	}},
}
