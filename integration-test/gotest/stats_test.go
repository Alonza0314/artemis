package integrationtest

import (
	"encoding/json"
	"net/http"
	"strconv"
	"testing"
)

// Home-page statistics: reading progress (POST .../read), words written by
// the author's own saves, GET /api/me/stats and readerCount on explore.

type continueReadingItem struct {
	NovelID               string  `json:"novelId"`
	Title                 string  `json:"title"`
	AuthorName            string  `json:"authorName"`
	HasCover              bool    `json:"hasCover"`
	LastChapterID         string  `json:"lastChapterId"`
	LastChapterTitle      string  `json:"lastChapterTitle"`
	NextChapterID         string  `json:"nextChapterId"`
	ChaptersRead          int     `json:"chaptersRead"`
	PublishedChapterCount int     `json:"publishedChapterCount"`
	LastReadAt            string  `json:"lastReadAt"`
	ResumeChapterID       string  `json:"resumeChapterId"`
	ResumeProgress        float64 `json:"resumeProgress"`
}

type readerStats struct {
	NovelsRead      int                   `json:"novelsRead"`
	ChaptersRead    int                   `json:"chaptersRead"`
	WordsRead       int                   `json:"wordsRead"`
	ReadingDays     int                   `json:"readingDays"`
	CurrentStreak   int                   `json:"currentStreak"`
	LongestStreak   int                   `json:"longestStreak"`
	ContinueReading []continueReadingItem `json:"continueReading"`
	Daily           []struct {
		Date         string `json:"date"`
		WordsRead    int    `json:"wordsRead"`
		ChaptersRead int    `json:"chaptersRead"`
	} `json:"daily"`
}

type authorStats struct {
	NovelCount            int `json:"novelCount"`
	ListedNovelCount      int `json:"listedNovelCount"`
	ChapterCount          int `json:"chapterCount"`
	PublishedChapterCount int `json:"publishedChapterCount"`
	TotalWords            int `json:"totalWords"`
	PublishedWords        int `json:"publishedWords"`
	WordsWrittenToday     int `json:"wordsWrittenToday"`
	WordsWrittenThisWeek  int `json:"wordsWrittenThisWeek"`
	WordsWrittenThisMonth int `json:"wordsWrittenThisMonth"`
	WritingDays           int `json:"writingDays"`
	CurrentStreak         int `json:"currentStreak"`
	LongestStreak         int `json:"longestStreak"`
	NoteCount             int `json:"noteCount"`
	CharacterCount        int `json:"characterCount"`
	Review                struct {
		Pending  int `json:"pending"`
		Rejected int `json:"rejected"`
		Approved int `json:"approved"`
	} `json:"review"`
	Readers struct {
		UniqueReaders int `json:"uniqueReaders"`
		ChapterReads  int `json:"chapterReads"`
	} `json:"readers"`
	TopNovels []struct {
		NovelID      string `json:"novelId"`
		Title        string `json:"title"`
		Readers      int    `json:"readers"`
		ChapterReads int    `json:"chapterReads"`
	} `json:"topNovels"`
	Daily []struct {
		Date         string `json:"date"`
		WordsWritten int    `json:"wordsWritten"`
	} `json:"daily"`
}

type userStats struct {
	Reader readerStats  `json:"reader"`
	Author *authorStats `json:"author"`
}

func readChapter(t *testing.T, token, novelID, chapterID string) *Response {
	t.Helper()
	return Do(t, http.MethodPost, publicNovelPath(novelID, "/chapters/"+chapterID+"/read"), token, nil)
}

func getStats(t *testing.T, token string) userStats {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/stats", token, nil)
	Expect(t, r, http.StatusOK, "")
	var s userStats
	r.JSON(t, &s)
	return s
}

// listedStatsNovel is a novel of a new author with n chapters (n >= 10), the
// first 10 published and listed.
func listedStatsNovel(t *testing.T, prefix string, n int) (AuthResponse, novel, []chapter) {
	t.Helper()
	author := newAuthor(t, prefix)
	nv, chapters := novelWithChapters(t, author.Token, prefix+" 的小說", n)
	listNovel(t, author.Token, newReviewer(t).Token, nv.ID, chapterIDs(chapters[:10]))
	return author, nv, chapters
}

func TestStatsReadingRecordsProgress(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statsread", 11)
	reader := Register(t, UniqueName("statsreader"), "password")

	s := getStats(t, reader.Token)
	if s.Reader.NovelsRead != 0 || s.Reader.ChaptersRead != 0 || len(s.Reader.Daily) != 30 || len(s.Reader.ContinueReading) != 0 {
		t.Fatalf("new reader %+v", s.Reader)
	}

	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	words := chapters[0].WordCount + chapters[1].WordCount

	r := getStats(t, reader.Token).Reader
	if r.NovelsRead != 1 || r.ChaptersRead != 2 || r.WordsRead != words || r.ReadingDays != 1 || r.CurrentStreak != 1 || r.LongestStreak != 1 {
		t.Fatalf("reader stats %+v (words %d)", r, words)
	}
	if today := r.Daily[len(r.Daily)-1]; today.WordsRead != words || today.ChaptersRead != 2 {
		t.Fatalf("today %+v", today)
	}
	if len(r.ContinueReading) != 1 {
		t.Fatalf("continue reading %+v", r.ContinueReading)
	}
	cr := r.ContinueReading[0]
	if cr.NovelID != nv.ID || cr.LastChapterID != chapters[1].ID || cr.LastChapterTitle != "第2章" || cr.NextChapterID != chapters[2].ID ||
		cr.ChaptersRead != 2 || cr.PublishedChapterCount != 10 || cr.LastReadAt == "" {
		t.Fatalf("continue item %+v", cr)
	}

	// readerCount on explore and the novel page
	rd := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	Expect(t, rd, http.StatusOK, "")
	var raw struct {
		ReaderCount int `json:"readerCount"`
	}
	rd.JSON(t, &raw)
	if raw.ReaderCount != 1 {
		t.Fatalf("readerCount %s", rd.Body)
	}
	page := Do(t, http.MethodGet, "/api/novels?authorId="+author.User.ID, reader.Token, nil)
	Expect(t, page, http.StatusOK, "")
	var items struct {
		Items []struct {
			ID          string `json:"id"`
			ReaderCount int    `json:"readerCount"`
		} `json:"items"`
	}
	page.JSON(t, &items)
	if len(items.Items) != 1 || items.Items[0].ReaderCount != 1 {
		t.Fatalf("explore %s", page.Body)
	}

	// the author sees the reader
	a := getStats(t, author.Token).Author
	if a == nil || a.ListedNovelCount != 1 || a.Readers.UniqueReaders != 1 || a.Readers.ChapterReads != 2 ||
		len(a.TopNovels) != 1 || a.TopNovels[0].NovelID != nv.ID || a.TopNovels[0].Readers != 1 || a.TopNovels[0].ChapterReads != 2 {
		t.Fatalf("author stats %+v", a)
	}
	if a.NovelCount != 1 || a.ChapterCount != 11 || a.PublishedChapterCount != 10 || a.TotalWords <= 0 || a.PublishedWords <= 0 || a.PublishedWords >= a.TotalWords {
		t.Fatalf("author manuscript stats %+v", a)
	}

	// a second reader adds a unique reader
	second := Register(t, UniqueName("statsreader2"), "password")
	Expect(t, readChapter(t, second.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	if a := getStats(t, author.Token).Author; a.Readers.UniqueReaders != 2 || a.Readers.ChapterReads != 3 {
		t.Fatalf("author readers %+v", a.Readers)
	}
}

func TestStatsRereadDoesNotDoubleCount(t *testing.T) {
	_, nv, chapters := listedStatsNovel(t, "statsreread", 10)
	reader := Register(t, UniqueName("statsrereader"), "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	r := getStats(t, reader.Token).Reader
	if r.ChaptersRead != 2 || r.WordsRead != chapters[0].WordCount+chapters[1].WordCount {
		t.Fatalf("after re-reads %+v", r)
	}
	if today := r.Daily[len(r.Daily)-1]; today.ChaptersRead != 2 {
		t.Fatalf("today %+v", today)
	}
	// the re-read is the last chapter read; the next unread one comes after it
	if cr := r.ContinueReading[0]; cr.LastChapterID != chapters[0].ID || cr.NextChapterID != chapters[2].ID {
		t.Fatalf("continue item %+v", cr)
	}
}

func TestStatsOwnNovelIsNotCounted(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statsown", 10)
	Expect(t, readChapter(t, author.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	s := getStats(t, author.Token)
	if s.Reader.ChaptersRead != 0 || s.Reader.NovelsRead != 0 || len(s.Reader.ContinueReading) != 0 || s.Reader.ReadingDays != 0 {
		t.Fatalf("own reading recorded %+v", s.Reader)
	}
	if s.Author == nil || s.Author.Readers.UniqueReaders != 0 || len(s.Author.TopNovels) != 0 {
		t.Fatalf("own reading counted as a reader %+v", s.Author)
	}
	r := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), author.Token, nil)
	var d struct {
		ReaderCount int `json:"readerCount"`
	}
	r.JSON(t, &d)
	if d.ReaderCount != 0 {
		t.Fatalf("readerCount %d", d.ReaderCount)
	}
}

func TestStatsUnpublishedOrUnlistedChaptersAreNotFound(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "stats404", 11)
	reader := Register(t, UniqueName("stats404reader"), "password")
	// chapter 11 is not published
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[10].ID), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, readChapter(t, reader.Token, nv.ID, "nope"), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, readChapter(t, reader.Token, "nope", chapters[0].ID), http.StatusNotFound, "NOVEL_NOT_FOUND")
	// a novel that is not listed
	draft, drafts := novelWithChapters(t, author.Token, "未上架", 1)
	Expect(t, readChapter(t, reader.Token, draft.ID, drafts[0].ID), http.StatusNotFound, "NOVEL_NOT_FOUND")
	// a disabled author's novel is not readable
	other, otherNovel, otherChapters := listedStatsNovel(t, "stats404disabled", 10)
	Expect(t, SetDisabled(t, AdminToken(t), other.User.ID, true), http.StatusOK, "")
	Expect(t, readChapter(t, reader.Token, otherNovel.ID, otherChapters[0].ID), http.StatusNotFound, "NOVEL_NOT_FOUND")
	// signed-in members only
	Expect(t, readChapter(t, "", nv.ID, chapters[0].ID), http.StatusUnauthorized, "UNAUTHORIZED")
	Expect(t, Do(t, http.MethodGet, "/api/me/stats", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")

	if r := getStats(t, reader.Token).Reader; r.ChaptersRead != 0 || r.ReadingDays != 0 {
		t.Fatalf("refused reads recorded %+v", r)
	}
}

func TestStatsAuthorWritingCountsOnlyAuthorSaves(t *testing.T) {
	author := newAuthor(t, "statswriter")
	if a := getStats(t, author.Token).Author; a == nil || a.WordsWrittenToday != 0 || a.NovelCount != 0 || len(a.Daily) != 30 {
		t.Fatalf("new author %+v", a)
	}
	nv := createNovel(t, author.Token, "寫作統計")
	v := createVolume(t, author.Token, nv.ID, "第一卷")
	// creating a chapter with content counts its words
	c := createChapter(t, author.Token, nv.ID, v.ID, "第一章", "一二三四五六七八九十")
	if c.WordCount != 10 {
		t.Fatalf("word count %d", c.WordCount)
	}
	expect := func(want int, what string) {
		t.Helper()
		a := getStats(t, author.Token).Author
		if a.WordsWrittenToday != want || a.WordsWrittenThisWeek != want || a.WordsWrittenThisMonth != want {
			t.Fatalf("%s: written today %d week %d month %d, want %d", what, a.WordsWrittenToday, a.WordsWrittenThisWeek, a.WordsWrittenThisMonth, want)
		}
		if last := a.Daily[len(a.Daily)-1]; last.WordsWritten != want {
			t.Fatalf("%s: daily %+v", what, last)
		}
	}
	expect(10, "create")
	// growth counts
	r := saveChapter(t, author.Token, c, c.Title, c.Content+"甲乙丙")
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)
	expect(13, "growth")
	// shrinking does not subtract
	r = saveChapter(t, author.Token, c, c.Title, "短")
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)
	expect(13, "shrink")
	// restoring a longer version does not count (the two saves merge into
	// one revision, so it goes back to the created text)
	shrink := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "chapter", c.ID, "update")
	Expect(t, restoreRevision(t, author.Token, nv.ID, shrink.ID), http.StatusOK, "")
	if got := getChapter(t, author.Token, nv.ID, c.ID); got.WordCount <= 1 {
		t.Fatalf("restored chapter %+v", got)
	}
	expect(13, "restore")

	// the AI's writes through MCP count for the author: 11 created, +5 grown
	m := newMcp(t, createAiToken(t, author.Token, "stats AI", nil).Secret)
	var created struct {
		Chapter chapter `json:"chapter"`
	}
	m.ok("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v.ID, "title": "AI 章", "content": "人工智慧寫了一大段內容"}, &created)
	m.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": created.Chapter.ID, "version": created.Chapter.Version, "content": "人工智慧又寫了更多更多更多的內容"}, nil)
	expect(13+11+5, "AI writes")

	a := getStats(t, author.Token).Author
	if a.WritingDays != 1 || a.CurrentStreak != 1 || a.LongestStreak != 1 || a.ChapterCount != 2 || a.NovelCount != 1 || a.ListedNovelCount != 0 {
		t.Fatalf("author stats %+v", a)
	}
}

func TestStatsAuthorCounts(t *testing.T) {
	author := newAuthor(t, "statscounts")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "計數", 12)
	createCharacter(t, author.Token, nv.ID, "黎九")
	createNote(t, author.Token, nv.ID, "隨筆", "")
	s := mustSubmit(t, author.Token, nv.ID, chapterIDs(chapters[:10]))
	a := getStats(t, author.Token).Author
	if a.Review.Pending != 10 || a.CharacterCount != 1 || a.NoteCount != 1 || a.ChapterCount != 12 {
		t.Fatalf("pending counts %+v", a)
	}
	ds := approvals(chapterIDs(chapters[:9]))
	ds = append(ds, decision{ChapterID: chapters[9].ID, Decision: "rejected", Feedback: "再改改"})
	Expect(t, decide(t, reviewer.Token, s.ID, ds...), http.StatusOK, "")
	a = getStats(t, author.Token).Author
	if a.Review.Pending != 0 || a.Review.Approved != 9 || a.Review.Rejected != 1 {
		t.Fatalf("decided counts %+v", a.Review)
	}
}

func TestStatsNonAuthorHasNoAuthorBlock(t *testing.T) {
	reader := Register(t, UniqueName("statsplain"), "password")
	r := Do(t, http.MethodGet, "/api/me/stats", reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var raw map[string]json.RawMessage
	r.JSON(t, &raw)
	if _, ok := raw["author"]; ok {
		t.Fatalf("author block for a reader: %s", r.Body)
	}
	if _, ok := raw["reader"]; !ok {
		t.Fatalf("no reader block: %s", r.Body)
	}
	// turning the author area off removes the block again
	author := newAuthor(t, "statsoff")
	if getStats(t, author.Token).Author == nil {
		t.Fatal("author block missing for an author")
	}
	Expect(t, Do(t, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	if s := getStats(t, author.Token); s.Author != nil {
		t.Fatalf("author block after turning the area off: %+v", s.Author)
	}
}

func TestStatsDaysValidation(t *testing.T) {
	reader := Register(t, UniqueName("statsdays"), "password")
	for _, q := range []string{"6", "91", "0", "-1", "abc"} {
		Expect(t, Do(t, http.MethodGet, "/api/me/stats?days="+q, reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
	for _, n := range []int{7, 90} {
		r := Do(t, http.MethodGet, "/api/me/stats?days="+strconv.Itoa(n), reader.Token, nil)
		Expect(t, r, http.StatusOK, "")
		var s userStats
		r.JSON(t, &s)
		if len(s.Reader.Daily) != n {
			t.Fatalf("days=%d: %d days", n, len(s.Reader.Daily))
		}
		for i := 1; i < len(s.Reader.Daily); i++ {
			if s.Reader.Daily[i-1].Date >= s.Reader.Daily[i].Date {
				t.Fatalf("days not oldest first: %+v", s.Reader.Daily)
			}
		}
	}
	author := newAuthor(t, "statsdaysauthor")
	r := Do(t, http.MethodGet, "/api/me/stats?days=14", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var s userStats
	r.JSON(t, &s)
	if s.Author == nil || len(s.Author.Daily) != 14 || len(s.Reader.Daily) != 14 {
		t.Fatalf("days=14 %+v", s)
	}
}

func TestStatsBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	_, nv, chapters := listedStatsNovel(t, "statsbackup", 10)
	readerName := UniqueName("statsbackupreader")
	reader := Register(t, readerName, "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	want := getStats(t, reader.Token).Reader

	backup := download(t, admin)
	files := readZip(t, backup)
	for _, name := range []string{"data/reading.json", "data/activity.json"} {
		if _, ok := files[name]; !ok {
			t.Fatalf("backup without %s", name)
		}
	}

	// reading after the backup is undone by the restore
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			ReadingProgress *int `json:"readingProgress"`
			Activity        *int `json:"activity"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.ReadingProgress == nil || *resp.Counts.ReadingProgress < 1 || resp.Counts.Activity == nil || *resp.Counts.Activity < 1 {
		t.Fatalf("restored counts %s", r.Body)
	}
	reader = Login(t, readerName, "password")
	got := getStats(t, reader.Token).Reader
	if got.ChaptersRead != want.ChaptersRead || got.WordsRead != want.WordsRead || got.NovelsRead != 1 || got.ReadingDays != want.ReadingDays {
		t.Fatalf("restored stats %+v, want %+v", got, want)
	}
	if len(got.ContinueReading) != 1 || got.ContinueReading[0].LastChapterID != chapters[0].ID {
		t.Fatalf("restored continue reading %+v", got.ContinueReading)
	}
}

// ---- where the reader left off (PUT /api/novels/{novelId}/position) ----

type readingResume struct {
	ChapterID    string  `json:"chapterId"`
	ChapterTitle string  `json:"chapterTitle"`
	Progress     float64 `json:"progress"`
}

func savePosition(t *testing.T, token, novelID string, body any) *Response {
	t.Helper()
	return Do(t, http.MethodPut, publicNovelPath(novelID, "/position"), token, body)
}

func position(chapterID string, progress float64) map[string]any {
	return map[string]any{"chapterId": chapterID, "progress": progress}
}

// novelResume is the resume of the novel page (nil when absent).
func novelResume(t *testing.T, token, novelID string) *readingResume {
	t.Helper()
	r := Do(t, http.MethodGet, publicNovelPath(novelID, ""), token, nil)
	Expect(t, r, http.StatusOK, "")
	var d struct {
		Resume *readingResume `json:"resume"`
	}
	r.JSON(t, &d)
	return d.Resume
}

// expectResume checks that the novel page, the home page and the shelf all
// continue novelID at chapterID, progress down.
func expectResume(t *testing.T, token, novelID, chapterID string, progress float64) {
	t.Helper()
	if r := novelResume(t, token, novelID); r == nil || r.ChapterID != chapterID || r.Progress != progress {
		t.Fatalf("novel page resume %+v, want %s at %v", r, chapterID, progress)
	}
	found := false
	for _, it := range getStats(t, token).Reader.ContinueReading {
		if it.NovelID == novelID {
			found = true
			if it.ResumeChapterID != chapterID || it.ResumeProgress != progress {
				t.Fatalf("home resume %+v, want %s at %v", it, chapterID, progress)
			}
		}
	}
	if !found {
		t.Fatalf("%s not on the home page", novelID)
	}
	for _, it := range getShelf(t, token).Entries {
		if it.NovelID == novelID && (it.ResumeChapterID != chapterID || it.ResumeProgress != progress) {
			t.Fatalf("shelf resume %+v, want %s at %v", it, chapterID, progress)
		}
	}
}

func TestStatsReadingPositionResumes(t *testing.T) {
	_, nv, chapters := listedStatsNovel(t, "statspos", 10)
	reader := Register(t, UniqueName("statsposreader"), "password")
	if r := novelResume(t, reader.Token, nv.ID); r != nil {
		t.Fatalf("resume before reading %+v", r)
	}
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)

	// reading chapters 1-2, then leaving chapter 3 part way down (kept to 3
	// decimals)
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[2].ID), http.StatusNoContent, "")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[2].ID, 0.42049)), http.StatusNoContent, "")
	expectResume(t, reader.Token, nv.ID, chapters[2].ID, 0.42)
	if r := novelResume(t, reader.Token, nv.ID); r.ChapterTitle != "第3章" {
		t.Fatalf("resume title %+v", r)
	}

	// finished chapter 3: the top of chapter 4
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[2].ID, 0.97)), http.StatusNoContent, "")
	expectResume(t, reader.Token, nv.ID, chapters[3].ID, 0)

	// going back to chapter 1 to re-read: that is where it continues
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[0].ID, 0.5)), http.StatusNoContent, "")
	expectResume(t, reader.Token, nv.ID, chapters[0].ID, 0.5)

	// finished the last chapter with everything read: nowhere to continue
	for _, c := range chapters[3:10] {
		Expect(t, readChapter(t, reader.Token, nv.ID, c.ID), http.StatusNoContent, "")
	}
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[9].ID, 1)), http.StatusNoContent, "")
	if r := novelResume(t, reader.Token, nv.ID); r != nil {
		t.Fatalf("resume after finishing %+v", r)
	}
	if cr := getStats(t, reader.Token).Reader.ContinueReading; len(cr) != 1 || cr[0].ResumeChapterID != "" {
		t.Fatalf("home after finishing %+v", cr)
	}
}

func TestStatsReadingPositionFallsBackWhenTheChapterIsGone(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statsposgone", 10)
	reader := Register(t, UniqueName("statsposgonereader"), "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[4].ID, 0.6)), http.StatusNoContent, "")
	expectResume(t, reader.Token, nv.ID, chapters[4].ID, 0.6)
	// the author deletes the chapter: the next unread chapter after the
	// last read one, from the top
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+chapters[4].ID), author.Token, nil), http.StatusNoContent, "")
	expectResume(t, reader.Token, nv.ID, chapters[1].ID, 0)
}

func TestStatsReadingPositionAloneIsNotReading(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statsposonly", 10)
	reader := Register(t, UniqueName("statsposonlyreader"), "password")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[1].ID, 0.3)), http.StatusNoContent, "")
	// the novel page continues there ...
	if r := novelResume(t, reader.Token, nv.ID); r == nil || r.ChapterID != chapters[1].ID || r.Progress != 0.3 {
		t.Fatalf("position-only resume %+v", r)
	}
	// ... but nothing counts it as reading
	s := getStats(t, reader.Token).Reader
	if s.NovelsRead != 0 || s.ChaptersRead != 0 || s.ReadingDays != 0 || len(s.ContinueReading) != 0 {
		t.Fatalf("position counted for the reader %+v", s)
	}
	a := getStats(t, author.Token).Author
	if a == nil || a.Readers.UniqueReaders != 0 || len(a.TopNovels) != 0 {
		t.Fatalf("position counted for the author %+v", a)
	}
	r := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	var d struct {
		ReaderCount int `json:"readerCount"`
	}
	r.JSON(t, &d)
	if d.ReaderCount != 0 {
		t.Fatalf("readerCount %d", d.ReaderCount)
	}
	if l := getLevels(t, reader.Token); l.Reader.Points != 0 || len(l.Reader.Recent) != 0 {
		t.Fatalf("position earned reader points: %+v", l.Reader)
	}
	for _, g := range getLevels(t, author.Token).Author.Recent {
		if g.Kind == "reader" {
			t.Fatalf("position earned the author a new reader: %+v", g)
		}
	}
	// on the shelf it continues there too
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)
	for _, it := range getShelf(t, reader.Token).Entries {
		if it.NovelID == nv.ID && (it.ResumeChapterID != chapters[1].ID || it.ResumeProgress != 0.3 || it.ChaptersRead != 0) {
			t.Fatalf("shelf %+v", it)
		}
	}
	// the first read makes it reading
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	if s := getStats(t, reader.Token).Reader; s.NovelsRead != 1 || len(s.ContinueReading) != 1 {
		t.Fatalf("after the first read %+v", s)
	}
}

func TestStatsReadingPositionValidation(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statsposbad", 11)
	_, otherNovel, otherChapters := listedStatsNovel(t, "statsposother", 10)
	reader := Register(t, UniqueName("statsposbadreader"), "password")
	// chapter 11 is not published; a chapter of another novel; no novel
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[10].ID, 0.5)), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(otherChapters[0].ID, 0.5)), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, savePosition(t, reader.Token, "nope", position(chapters[0].ID, 0.5)), http.StatusNotFound, "NOVEL_NOT_FOUND")
	draft, drafts := novelWithChapters(t, author.Token, "未上架", 1)
	Expect(t, savePosition(t, reader.Token, draft.ID, position(drafts[0].ID, 0.5)), http.StatusNotFound, "NOVEL_NOT_FOUND")
	for name, body := range map[string]any{
		"above 1":      position(chapters[0].ID, 1.2),
		"negative":     position(chapters[0].ID, -0.01),
		"no progress":  map[string]any{"chapterId": chapters[0].ID},
		"no chapter":   map[string]any{"progress": 0.5},
		"not a number": map[string]any{"chapterId": chapters[0].ID, "progress": "half"},
		"no body":      nil,
	} {
		r := savePosition(t, reader.Token, nv.ID, body)
		if r.Status != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", name, r.Status, r.Body)
		}
		Expect(t, r, http.StatusBadRequest, "INVALID_REQUEST")
	}
	Expect(t, savePosition(t, "", nv.ID, position(chapters[0].ID, 0.5)), http.StatusUnauthorized, "UNAUTHORIZED")
	if r := novelResume(t, reader.Token, nv.ID); r != nil {
		t.Fatalf("refused positions stored %+v", r)
	}
	if r := novelResume(t, reader.Token, otherNovel.ID); r != nil {
		t.Fatalf("refused positions stored in the other novel %+v", r)
	}

	// the author's own novel: accepted, not stored
	Expect(t, savePosition(t, author.Token, nv.ID, position(chapters[0].ID, 0.5)), http.StatusNoContent, "")
	if r := novelResume(t, author.Token, nv.ID); r != nil {
		t.Fatalf("own novel position stored %+v", r)
	}
}

func TestStatsReadingPositionBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	_, nv, chapters := listedStatsNovel(t, "statsposbackup", 10)
	readerName, onlyName := UniqueName("statsposbackupreader"), UniqueName("statsposbackuponly")
	reader := Register(t, readerName, "password")
	only := Register(t, onlyName, "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[1].ID, 0.25)), http.StatusNoContent, "")
	Expect(t, savePosition(t, only.Token, nv.ID, position(chapters[3].ID, 0.75)), http.StatusNoContent, "")

	backup := download(t, admin)
	// moving on after the backup is undone by the restore
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[5].ID, 0.5)), http.StatusNoContent, "")
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup), http.StatusOK, "")

	reader = Login(t, readerName, "password")
	only = Login(t, onlyName, "password")
	if r := novelResume(t, reader.Token, nv.ID); r == nil || r.ChapterID != chapters[1].ID || r.Progress != 0.25 {
		t.Fatalf("restored resume %+v", r)
	}
	if r := novelResume(t, only.Token, nv.ID); r == nil || r.ChapterID != chapters[3].ID || r.Progress != 0.75 {
		t.Fatalf("restored position-only resume %+v", r)
	}
	if s := getStats(t, only.Token).Reader; s.NovelsRead != 0 || len(s.ContinueReading) != 0 {
		t.Fatalf("restored position-only counted %+v", s)
	}
}

// readChapters answers the ids of the chapters the table of contents of
// novelID marks as read for token.
func readChapters(t *testing.T, token, novelID string) map[string]bool {
	t.Helper()
	r := Do(t, http.MethodGet, publicNovelPath(novelID, ""), token, nil)
	Expect(t, r, http.StatusOK, "")
	var d publicNovelDetail
	r.JSON(t, &d)
	read := map[string]bool{}
	for _, v := range d.Volumes {
		for _, c := range v.Chapters {
			if c.Read {
				read[c.ID] = true
			}
		}
	}
	return read
}

func TestStatsTableOfContentsMarksReadChapters(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "statstoc", 10)
	reader := Register(t, UniqueName("statstocreader"), "password")
	other := Register(t, UniqueName("statstocother"), "password")
	if read := readChapters(t, reader.Token, nv.ID); len(read) != 0 {
		t.Fatalf("read before reading %v", read)
	}

	// chapters 1-2 read, chapter 3 open part way down: only 1-2 are read
	for _, c := range chapters[:3] {
		Expect(t, readChapter(t, reader.Token, nv.ID, c.ID), http.StatusNoContent, "")
	}
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[2].ID, 0.5)), http.StatusNoContent, "")
	if read := readChapters(t, reader.Token, nv.ID); len(read) != 2 || !read[chapters[0].ID] || !read[chapters[1].ID] {
		t.Fatalf("read mid chapter 3 %v", read)
	}

	// finishing chapter 3 marks it read
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[2].ID, 0.97)), http.StatusNoContent, "")
	if read := readChapters(t, reader.Token, nv.ID); len(read) != 3 || !read[chapters[2].ID] {
		t.Fatalf("read after finishing chapter 3 %v", read)
	}

	// a position alone is not reading
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[6].ID, 1)), http.StatusNoContent, "")
	if read := readChapters(t, reader.Token, nv.ID); len(read) != 3 || read[chapters[6].ID] {
		t.Fatalf("read after a position in chapter 7 %v", read)
	}

	// each member sees only their own reads; the author's own are never recorded
	if read := readChapters(t, other.Token, nv.ID); len(read) != 0 {
		t.Fatalf("another member sees %v", read)
	}
	Expect(t, readChapter(t, author.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	if read := readChapters(t, author.Token, nv.ID); len(read) != 0 {
		t.Fatalf("the author sees %v", read)
	}
}
