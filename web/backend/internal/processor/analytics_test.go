package processor

import (
	"backend/internal/context"
	"backend/model"
	"bytes"
	"path/filepath"
	"testing"
	"time"
)

const uaDesktop = "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/130.0 Safari/537.36"

func TestBots(t *testing.T) {
	for _, ua := range []string{"", "Googlebot/2.1", "Mozilla/5.0 HeadlessChrome/130.0", "curl/8.0", "python-requests/2.31"} {
		if !isBot(ua) {
			t.Errorf("%q is not a bot", ua)
		}
	}
	if isBot(uaDesktop) || isBot("Go-http-client/1.1") {
		t.Error("a browser counted as a bot")
	}
}

func TestNormalizeAnalyticsDays(t *testing.T) {
	if d, e := NormalizeAnalyticsDays(0); e != nil || d != 30 {
		t.Fatalf("default %d %v", d, e)
	}
	for _, d := range []int{6, 366, -1} {
		if _, e := NormalizeAnalyticsDays(d); e == nil {
			t.Fatalf("%d accepted", d)
		}
	}
}

// analyticsNow is noon today, and the clock of the events the processor
// counts itself from now on: the tests add minutes to it, never crossing
// an hour or a day.
func analyticsNow(t *testing.T, p *Processor) time.Time {
	t.Helper()
	now := time.Now()
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.Local)
	p.an.clock = func() time.Time { return noon }
	return noon
}

func view(page string) *model.AnalyticsBeacon {
	return &model.AnalyticsBeacon{Kind: analyticsKindView, Page: page}
}

func TestAnalyticsBeacons(t *testing.T) {
	p := newTestProcessor(t)
	t0 := analyticsNow(t, p)
	a := mustRegister(t, p, "an-a", "password")
	b := mustRegister(t, p, "an-b", "password")
	admin := adminUser(t, p)

	p.analyticsBeacon(t0, a.ID, view("home"))
	p.analyticsBeacon(t0.Add(60*time.Second), a.ID, &model.AnalyticsBeacon{Kind: analyticsKindPing, Page: "read"})
	p.analyticsBeacon(t0.Add(90*time.Second), a.ID, &model.AnalyticsBeacon{Kind: analyticsKindView, Page: "read", NovelID: "n1", ChapterID: "c1"})
	p.analyticsBeacon(t0, b.ID, view("explore"))

	// not counted: staff, bots
	if e := p.RecordAnalyticsBeacon(admin, view("admin"), uaDesktop); e != nil {
		t.Fatal(e)
	}
	if e := p.RecordAnalyticsBeacon(b, view("home"), "Googlebot/2.1"); e != nil {
		t.Fatal(e)
	}
	for _, bad := range []*model.AnalyticsBeacon{{Kind: "click", Page: "home"}, {Kind: "view", Page: "nowhere"}, {Kind: "view", Page: "home", NovelID: string(make([]byte, 65))}} {
		if e := p.RecordAnalyticsBeacon(a, bad, uaDesktop); e == nil || e.Code != model.ErrCodeInvalidRequest {
			t.Fatalf("%+v accepted: %+v", bad, e)
		}
	}

	r, errDetail := p.platformAnalytics(t0.Add(2*time.Minute), 7)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	tot := r.Totals
	if tot.PageViews != 3 || tot.Visitors != 2 || tot.Sessions != 2 || tot.ActiveSeconds != 90 || tot.ReadingSeconds != 30 {
		t.Fatalf("totals %+v", tot)
	}
	if tot.NewMembers != 2 || tot.NewVisitors != 2 || tot.ReturningVisitors != 0 || tot.ChaptersOpened != 1 {
		t.Fatalf("members %+v", tot)
	}
	if r.Now.Online != 2 || r.Now.Reading != 1 || r.Now.DailyActive != 2 || r.Now.MonthlyActive != 2 || r.Now.Members != 2 {
		t.Fatalf("now %+v", r.Now)
	}
	if len(r.Daily) != 7 || r.Daily[6].PageViews != 3 || r.Daily[6].Visitors != 2 || r.Daily[0].PageViews != 0 {
		t.Fatalf("daily %+v", r.Daily)
	}
	if len(r.Hours) != 1 || r.Hours[0].PageViews != 3 || r.Hours[0].Members != 2 {
		t.Fatalf("hours %+v", r.Hours)
	}

	// the minute point and the live view
	p.analyticsTick(t0.Add(2 * time.Minute))
	points, _ := p.ListAnalyticsPoints(context.AnalyticsMinute, t0, t0.Add(time.Hour))
	if len(points) != 1 || !points[0].Time.Equal(t0.Add(time.Minute)) || points[0].PageViews != 3 || points[0].Online != 2 || points[0].Reading != 1 {
		t.Fatalf("minute points %+v", points)
	}
	live, errDetail := p.analyticsLive(t0.Add(2*time.Minute + 10*time.Second))
	if errDetail != nil || len(live.Minutes) != analyticsLiveMinutes || live.Online != 2 {
		t.Fatalf("live %+v %v", live, errDetail)
	}
	if m := live.Minutes[len(live.Minutes)-2]; m.PageViews != 3 || m.Online != 2 {
		t.Fatalf("live minute %+v", m)
	}
}

func TestAnalyticsSessionsAndLimits(t *testing.T) {
	p := newTestProcessor(t)
	t0 := analyticsNow(t, p)
	a := mustRegister(t, p, "an-s", "password")
	p.analyticsBeacon(t0, a.ID, view("home"))
	// a long pause: a new session, no time credited
	p.analyticsBeacon(t0.Add(31*time.Minute), a.ID, view("home"))
	// a gap above the credit limit but inside the session: no time either
	p.analyticsBeacon(t0.Add(35*time.Minute), a.ID, view("home"))
	for range 70 {
		p.analyticsBeacon(t0.Add(40*time.Minute), a.ID, view("home"))
	}
	r, _ := p.platformAnalytics(t0.Add(41*time.Minute), 7)
	if r.Totals.Sessions != 2 || r.Totals.ActiveSeconds != 0 || r.Totals.PageViews != 3+analyticsMaxViewsPerMinute {
		t.Fatalf("totals %+v", r.Totals)
	}
}

func TestAnalyticsEvents(t *testing.T) {
	p := newTestProcessor(t)
	a := mustRegister(t, p, "an-e", "password")
	admin := adminUser(t, p)
	p.analyticsRead(a.ID, true)
	p.analyticsRead(a.ID, false)
	p.analyticsWrote(a.ID, 120)
	p.analyticsShelved(a.ID)
	p.analyticsNovelCreated(a.ID)
	p.analyticsPosition(a.ID, "n", "c", 0.5)
	p.analyticsPosition(a.ID, "n", "c", 1)
	p.analyticsPosition(a.ID, "n", "c", 0.99)
	// staff count nowhere
	p.analyticsRead(admin.ID, true)
	p.analyticsWrote(admin.ID, 500)
	p.analyticsNovelCreated(admin.ID)

	r, _ := p.platformAnalytics(time.Now(), 7)
	tot := r.Totals
	if tot.ChaptersRead != 1 || tot.WordsWritten != 120 || tot.ShelfAdds != 1 || tot.NovelsCreated != 1 || tot.ChaptersFinished != 1 || tot.NewMembers != 1 {
		t.Fatalf("totals %+v", tot)
	}
	today := r.Daily[len(r.Daily)-1]
	if today.ActiveReaders != 1 || today.ActiveAuthors != 1 || today.Visitors != 0 {
		t.Fatalf("today %+v", today)
	}
	// reading and writing are not visits
	if tot.Visitors != 0 || r.Now.DailyActive != 0 {
		t.Fatalf("visitors %+v %+v", tot, r.Now)
	}
}

func TestAnalyticsSurvivesRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	p := newTestProcessorAt(t, path)
	t0 := analyticsNow(t, p)
	a := mustRegister(t, p, "an-r", "password")
	p.analyticsBeacon(t0, a.ID, view("home"))
	p.analyticsRead(a.ID, true)
	p.StartAnalytics()
	p.Release()

	p = newTestProcessorAt(t, path)
	t.Cleanup(p.Release)
	p.an.clock = func() time.Time { return t0 }
	p.analyticsBeacon(t0.Add(time.Minute), a.ID, view("home"))
	r, _ := p.platformAnalytics(t0.Add(2*time.Minute), 7)
	today := r.Daily[len(r.Daily)-1]
	// the member is not counted twice; the presence is gone, so a session
	// starts again
	if today.PageViews != 2 || today.Visitors != 1 || today.ChaptersRead != 1 || today.ActiveReaders != 1 || today.Sessions != 2 {
		t.Fatalf("today %+v", today)
	}
	if len(r.Hours) != 1 || r.Hours[0].PageViews != 2 || r.Hours[0].Members < 1 {
		t.Fatalf("hours %+v", r.Hours)
	}
}

func TestAnalyticsRetention(t *testing.T) {
	p := newTestProcessor(t)
	now := analyticsNow(t, p)
	joined := now.AddDate(0, 0, -10)
	for i, returned := range []bool{true, false} {
		u, err := p.newUserRecord("ret"+string(rune('a'+i)), "password", "", model.AdminRoleNone)
		if err != nil {
			t.Fatal(err)
		}
		u.CreatedAt = joined
		if err := p.CreateUser(u); err != nil {
			t.Fatal(err)
		}
		if returned {
			if err := p.PutAnalyticsMemberDay(&context.AnalyticsMemberDayRecord{Date: dayOf(joined.AddDate(0, 0, 1)), UserID: u.ID, Visited: true}); err != nil {
				t.Fatal(err)
			}
		}
	}
	r, _ := p.platformAnalytics(now, 30)
	want := []model.AnalyticsRetention{{Day: 1, Cohort: 2, Returned: 1}, {Day: 7, Cohort: 2, Returned: 0}, {Day: 30, Cohort: 0, Returned: 0}}
	if len(r.Retention) != 3 {
		t.Fatalf("retention %+v", r.Retention)
	}
	for i := range want {
		if r.Retention[i] != want[i] {
			t.Fatalf("retention %+v, want %+v", r.Retention, want)
		}
	}
	// joined before the range: not in the cohort
	r, _ = p.platformAnalytics(now, 7)
	if r.Retention[0].Cohort != 0 || r.Totals.NewVisitors != 0 || r.Totals.Visitors != 0 {
		t.Fatalf("7 days %+v %+v", r.Retention, r.Totals)
	}
}

func TestAnalyticsInBackups(t *testing.T) {
	p := newTestProcessor(t)
	t0 := analyticsNow(t, p)
	a := mustRegister(t, p, "an-bk", "password")
	p.analyticsBeacon(t0, a.ID, view("home"))
	p.flushAnalytics(t0)
	var buf bytes.Buffer
	_, counts, errDetail := p.ExportBackup(&buf)
	if errDetail != nil || counts.AnalyticsDays != 1 || counts.AnalyticsMemberDays != 1 {
		t.Fatalf("export %+v %v", counts, errDetail)
	}
	// more traffic after the backup is gone after restoring it
	p.analyticsBeacon(t0.Add(time.Minute), a.ID, view("home"))
	data := buf.Bytes()
	if _, errDetail := p.RestoreBackup(bytes.NewReader(data), int64(len(data))); errDetail != nil {
		t.Fatal(errDetail)
	}
	r, _ := p.platformAnalytics(t0.Add(2*time.Minute), 7)
	if today := r.Daily[len(r.Daily)-1]; today.PageViews != 1 || today.Visitors != 1 {
		t.Fatalf("after restore %+v", today)
	}
}
