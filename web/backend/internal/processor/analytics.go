package processor

// Platform analytics: what members do on the site, counted in memory and
// written to the DB once a minute (minute and hour points, the day's record,
// who was active today). Only totals are kept, never a member's browsing:
// the one per-member record is which days they visited / read / wrote
// (kept MaxAnalyticsMemberDays days). Platform staff (reviewers, managers)
// and bots are never counted. See docs/analytics.md.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"strings"
	"sync"
	"time"
)

const (
	// a member is online while their last activity is this recent
	analyticsOnlineWindow = 5 * time.Minute
	// a longer pause ends a session
	analyticsSessionGap = 30 * time.Minute
	// the time between two events of a member counts as time on the site
	// only up to this (the web app pings every minute while visible)
	analyticsMaxCredit = 2 * time.Minute
	// how long minute and hour points are kept
	analyticsMinuteKeep = 48 * time.Hour
	analyticsHourKeep   = 90 * 24 * time.Hour
	// page views of one member counted per minute at most
	analyticsMaxViewsPerMinute = 60
	analyticsKindView          = "view"
	analyticsKindPing          = "ping"
	analyticsPageRead          = "read"

	// a chapter counts as finished once the saved position reaches this
	analyticsFinishedProgress = 0.97
)

// analyticsPages are the page kinds a beacon may report.
var analyticsPages = map[string]bool{
	"home": true, "explore": true, "novel": true, analyticsPageRead: true,
	"shelf": true, "rankings": true, "profile": true, "author": true,
	"write": true, "settings": true, "admin": true, "other": true,
}

type analyticsPresence struct {
	lastSeen time.Time
	page     string
	// page views counted in minute (the rate limit)
	minute time.Time
	views  int
}

// analytics is the in-memory state; a pointer in Processor, since the
// backend embeds Processor by value.
type analytics struct {
	mu sync.Mutex

	presence map[string]*analyticsPresence

	// page views of the minute in progress
	minuteViews int

	// the hour in progress (UTC) and its distinct members
	hour        context.AnalyticsPointRecord
	hourMembers map[string]struct{}

	// the day in progress (nil until loaded), what each member did on it
	// (as stored, plus what is not written yet), the members whose record
	// changed, the staff seen today, and the (member, chapter) pairs
	// opened / finished today
	day      *context.AnalyticsDayRecord
	members  map[string]*context.AnalyticsMemberDayRecord
	dirty    map[string]struct{}
	staff    map[string]bool
	opened   map[string]struct{}
	finished map[string]struct{}

	lastPrune time.Time

	// the clock of the events the processor counts itself (time.Now; tests
	// replace it)
	clock func() time.Time

	stop chan struct{}
	done chan struct{}
}

func newAnalytics() *analytics {
	return &analytics{presence: map[string]*analyticsPresence{}, hourMembers: map[string]struct{}{}, clock: time.Now}
}

// ---- background loop ----

// StartAnalytics starts writing the analytics to the DB once a minute, at
// the start of each minute. Release stops it (and writes what is left).
func (p *Processor) StartAnalytics() {
	a := p.an
	a.mu.Lock()
	if a.stop != nil {
		a.mu.Unlock()
		return
	}
	a.stop, a.done = make(chan struct{}), make(chan struct{})
	stop, done := a.stop, a.done
	a.mu.Unlock()
	go func() {
		defer close(done)
		for {
			now := time.Now()
			wait := now.Truncate(time.Minute).Add(time.Minute).Sub(now)
			select {
			case <-stop:
				return
			case <-time.After(wait):
				p.analyticsTick(time.Now())
			}
		}
	}()
}

// stopAnalytics stops the loop started by StartAnalytics and writes the
// state of the hour and day in progress.
func (p *Processor) stopAnalytics() {
	a := p.an
	a.mu.Lock()
	stop, done := a.stop, a.done
	a.stop, a.done = nil, nil
	a.mu.Unlock()
	if stop == nil {
		return
	}
	close(stop)
	<-done
	p.flushAnalytics(time.Now())
}

// analyticsTick runs at the start of each minute: it writes the point of
// the minute that just ended, the hour and day in progress (closing them
// when they ended) and prunes old points once an hour.
func (p *Processor) analyticsTick(now time.Time) {
	a := p.an
	a.mu.Lock()
	defer a.mu.Unlock()
	online, reading := a.countOnline(now)
	minute := context.AnalyticsPointRecord{
		Time: now.Truncate(time.Minute).Add(-time.Minute), PageViews: a.minuteViews, Online: online, Reading: reading,
	}
	a.minuteViews = 0
	if err := p.PutAnalyticsPoint(context.AnalyticsMinute, &minute); err != nil {
		p.ProcLog.Warnf("Failed to store the analytics of %s: %v", minute.Time.Format(time.RFC3339), err)
	}
	// the online count belongs to the day the minute was in
	p.analyticsRollover(minute.Time)
	if a.day != nil {
		a.day.PeakOnline = max(a.day.PeakOnline, online)
	}
	p.analyticsRollover(now)
	p.writeAnalytics()
	a.prunePresence(now)
	if now.Sub(a.lastPrune) >= time.Hour {
		a.lastPrune = now
		p.pruneAnalytics(now)
	}
}

// flushAnalytics writes the hour and day in progress, so a report read
// right after sees everything counted so far.
func (p *Processor) flushAnalytics(now time.Time) {
	a := p.an
	a.mu.Lock()
	defer a.mu.Unlock()
	p.analyticsRollover(now)
	p.writeAnalytics()
}

// reloadAnalytics drops the day in progress, so it is read again from the
// DB (after a restore replaced it).
func (p *Processor) reloadAnalytics() {
	a := p.an
	a.mu.Lock()
	defer a.mu.Unlock()
	a.day = nil
}

func (p *Processor) pruneAnalytics(now time.Time) {
	if err := p.PruneAnalyticsPoints(context.AnalyticsMinute, now.Add(-analyticsMinuteKeep)); err != nil {
		p.ProcLog.Warnf("Failed to prune analytics minutes: %v", err)
	}
	if err := p.PruneAnalyticsPoints(context.AnalyticsHour, now.Add(-analyticsHourKeep)); err != nil {
		p.ProcLog.Warnf("Failed to prune analytics hours: %v", err)
	}
	if err := p.PruneAnalyticsMemberDays(lastDays(now, context.MaxAnalyticsMemberDays)[0]); err != nil {
		p.ProcLog.Warnf("Failed to prune analytics member days: %v", err)
	}
}

// ---- state (a.mu held) ----

// analyticsRollover makes the hour and day of now the ones in progress:
// a finished hour or day is written first. It loads the day from the DB
// when it has not been yet.
func (p *Processor) analyticsRollover(now time.Time) {
	a := p.an
	hour := now.UTC().Truncate(time.Hour)
	if !a.hour.Time.Equal(hour) {
		if !a.hour.Time.IsZero() && hour.After(a.hour.Time) {
			p.writeAnalyticsHour()
		}
		if a.hour.Time.IsZero() || hour.After(a.hour.Time) {
			a.hour = context.AnalyticsPointRecord{Time: hour}
			a.hourMembers = map[string]struct{}{}
			p.loadAnalyticsHour()
		}
	}
	date := dayOf(now)
	if a.day != nil && a.day.Date == date {
		return
	}
	if a.day != nil && date < a.day.Date {
		// a clock step back: keep counting into the newer day
		return
	}
	if a.day != nil {
		p.writeAnalytics()
	}
	p.loadAnalyticsDay(date)
}

// loadAnalyticsHour continues an hour stored before a restart.
func (p *Processor) loadAnalyticsHour() {
	a := p.an
	points, err := p.ListAnalyticsPoints(context.AnalyticsHour, a.hour.Time, a.hour.Time.Add(time.Hour))
	if err != nil {
		p.ProcLog.Warnf("Failed to load the analytics hour: %v", err)
		return
	}
	if len(points) == 1 {
		a.hour = *points[0]
	}
}

func (p *Processor) loadAnalyticsDay(date string) {
	a := p.an
	a.day = &context.AnalyticsDayRecord{Date: date}
	a.members = map[string]*context.AnalyticsMemberDayRecord{}
	a.dirty = map[string]struct{}{}
	a.staff = map[string]bool{}
	a.opened = map[string]struct{}{}
	a.finished = map[string]struct{}{}
	if days, err := p.ListAnalyticsDays(date, date); err != nil {
		p.ProcLog.Warnf("Failed to load the analytics of %s: %v", date, err)
	} else if len(days) == 1 {
		a.day = days[0]
	}
	if members, err := p.ListAnalyticsMemberDays(date, date); err != nil {
		p.ProcLog.Warnf("Failed to load the active members of %s: %v", date, err)
	} else {
		for _, m := range members {
			a.members[m.UserID] = m
		}
	}
}

func (p *Processor) writeAnalyticsHour() {
	a := p.an
	a.hour.Members = max(a.hour.Members, len(a.hourMembers))
	if err := p.PutAnalyticsPoint(context.AnalyticsHour, &a.hour); err != nil {
		p.ProcLog.Warnf("Failed to store the analytics hour %s: %v", a.hour.Time.Format(time.RFC3339), err)
	}
}

// writeAnalytics writes the hour and day in progress and the member days
// that changed.
func (p *Processor) writeAnalytics() {
	a := p.an
	if !a.hour.Time.IsZero() {
		p.writeAnalyticsHour()
	}
	if a.day == nil {
		return
	}
	for id := range a.dirty {
		if err := p.PutAnalyticsMemberDay(a.members[id]); err != nil && !errors.Is(err, context.ErrUserNotFound) {
			p.ProcLog.Warnf("Failed to store the activity of %s on %s: %v", id, a.day.Date, err)
			continue
		}
		delete(a.dirty, id)
	}
	visitors, readers, authors := 0, 0, 0
	for _, m := range a.members {
		if m.Visited {
			visitors++
		}
		if m.Read {
			readers++
		}
		if m.Wrote {
			authors++
		}
	}
	a.day.Visitors, a.day.ActiveReaders, a.day.ActiveAuthors = visitors, readers, authors
	// the pairs are not kept over a restart: never count below what was
	// stored before it
	a.day.ChaptersOpened = max(a.day.ChaptersOpened, len(a.opened))
	a.day.ChaptersFinished = max(a.day.ChaptersFinished, len(a.finished))
	if err := p.PutAnalyticsDay(a.day); err != nil {
		p.ProcLog.Warnf("Failed to store the analytics of %s: %v", a.day.Date, err)
	}
}

// countOnline counts the members active in the last analyticsOnlineWindow,
// and those of them last seen on a chapter.
func (a *analytics) countOnline(now time.Time) (online, reading int) {
	for _, pr := range a.presence {
		if now.Sub(pr.lastSeen) <= analyticsOnlineWindow {
			online++
			if pr.page == analyticsPageRead {
				reading++
			}
		}
	}
	return online, reading
}

// prunePresence forgets members whose session ended.
func (a *analytics) prunePresence(now time.Time) {
	for id, pr := range a.presence {
		if now.Sub(pr.lastSeen) > analyticsSessionGap {
			delete(a.presence, id)
		}
	}
}

// member returns what userID did today, nil for staff. Roles are looked up
// once a day.
func (p *Processor) analyticsMember(userID string) *context.AnalyticsMemberDayRecord {
	a := p.an
	isStaff, known := a.staff[userID]
	if !known {
		u, err := p.GetUserByID(userID)
		if err != nil {
			return nil
		}
		isStaff = u.AdminRole != model.AdminRoleNone
		a.staff[userID] = isStaff
	}
	if isStaff {
		return nil
	}
	m := a.members[userID]
	if m == nil {
		m = &context.AnalyticsMemberDayRecord{Date: a.day.Date, UserID: userID}
		a.members[userID] = m
	}
	return m
}

// mark sets a flag of a member's day; the record is written when it changed.
func (a *analytics) mark(m *context.AnalyticsMemberDayRecord, flag *bool) {
	if !*flag {
		*flag = true
		a.dirty[m.UserID] = struct{}{}
	}
}

// ---- events ----

// RecordAnalyticsBeacon counts a page view or ping of user. 400
// INVALID_REQUEST for an unknown kind or page; staff and bots are accepted
// but not counted. userAgent is the request's.
func (p *Processor) RecordAnalyticsBeacon(user *model.User, req *model.AnalyticsBeacon, userAgent string) *model.ErrorDetail {
	if req.Kind != analyticsKindView && req.Kind != analyticsKindPing {
		e := errInvalidRequest("kind must be view or ping")
		e.Field = "kind"
		return e
	}
	if !analyticsPages[req.Page] {
		e := errInvalidRequest("unknown page")
		e.Field = "page"
		return e
	}
	if len(req.NovelID) > 64 || len(req.ChapterID) > 64 {
		return errInvalidRequest("novelId or chapterId too long")
	}
	if user.AdminRole != model.AdminRoleNone || isBot(userAgent) {
		return nil
	}
	p.analyticsBeacon(time.Now(), user.ID, req)
	return nil
}

func (p *Processor) analyticsBeacon(now time.Time, userID string, req *model.AnalyticsBeacon) {
	a := p.an
	a.mu.Lock()
	defer a.mu.Unlock()
	p.analyticsRollover(now)
	m := p.analyticsMember(userID)
	if m == nil {
		return
	}
	day := a.day

	pr := a.presence[userID]
	if pr == nil || now.Sub(pr.lastSeen) > analyticsSessionGap {
		day.Sessions++
	}
	if pr != nil {
		if gap := now.Sub(pr.lastSeen); gap > 0 && gap <= analyticsMaxCredit {
			secs := int64(gap.Seconds())
			day.ActiveSeconds += secs
			a.hour.ActiveSeconds += secs
			if pr.page == analyticsPageRead {
				day.ReadingSeconds += secs
				a.hour.ReadingSeconds += secs
			}
		}
	} else {
		pr = &analyticsPresence{}
		a.presence[userID] = pr
	}
	pr.lastSeen, pr.page = now, req.Page

	if req.Kind == analyticsKindView {
		if minute := now.Truncate(time.Minute); !pr.minute.Equal(minute) {
			pr.minute, pr.views = minute, 0
		}
		pr.views++
		if pr.views <= analyticsMaxViewsPerMinute {
			day.PageViews++
			a.hour.PageViews++
			a.minuteViews++
			if req.Page == analyticsPageRead && req.NovelID != "" && req.ChapterID != "" {
				a.opened[userID+"/"+req.NovelID+"/"+req.ChapterID] = struct{}{}
			}
		}
	}
	a.hourMembers[userID] = struct{}{}
	a.mark(m, &m.Visited)
}

// analyticsEvent runs fn on the day in progress and what userID did on it,
// unless userID is staff.
func (p *Processor) analyticsEvent(userID string, fn func(day *context.AnalyticsDayRecord, m *context.AnalyticsMemberDayRecord)) {
	a := p.an
	a.mu.Lock()
	defer a.mu.Unlock()
	p.analyticsRollover(a.clock())
	if m := p.analyticsMember(userID); m != nil {
		fn(a.day, m)
	}
}

// analyticsJoined counts a new member.
func (p *Processor) analyticsJoined(userID string) {
	p.analyticsEvent(userID, func(day *context.AnalyticsDayRecord, _ *context.AnalyticsMemberDayRecord) {
		day.NewMembers++
	})
}

// analyticsRead counts a chapter read (firstRead: the member's first read
// of it).
func (p *Processor) analyticsRead(userID string, firstRead bool) {
	p.analyticsEvent(userID, func(day *context.AnalyticsDayRecord, m *context.AnalyticsMemberDayRecord) {
		if firstRead {
			day.ChaptersRead++
		}
		p.an.mark(m, &m.Read)
	})
}

// analyticsPosition counts a chapter as finished once the saved position
// reaches its end.
func (p *Processor) analyticsPosition(userID, novelID, chapterID string, progress float64) {
	if progress < analyticsFinishedProgress {
		return
	}
	p.analyticsEvent(userID, func(*context.AnalyticsDayRecord, *context.AnalyticsMemberDayRecord) {
		p.an.finished[userID+"/"+novelID+"/"+chapterID] = struct{}{}
	})
}

// analyticsWrote counts words written for userID (by them or their AI).
func (p *Processor) analyticsWrote(userID string, words int) {
	p.analyticsEvent(userID, func(day *context.AnalyticsDayRecord, m *context.AnalyticsMemberDayRecord) {
		day.WordsWritten += words
		p.an.mark(m, &m.Wrote)
	})
}

// analyticsShelved counts a novel put on a shelf.
func (p *Processor) analyticsShelved(userID string) {
	p.analyticsEvent(userID, func(day *context.AnalyticsDayRecord, _ *context.AnalyticsMemberDayRecord) {
		day.ShelfAdds++
	})
}

// analyticsNovelCreated counts a new novel.
func (p *Processor) analyticsNovelCreated(userID string) {
	p.analyticsEvent(userID, func(day *context.AnalyticsDayRecord, _ *context.AnalyticsMemberDayRecord) {
		day.NovelsCreated++
	})
}

// ---- user agent ----

var botMarkers = []string{"bot", "crawl", "spider", "slurp", "headless", "curl/", "wget/", "python-", "scrapy", "phantomjs", "lighthouse"}

// isBot tells whether userAgent is a crawler or an automated browser; an
// empty one counts as a bot.
func isBot(userAgent string) bool {
	ua := strings.ToLower(userAgent)
	if strings.TrimSpace(ua) == "" {
		return true
	}
	for _, m := range botMarkers {
		if strings.Contains(ua, m) {
			return true
		}
	}
	return false
}
