package processor

// Reading and writing statistics for the home page. Reading is recorded by
// the reader page (ReadChapter); words written by the author's own chapter
// saves (countWordsWritten, never the AI, restores or undo). Days are
// YYYY-MM-DD in the server's local time.

import (
	"backend/internal/context"
	"backend/model"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"sort"
	"time"
)

const (
	defaultStatsDays = 30
	minStatsDays     = 7
	maxStatsDays     = 90
	// maxContinueReading is how many recently read novels the home page shows
	maxContinueReading = 3
	// maxTopNovels is how many of an author's most read novels are listed
	maxTopNovels = 3
)

const dateLayout = "2006-01-02"

// dayOf is the server-local day of t.
func dayOf(t time.Time) string { return t.Local().Format(dateLayout) }

// lastDays returns the n server-local days up to and including the day of
// now, oldest first.
func lastDays(now time.Time, n int) []string {
	now = now.Local()
	// noon, so a DST change never skips or repeats a day
	noon := time.Date(now.Year(), now.Month(), now.Day(), 12, 0, 0, 0, time.Local)
	out := make([]string, n)
	for i := range n {
		out[i] = noon.AddDate(0, 0, i-n+1).Format(dateLayout)
	}
	return out
}

// streaks returns the current and longest run of consecutive active days.
// active is sorted ascending; the current run ends today, or yesterday when
// today is not active (yet).
func streaks(active []string, today string) (current, longest int) {
	set := make(map[string]bool, len(active))
	run := 0
	var prev time.Time
	for _, d := range active {
		t, err := time.Parse(dateLayout, d)
		if err != nil {
			continue
		}
		set[d] = true
		if run > 0 && t.Sub(prev) == 24*time.Hour {
			run++
		} else {
			run = 1
		}
		prev = t
		longest = max(longest, run)
	}
	day, err := time.Parse(dateLayout, today)
	if err != nil {
		return 0, longest
	}
	if !set[today] {
		day = day.AddDate(0, 0, -1)
	}
	for set[day.Format(dateLayout)] {
		current++
		day = day.AddDate(0, 0, -1)
	}
	return current, longest
}

// NormalizeStatsDays fills in the default and checks the range (400
// INVALID_REQUEST).
func NormalizeStatsDays(days int) (int, *model.ErrorDetail) {
	if days == 0 {
		return defaultStatsDays, nil
	}
	if days < minStatsDays || days > maxStatsDays {
		return 0, errInvalidRequest(fmt.Sprintf("days must be between %d and %d", minStatsDays, maxStatsDays))
	}
	return days, nil
}

// ReadChapter records that userID read the published chapter chapterID of
// the listed novel novelID: 404 like GetPublicChapter otherwise. Reading
// one's own novel is not recorded (nil, nothing changes).
func (p *Processor) ReadChapter(userID, novelID, chapterID string) *model.ErrorDetail {
	n, errDetail := p.listedNovel(novelID, p.newNameCache())
	if errDetail != nil {
		return errDetail
	}
	c, err := p.GetChapter(novelID, chapterID)
	if err != nil {
		return p.manuscriptStoreError(err, "load chapter")
	}
	if !c.IsPublished() {
		return errChapterNotFound()
	}
	if n.AuthorID == userID {
		return nil
	}
	now := time.Now()
	firstRead, err := p.RecordChapterRead(context.ChapterRead{
		UserID: userID, NovelID: novelID, ChapterID: chapterID, Words: c.PublishedWordCount, At: now.UTC(), Date: dayOf(now),
	})
	if err != nil {
		return p.manuscriptStoreError(err, "record reading")
	}
	p.creditChapterRead(userID, n, chapterID, c.PublishedWordCount, firstRead, now)
	p.analyticsRead(userID, firstRead)
	return nil
}

// positionScale rounds a reading position to 3 decimals.
const positionScale = 1000

// SaveMyReadingPosition saves where userID left off in the listed novel
// novelID: the published chapter chapterID, progress (0..1, rounded to 3
// decimals) down its text. 404 like ReadChapter, 400 INVALID_REQUEST for a
// missing chapter id or a progress outside 0..1. The member's own novel is
// accepted but not saved, like its reads.
func (p *Processor) SaveMyReadingPosition(userID, novelID string, req *model.SaveReadingPositionRequest) *model.ErrorDetail {
	if req.ChapterID == "" {
		e := errInvalidRequest("chapterId is required")
		e.Field = "chapterId"
		return e
	}
	if req.Progress == nil || math.IsNaN(*req.Progress) || *req.Progress < 0 || *req.Progress > 1 {
		e := errInvalidRequest("progress must be a number from 0 to 1")
		e.Field = "progress"
		return e
	}
	n, errDetail := p.listedNovel(novelID, p.newNameCache())
	if errDetail != nil {
		return errDetail
	}
	c, err := p.GetChapter(novelID, req.ChapterID)
	if err != nil {
		return p.manuscriptStoreError(err, "load chapter")
	}
	if !c.IsPublished() {
		return errChapterNotFound()
	}
	if n.AuthorID == userID {
		return nil
	}
	progress := math.Round(*req.Progress*positionScale) / positionScale
	if err := p.SaveReadingPosition(context.ReadingPosition{
		UserID: userID, NovelID: novelID, ChapterID: c.ID, Progress: progress, At: time.Now().UTC(),
	}); err != nil {
		return p.manuscriptStoreError(err, "save the reading position")
	}
	p.analyticsPosition(userID, novelID, c.ID, progress)
	return nil
}

// readingResume returns where userID continues novelID among chapters
// (all of the novel, in reading order; nil when they have no progress or
// nowhere to continue) and their progress record (nil when none). A failure
// to load is logged and answers nil, nil.
func (p *Processor) readingResume(userID, novelID string, chapters []*context.ChapterRecord) (*model.ReadingResume, *context.ReadingProgressRecord) {
	r, err := p.GetReadingProgress(userID, novelID)
	if err != nil {
		if !errors.Is(err, context.ErrReadingProgressNotFound) {
			p.ProcLog.Warnf("Failed to load the reading progress of %s in %s: %v", userID, novelID, err)
		}
		return nil, nil
	}
	return readingPositionOf(chapters, r).resume(r), r
}

// chapterFinished reports whether the member of r has read chapterID: a
// recorded read, except the chapter of the saved position while it is not
// yet read to the end (progress < finishedProgress).
func chapterFinished(r *context.ReadingProgressRecord, chapterID string) bool {
	if r == nil {
		return false
	}
	if _, ok := r.Chapters[chapterID]; !ok {
		return false
	}
	return r.PositionChapterID != chapterID || r.PositionProgress >= finishedProgress
}

// countWordsWritten adds the growth delta of a chapter to today's words
// written of the author: their own saves and their AI assistant's (an AI
// actor acts for the token's owner, the author); restores and undo do not
// come through here. A failure is logged, never returned, so it cannot fail
// the save.
func (p *Processor) countWordsWritten(actor Actor, delta int) {
	if delta <= 0 {
		return
	}
	now := time.Now()
	if err := p.AddWordsWritten(actor.UserID, dayOf(now), delta); err != nil {
		p.ProcLog.Warnf("Failed to count words written by %s: %v", actor.UserID, err)
		return
	}
	p.creditWritingDay(actor.UserID, now)
	p.analyticsWrote(actor.UserID, delta)
}

// GetMyStats returns the statistics of user over the last days days (already
// normalized): reader stats always, author stats when user.IsAuthor.
func (p *Processor) GetMyStats(user *model.User, days int) (*model.UserStats, *model.ErrorDetail) {
	now := time.Now()
	today := dayOf(now)
	series := lastDays(now, days)
	activity, err := p.ListDailyActivity(user.ID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load activity of %s: %v", user.ID, err)
		return nil, errInternal("Failed to load statistics")
	}
	byDay := make(map[string]*context.DailyActivityRecord, len(activity))
	for _, a := range activity {
		byDay[a.Date] = a
	}
	reader, errDetail := p.readerStats(user.ID, activity, byDay, series, today)
	if errDetail != nil {
		return nil, errDetail
	}
	out := &model.UserStats{Reader: *reader}
	if user.IsAuthor {
		author, errDetail := p.authorStats(user.ID, activity, byDay, series, now)
		if errDetail != nil {
			return nil, errDetail
		}
		out.Author = author
	}
	return out, nil
}

func (p *Processor) readerStats(userID string, activity []*context.DailyActivityRecord, byDay map[string]*context.DailyActivityRecord, series []string, today string) (*model.ReaderStats, *model.ErrorDetail) {
	progress, err := p.ListReadingProgressByUser(userID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load reading progress of %s: %v", userID, err)
		return nil, errInternal("Failed to load statistics")
	}
	s := &model.ReaderStats{ContinueReading: []model.ContinueReadingItem{}, Daily: make([]model.DailyReading, len(series))}
	for _, r := range progress {
		if r.HasReads() {
			s.NovelsRead++
		}
		s.ChaptersRead += len(r.Chapters)
		s.WordsRead += r.Words()
	}
	var active []string
	for _, a := range activity {
		if a.ReadingDay || a.ChaptersRead > 0 {
			active = append(active, a.Date)
		}
	}
	s.ReadingDays = len(active)
	s.CurrentStreak, s.LongestStreak = streaks(active, today)
	for i, d := range series {
		s.Daily[i] = model.DailyReading{Date: d}
		if a := byDay[d]; a != nil {
			s.Daily[i].WordsRead, s.Daily[i].ChaptersRead = a.WordsRead, a.ChaptersRead
		}
	}

	names := p.newNameCache()
	for _, r := range progress {
		if len(s.ContinueReading) == maxContinueReading {
			break
		}
		if !r.HasReads() {
			// only a position: not reading yet as far as statistics go
			continue
		}
		item, ok := p.continueReadingItem(r, names)
		if ok {
			s.ContinueReading = append(s.ContinueReading, item)
		}
	}
	return s, nil
}

// continueReadingItem builds the home-page card of r; ok is false when the
// novel can no longer be read (gone, not listed, author disabled) or fails
// to load.
func (p *Processor) continueReadingItem(r *context.ReadingProgressRecord, names *nameCache) (model.ContinueReadingItem, bool) {
	n, err := p.GetNovel(r.NovelID)
	if err != nil || !visibleToReaders(n, names) {
		return model.ContinueReadingItem{}, false
	}
	chapters, err := p.ListChapters(r.NovelID)
	if err != nil {
		p.ProcLog.Warnf("Failed to load chapters of %s: %v", r.NovelID, err)
		return model.ContinueReadingItem{}, false
	}
	item := model.ContinueReadingItem{
		NovelID: n.ID, Title: n.Title, AuthorName: names.name(n.AuthorID), HasCover: n.HasCover,
		LastChapterID: r.LastChapterID, LastReadAt: r.LastReadAt,
	}
	if n.HasCover {
		item.CoverUpdatedAt = timePtr(n.CoverUpdatedAt)
	}
	pos := readingPositionOf(chapters, r)
	item.PublishedChapterCount = pos.published
	item.ChaptersRead, item.LastChapterTitle, item.NextChapterID = pos.read, pos.lastTitle, pos.nextID
	if resume := pos.resume(r); resume != nil {
		item.ResumeChapterID, item.ResumeProgress = resume.ChapterID, resume.Progress
	}
	return item, true
}

// readingPosition is where a member stands in a novel: published chapters,
// how many of them they read, the published title of the last read one and
// the next chapter to read.
type readingPosition struct {
	published, read   int
	lastTitle, nextID string
	// the published chapters in reading order
	chapters []*context.ChapterRecord
}

// finishedProgress is how far down a chapter counts as finished: resuming
// then opens the next chapter.
const finishedProgress = 0.97

// resume resolves where r continues (nil = nothing started or nowhere to
// continue): the saved position when its chapter is still published (the
// top of the next published chapter when it was finished, progress >=
// finishedProgress); otherwise, once something was read, the top of the
// next unread chapter. A finished last chapter falls back the same way.
func (pos readingPosition) resume(r *context.ReadingProgressRecord) *model.ReadingResume {
	if r == nil {
		return nil
	}
	if r.HasPosition() {
		for i, c := range pos.chapters {
			if c.ID != r.PositionChapterID {
				continue
			}
			if r.PositionProgress < finishedProgress {
				return &model.ReadingResume{ChapterID: c.ID, ChapterTitle: c.PublishedTitle, Progress: r.PositionProgress}
			}
			if i+1 < len(pos.chapters) {
				next := pos.chapters[i+1]
				return &model.ReadingResume{ChapterID: next.ID, ChapterTitle: next.PublishedTitle}
			}
			break
		}
	}
	if !r.HasReads() || pos.nextID == "" {
		return nil
	}
	for _, c := range pos.chapters {
		if c.ID == pos.nextID {
			return &model.ReadingResume{ChapterID: c.ID, ChapterTitle: c.PublishedTitle}
		}
	}
	return nil
}

// readingPositionOf computes the reading position of r (nil = nothing read)
// among chapters (in reading order): the next chapter is the first unread
// published one after the last read one (from the start when that one is no
// longer published, or nothing was read).
func readingPositionOf(chapters []*context.ChapterRecord, r *context.ReadingProgressRecord) readingPosition {
	published := make([]*context.ChapterRecord, 0, len(chapters))
	for _, c := range chapters {
		if c.IsPublished() {
			published = append(published, c)
		}
	}
	pos := readingPosition{published: len(published), chapters: published}
	read := map[string]context.ReadingChapterRecord{}
	lastID := ""
	if r != nil {
		read, lastID = r.Chapters, r.LastChapterID
	}
	last := -1
	for i, c := range published {
		if _, ok := read[c.ID]; ok {
			pos.read++
		}
		if lastID != "" && c.ID == lastID {
			last = i
			pos.lastTitle = c.PublishedTitle
		}
	}
	for _, c := range published[last+1:] {
		if _, ok := read[c.ID]; !ok {
			pos.nextID = c.ID
			break
		}
	}
	return pos
}

func (p *Processor) authorStats(userID string, activity []*context.DailyActivityRecord, byDay map[string]*context.DailyActivityRecord, series []string, now time.Time) (*model.AuthorStats, *model.ErrorDetail) {
	today := dayOf(now)
	fail := func(what string, err error) (*model.AuthorStats, *model.ErrorDetail) {
		p.ProcLog.Errorf("Failed to load %s of %s: %v", what, userID, err)
		return nil, errInternal("Failed to load statistics")
	}
	novels, err := p.ListNovelsByAuthor(userID)
	if err != nil {
		return fail("novels", err)
	}
	s := &model.AuthorStats{TopNovels: []model.TopNovel{}, Daily: make([]model.DailyWriting, len(series))}
	readers := map[string]struct{}{}
	shelvers := map[string]struct{}{}
	for _, n := range novels {
		s.NovelCount++
		s.CharacterCount += n.CharacterCount
		chapters, err := p.ListChapters(n.ID)
		if err != nil {
			return fail("chapters", err)
		}
		for _, c := range chapters {
			s.ChapterCount++
			s.TotalWords += c.WordCount
			if c.IsPublished() {
				s.PublishedChapterCount++
				s.PublishedWords += c.PublishedWordCount
			}
			switch c.Status.Normalize() {
			case model.ChapterStatusPending:
				s.Review.Pending++
			case model.ChapterStatusRejected:
				s.Review.Rejected++
			case model.ChapterStatusApproved:
				s.Review.Approved++
			}
		}
		notes, err := p.ListNotes(n.ID)
		if err != nil {
			return fail("notes", err)
		}
		s.NoteCount += len(notes)
		if n.ListedAt.IsZero() {
			continue
		}
		s.ListedNovelCount++
		progress, err := p.ListReadingProgressByNovel(n.ID)
		if err != nil {
			return fail("readers", err)
		}
		top := model.TopNovel{NovelID: n.ID, Title: n.Title}
		for _, r := range progress {
			if r.UserID == userID || !r.HasReads() {
				continue
			}
			readers[r.UserID] = struct{}{}
			top.Readers++
			top.ChapterReads += len(r.Chapters)
		}
		s.Readers.ChapterReads += top.ChapterReads
		shelved, err := p.ListNovelShelvers(n.ID)
		if err != nil {
			return fail("shelves", err)
		}
		for _, id := range shelved {
			if id == userID {
				continue
			}
			shelvers[id] = struct{}{}
			top.ShelfCount++
		}
		if top.Readers > 0 || top.ShelfCount > 0 {
			s.TopNovels = append(s.TopNovels, top)
		}
	}
	s.Readers.UniqueReaders = len(readers)
	s.ShelvedBy = len(shelvers)
	sort.SliceStable(s.TopNovels, func(i, j int) bool {
		a, b := s.TopNovels[i], s.TopNovels[j]
		if a.Readers != b.Readers {
			return a.Readers > b.Readers
		}
		if a.ChapterReads != b.ChapterReads {
			return a.ChapterReads > b.ChapterReads
		}
		if a.ShelfCount != b.ShelfCount {
			return a.ShelfCount > b.ShelfCount
		}
		return a.Title < b.Title
	})
	if len(s.TopNovels) > maxTopNovels {
		s.TopNovels = s.TopNovels[:maxTopNovels]
	}

	var active []string
	for _, a := range activity {
		if a.WordsWritten > 0 {
			active = append(active, a.Date)
		}
	}
	s.WritingDays = len(active)
	s.CurrentStreak, s.LongestStreak = streaks(active, today)
	for i, d := range series {
		s.Daily[i] = model.DailyWriting{Date: d}
		if a := byDay[d]; a != nil {
			s.Daily[i].WordsWritten = a.WordsWritten
		}
	}
	// today / the last 7 / the last 30 days, whatever the series length
	month := lastDays(now, 30)
	for i, d := range month {
		a := byDay[d]
		if a == nil {
			continue
		}
		s.WordsWrittenThisMonth += a.WordsWritten
		if i >= len(month)-7 {
			s.WordsWrittenThisWeek += a.WordsWritten
		}
		if d == today {
			s.WordsWrittenToday = a.WordsWritten
		}
	}
	return s, nil
}

// BackfillWritingActivity fills in the words written per day from the
// chapter history, for the writing done before daily activity was recorded:
// for every author, the growth of each chapter create / update revision
// (author or AI; restores are not writing) is added to the day it was last
// saved. Days that already have words written are left alone, so it is safe
// to run on every start: recorded days are never counted twice, and once a
// day is filled in it is skipped. It returns how many days were filled in.
func (p *Processor) BackfillWritingActivity() (int, error) {
	users, err := p.ListUsers()
	if err != nil {
		return 0, err
	}
	filled := 0
	for _, u := range users {
		novels, err := p.ListNovelsByAuthor(u.ID)
		if err != nil {
			return filled, err
		}
		if len(novels) == 0 {
			continue
		}
		perDay := map[string]int{}
		for _, n := range novels {
			revs, _, _, err := p.ListRevisions(n.ID, context.RevisionQuery{})
			if err != nil {
				return filled, err
			}
			for _, r := range revs {
				if r.Target != model.RevisionTargetChapter || (r.Action != model.RevisionActionCreate && r.Action != model.RevisionActionUpdate) {
					continue
				}
				if delta := snapshotWords(r.After) - snapshotWords(r.Before); delta > 0 {
					perDay[dayOf(r.UpdatedAt)] += delta
				}
			}
		}
		if len(perDay) == 0 {
			continue
		}
		days, err := p.ListDailyActivity(u.ID)
		if err != nil {
			return filled, err
		}
		recorded := make(map[string]bool, len(days))
		for _, d := range days {
			if d.WordsWritten > 0 {
				recorded[d.Date] = true
			}
		}
		for day, words := range perDay {
			if recorded[day] {
				continue
			}
			if err := p.AddWordsWritten(u.ID, day, words); err != nil {
				return filled, err
			}
			filled++
		}
	}
	return filled, nil
}

// snapshotWords is the word count in a chapter revision snapshot, 0 when
// there is none (the before of a create).
func snapshotWords(raw []byte) int {
	if len(raw) == 0 {
		return 0
	}
	var c struct {
		WordCount int `json:"wordCount"`
	}
	if json.Unmarshal(raw, &c) != nil {
		return 0
	}
	return c.WordCount
}
