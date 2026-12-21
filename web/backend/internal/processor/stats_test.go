package processor

import (
	"backend/internal/context"
	"backend/model"
	"fmt"
	"testing"
	"time"
)

func TestStreaks(t *testing.T) {
	cases := []struct {
		active           []string
		today            string
		current, longest int
	}{
		{nil, "2026-06-10", 0, 0},
		{[]string{"2026-06-10"}, "2026-06-10", 1, 1},
		// today not active yet: the run up to yesterday still counts
		{[]string{"2026-06-08", "2026-06-09"}, "2026-06-10", 2, 2},
		{[]string{"2026-06-07", "2026-06-08"}, "2026-06-10", 0, 2},
		{[]string{"2026-05-30", "2026-05-31", "2026-06-01", "2026-06-05", "2026-06-09", "2026-06-10"}, "2026-06-10", 2, 3},
		// across a year and a leap day
		{[]string{"2027-12-31", "2028-01-01", "2028-02-28", "2028-02-29", "2028-03-01"}, "2028-03-01", 3, 3},
	}
	for _, c := range cases {
		cur, long := streaks(c.active, c.today)
		if cur != c.current || long != c.longest {
			t.Errorf("streaks(%v, %s) = %d, %d; want %d, %d", c.active, c.today, cur, long, c.current, c.longest)
		}
	}
}

func TestLastDays(t *testing.T) {
	now := time.Date(2026, 3, 2, 10, 0, 0, 0, time.Local)
	got := lastDays(now, 3)
	if len(got) != 3 || got[0] != "2026-02-28" || got[1] != "2026-03-01" || got[2] != "2026-03-02" {
		t.Fatalf("lastDays %v", got)
	}
}

func TestNormalizeStatsDays(t *testing.T) {
	if d, e := NormalizeStatsDays(0); e != nil || d != 30 {
		t.Fatalf("default %d %v", d, e)
	}
	for _, d := range []int{7, 90} {
		if got, e := NormalizeStatsDays(d); e != nil || got != d {
			t.Fatalf("%d: %d %v", d, got, e)
		}
	}
	for _, d := range []int{6, 91, -1} {
		if _, e := NormalizeStatsDays(d); e == nil {
			t.Fatalf("%d accepted", d)
		}
	}
}

func TestBackfillWritingActivity(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "backfill", "password")
	if _, errDetail := p.SetAuthor(u.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	actor := AuthorActor(u.ID)
	nv, errDetail := p.CreateMyNovel(actor, &model.RequestCreateNovel{Title: "舊書"})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	// today's writing is recorded as it happens
	vol, errDetail := p.CreateMyVolume(actor, nv.ID, &model.RequestVolume{Title: "卷一"})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.CreateMyChapter(actor, nv.ID, &model.RequestCreateChapter{VolumeID: vol.ID, Title: "今天", Content: "今天寫的"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	// older history from before daily activity was recorded: a create of 10
	// words and an update growing it by 5 three days ago, a shrink and a
	// restore that must not count
	old := time.Now().AddDate(0, 0, -3)
	snap := func(words int) []byte { return []byte(fmt.Sprintf(`{"wordCount":%d}`, words)) }
	for _, r := range []*context.RevisionRecord{
		{Action: model.RevisionActionCreate, After: snap(10)},
		{Action: model.RevisionActionUpdate, Before: snap(10), After: snap(15)},
		{Action: model.RevisionActionUpdate, Before: snap(15), After: snap(3)},
		{Action: model.RevisionActionRestore, Before: snap(3), After: snap(15)},
	} {
		r.NovelID, r.Target, r.TargetID, r.ActorKind, r.CreatedAt, r.UpdatedAt = nv.ID, model.RevisionTargetChapter, "old", model.RevisionActorAuthor, old, old
		if _, err := p.AddRevision(r, time.Time{}); err != nil {
			t.Fatal(err)
		}
	}
	words := func() map[string]int {
		days, err := p.ListDailyActivity(u.ID)
		if err != nil {
			t.Fatal(err)
		}
		m := map[string]int{}
		for _, d := range days {
			m[d.Date] = d.WordsWritten
		}
		return m
	}
	today := words()[dayOf(time.Now())]
	if n, err := p.BackfillWritingActivity(); err != nil || n != 1 {
		t.Fatalf("backfill filled %d days, err %v", n, err)
	}
	got := words()
	if got[dayOf(old)] != 15 || got[dayOf(time.Now())] != today {
		t.Fatalf("after backfill %v (today was %d)", got, today)
	}
	// running again changes nothing
	if n, err := p.BackfillWritingActivity(); err != nil || n != 0 {
		t.Fatalf("second backfill filled %d days, err %v", n, err)
	}
	if again := words(); again[dayOf(old)] != 15 {
		t.Fatalf("second backfill %v", again)
	}
}

func TestReadingResume(t *testing.T) {
	published := func(id string) *context.ChapterRecord {
		return &context.ChapterRecord{ID: id, Status: model.ChapterStatusPublished, PublishedTitle: "t-" + id, PublishedAt: time.Now()}
	}
	draft := &context.ChapterRecord{ID: "d", Status: model.ChapterStatusDraft}
	chapters := []*context.ChapterRecord{published("c1"), published("c2"), draft, published("c3")}
	read := func(ids ...string) map[string]context.ReadingChapterRecord {
		m := map[string]context.ReadingChapterRecord{}
		for _, id := range ids {
			m[id] = context.ReadingChapterRecord{ReadAt: time.Now()}
		}
		return m
	}
	cases := []struct {
		name string
		r    *context.ReadingProgressRecord
		want *model.ReadingResume
	}{
		{"no progress", nil, nil},
		{"mid chapter", &context.ReadingProgressRecord{Chapters: read("c1"), LastChapterID: "c1", PositionChapterID: "c2", PositionProgress: 0.42},
			&model.ReadingResume{ChapterID: "c2", ChapterTitle: "t-c2", Progress: 0.42}},
		{"position only", &context.ReadingProgressRecord{Chapters: read(), PositionChapterID: "c1", PositionProgress: 0.5},
			&model.ReadingResume{ChapterID: "c1", ChapterTitle: "t-c1", Progress: 0.5}},
		{"finished: next published chapter, skipping drafts", &context.ReadingProgressRecord{Chapters: read("c2"), LastChapterID: "c2", PositionChapterID: "c2", PositionProgress: 0.97},
			&model.ReadingResume{ChapterID: "c3", ChapterTitle: "t-c3"}},
		{"finished the last chapter, everything read", &context.ReadingProgressRecord{Chapters: read("c1", "c2", "c3"), LastChapterID: "c3", PositionChapterID: "c3", PositionProgress: 1}, nil},
		{"finished the last chapter, an earlier one unread", &context.ReadingProgressRecord{Chapters: read("c1"), LastChapterID: "c1", PositionChapterID: "c3", PositionProgress: 1},
			&model.ReadingResume{ChapterID: "c2", ChapterTitle: "t-c2"}},
		{"position chapter gone: next unread", &context.ReadingProgressRecord{Chapters: read("c1"), LastChapterID: "c1", PositionChapterID: "gone", PositionProgress: 0.3},
			&model.ReadingResume{ChapterID: "c2", ChapterTitle: "t-c2"}},
		{"position chapter unpublished: next unread", &context.ReadingProgressRecord{Chapters: read("c1"), LastChapterID: "c1", PositionChapterID: "d", PositionProgress: 0.3},
			&model.ReadingResume{ChapterID: "c2", ChapterTitle: "t-c2"}},
		{"no position (older progress): next unread", &context.ReadingProgressRecord{Chapters: read("c1", "c2"), LastChapterID: "c2"},
			&model.ReadingResume{ChapterID: "c3", ChapterTitle: "t-c3"}},
		{"position-only, chapter gone: nothing", &context.ReadingProgressRecord{Chapters: read(), PositionChapterID: "gone", PositionProgress: 0.3}, nil},
	}
	for _, c := range cases {
		got := readingPositionOf(chapters, c.r).resume(c.r)
		if (got == nil) != (c.want == nil) || (got != nil && *got != *c.want) {
			t.Errorf("%s: got %+v, want %+v", c.name, got, c.want)
		}
	}
}

func TestChapterFinished(t *testing.T) {
	r := &context.ReadingProgressRecord{
		Chapters:          map[string]context.ReadingChapterRecord{"c1": {ReadAt: time.Now()}, "c2": {ReadAt: time.Now()}},
		PositionChapterID: "c2",
		PositionProgress:  0.5,
	}
	cases := []struct {
		name string
		r    *context.ReadingProgressRecord
		id   string
		want bool
	}{
		{"no progress", nil, "c1", false},
		{"recorded read", r, "c1", true},
		{"never opened", r, "c3", false},
		{"open at the saved position, not finished", r, "c2", false},
		{"saved position at the end", &context.ReadingProgressRecord{Chapters: r.Chapters, PositionChapterID: "c2", PositionProgress: 0.97}, "c2", true},
		{"saved position without a recorded read", &context.ReadingProgressRecord{Chapters: r.Chapters, PositionChapterID: "c3", PositionProgress: 1}, "c3", false},
	}
	for _, c := range cases {
		if got := chapterFinished(c.r, c.id); got != c.want {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}
