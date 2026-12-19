package internal

import (
	"backend/model"
	"encoding/json"
	"net/http"
	"testing"
)

func readPath(novelID, chapterID string) string { return publicChapterPath(novelID, chapterID) + "/read" }

// listedNovel creates a novel with n chapters (n >= 10) and lists it by
// publishing its first 10.
func listedNovel(t *testing.T, b *backend, author, reviewer model.AuthResponse, n int) (model.Novel, []model.Chapter) {
	t.Helper()
	novel, chapters := novelWithChapters(t, b, author.Token, n)
	first := ids(chapters[:10])
	sub := submit(t, b, author.Token, novel.ID, first)
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, approveAll(first)), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": first}), http.StatusOK, "")
	return novel, chapters
}

func myStats(t *testing.T, b *backend, token string) model.UserStats {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/me/stats", token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.UserStats](t, w)
}

func TestStatsReadingAndWriting(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reviewer := newReviewer(t, b, "rev")
	reader := register(t, b, "reader", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 11)

	// a new reader: zeros, no author block, a zero-filled series
	s := myStats(t, b, reader.Token)
	if s.Author != nil || s.Reader.NovelsRead != 0 || len(s.Reader.Daily) != 30 || len(s.Reader.ContinueReading) != 0 {
		t.Fatalf("new reader %+v", s)
	}
	raw := doRequest(t, b, http.MethodGet, "/api/me/stats", reader.Token, nil).Body.Bytes()
	var asMap map[string]any
	if err := json.Unmarshal(raw, &asMap); err != nil || asMap["author"] != nil {
		t.Fatalf("author key present for a non-author: %s", raw)
	}

	// days validation
	for _, q := range []string{"6", "91", "0", "x"} {
		expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me/stats?days="+q, reader.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	if s := decode[model.UserStats](t, doRequest(t, b, http.MethodGet, "/api/me/stats?days=7", reader.Token, nil)); len(s.Reader.Daily) != 7 {
		t.Fatalf("days=7: %d", len(s.Reader.Daily))
	}

	// reading: 204, re-read does not double count, unpublished is 404
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[1].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[10].ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath("ghost", chapters[0].ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	// the author's own reading is not recorded
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[2].ID), author.Token, nil), http.StatusNoContent, "")

	words := chapters[0].WordCount + chapters[1].WordCount
	s = myStats(t, b, reader.Token)
	r := s.Reader
	if r.NovelsRead != 1 || r.ChaptersRead != 2 || r.WordsRead != words || r.ReadingDays != 1 || r.CurrentStreak != 1 || r.LongestStreak != 1 {
		t.Fatalf("reader stats %+v", r)
	}
	if last := r.Daily[len(r.Daily)-1]; last.WordsRead != words || last.ChaptersRead != 2 {
		t.Fatalf("today %+v", last)
	}
	if len(r.ContinueReading) != 1 {
		t.Fatalf("continue %+v", r.ContinueReading)
	}
	cr := r.ContinueReading[0]
	if cr.NovelID != novel.ID || cr.LastChapterID != chapters[0].ID || cr.LastChapterTitle != chapters[0].Title ||
		cr.NextChapterID != chapters[2].ID || cr.ChaptersRead != 2 || cr.PublishedChapterCount != 10 || cr.AuthorName != "writer" {
		t.Fatalf("continue item %+v", cr)
	}
	if p := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil)); p.ReaderCount != 1 {
		t.Fatalf("reader count %d", p.ReaderCount)
	}
	if page := decode[model.PublicNovelPage](t, doRequest(t, b, http.MethodGet, "/api/novels", reader.Token, nil)); len(page.Items) != 1 || page.Items[0].ReaderCount != 1 {
		t.Fatalf("explore reader count %+v", page.Items)
	}

	// author: readers, review counts, words written
	a := myStats(t, b, author.Token).Author
	if a == nil || a.NovelCount != 1 || a.ListedNovelCount != 1 || a.ChapterCount != 11 || a.PublishedChapterCount != 10 ||
		a.Readers.UniqueReaders != 1 || a.Readers.ChapterReads != 2 || len(a.TopNovels) != 1 || a.TopNovels[0].Readers != 1 {
		t.Fatalf("author stats %+v", a)
	}
	before := a.WordsWrittenToday
	if before <= 0 || a.WordsWrittenToday != a.WordsWrittenThisWeek || a.WritingDays != 1 || a.CurrentStreak != 1 {
		t.Fatalf("words written %+v", a)
	}
	// growth counts, shrinking does not, the AI's writes count for the author
	c := getChapter(t, b, author.Token, novel.ID, chapters[10].ID)
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, c.ID, c.Version, c.Title, c.Content+"一二三四五", ""), http.StatusOK, "")
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, c.ID, c.Version+1, c.Title, "短", ""), http.StatusOK, "")
	ai := aiActor(t, b, author.User.ID)
	cur := getChapter(t, b, author.Token, novel.ID, c.ID)
	if _, errDetail := b.Processor.UpdateMyChapter(ai, novel.ID, c.ID, &model.RequestChapter{Version: cur.Version, Title: cur.Title, Content: "很長很長很長很長很長很長的內容"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := b.Processor.CreateMyChapter(ai, novel.ID, &model.RequestCreateChapter{VolumeID: c.VolumeID, Title: "AI", Content: "人工智慧寫的"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if a := myStats(t, b, author.Token).Author; a.WordsWrittenToday != before+5+14+6 {
		t.Fatalf("words written after edits %d, want %d", a.WordsWrittenToday, before+5+14+6)
	}
}

func TestStatsBackupRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "writer")
	reviewer := newReviewer(t, b, "rev")
	reader := register(t, b, "reader", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 10)
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	want := myStats(t, b, reader.Token).Reader

	data := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, data)
	var manifest struct {
		Counts struct {
			ReadingProgress *int `json:"readingProgress"`
			Activity        *int `json:"activity"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.ReadingProgress == nil ||
		*manifest.Counts.ReadingProgress != 1 || manifest.Counts.Activity == nil || *manifest.Counts.Activity < 2 {
		t.Fatalf("manifest %s", files["manifest.json"])
	}
	if files["data/reading.json"] == nil || files["data/activity.json"] == nil {
		t.Fatal("reading files missing")
	}
	// read more after the backup; the restore undoes it
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[1].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, restoreBackup(t, b, admin.Token, data), http.StatusOK, "")
	reader = login(t, b, "reader", "password")
	got := myStats(t, b, reader.Token).Reader
	if got.ChaptersRead != want.ChaptersRead || got.WordsRead != want.WordsRead || got.ReadingDays != want.ReadingDays {
		t.Fatalf("restored %+v, want %+v", got, want)
	}

	// invalid reading data is refused (same counts, one bad field)
	mutate := func(name string, change func(r map[string]any)) []byte {
		var recs []map[string]any
		if err := json.Unmarshal(files[name], &recs); err != nil || len(recs) == 0 {
			t.Fatalf("%s: %v", name, err)
		}
		change(recs[0])
		content, _ := json.Marshal(recs)
		var entries []zipEntry
		for n, d := range files {
			if n == name {
				d = content
			}
			entries = append(entries, zipEntry{n, d})
		}
		return makeZip(t, entries...)
	}
	for name, data := range map[string][]byte{
		"activity of unknown user": mutate("data/activity.json", func(r map[string]any) { r["userId"] = "ghost" }),
		"activity bad date":        mutate("data/activity.json", func(r map[string]any) { r["date"] = "2026-13-01" }),
		"activity negative":        mutate("data/activity.json", func(r map[string]any) { r["wordsRead"] = -1 }),
		"progress unknown novel":   mutate("data/reading.json", func(r map[string]any) { r["novelId"] = "ghost" }),
		"progress no lastReadAt":   mutate("data/reading.json", func(r map[string]any) { delete(r, "lastReadAt") }),
	} {
		w := restoreBackup(t, b, admin.Token, data)
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
		expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidBackup)
	}
}

func positionPath(novelID string) string { return publicNovelPath(novelID) + "/position" }

func putPosition(t *testing.T, b *backend, token, novelID string, body any) int {
	t.Helper()
	return doRequest(t, b, http.MethodPut, positionPath(novelID), token, body).Code
}

func TestReadingPosition(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reviewer := newReviewer(t, b, "rev")
	reader := register(t, b, "reader", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 11)
	other, otherChapters := listedNovel(t, b, author, reviewer, 10)
	resumeOf := func(token string) *model.ReadingResume {
		t.Helper()
		return decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), token, nil)).Resume
	}
	if r := resumeOf(reader.Token); r != nil {
		t.Fatalf("resume before reading: %+v", r)
	}

	// validation and permissions
	pos := func(chapterID string, progress float64) map[string]any {
		return map[string]any{"chapterId": chapterID, "progress": progress}
	}
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), "", pos(chapters[0].ID, 0.5)), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), reader.Token, pos(chapters[10].ID, 0.5)), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), reader.Token, pos(otherChapters[0].ID, 0.5)), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath("ghost"), reader.Token, pos(chapters[0].ID, 0.5)), http.StatusNotFound, model.ErrCodeNovelNotFound)
	for name, body := range map[string]any{
		"above 1":      pos(chapters[0].ID, 1.01),
		"negative":     pos(chapters[0].ID, -0.1),
		"no progress":  map[string]any{"chapterId": chapters[0].ID},
		"no chapter":   map[string]any{"progress": 0.5},
		"not a number": map[string]any{"chapterId": chapters[0].ID, "progress": "half"},
	} {
		if code := putPosition(t, b, reader.Token, novel.ID, body); code != http.StatusBadRequest {
			t.Fatalf("%s: %d", name, code)
		}
	}
	// the author's own novel: accepted, not stored
	if code := putPosition(t, b, author.Token, novel.ID, pos(chapters[1].ID, 0.5)); code != http.StatusNoContent {
		t.Fatalf("own novel: %d", code)
	}
	if r := resumeOf(author.Token); r != nil {
		t.Fatalf("own novel stored: %+v", r)
	}

	// a position only: resumes there, but counts nowhere
	if code := putPosition(t, b, reader.Token, novel.ID, pos(chapters[2].ID, 0.45678)); code != http.StatusNoContent {
		t.Fatalf("save: %d", code)
	}
	if r := resumeOf(reader.Token); r == nil || r.ChapterID != chapters[2].ID || r.ChapterTitle != chapters[2].Title || r.Progress != 0.457 {
		t.Fatalf("position only resume: %+v", r)
	}
	s := myStats(t, b, reader.Token).Reader
	if s.NovelsRead != 0 || s.ChaptersRead != 0 || len(s.ContinueReading) != 0 {
		t.Fatalf("position only counted: %+v", s)
	}
	if d := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil)); d.ReaderCount != 0 {
		t.Fatalf("position only is a reader: %d", d.ReaderCount)
	}
	if a := myStats(t, b, author.Token).Author; a.Readers.UniqueReaders != 0 || len(a.TopNovels) != 0 {
		t.Fatalf("position only in author stats: %+v", a)
	}

	// reads plus a position mid chapter: home and shelf resume there too
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[1].ID), reader.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), reader.Token, pos(chapters[1].ID, 0.5)), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/me/shelf/novels/"+novel.ID, reader.Token, nil), http.StatusCreated, "")
	check := func(name, chapterID string, progress float64) {
		t.Helper()
		if r := resumeOf(reader.Token); r == nil || r.ChapterID != chapterID || r.Progress != progress {
			t.Fatalf("%s: novel resume %+v", name, r)
		}
		cr := myStats(t, b, reader.Token).Reader.ContinueReading
		if len(cr) != 1 || cr[0].ResumeChapterID != chapterID || cr[0].ResumeProgress != progress {
			t.Fatalf("%s: home %+v", name, cr)
		}
		shelf := decode[model.Shelf](t, doRequest(t, b, http.MethodGet, "/api/me/shelf", reader.Token, nil))
		if len(shelf.Entries) != 1 || shelf.Entries[0].ResumeChapterID != chapterID || shelf.Entries[0].ResumeProgress != progress {
			t.Fatalf("%s: shelf %+v", name, shelf.Entries)
		}
	}
	check("mid chapter", chapters[1].ID, 0.5)
	if s := myStats(t, b, reader.Token).Reader; s.NovelsRead != 1 || s.ChaptersRead != 2 {
		t.Fatalf("reads with a position: %+v", s)
	}

	// finished: the top of the next published chapter
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), reader.Token, pos(chapters[1].ID, 0.98)), http.StatusNoContent, "")
	check("finished", chapters[2].ID, 0)

	// the position's chapter is gone: the next unread chapter
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(novel.ID), reader.Token, pos(chapters[5].ID, 0.3)), http.StatusNoContent, "")
	check("before delete", chapters[5].ID, 0.3)
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(novel.ID, chapters[5].ID), author.Token, nil), http.StatusNoContent, "")
	check("chapter gone", chapters[2].ID, 0)

	// positions in another novel are separate
	expectStatus(t, doRequest(t, b, http.MethodPut, positionPath(other.ID), reader.Token, pos(otherChapters[3].ID, 0.2)), http.StatusNoContent, "")
	if d := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(other.ID), reader.Token, nil)); d.Resume == nil || d.Resume.ChapterID != otherChapters[3].ID {
		t.Fatalf("other novel: %+v", d.Resume)
	}
	check("unchanged by the other novel", chapters[2].ID, 0)
}
