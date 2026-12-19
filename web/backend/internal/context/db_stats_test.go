package context

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the reading statistics (reading progress and daily
// activity). They run for every implementation through TestDbContract.

var statsSeq int

// statsFixture is an author with one novel and a reader.
type statsFixture struct {
	author, reader *UserRecord
	novel          *NovelRecord
}

func newStatsFixture(t *testing.T, db DbIf) *statsFixture {
	t.Helper()
	statsSeq++
	f := &statsFixture{
		author: newAuthor(t, db, fmt.Sprintf("st-author%d", statsSeq)),
		reader: mustCreate(t, db, newRecord(fmt.Sprintf("st-reader%d", statsSeq), model.AdminRoleNone)),
	}
	f.novel = mustCreateNovel(t, db, newNovelRec(f.author.ID, "n"))
	return f
}

func mustRead(t *testing.T, db DbIf, r ChapterRead) bool {
	t.Helper()
	first, err := db.RecordChapterRead(r)
	if err != nil {
		t.Fatalf("record read %+v: %v", r, err)
	}
	return first
}

func activityOf(t *testing.T, db DbIf, userID string) []*DailyActivityRecord {
	t.Helper()
	days, err := db.ListDailyActivity(userID)
	if err != nil {
		t.Fatalf("list activity: %v", err)
	}
	return days
}

var statsBase = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

var statsContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"record chapter read: progress, first read counts once, re-read updates readAt", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		at1, at2, at3 := statsBase, statsBase.Add(time.Hour), statsBase.Add(25*time.Hour)
		if !mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c1", Words: 100, At: at1, Date: "2026-06-01"}) {
			t.Fatal("first read not reported")
		}
		if !mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c2", Words: 50, At: at2, Date: "2026-06-01"}) {
			t.Fatal("first read of c2 not reported")
		}
		// a re-read on another day with another word count
		if mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c1", Words: 999, At: at3, Date: "2026-06-02"}) {
			t.Fatal("re-read reported as first")
		}
		list, err := db.ListReadingProgressByUser(f.reader.ID)
		if err != nil || len(list) != 1 {
			t.Fatalf("by user: %+v %v", list, err)
		}
		p := list[0]
		want := &ReadingProgressRecord{
			UserID: f.reader.ID, NovelID: f.novel.ID, LastChapterID: "c1", FirstReadAt: at1, LastReadAt: at3,
			Chapters: map[string]ReadingChapterRecord{"c1": {ReadAt: at3, Words: 100}, "c2": {ReadAt: at2, Words: 50}},
		}
		if !reflect.DeepEqual(p, want) {
			t.Fatalf("progress:\n got %+v\nwant %+v", p, want)
		}
		if p.Words() != 150 {
			t.Fatalf("words %d", p.Words())
		}
		days := activityOf(t, db, f.reader.ID)
		wantDays := []*DailyActivityRecord{
			{UserID: f.reader.ID, Date: "2026-06-01", WordsRead: 150, ChaptersRead: 2, ReadingDay: true},
			{UserID: f.reader.ID, Date: "2026-06-02", ReadingDay: true},
		}
		if !reflect.DeepEqual(days, wantDays) {
			t.Fatalf("activity:\n got %+v\nwant %+v", days, wantDays)
		}
		byNovel, err := db.ListReadingProgressByNovel(f.novel.ID)
		if err != nil || len(byNovel) != 1 || !reflect.DeepEqual(byNovel[0], want) {
			t.Fatalf("by novel: %+v %v", byNovel, err)
		}
	}},
	{"record chapter read: unknown user or novel", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		if _, err := db.RecordChapterRead(ChapterRead{UserID: "ghost", NovelID: f.novel.ID, ChapterID: "c", At: statsBase, Date: "2026-06-01"}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if _, err := db.RecordChapterRead(ChapterRead{UserID: f.reader.ID, NovelID: "ghost", ChapterID: "c", At: statsBase, Date: "2026-06-01"}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("unknown novel: %v", err)
		}
		if list, _ := db.ListReadingProgressByUser(f.reader.ID); len(list) != 0 {
			t.Fatalf("refused read stored: %+v", list)
		}
		if days := activityOf(t, db, f.reader.ID); len(days) != 0 {
			t.Fatalf("refused read counted: %+v", days)
		}
	}},
	{"progress lists: by user newest first, by novel by user, reader counts", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		other := mustCreateNovel(t, db, newNovelRec(f.author.ID, "other"))
		second := mustCreate(t, db, newRecord("st-second", model.AdminRoleNone))
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "a", At: statsBase, Date: "2026-06-01"})
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: other.ID, ChapterID: "b", At: statsBase.Add(time.Minute), Date: "2026-06-01"})
		mustRead(t, db, ChapterRead{UserID: second.ID, NovelID: f.novel.ID, ChapterID: "a", At: statsBase, Date: "2026-06-01"})
		list, err := db.ListReadingProgressByUser(f.reader.ID)
		if err != nil || len(list) != 2 || list[0].NovelID != other.ID || list[1].NovelID != f.novel.ID {
			t.Fatalf("by user: %+v %v", list, err)
		}
		// reading the older one again moves it to the front
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "a", At: statsBase.Add(time.Hour), Date: "2026-06-01"})
		if list, _ := db.ListReadingProgressByUser(f.reader.ID); list[0].NovelID != f.novel.ID {
			t.Fatalf("by user after re-read: %s", list[0].NovelID)
		}
		byNovel, err := db.ListReadingProgressByNovel(f.novel.ID)
		if err != nil || len(byNovel) != 2 || byNovel[0].UserID > byNovel[1].UserID {
			t.Fatalf("by novel: %+v %v", byNovel, err)
		}
		if none, err := db.ListReadingProgressByNovel("ghost"); err != nil || none == nil || len(none) != 0 {
			t.Fatalf("unknown novel: %+v %v", none, err)
		}
		if none, err := db.ListReadingProgressByUser("ghost"); err != nil || none == nil || len(none) != 0 {
			t.Fatalf("unknown user: %+v %v", none, err)
		}
		counts, err := db.CountNovelReaders([]string{f.novel.ID, other.ID, "ghost"})
		if err != nil || !reflect.DeepEqual(counts, map[string]int{f.novel.ID: 2, other.ID: 1, "ghost": 0}) {
			t.Fatalf("counts: %+v %v", counts, err)
		}
	}},
	{"reading position: position-only progress, kept by reads, not a reader, snapshot", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		if _, err := db.GetReadingProgress(f.reader.ID, f.novel.ID); !errors.Is(err, ErrReadingProgressNotFound) {
			t.Fatalf("none yet: %v", err)
		}
		at1, at2 := statsBase, statsBase.Add(time.Hour)
		if err := db.SaveReadingPosition(ReadingPosition{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c1", Progress: 0.4, At: at1}); err != nil {
			t.Fatal(err)
		}
		got, err := db.GetReadingProgress(f.reader.ID, f.novel.ID)
		want := &ReadingProgressRecord{
			UserID: f.reader.ID, NovelID: f.novel.ID, Chapters: map[string]ReadingChapterRecord{},
			PositionChapterID: "c1", PositionProgress: 0.4, PositionAt: at1,
		}
		if err != nil || !reflect.DeepEqual(got, want) || got.HasReads() || !got.HasPosition() {
			t.Fatalf("position only:\n got %+v %v\nwant %+v", got, err, want)
		}
		// listed (callers skip it), but no reader and no activity
		if list, _ := db.ListReadingProgressByUser(f.reader.ID); len(list) != 1 || !reflect.DeepEqual(list[0], want) {
			t.Fatalf("by user: %+v", list)
		}
		if list, _ := db.ListReadingProgressByNovel(f.novel.ID); len(list) != 1 {
			t.Fatalf("by novel: %+v", list)
		}
		if counts, err := db.CountNovelReaders([]string{f.novel.ID}); err != nil || counts[f.novel.ID] != 0 {
			t.Fatalf("position-only counted as reader: %+v %v", counts, err)
		}
		if days := activityOf(t, db, f.reader.ID); len(days) != 0 {
			t.Fatalf("position counted as activity: %+v", days)
		}
		snap, err := db.Snapshot()
		if err != nil || len(snap.ReadingProgress) != 1 || !reflect.DeepEqual(snap.ReadingProgress[0], want) {
			t.Fatalf("snapshot: %+v %v", snap.ReadingProgress, err)
		}
		// the first read sets FirstReadAt and keeps the position
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c1", Words: 10, At: at2, Date: "2026-06-01"})
		got, _ = db.GetReadingProgress(f.reader.ID, f.novel.ID)
		if got.FirstReadAt != at2 || got.LastReadAt != at2 || got.PositionChapterID != "c1" || got.PositionProgress != 0.4 || !got.PositionAt.Equal(at1) {
			t.Fatalf("after read: %+v", got)
		}
		if counts, _ := db.CountNovelReaders([]string{f.novel.ID}); counts[f.novel.ID] != 1 {
			t.Fatalf("reader not counted: %+v", counts)
		}
		// moving on keeps the reads
		if err := db.SaveReadingPosition(ReadingPosition{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "c2", Progress: 1, At: at2}); err != nil {
			t.Fatal(err)
		}
		got, _ = db.GetReadingProgress(f.reader.ID, f.novel.ID)
		if got.PositionChapterID != "c2" || got.PositionProgress != 1 || len(got.Chapters) != 1 || got.FirstReadAt != at2 {
			t.Fatalf("moved: %+v", got)
		}
		if err := db.SaveReadingPosition(ReadingPosition{UserID: "ghost", NovelID: f.novel.ID, ChapterID: "c", At: at1}); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if err := db.SaveReadingPosition(ReadingPosition{UserID: f.reader.ID, NovelID: "ghost", ChapterID: "c", At: at1}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("unknown novel: %v", err)
		}
		if _, err := db.GetReadingProgress(f.reader.ID, "ghost"); !errors.Is(err, ErrReadingProgressNotFound) {
			t.Fatalf("unknown novel get: %v", err)
		}
	}},
	{"words written: adds, ignores <= 0, unknown user", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		for _, w := range []int{30, 0, -10, 12} {
			if err := db.AddWordsWritten(f.author.ID, "2026-06-03", w); err != nil {
				t.Fatalf("add %d: %v", w, err)
			}
		}
		if err := db.AddWordsWritten(f.author.ID, "2026-06-01", 5); err != nil {
			t.Fatal(err)
		}
		days := activityOf(t, db, f.author.ID)
		want := []*DailyActivityRecord{
			{UserID: f.author.ID, Date: "2026-06-01", WordsWritten: 5},
			{UserID: f.author.ID, Date: "2026-06-03", WordsWritten: 42},
		}
		if !reflect.DeepEqual(days, want) {
			t.Fatalf("activity:\n got %+v\nwant %+v", days, want)
		}
		if err := db.AddWordsWritten("ghost", "2026-06-03", 5); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}
		if none := activityOf(t, db, f.reader.ID); none == nil || len(none) != 0 {
			t.Fatalf("other user: %+v", none)
		}
	}},
	{"activity keeps at most MaxActivityDaysPerUser days per user", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		start := time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)
		total := MaxActivityDaysPerUser + 5
		for i := range total {
			if err := db.AddWordsWritten(f.author.ID, start.AddDate(0, 0, i).Format("2006-01-02"), 1); err != nil {
				t.Fatal(err)
			}
		}
		if err := db.AddWordsWritten(f.reader.ID, "2025-01-01", 1); err != nil {
			t.Fatal(err)
		}
		days := activityOf(t, db, f.author.ID)
		if len(days) != MaxActivityDaysPerUser || days[0].Date != start.AddDate(0, 0, 5).Format("2006-01-02") ||
			days[len(days)-1].Date != start.AddDate(0, 0, total-1).Format("2006-01-02") {
			t.Fatalf("kept %d days, %s .. %s", len(days), days[0].Date, days[len(days)-1].Date)
		}
		// a read prunes too
		mustRead(t, db, ChapterRead{UserID: f.author.ID, NovelID: f.novel.ID, ChapterID: "x", At: statsBase, Date: start.AddDate(0, 0, total).Format("2006-01-02")})
		if days := activityOf(t, db, f.author.ID); len(days) != MaxActivityDaysPerUser || days[0].Date != start.AddDate(0, 0, 6).Format("2006-01-02") {
			t.Fatalf("after read: %d days from %s", len(days), days[0].Date)
		}
		// other users are not pruned by it
		if other := activityOf(t, db, f.reader.ID); len(other) != 1 {
			t.Fatalf("other user pruned: %+v", other)
		}
	}},
	{"delete novel removes its reading progress, keeps daily activity", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		other := mustCreateNovel(t, db, newNovelRec(f.author.ID, "other"))
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "a", Words: 10, At: statsBase, Date: "2026-06-01"})
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: other.ID, ChapterID: "b", Words: 5, At: statsBase, Date: "2026-06-01"})
		if err := db.DeleteNovel(f.novel.ID); err != nil {
			t.Fatal(err)
		}
		list, _ := db.ListReadingProgressByUser(f.reader.ID)
		if len(list) != 1 || list[0].NovelID != other.ID {
			t.Fatalf("by user after delete: %+v", list)
		}
		if byNovel, _ := db.ListReadingProgressByNovel(f.novel.ID); len(byNovel) != 0 {
			t.Fatalf("by novel after delete: %+v", byNovel)
		}
		if counts, _ := db.CountNovelReaders([]string{f.novel.ID}); counts[f.novel.ID] != 0 {
			t.Fatalf("count after delete: %+v", counts)
		}
		if days := activityOf(t, db, f.reader.ID); len(days) != 1 || days[0].WordsRead != 15 {
			t.Fatalf("activity after delete: %+v", days)
		}
		if snap, _ := db.Snapshot(); len(snap.ReadingProgress) != 1 {
			t.Fatalf("snapshot after delete: %+v", snap.ReadingProgress)
		}
	}},
	{"snapshot and restore of reading progress and activity", func(t *testing.T, db DbIf) {
		f := newStatsFixture(t, db)
		mustRead(t, db, ChapterRead{UserID: f.reader.ID, NovelID: f.novel.ID, ChapterID: "a", Words: 10, At: statsBase, Date: "2026-06-01"})
		mustRead(t, db, ChapterRead{UserID: f.author.ID, NovelID: f.novel.ID, ChapterID: "a", Words: 10, At: statsBase, Date: "2026-06-01"})
		if err := db.AddWordsWritten(f.author.ID, "2026-05-30", 7); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot()
		if err != nil || len(snap.ReadingProgress) != 2 || len(snap.Activity) != 3 {
			t.Fatalf("snapshot: %+v %+v %v", snap.ReadingProgress, snap.Activity, err)
		}
		if snap.ReadingProgress[0].UserID > snap.ReadingProgress[1].UserID {
			t.Fatal("reading progress not ordered by user")
		}
		if a := snap.Activity; a[0].UserID > a[1].UserID || (a[0].UserID == a[1].UserID && a[0].Date > a[1].Date) {
			t.Fatal("activity not ordered by user, date")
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
			if !reflect.DeepEqual(again.ReadingProgress, snap.ReadingProgress) || !reflect.DeepEqual(again.Activity, snap.Activity) {
				t.Fatalf("%s: round trip:\n got %+v %+v\nwant %+v %+v", name, again.ReadingProgress, again.Activity, snap.ReadingProgress, snap.Activity)
			}
			// the by-user index is rebuilt
			if list, _ := fresh.ListReadingProgressByUser(f.reader.ID); len(list) != 1 {
				t.Fatalf("%s: index not rebuilt: %+v", name, list)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"progress of unknown user":  {func(s *Snapshot) { s.ReadingProgress[0].UserID = "ghost" }, ErrOrphanReadingProgress},
			"progress of unknown novel": {func(s *Snapshot) { s.ReadingProgress[0].NovelID = "ghost" }, ErrOrphanReadingProgress},
			"duplicate progress": {func(s *Snapshot) {
				c := *s.ReadingProgress[0]
				s.ReadingProgress = append(s.ReadingProgress, &c)
			}, ErrDuplicateReadingProgress},
			"activity of unknown user": {func(s *Snapshot) { s.Activity[0].UserID = "ghost" }, ErrOrphanActivity},
			"duplicate activity": {func(s *Snapshot) {
				c := *s.Activity[0]
				s.Activity = append(s.Activity, &c)
			}, ErrDuplicateActivity},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		// nothing changed by the refused restores
		if again, _ := db.Snapshot(); !reflect.DeepEqual(again.ReadingProgress, snap.ReadingProgress) || !reflect.DeepEqual(again.Activity, snap.Activity) {
			t.Fatal("refused restore changed data")
		}
		// nil means none
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatal(err)
		}
		if again, _ := db.Snapshot(); len(again.ReadingProgress) != 0 || len(again.Activity) != 0 {
			t.Fatalf("restore without reading data kept some: %+v", again)
		}
		if list, _ := db.ListReadingProgressByUser(f.reader.ID); len(list) != 0 {
			t.Fatalf("index kept: %+v", list)
		}
	}},
}
