package processor

// Reader and author levels. Every source of 月光 points is a credit with a
// unique key (see docs/levels.md); raising a credit keeps the maximum, so
// re-reading, re-publishing, restarts and the startup backfill never count
// twice, and deleting things never takes points away. 100 points make one
// 新月; the level is the base-10 breakdown of the moons (新月 → 下弦月 →
// 上弦月 → 滿月 → 月冠, the last unbounded). A failure to credit is logged and
// never fails the action that earned it.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"strings"
	"time"
)

const (
	// pointsPerMoon is how many 月光 points make one 新月
	pointsPerMoon = 100

	// reader track
	wordsPerReadPoint    = 20  // first read of a chapter: words / 20
	pointsReadingDay     = 20  // a day with any chapter read
	readingStreakDays    = 7   // every 7 consecutive reading days ...
	pointsReadingStreak  = 100 // ... earn this
	wordsPerPublishPoint = 10  // author: the published words of a chapter / 10
	pointsApproved       = 50  // author: a chapter approved in review (first time)
	pointsListed         = 500 // author: a novel listed in explore
	pointsNewReader      = 30  // author: another member's first read of one of my novels
	pointsWritingDay     = 20  // author: a day with words written

	// maxRecentGains is how many recent credits GET /api/me/levels returns
	maxRecentGains = 20
)

// ---- tier math ----

// levelSummary breaks points down into moons and tiers.
func levelSummary(points int64) model.LevelSummary {
	if points < 0 {
		points = 0
	}
	moons := points / pointsPerMoon
	s := model.LevelSummary{
		Points: points,
		Moons:  moons,
		Tiers: model.LevelTiers{
			NewMoon:      int(moons % 10),
			LastQuarter:  int(moons / 10 % 10),
			FirstQuarter: int(moons / 100 % 10),
			FullMoon:     int(moons / 1000 % 10),
			Crown:        moons / 10000,
		},
	}
	switch t := s.Tiers; {
	case t.Crown > 0:
		s.Headline = model.LevelHeadline{Tier: model.LevelTierCrown, Count: t.Crown}
	case t.FullMoon > 0:
		s.Headline = model.LevelHeadline{Tier: model.LevelTierFullMoon, Count: int64(t.FullMoon)}
	case t.FirstQuarter > 0:
		s.Headline = model.LevelHeadline{Tier: model.LevelTierFirstQuarter, Count: int64(t.FirstQuarter)}
	case t.LastQuarter > 0:
		s.Headline = model.LevelHeadline{Tier: model.LevelTierLastQuarter, Count: int64(t.LastQuarter)}
	default:
		s.Headline = model.LevelHeadline{Tier: model.LevelTierNewMoon, Count: int64(t.NewMoon)}
	}
	return s
}

// ---- credit keys and points ----

func readCreditKey(chapterID string) string    { return "read:" + chapterID }
func readingDayCreditKey(date string) string   { return "rday:" + date }
func streakCreditKey(endDate string) string    { return "rstreak:" + endDate }
func publishCreditKey(chapterID string) string { return "pub:" + chapterID }
func approveCreditKey(chapterID string) string { return "approve:" + chapterID }
func listedCreditKey(novelID string) string    { return "listed:" + novelID }
func readerCreditKey(novelID, userID string) string {
	return "reader:" + novelID + ":" + userID
}
func writingDayCreditKey(date string) string { return "wday:" + date }

func readPoints(words int) int64    { return int64(max(words, 0) / wordsPerReadPoint) }
func publishPoints(words int) int64 { return int64(max(words, 0) / wordsPerPublishPoint) }

// streakMilestones returns the last day of every 7, 14, 21, ... consecutive
// days of the sorted days active.
func streakMilestones(active []string) []string {
	var out []string
	run := 0
	var prev time.Time
	for _, d := range active {
		t, err := time.Parse(dateLayout, d)
		if err != nil {
			continue
		}
		if run > 0 && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		prev = t
		if run%readingStreakDays == 0 {
			out = append(out, d)
		}
	}
	return out
}

// readingDays returns the days of activity with any chapter read.
func readingDays(activity []*context.DailyActivityRecord) []string {
	var out []string
	for _, a := range activity {
		if a.ReadingDay || a.ChaptersRead > 0 {
			out = append(out, a.Date)
		}
	}
	return out
}

// dayTime is noon (server local time) of the day date, the time of a credit
// for a whole day when the backfill does not know a better one.
func dayTime(date string) time.Time {
	t, err := time.ParseInLocation(dateLayout, date, time.Local)
	if err != nil {
		return time.Time{}
	}
	return t.Add(12 * time.Hour).UTC()
}

// ---- raising ----

// raiseCredits raises credits, logging (never returning) a failure.
func (p *Processor) raiseCredits(what string, raises ...context.LevelRaise) {
	if len(raises) == 0 {
		return
	}
	if _, err := p.RaiseLevelCredits(raises); err != nil {
		p.ProcLog.Warnf("Failed to credit level points for %s: %v", what, err)
	}
}

// raiseAuthorCredits raises author-track credits of userID when they have
// the author area on (points already earned stay when it is turned off).
func (p *Processor) raiseAuthorCredits(userID, what string, raises ...context.LevelRaise) {
	if len(raises) == 0 {
		return
	}
	u, err := p.GetUserByID(userID)
	if err != nil {
		if !errors.Is(err, context.ErrUserNotFound) {
			p.ProcLog.Warnf("Failed to credit level points for %s: %v", what, err)
		}
		return
	}
	if !u.IsAuthor {
		return
	}
	p.raiseCredits(what, raises...)
}

func authorRaise(userID, key, novelID string, points int64, at time.Time) context.LevelRaise {
	return context.LevelRaise{UserID: userID, Track: model.LevelTrackAuthor, Key: key, NovelID: novelID, Points: points, At: at}
}

func readerRaise(userID, key, novelID string, points int64, at time.Time) context.LevelRaise {
	return context.LevelRaise{UserID: userID, Track: model.LevelTrackReader, Key: key, NovelID: novelID, Points: points, At: at}
}

// creditChapterRead credits a recorded read of chapterID (words published
// words) of novel n by readerID at now: the first read and the distinct
// reader (firstRead only), the reading day and the reading streaks.
func (p *Processor) creditChapterRead(readerID string, n *context.NovelRecord, chapterID string, words int, firstRead bool, now time.Time) {
	at, today := now.UTC(), dayOf(now)
	raises := []context.LevelRaise{readerRaise(readerID, readingDayCreditKey(today), "", pointsReadingDay, at)}
	if firstRead {
		raises = append(raises, readerRaise(readerID, readCreditKey(chapterID), n.ID, readPoints(words), at))
	}
	activity, err := p.ListDailyActivity(readerID)
	if err != nil {
		p.ProcLog.Warnf("Failed to load activity of %s for streak points: %v", readerID, err)
	} else {
		// every milestone, so a missed one heals; each is credited once
		for _, d := range streakMilestones(readingDays(activity)) {
			raises = append(raises, readerRaise(readerID, streakCreditKey(d), "", pointsReadingStreak, at))
		}
	}
	p.raiseCredits("reading", raises...)
	if firstRead {
		p.raiseAuthorCredits(n.AuthorID, "a new reader", authorRaise(n.AuthorID, readerCreditKey(n.ID, readerID), n.ID, pointsNewReader, at))
	}
}

// creditWritingDay credits today as a writing day of userID.
func (p *Processor) creditWritingDay(userID string, now time.Time) {
	p.raiseAuthorCredits(userID, "a writing day", authorRaise(userID, writingDayCreditKey(dayOf(now)), "", pointsWritingDay, now.UTC()))
}

// creditPublished credits the published words of chapterIDs of novelID
// (owned by authorID) and the listing of the novel.
func (p *Processor) creditPublished(authorID, novelID string, chapterIDs []string) {
	n, err := p.GetNovel(novelID)
	if err != nil {
		p.ProcLog.Warnf("Failed to load novel %s for publish points: %v", novelID, err)
		return
	}
	chapters, err := p.ListChapters(novelID)
	if err != nil {
		p.ProcLog.Warnf("Failed to load chapters of %s for publish points: %v", novelID, err)
		return
	}
	want := make(map[string]struct{}, len(chapterIDs))
	for _, id := range chapterIDs {
		want[id] = struct{}{}
	}
	var raises []context.LevelRaise
	for _, c := range chapters {
		if _, ok := want[c.ID]; ok && c.IsPublished() {
			raises = append(raises, authorRaise(authorID, publishCreditKey(c.ID), novelID, publishPoints(c.PublishedWordCount), c.PublishedAt))
		}
	}
	if !n.ListedAt.IsZero() {
		raises = append(raises, authorRaise(authorID, listedCreditKey(novelID), novelID, pointsListed, n.ListedAt))
	}
	p.raiseAuthorCredits(authorID, "publishing", raises...)
}

// creditApproved credits the approved chapters among decisions of novel n.
func (p *Processor) creditApproved(n *context.NovelRecord, decisions []context.ReviewDecisionInput, at time.Time) {
	var raises []context.LevelRaise
	for _, d := range decisions {
		if d.Decision == model.ReviewDecisionApproved {
			raises = append(raises, authorRaise(n.AuthorID, approveCreditKey(d.ChapterID), n.ID, pointsApproved, at))
		}
	}
	p.raiseAuthorCredits(n.AuthorID, "approved chapters", raises...)
}

// ---- reading levels ----

// authorLevelOf returns the author-track summary of userID; a failure is
// logged and answers an empty level.
func (p *Processor) authorLevelOf(userID string) model.LevelSummary {
	totals, err := p.GetLevelTotals(userID)
	if err != nil {
		p.ProcLog.Warnf("Failed to load the level of %s: %v", userID, err)
		return levelSummary(0)
	}
	return levelSummary(totals[model.LevelTrackAuthor])
}

// GetMyLevels returns the levels of user: the reader track always, the
// author track when user.IsAuthor or it has points.
func (p *Processor) GetMyLevels(user *model.User) (*model.UserLevels, *model.ErrorDetail) {
	totals, err := p.GetLevelTotals(user.ID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load the levels of %s: %v", user.ID, err)
		return nil, errInternal("Failed to load levels")
	}
	refs := newGainRefs(p)
	reader, errDetail := p.level(user.ID, model.LevelTrackReader, totals[model.LevelTrackReader], refs)
	if errDetail != nil {
		return nil, errDetail
	}
	out := &model.UserLevels{Reader: *reader}
	if points, ok := totals[model.LevelTrackAuthor]; user.IsAuthor || (ok && points > 0) {
		author, errDetail := p.level(user.ID, model.LevelTrackAuthor, points, refs)
		if errDetail != nil {
			return nil, errDetail
		}
		out.Author = author
	}
	return out, nil
}

func (p *Processor) level(userID string, track model.LevelTrack, points int64, refs *gainRefs) (*model.Level, *model.ErrorDetail) {
	credits, err := p.ListRecentLevelCredits(userID, track, maxRecentGains)
	if err != nil {
		p.ProcLog.Errorf("Failed to load the level credits of %s: %v", userID, err)
		return nil, errInternal("Failed to load levels")
	}
	l := &model.Level{
		LevelSummary: levelSummary(points),
		Track:        track,
		Progress:     model.LevelProgress{Points: int(max(points, 0) % pointsPerMoon), PerMoon: pointsPerMoon},
		Recent:       make([]model.LevelGain, 0, len(credits)),
	}
	for _, c := range credits {
		if g, ok := refs.gain(c); ok {
			l.Recent = append(l.Recent, g)
		}
	}
	return l, nil
}

// gainRefs resolves the novels and chapters of credits, each once.
type gainRefs struct {
	p        *Processor
	novels   map[string]*context.NovelRecord
	chapters map[string]map[string]*context.ChapterRecord
}

func newGainRefs(p *Processor) *gainRefs {
	return &gainRefs{p: p, novels: map[string]*context.NovelRecord{}, chapters: map[string]map[string]*context.ChapterRecord{}}
}

func (r *gainRefs) novel(id string) *context.NovelRecord {
	if n, ok := r.novels[id]; ok {
		return n
	}
	n, err := r.p.GetNovel(id)
	if err != nil {
		n = nil
	}
	r.novels[id] = n
	return n
}

func (r *gainRefs) chapter(novelID, chapterID string) *context.ChapterRecord {
	byID, ok := r.chapters[novelID]
	if !ok {
		byID = map[string]*context.ChapterRecord{}
		if r.novel(novelID) != nil {
			if chapters, err := r.p.ListChapters(novelID); err == nil {
				for _, c := range chapters {
					byID[c.ID] = c
				}
			}
		}
		r.chapters[novelID] = byID
	}
	return byID[chapterID]
}

// gain is c as the member sees it; ok is false for a key of an unknown kind.
// Readers see the published chapter title, authors their own.
func (r *gainRefs) gain(c *context.LevelCreditRecord) (model.LevelGain, bool) {
	kind, rest, _ := strings.Cut(c.Key, ":")
	g := model.LevelGain{Kind: model.LevelGainKind(kind), Points: c.Points, At: c.UpdatedAt}
	if !g.Kind.Valid() {
		return g, false
	}
	ref := &model.LevelGainRef{}
	novelRef := func(novelID string) {
		ref.NovelID = novelID
		if n := r.novel(novelID); n != nil {
			ref.NovelTitle = n.Title
		}
	}
	switch g.Kind {
	case model.LevelGainReadingDay, model.LevelGainStreak, model.LevelGainWritingDay:
		ref.Date = rest
	case model.LevelGainRead, model.LevelGainPublished, model.LevelGainApproved:
		ref.ChapterID = rest
		if c.NovelID != "" {
			novelRef(c.NovelID)
			if ch := r.chapter(c.NovelID, rest); ch != nil {
				ref.ChapterTitle = ch.Title
				if g.Kind == model.LevelGainRead && ch.IsPublished() {
					ref.ChapterTitle = ch.PublishedTitle
				}
			}
		}
	case model.LevelGainListed:
		novelRef(rest)
	case model.LevelGainReader:
		// never the reader's id: only the novel
		novelID, _, _ := strings.Cut(rest, ":")
		novelRef(novelID)
	}
	g.Ref = ref
	return g, true
}

// ---- backfill ----

// BackfillLevels builds every credit from the existing data: reading
// progress (first reads, and distinct readers for the authors), daily
// activity (reading and writing days, reading streaks), published chapters,
// chapters ever approved (current status, latest review or any submission)
// and listed novels. Raising keeps the maximum, so it is safe to run on
// every start; it returns how many credits were created or grew.
func (p *Processor) BackfillLevels() (int, error) {
	users, err := p.ListUsers()
	if err != nil {
		return 0, err
	}
	added := 0
	for _, u := range users {
		raises, err := p.levelBackfillRaises(u)
		if err != nil {
			return added, fmt.Errorf("user %s: %w", u.ID, err)
		}
		if len(raises) == 0 {
			continue
		}
		now := time.Now().UTC()
		for i := range raises {
			if raises[i].At.IsZero() {
				raises[i].At = now
			}
		}
		deltas, err := p.RaiseLevelCredits(raises)
		if err != nil {
			return added, fmt.Errorf("user %s: %w", u.ID, err)
		}
		for _, d := range deltas {
			if d > 0 {
				added++
			}
		}
	}
	return added, nil
}

func (p *Processor) levelBackfillRaises(u *context.UserRecord) ([]context.LevelRaise, error) {
	var raises []context.LevelRaise
	progress, err := p.ListReadingProgressByUser(u.ID)
	if err != nil {
		return nil, err
	}
	for _, r := range progress {
		for chapterID, ch := range r.Chapters {
			raises = append(raises, readerRaise(u.ID, readCreditKey(chapterID), r.NovelID, readPoints(ch.Words), ch.ReadAt))
		}
	}
	activity, err := p.ListDailyActivity(u.ID)
	if err != nil {
		return nil, err
	}
	reading := readingDays(activity)
	for _, d := range reading {
		raises = append(raises, readerRaise(u.ID, readingDayCreditKey(d), "", pointsReadingDay, dayTime(d)))
	}
	for _, d := range streakMilestones(reading) {
		raises = append(raises, readerRaise(u.ID, streakCreditKey(d), "", pointsReadingStreak, dayTime(d)))
	}
	if !u.IsAuthor {
		return raises, nil
	}

	for _, a := range activity {
		if a.WordsWritten > 0 {
			raises = append(raises, authorRaise(u.ID, writingDayCreditKey(a.Date), "", pointsWritingDay, dayTime(a.Date)))
		}
	}
	novels, err := p.ListNovelsByAuthor(u.ID)
	if err != nil {
		return nil, err
	}
	for _, n := range novels {
		chapters, err := p.ListChapters(n.ID)
		if err != nil {
			return nil, err
		}
		for _, c := range chapters {
			if c.IsPublished() {
				raises = append(raises, authorRaise(u.ID, publishCreditKey(c.ID), n.ID, publishPoints(c.PublishedWordCount), c.PublishedAt))
			}
			switch {
			case c.Review != nil && c.Review.Decision == model.ReviewDecisionApproved:
				raises = append(raises, authorRaise(u.ID, approveCreditKey(c.ID), n.ID, pointsApproved, c.Review.DecidedAt))
			case c.IsPublished():
				raises = append(raises, authorRaise(u.ID, approveCreditKey(c.ID), n.ID, pointsApproved, c.PublishedAt))
			case c.Status == model.ChapterStatusApproved:
				raises = append(raises, authorRaise(u.ID, approveCreditKey(c.ID), n.ID, pointsApproved, c.UpdatedAt))
			}
		}
		subs, err := p.ListSubmissions(n.ID)
		if err != nil {
			return nil, err
		}
		for _, s := range subs {
			for _, it := range s.Items {
				if it.Decision == model.ReviewDecisionApproved {
					raises = append(raises, authorRaise(u.ID, approveCreditKey(it.ChapterID), n.ID, pointsApproved, it.DecidedAt))
				}
			}
		}
		if n.ListedAt.IsZero() {
			continue
		}
		raises = append(raises, authorRaise(u.ID, listedCreditKey(n.ID), n.ID, pointsListed, n.ListedAt))
		readers, err := p.ListReadingProgressByNovel(n.ID)
		if err != nil {
			return nil, err
		}
		for _, r := range readers {
			if r.UserID != u.ID && len(r.Chapters) > 0 {
				raises = append(raises, authorRaise(u.ID, readerCreditKey(n.ID, r.UserID), n.ID, pointsNewReader, r.FirstReadAt))
			}
		}
	}
	return raises, nil
}
