package context

import (
	"errors"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the platform analytics. They run for every
// implementation through TestDbContract.

var analyticsBase = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

func pointTimes(points []*AnalyticsPointRecord) []time.Time {
	out := []time.Time{}
	for _, p := range points {
		out = append(out, p.Time)
	}
	return out
}

var analyticsContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"analytics points are stored per minute and hour", func(t *testing.T, db DbIf) {
		for i := range 3 {
			// seconds inside the minute are truncated away
			at := analyticsBase.Add(time.Duration(i)*time.Minute + 17*time.Second)
			if err := db.PutAnalyticsPoint(AnalyticsMinute, &AnalyticsPointRecord{Time: at, PageViews: i + 1, Online: 5}); err != nil {
				t.Fatal(err)
			}
		}
		// replacing a minute
		if err := db.PutAnalyticsPoint(AnalyticsMinute, &AnalyticsPointRecord{Time: analyticsBase, PageViews: 9}); err != nil {
			t.Fatal(err)
		}
		if err := db.PutAnalyticsPoint(AnalyticsHour, &AnalyticsPointRecord{Time: analyticsBase.Add(30 * time.Minute), Members: 4}); err != nil {
			t.Fatal(err)
		}
		points, err := db.ListAnalyticsPoints(AnalyticsMinute, analyticsBase, analyticsBase.Add(time.Hour))
		if err != nil || len(points) != 3 {
			t.Fatalf("minutes: %+v %v", points, err)
		}
		if points[0].PageViews != 9 || points[1].PageViews != 2 || !points[1].Time.Equal(analyticsBase.Add(time.Minute)) {
			t.Fatalf("minute values: %+v %+v", points[0], points[1])
		}
		// to is exclusive, from inclusive
		points, _ = db.ListAnalyticsPoints(AnalyticsMinute, analyticsBase.Add(time.Minute), analyticsBase.Add(2*time.Minute))
		if got := pointTimes(points); len(got) != 1 || !got[0].Equal(analyticsBase.Add(time.Minute)) {
			t.Fatalf("range: %v", got)
		}
		hours, _ := db.ListAnalyticsPoints(AnalyticsHour, analyticsBase.Add(-time.Hour), analyticsBase.Add(time.Hour))
		if len(hours) != 1 || !hours[0].Time.Equal(analyticsBase) || hours[0].Members != 4 {
			t.Fatalf("hours: %+v", hours)
		}
		if err := db.PruneAnalyticsPoints(AnalyticsMinute, analyticsBase.Add(2*time.Minute)); err != nil {
			t.Fatal(err)
		}
		points, _ = db.ListAnalyticsPoints(AnalyticsMinute, analyticsBase, analyticsBase.Add(time.Hour))
		if got := pointTimes(points); len(got) != 1 || !got[0].Equal(analyticsBase.Add(2*time.Minute)) {
			t.Fatalf("after prune: %v", got)
		}
		if hours, _ := db.ListAnalyticsPoints(AnalyticsHour, analyticsBase, analyticsBase.Add(time.Hour)); len(hours) != 1 {
			t.Fatal("pruning minutes touched the hours")
		}
		if err := db.PutAnalyticsPoint("day", &AnalyticsPointRecord{Time: analyticsBase}); err == nil {
			t.Fatal("unknown granularity accepted")
		}
		if err := db.PutAnalyticsPoint(AnalyticsHour, &AnalyticsPointRecord{}); err == nil {
			t.Fatal("zero time accepted")
		}
	}},
	{"analytics days", func(t *testing.T, db DbIf) {
		for _, d := range []string{"2026-06-03", "2026-06-01", "2026-06-02"} {
			if err := db.PutAnalyticsDay(&AnalyticsDayRecord{Date: d, PageViews: 1}); err != nil {
				t.Fatal(err)
			}
		}
		if err := db.PutAnalyticsDay(&AnalyticsDayRecord{Date: "2026-06-02", PageViews: 7}); err != nil {
			t.Fatal(err)
		}
		days, err := db.ListAnalyticsDays("2026-06-02", "2026-06-03")
		if err != nil || len(days) != 2 || days[0].Date != "2026-06-02" || days[0].PageViews != 7 || days[1].Date != "2026-06-03" {
			t.Fatalf("days: %+v %v", days, err)
		}
		if err := db.PutAnalyticsDay(&AnalyticsDayRecord{Date: "June 1"}); !errors.Is(err, ErrInvalidAnalyticsDay) {
			t.Fatalf("bad date: %v", err)
		}
	}},
	{"analytics member days merge their flags", func(t *testing.T, db DbIf) {
		a := mustCreate(t, db, newRecord("an-a", model.AdminRoleNone))
		b := mustCreate(t, db, newRecord("an-b", model.AdminRoleNone))
		put := func(r *AnalyticsMemberDayRecord) {
			t.Helper()
			if err := db.PutAnalyticsMemberDay(r); err != nil {
				t.Fatal(err)
			}
		}
		put(&AnalyticsMemberDayRecord{Date: "2026-06-02", UserID: b.ID, Visited: true})
		put(&AnalyticsMemberDayRecord{Date: "2026-06-02", UserID: a.ID, Read: true})
		put(&AnalyticsMemberDayRecord{Date: "2026-06-02", UserID: a.ID, Visited: true})
		put(&AnalyticsMemberDayRecord{Date: "2026-06-01", UserID: a.ID, Wrote: true})
		put(&AnalyticsMemberDayRecord{Date: "2026-06-03", UserID: a.ID, Visited: true})
		got, err := db.ListAnalyticsMemberDays("2026-06-01", "2026-06-02")
		want := []*AnalyticsMemberDayRecord{
			{Date: "2026-06-01", UserID: a.ID, Wrote: true},
			{Date: "2026-06-02", UserID: a.ID, Visited: true, Read: true},
			{Date: "2026-06-02", UserID: b.ID, Visited: true},
		}
		if a.ID > b.ID {
			want[1], want[2] = want[2], want[1]
		}
		if err != nil || !reflect.DeepEqual(got, want) {
			t.Fatalf("member days:\n got %+v\nwant %+v (%v)", got, want, err)
		}
		if err := db.PutAnalyticsMemberDay(&AnalyticsMemberDayRecord{Date: "2026-06-01", UserID: "ghost"}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if err := db.PutAnalyticsMemberDay(&AnalyticsMemberDayRecord{Date: "x", UserID: a.ID}); !errors.Is(err, ErrInvalidAnalyticsDay) {
			t.Fatalf("bad date: %v", err)
		}
		if err := db.PruneAnalyticsMemberDays("2026-06-02"); err != nil {
			t.Fatal(err)
		}
		if got, _ := db.ListAnalyticsMemberDays("2000-01-01", "2099-01-01"); len(got) != 3 || got[0].Date != "2026-06-02" {
			t.Fatalf("after prune: %+v", got)
		}
	}},
	{"snapshot and restore of analytics", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("an-snap", model.AdminRoleNone))
		if err := db.PutAnalyticsDay(&AnalyticsDayRecord{Date: "2026-06-01", PageViews: 3}); err != nil {
			t.Fatal(err)
		}
		if err := db.PutAnalyticsMemberDay(&AnalyticsMemberDayRecord{Date: "2026-06-01", UserID: u.ID, Visited: true}); err != nil {
			t.Fatal(err)
		}
		if err := db.PutAnalyticsPoint(AnalyticsHour, &AnalyticsPointRecord{Time: analyticsBase, PageViews: 3}); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot()
		if err != nil || len(snap.AnalyticsDays) != 1 || len(snap.AnalyticsMemberDays) != 1 {
			t.Fatalf("snapshot: %+v %+v %v", snap.AnalyticsDays, snap.AnalyticsMemberDays, err)
		}
		for name, open := range dbFactories {
			fresh := open(t)
			// operational points survive a restore
			if err := fresh.PutAnalyticsPoint(AnalyticsMinute, &AnalyticsPointRecord{Time: analyticsBase, PageViews: 1}); err != nil {
				t.Fatal(err)
			}
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, err := fresh.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(again.AnalyticsDays, snap.AnalyticsDays) || !reflect.DeepEqual(again.AnalyticsMemberDays, snap.AnalyticsMemberDays) {
				t.Fatalf("%s: round trip:\n got %+v %+v\nwant %+v %+v", name, again.AnalyticsDays, again.AnalyticsMemberDays, snap.AnalyticsDays, snap.AnalyticsMemberDays)
			}
			if points, _ := fresh.ListAnalyticsPoints(AnalyticsMinute, analyticsBase, analyticsBase.Add(time.Hour)); len(points) != 1 {
				t.Fatalf("%s: restore cleared the minute points", name)
			}
			if points, _ := fresh.ListAnalyticsPoints(AnalyticsHour, analyticsBase, analyticsBase.Add(time.Hour)); len(points) != 0 {
				t.Fatalf("%s: restore brought hour points", name)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"bad day date":   {func(s *Snapshot) { s.AnalyticsDays[0].Date = "nope" }, ErrInvalidAnalyticsDay},
			"duplicate day":  {func(s *Snapshot) { s.AnalyticsDays = append(s.AnalyticsDays, &AnalyticsDayRecord{Date: "2026-06-01"}) }, ErrDuplicateAnalyticsDay},
			"orphan member":  {func(s *Snapshot) { s.AnalyticsMemberDays[0].UserID = "ghost" }, ErrOrphanAnalyticsMemberDay},
			"bad member day": {func(s *Snapshot) { s.AnalyticsMemberDays[0].Date = "" }, ErrInvalidAnalyticsDay},
			"duplicate member day": {func(s *Snapshot) {
				c := *s.AnalyticsMemberDays[0]
				s.AnalyticsMemberDays = append(s.AnalyticsMemberDays, &c)
			}, ErrDuplicateAnalyticsMemberDay},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", name, err, tc.want)
			}
		}
	}},
}
