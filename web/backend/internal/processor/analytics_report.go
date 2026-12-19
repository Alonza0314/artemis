package processor

// The platform analytics report for managers (GET /api/admin/analytics and
// /live), built from what analytics.go stored.

import (
	"backend/internal/context"
	"backend/model"
	"fmt"
	"time"
)

const (
	defaultAnalyticsDays = 30
	minAnalyticsDays     = 7
	maxAnalyticsDays     = 365
	// the heat map covers at most the hours kept
	maxAnalyticsHourDays = 90
	// the live chart: the last 24 hours
	analyticsLiveMinutes = 24 * 60
)

// analyticsRetentionDays are the days after joining the retention is
// measured on.
var analyticsRetentionDays = []int{1, 7, 30}

// NormalizeAnalyticsDays fills in the default and checks the range (400
// INVALID_REQUEST).
func NormalizeAnalyticsDays(days int) (int, *model.ErrorDetail) {
	if days == 0 {
		return defaultAnalyticsDays, nil
	}
	if days < minAnalyticsDays || days > maxAnalyticsDays {
		return 0, errInvalidRequest(fmt.Sprintf("days must be between %d and %d", minAnalyticsDays, maxAnalyticsDays))
	}
	return days, nil
}

// GetAnalyticsLive returns who is online now and the last 24 hours minute
// by minute.
func (p *Processor) GetAnalyticsLive() (*model.AnalyticsLive, *model.ErrorDetail) {
	return p.analyticsLive(time.Now())
}

func (p *Processor) analyticsLive(now time.Time) (*model.AnalyticsLive, *model.ErrorDetail) {
	current := now.UTC().Truncate(time.Minute)
	from := current.Add(-(analyticsLiveMinutes - 1) * time.Minute)
	points, err := p.ListAnalyticsPoints(context.AnalyticsMinute, from, current)
	if err != nil {
		p.ProcLog.Errorf("Failed to load the analytics minutes: %v", err)
		return nil, errInternal("Failed to load the analytics")
	}
	byTime := make(map[time.Time]*context.AnalyticsPointRecord, len(points))
	for _, pt := range points {
		byTime[pt.Time.UTC()] = pt
	}
	a := p.an
	a.mu.Lock()
	online, reading := a.countOnline(now)
	inProgress := a.minuteViews
	a.mu.Unlock()

	out := &model.AnalyticsLive{Online: online, Reading: reading, Minutes: make([]model.AnalyticsMinute, 0, analyticsLiveMinutes)}
	for t := from; !t.After(current); t = t.Add(time.Minute) {
		m := model.AnalyticsMinute{Time: t}
		if pt := byTime[t]; pt != nil {
			m.PageViews, m.Online, m.Reading = pt.PageViews, pt.Online, pt.Reading
		}
		if t.Equal(current) {
			m.PageViews, m.Online, m.Reading = inProgress, online, reading
		}
		out.Minutes = append(out.Minutes, m)
	}
	return out, nil
}

// GetPlatformAnalytics returns the platform analytics of the last days days
// (already normalized).
func (p *Processor) GetPlatformAnalytics(days int) (*model.PlatformAnalytics, *model.ErrorDetail) {
	return p.platformAnalytics(time.Now(), days)
}

func (p *Processor) platformAnalytics(now time.Time, days int) (*model.PlatformAnalytics, *model.ErrorDetail) {
	p.flushAnalytics(now)
	internal := func(what string, err error) *model.ErrorDetail {
		p.ProcLog.Errorf("Failed to load %s: %v", what, err)
		return errInternal("Failed to load the analytics")
	}

	dates := lastDays(now, days)
	from, today := dates[0], dates[len(dates)-1]
	records, err := p.ListAnalyticsDays(from, today)
	if err != nil {
		return nil, internal("the analytics days", err)
	}
	byDate := make(map[string]*context.AnalyticsDayRecord, len(records))
	for _, r := range records {
		byDate[r.Date] = r
	}

	// member days: the range, and at least the last 30 days for the active
	// member counts
	memberFrom := min(from, lastDays(now, 30)[0])
	memberDays, err := p.ListAnalyticsMemberDays(memberFrom, today)
	if err != nil {
		return nil, internal("the active members", err)
	}
	users, err := p.ListUsers()
	if err != nil {
		return nil, internal("the users", err)
	}
	joined := map[string]string{} // member id -> day joined, staff left out
	for _, u := range users {
		if u.AdminRole == model.AdminRoleNone {
			joined[u.ID] = dayOf(u.CreatedAt)
		}
	}

	out := &model.PlatformAnalytics{Days: days, From: from, To: today, Daily: make([]model.AnalyticsDay, 0, days)}

	// right now
	a := p.an
	a.mu.Lock()
	out.Now.Online, out.Now.Reading = a.countOnline(now)
	a.mu.Unlock()
	week, month := lastDays(now, 7)[0], lastDays(now, 30)[0]
	dailySet, weeklySet, monthlySet, rangeSet := map[string]bool{}, map[string]bool{}, map[string]bool{}, map[string]bool{}
	visited := map[string]map[string]bool{} // date -> members who visited
	for _, m := range memberDays {
		if !m.Visited {
			continue
		}
		if visited[m.Date] == nil {
			visited[m.Date] = map[string]bool{}
		}
		visited[m.Date][m.UserID] = true
		if m.Date == today {
			dailySet[m.UserID] = true
		}
		if m.Date >= week {
			weeklySet[m.UserID] = true
		}
		if m.Date >= month {
			monthlySet[m.UserID] = true
		}
		if m.Date >= from {
			rangeSet[m.UserID] = true
		}
	}
	out.Now.DailyActive, out.Now.WeeklyActive, out.Now.MonthlyActive = len(dailySet), len(weeklySet), len(monthlySet)
	out.Now.Members = len(joined)
	if listed, err := p.ListListedNovels(); err != nil {
		return nil, internal("the listed novels", err)
	} else {
		out.Now.ListedNovels = len(listed)
	}

	// the days and the totals
	t := &out.Totals
	for _, date := range dates {
		d := model.AnalyticsDay{Date: date}
		if r := byDate[date]; r != nil {
			d = model.AnalyticsDay{
				Date: date, PageViews: r.PageViews, Visitors: r.Visitors, Sessions: r.Sessions,
				ActiveSeconds: r.ActiveSeconds, ReadingSeconds: r.ReadingSeconds, PeakOnline: r.PeakOnline,
				NewMembers: r.NewMembers, ChaptersRead: r.ChaptersRead, WordsWritten: r.WordsWritten,
				ActiveReaders: r.ActiveReaders, ActiveAuthors: r.ActiveAuthors, ShelfAdds: r.ShelfAdds, NovelsCreated: r.NovelsCreated,
			}
			t.ChaptersOpened += r.ChaptersOpened
			t.ChaptersFinished += r.ChaptersFinished
		}
		out.Daily = append(out.Daily, d)
		t.PageViews += d.PageViews
		t.Sessions += d.Sessions
		t.ActiveSeconds += d.ActiveSeconds
		t.ReadingSeconds += d.ReadingSeconds
		t.PeakOnline = max(t.PeakOnline, d.PeakOnline)
		t.NewMembers += d.NewMembers
		t.ChaptersRead += d.ChaptersRead
		t.WordsWritten += d.WordsWritten
		t.ShelfAdds += d.ShelfAdds
		t.NovelsCreated += d.NovelsCreated
	}
	t.Visitors = len(rangeSet)
	for id := range rangeSet {
		if j, ok := joined[id]; ok && j >= from {
			t.NewVisitors++
		}
	}
	t.ReturningVisitors = t.Visitors - t.NewVisitors
	if t.Sessions > 0 {
		t.AvgSessionSeconds = float64(t.ActiveSeconds) / float64(t.Sessions)
		t.PagesPerSession = float64(t.PageViews) / float64(t.Sessions)
	}
	if t.ChaptersOpened > 0 {
		t.CompletionRate = min(1, float64(t.ChaptersFinished)/float64(t.ChaptersOpened))
	}

	// retention: members who joined in the range, on the n-th day after
	for _, n := range analyticsRetentionDays {
		r := model.AnalyticsRetention{Day: n}
		for id, j := range joined {
			if j < from {
				continue
			}
			jt, err := time.ParseInLocation(dateLayout, j, time.Local)
			if err != nil {
				continue
			}
			target := time.Date(jt.Year(), jt.Month(), jt.Day()+n, 12, 0, 0, 0, time.Local).Format(dateLayout)
			// only days that are over
			if target >= today {
				continue
			}
			r.Cohort++
			if visited[target][id] {
				r.Returned++
			}
		}
		out.Retention = append(out.Retention, r)
	}

	// the hours, for the heat map
	hourDays := min(days, maxAnalyticsHourDays)
	hourFrom := now.UTC().Truncate(time.Hour).Add(-time.Duration(hourDays*24-1) * time.Hour)
	hours, err := p.ListAnalyticsPoints(context.AnalyticsHour, hourFrom, now.UTC().Truncate(time.Hour).Add(time.Hour))
	if err != nil {
		return nil, internal("the analytics hours", err)
	}
	out.Hours = make([]model.AnalyticsHour, 0, len(hours))
	for _, h := range hours {
		out.Hours = append(out.Hours, model.AnalyticsHour{Time: h.Time.UTC(), PageViews: h.PageViews, Members: h.Members})
	}

	return out, nil
}
