package context

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the levels (level credits and totals). They run for
// every implementation through TestDbContract.

var levelSeq int

func newLevelUser(t *testing.T, db DbIf) *UserRecord {
	t.Helper()
	levelSeq++
	return mustCreate(t, db, newRecord(fmt.Sprintf("lv-user%d", levelSeq), model.AdminRoleNone))
}

func mustRaise(t *testing.T, db DbIf, raises ...LevelRaise) []int64 {
	t.Helper()
	deltas, err := db.RaiseLevelCredits(raises)
	if err != nil {
		t.Fatalf("raise %+v: %v", raises, err)
	}
	return deltas
}

func totalsOf(t *testing.T, db DbIf, userID string) map[model.LevelTrack]int64 {
	t.Helper()
	totals, err := db.GetLevelTotals(userID)
	if err != nil {
		t.Fatalf("totals: %v", err)
	}
	return totals
}

func recentKeys(t *testing.T, db DbIf, userID string, track model.LevelTrack, limit int) []string {
	t.Helper()
	list, err := db.ListRecentLevelCredits(userID, track, limit)
	if err != nil {
		t.Fatalf("recent: %v", err)
	}
	keys := make([]string, len(list))
	for i, c := range list {
		keys[i] = c.Key
	}
	return keys
}

var levelBase = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

var levelContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"raise level credit: max semantics, delta and totals", func(t *testing.T, db DbIf) {
		u := newLevelUser(t, db)
		if got := totalsOf(t, db, u.ID); len(got) != 0 {
			t.Fatalf("totals before any credit: %v", got)
		}
		reader := model.LevelTrackReader
		if d := mustRaise(t, db, LevelRaise{UserID: u.ID, Track: reader, Key: "read:c1", NovelID: "n1", Points: 10, At: levelBase}); !reflect.DeepEqual(d, []int64{10}) {
			t.Fatalf("first raise delta %v", d)
		}
		// fewer or equal points change nothing, not even UpdatedAt
		if d := mustRaise(t, db, LevelRaise{UserID: u.ID, Track: reader, Key: "read:c1", Points: 10, At: levelBase.Add(time.Hour)},
			LevelRaise{UserID: u.ID, Track: reader, Key: "read:c1", Points: 3, At: levelBase.Add(time.Hour)}); !reflect.DeepEqual(d, []int64{0, 0}) {
			t.Fatalf("no-growth deltas %v", d)
		}
		list, _ := db.ListRecentLevelCredits(u.ID, reader, 10)
		want := &LevelCreditRecord{UserID: u.ID, Track: reader, Key: "read:c1", NovelID: "n1", Points: 10, CreatedAt: levelBase, UpdatedAt: levelBase}
		if len(list) != 1 || !reflect.DeepEqual(list[0], want) {
			t.Fatalf("after no-growth raises: %+v", list)
		}
		// growth adds the difference only; NovelID is kept when the raise has none
		at := levelBase.Add(2 * time.Hour)
		if d := mustRaise(t, db, LevelRaise{UserID: u.ID, Track: reader, Key: "read:c1", Points: 25, At: at}); !reflect.DeepEqual(d, []int64{15}) {
			t.Fatalf("growth delta %v", d)
		}
		list, _ = db.ListRecentLevelCredits(u.ID, reader, 10)
		want.Points, want.UpdatedAt = 25, at
		if len(list) != 1 || !reflect.DeepEqual(list[0], want) {
			t.Fatalf("after growth: %+v", list)
		}
		// zero or negative points never create a credit
		if d := mustRaise(t, db, LevelRaise{UserID: u.ID, Track: reader, Key: "read:c2", Points: 0, At: at},
			LevelRaise{UserID: u.ID, Track: reader, Key: "read:c3", Points: -5, At: at}); !reflect.DeepEqual(d, []int64{0, 0}) {
			t.Fatalf("non-positive deltas %v", d)
		}
		// the tracks are separate
		mustRaise(t, db, LevelRaise{UserID: u.ID, Track: model.LevelTrackAuthor, Key: "read:c1", Points: 7, At: at})
		if got := totalsOf(t, db, u.ID); !reflect.DeepEqual(got, map[model.LevelTrack]int64{reader: 25, model.LevelTrackAuthor: 7}) {
			t.Fatalf("totals %v", got)
		}
		if got := recentKeys(t, db, u.ID, reader, 10); !reflect.DeepEqual(got, []string{"read:c1"}) {
			t.Fatalf("reader credits %v", got)
		}
	}},
	{"raise level credits: one credit twice in a call, errors are all or nothing", func(t *testing.T, db DbIf) {
		u := newLevelUser(t, db)
		author := model.LevelTrackAuthor
		d := mustRaise(t, db,
			LevelRaise{UserID: u.ID, Track: author, Key: "pub:c1", Points: 30, At: levelBase},
			LevelRaise{UserID: u.ID, Track: author, Key: "pub:c1", Points: 50, At: levelBase.Add(time.Minute)},
			LevelRaise{UserID: u.ID, Track: author, Key: "pub:c1", Points: 40, At: levelBase.Add(2 * time.Minute)})
		if !reflect.DeepEqual(d, []int64{30, 20, 0}) {
			t.Fatalf("deltas %v", d)
		}
		if got := totalsOf(t, db, u.ID)[author]; got != 50 {
			t.Fatalf("total %d", got)
		}
		if _, err := db.RaiseLevelCredits([]LevelRaise{
			{UserID: u.ID, Track: author, Key: "pub:c2", Points: 10, At: levelBase},
			{UserID: "ghost", Track: author, Key: "pub:c3", Points: 10, At: levelBase},
		}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if _, err := db.RaiseLevelCredits([]LevelRaise{{UserID: u.ID, Track: "nope", Key: "x", Points: 10, At: levelBase}}); !errors.Is(err, ErrInvalidLevelTrack) {
			t.Fatalf("unknown track: %v", err)
		}
		if got := totalsOf(t, db, u.ID)[author]; got != 50 {
			t.Fatalf("a refused call changed the total: %d", got)
		}
		if got := recentKeys(t, db, u.ID, author, 10); !reflect.DeepEqual(got, []string{"pub:c1"}) {
			t.Fatalf("a refused call stored credits: %v", got)
		}
		if got := totalsOf(t, db, "ghost"); got == nil || len(got) != 0 {
			t.Fatalf("totals of an unknown user: %v", got)
		}
	}},
	{"list recent level credits: newest first, then key, limited", func(t *testing.T, db DbIf) {
		u, other := newLevelUser(t, db), newLevelUser(t, db)
		reader := model.LevelTrackReader
		mustRaise(t, db,
			LevelRaise{UserID: u.ID, Track: reader, Key: "rday:2026-06-01", Points: 20, At: levelBase},
			LevelRaise{UserID: u.ID, Track: reader, Key: "read:b", Points: 5, At: levelBase.Add(time.Hour)},
			LevelRaise{UserID: u.ID, Track: reader, Key: "read:a", Points: 5, At: levelBase.Add(time.Hour)},
			LevelRaise{UserID: u.ID, Track: reader, Key: "rday:2026-06-02", Points: 20, At: levelBase.Add(24 * time.Hour)},
			LevelRaise{UserID: other.ID, Track: reader, Key: "read:z", Points: 5, At: levelBase.Add(48 * time.Hour)},
		)
		if got := recentKeys(t, db, u.ID, reader, 10); !reflect.DeepEqual(got, []string{"rday:2026-06-02", "read:a", "read:b", "rday:2026-06-01"}) {
			t.Fatalf("order %v", got)
		}
		// growth moves a credit to the front
		mustRaise(t, db, LevelRaise{UserID: u.ID, Track: reader, Key: "rday:2026-06-01", Points: 40, At: levelBase.Add(72 * time.Hour)})
		if got := recentKeys(t, db, u.ID, reader, 2); !reflect.DeepEqual(got, []string{"rday:2026-06-01", "rday:2026-06-02"}) {
			t.Fatalf("after growth, limit 2: %v", got)
		}
		if got := recentKeys(t, db, u.ID, reader, 0); len(got) != 0 {
			t.Fatalf("limit 0: %v", got)
		}
		if got := recentKeys(t, db, u.ID, model.LevelTrackAuthor, 10); got == nil || len(got) != 0 {
			t.Fatalf("empty track: %v", got)
		}
	}},
	{"snapshot and restore of level credits", func(t *testing.T, db DbIf) {
		a, b := newLevelUser(t, db), newLevelUser(t, db)
		mustRaise(t, db,
			LevelRaise{UserID: b.ID, Track: model.LevelTrackReader, Key: "read:x", NovelID: "n", Points: 5, At: levelBase},
			LevelRaise{UserID: a.ID, Track: model.LevelTrackReader, Key: "rday:2026-06-01", Points: 20, At: levelBase},
			LevelRaise{UserID: a.ID, Track: model.LevelTrackAuthor, Key: "listed:n", NovelID: "n", Points: 500, At: levelBase.Add(time.Hour)},
			LevelRaise{UserID: a.ID, Track: model.LevelTrackAuthor, Key: "approve:c", NovelID: "n", Points: 50, At: levelBase},
		)
		snap, err := db.Snapshot()
		if err != nil || len(snap.LevelCredits) != 4 {
			t.Fatalf("snapshot: %+v %v", snap.LevelCredits, err)
		}
		for i := 1; i < len(snap.LevelCredits); i++ {
			if levelCreditSnapshotLess(snap.LevelCredits[i], snap.LevelCredits[i-1]) {
				t.Fatalf("level credits not ordered: %+v", snap.LevelCredits)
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
			if !reflect.DeepEqual(again.LevelCredits, snap.LevelCredits) {
				t.Fatalf("%s: round trip:\n got %+v\nwant %+v", name, again.LevelCredits, snap.LevelCredits)
			}
			// totals and the recent index are rebuilt
			if got := totalsOf(t, fresh, a.ID); !reflect.DeepEqual(got, map[model.LevelTrack]int64{model.LevelTrackReader: 20, model.LevelTrackAuthor: 550}) {
				t.Fatalf("%s: totals %v", name, got)
			}
			if got := recentKeys(t, fresh, a.ID, model.LevelTrackAuthor, 10); !reflect.DeepEqual(got, []string{"listed:n", "approve:c"}) {
				t.Fatalf("%s: recent %v", name, got)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"credit of unknown user": {func(s *Snapshot) { s.LevelCredits[0].UserID = "ghost" }, ErrOrphanLevelCredit},
			"unknown track":          {func(s *Snapshot) { s.LevelCredits[0].Track = "nope" }, ErrInvalidLevelTrack},
			"duplicate credit": {func(s *Snapshot) {
				c := *s.LevelCredits[0]
				s.LevelCredits = append(s.LevelCredits, &c)
			}, ErrDuplicateLevelCredit},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if again, _ := db.Snapshot(); !reflect.DeepEqual(again.LevelCredits, snap.LevelCredits) {
			t.Fatal("refused restore changed data")
		}
		// nil means none, and the totals go with them
		if err := db.Restore(&Snapshot{Users: snap.Users}); err != nil {
			t.Fatal(err)
		}
		if again, _ := db.Snapshot(); len(again.LevelCredits) != 0 {
			t.Fatalf("restore without credits kept some: %+v", again.LevelCredits)
		}
		if got := totalsOf(t, db, a.ID); len(got) != 0 {
			t.Fatalf("totals kept: %v", got)
		}
		if got := recentKeys(t, db, a.ID, model.LevelTrackAuthor, 10); len(got) != 0 {
			t.Fatalf("index kept: %v", got)
		}
	}},
	{"list level totals: members with points on a track, newest credit as reachedAt", func(t *testing.T, db DbIf) {
		reader, author := model.LevelTrackReader, model.LevelTrackAuthor
		if got, err := db.ListLevelTotals(reader); err != nil || got == nil || len(got) != 0 {
			t.Fatalf("empty: %v %v", got, err)
		}
		if _, err := db.ListLevelTotals("nope"); !errors.Is(err, ErrInvalidLevelTrack) {
			t.Fatalf("unknown track: %v", err)
		}
		a, b, c := newLevelUser(t, db), newLevelUser(t, db), newLevelUser(t, db)
		mustRaise(t, db,
			LevelRaise{UserID: a.ID, Track: reader, Key: "rday:1", Points: 20, At: levelBase},
			LevelRaise{UserID: a.ID, Track: reader, Key: "rday:2", Points: 20, At: levelBase.Add(2 * time.Hour)},
			LevelRaise{UserID: a.ID, Track: reader, Key: "read:x", Points: 5, At: levelBase.Add(time.Hour)},
			LevelRaise{UserID: b.ID, Track: reader, Key: "rday:1", Points: 7, At: levelBase.Add(3 * time.Hour)},
			LevelRaise{UserID: b.ID, Track: author, Key: "wday:1", Points: 20, At: levelBase.Add(4 * time.Hour)},
			// a credit of 0 points creates nothing, so c is not listed
			LevelRaise{UserID: c.ID, Track: reader, Key: "rday:1", Points: 0, At: levelBase},
		)
		// growing an older credit moves reachedAt to the raise
		mustRaise(t, db, LevelRaise{UserID: b.ID, Track: reader, Key: "rday:1", Points: 9, At: levelBase.Add(5 * time.Hour)})

		check := func(track model.LevelTrack, want []LevelTotal) {
			t.Helper()
			got, err := db.ListLevelTotals(track)
			if err != nil {
				t.Fatal(err)
			}
			if len(got) != len(want) {
				t.Fatalf("%s totals %+v, want %+v", track, got, want)
			}
			for i := range want {
				if got[i].UserID != want[i].UserID || got[i].Points != want[i].Points || !got[i].ReachedAt.Equal(want[i].ReachedAt) {
					t.Fatalf("%s totals %+v, want %+v", track, got, want)
				}
			}
		}
		wantReader := []LevelTotal{{UserID: a.ID, Points: 45, ReachedAt: levelBase.Add(2 * time.Hour)}, {UserID: b.ID, Points: 9, ReachedAt: levelBase.Add(5 * time.Hour)}}
		if b.ID < a.ID {
			wantReader[0], wantReader[1] = wantReader[1], wantReader[0]
		}
		check(reader, wantReader)
		check(author, []LevelTotal{{UserID: b.ID, Points: 20, ReachedAt: levelBase.Add(4 * time.Hour)}})

		// restored totals and reachedAt come from the credits
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if err := db.Restore(snap); err != nil {
			t.Fatal(err)
		}
		check(reader, wantReader)
		if err := db.Restore(&Snapshot{Users: snap.Users}); err != nil {
			t.Fatal(err)
		}
		check(reader, nil)
	}},
}
