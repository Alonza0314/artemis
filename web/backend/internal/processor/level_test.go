package processor

import (
	"backend/internal/context"
	"backend/model"
	"reflect"
	"testing"
	"time"
)

func TestLevelSummaryTiers(t *testing.T) {
	cases := []struct {
		points   int64
		tiers    model.LevelTiers
		headline model.LevelHeadline
	}{
		{0, model.LevelTiers{}, model.LevelHeadline{Tier: model.LevelTierNewMoon, Count: 0}},
		{99, model.LevelTiers{}, model.LevelHeadline{Tier: model.LevelTierNewMoon, Count: 0}},
		{100, model.LevelTiers{NewMoon: 1}, model.LevelHeadline{Tier: model.LevelTierNewMoon, Count: 1}},
		// 99 moons
		{9999, model.LevelTiers{NewMoon: 9, LastQuarter: 9}, model.LevelHeadline{Tier: model.LevelTierLastQuarter, Count: 9}},
		// 100 moons: one 上弦月, everything below starts again
		{10000, model.LevelTiers{FirstQuarter: 1}, model.LevelHeadline{Tier: model.LevelTierFirstQuarter, Count: 1}},
		// 999 moons
		{99999, model.LevelTiers{NewMoon: 9, LastQuarter: 9, FirstQuarter: 9}, model.LevelHeadline{Tier: model.LevelTierFirstQuarter, Count: 9}},
		// 1000 moons: one 滿月
		{100000, model.LevelTiers{FullMoon: 1}, model.LevelHeadline{Tier: model.LevelTierFullMoon, Count: 1}},
		// 9999 moons
		{999999, model.LevelTiers{NewMoon: 9, LastQuarter: 9, FirstQuarter: 9, FullMoon: 9}, model.LevelHeadline{Tier: model.LevelTierFullMoon, Count: 9}},
		// 10000 moons: one 月冠, from 新月 again
		{1000000, model.LevelTiers{Crown: 1}, model.LevelHeadline{Tier: model.LevelTierCrown, Count: 1}},
		{1012345, model.LevelTiers{Crown: 1, LastQuarter: 2, FirstQuarter: 1, NewMoon: 3}, model.LevelHeadline{Tier: model.LevelTierCrown, Count: 1}},
		// 月冠 beyond 10 does not roll over
		{12 * 1000000, model.LevelTiers{Crown: 12}, model.LevelHeadline{Tier: model.LevelTierCrown, Count: 12}},
		// 1,000,000 moons = 100 月冠
		{100000000, model.LevelTiers{Crown: 100}, model.LevelHeadline{Tier: model.LevelTierCrown, Count: 100}},
		{-5, model.LevelTiers{}, model.LevelHeadline{Tier: model.LevelTierNewMoon, Count: 0}},
	}
	for _, c := range cases {
		got := levelSummary(c.points)
		if got.Tiers != c.tiers || got.Headline != c.headline {
			t.Errorf("levelSummary(%d) = %+v %+v; want %+v %+v", c.points, got.Tiers, got.Headline, c.tiers, c.headline)
		}
		if c.points >= 0 && (got.Points != c.points || got.Moons != c.points/100) {
			t.Errorf("levelSummary(%d) points %d moons %d", c.points, got.Points, got.Moons)
		}
	}
}

func TestStreakMilestones(t *testing.T) {
	days := func(start string, n int) []string {
		t0, _ := time.Parse(dateLayout, start)
		out := make([]string, n)
		for i := range n {
			out[i] = t0.AddDate(0, 0, i).Format(dateLayout)
		}
		return out
	}
	if got := streakMilestones(days("2026-06-01", 6)); len(got) != 0 {
		t.Fatalf("6 days: %v", got)
	}
	if got := streakMilestones(days("2026-06-01", 15)); !reflect.DeepEqual(got, []string{"2026-06-07", "2026-06-14"}) {
		t.Fatalf("15 days: %v", got)
	}
	// a gap starts over; across a month end
	active := append(days("2026-05-20", 5), days("2026-05-27", 7)...)
	if got := streakMilestones(active); !reflect.DeepEqual(got, []string{"2026-06-02"}) {
		t.Fatalf("with a gap: %v", got)
	}
}

func TestLevelCreditsAndBackfill(t *testing.T) {
	p := newTestProcessor(t)
	author := mustRegister(t, p, "lvauthor", "password")
	if _, errDetail := p.SetAuthor(author.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	reader := mustRegister(t, p, "lvreader", "password")
	nv := &context.NovelRecord{ID: "lvnovel", AuthorID: author.ID, Title: "月", ListedAt: time.Now().UTC()}
	if err := p.CreateNovel(nv); err != nil {
		t.Fatal(err)
	}

	// a first read earns words / 20, the day and (author) a new reader;
	// raising again changes nothing
	now := time.Now()
	for range 2 {
		p.creditChapterRead(reader.ID, nv, "c1", 410, true, now)
	}
	p.creditChapterRead(reader.ID, nv, "c1", 410, false, now)
	totals, _ := p.GetLevelTotals(reader.ID)
	if totals[model.LevelTrackReader] != 20+20 {
		t.Fatalf("reader points %v", totals)
	}
	totals, _ = p.GetLevelTotals(author.ID)
	if totals[model.LevelTrackAuthor] != 30 || totals[model.LevelTrackReader] != 0 {
		t.Fatalf("author points %v", totals)
	}

	// an author with the author area off earns nothing more, keeps the rest
	if _, errDetail := p.SetAuthor(author.ID, false); errDetail != nil {
		t.Fatal(errDetail)
	}
	p.creditWritingDay(author.ID, now)
	if totals, _ = p.GetLevelTotals(author.ID); totals[model.LevelTrackAuthor] != 30 {
		t.Fatalf("author points after turning off %v", totals)
	}
	levels, errDetail := p.GetMyLevels(&model.User{ID: author.ID})
	if errDetail != nil || levels.Author == nil || levels.Author.Points != 30 {
		t.Fatalf("levels of a former author %+v %v", levels, errDetail)
	}
	if _, errDetail := p.SetAuthor(author.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}

	// the backfill finds what the hooks credited already, plus the listing
	// (the novel was stored listed directly, not through publishing)
	if _, err := p.RecordChapterRead(context.ChapterRead{UserID: reader.ID, NovelID: nv.ID, ChapterID: "c1", Words: 410, At: now.UTC(), Date: dayOf(now)}); err != nil {
		t.Fatal(err)
	}
	if n, err := p.BackfillLevels(); err != nil || n != 1 {
		t.Fatalf("backfill of credited data added %d, err %v", n, err)
	}
	if totals, _ = p.GetLevelTotals(author.ID); totals[model.LevelTrackAuthor] != 30+500 {
		t.Fatalf("author points after backfill %v", totals)
	}
	// data without credits: 8 days of reading in a row before levels existed
	start := now.AddDate(0, 0, -20)
	for i := range 8 {
		at := start.AddDate(0, 0, i)
		if _, err := p.RecordChapterRead(context.ChapterRead{UserID: reader.ID, NovelID: nv.ID, ChapterID: "c2", Words: 100, At: at.UTC(), Date: dayOf(at)}); err != nil {
			t.Fatal(err)
		}
	}
	n, err := p.BackfillLevels()
	if err != nil || n != 1+8+1 {
		t.Fatalf("backfill added %d credits, err %v", n, err)
	}
	totals, _ = p.GetLevelTotals(reader.ID)
	if want := int64(20 + 20 + 5 + 8*20 + 100); totals[model.LevelTrackReader] != want {
		t.Fatalf("reader points after backfill %d, want %d", totals[model.LevelTrackReader], want)
	}
	if n, err := p.BackfillLevels(); err != nil || n != 0 {
		t.Fatalf("second backfill added %d, err %v", n, err)
	}

	levels, errDetail = p.GetMyLevels(&model.User{ID: reader.ID})
	if errDetail != nil || levels.Author != nil {
		t.Fatalf("reader levels %+v %v", levels, errDetail)
	}
	if levels.Reader.Progress != (model.LevelProgress{Points: int(levels.Reader.Points % 100), PerMoon: 100}) || len(levels.Reader.Recent) != 12 {
		t.Fatalf("reader level %+v", levels.Reader)
	}
	var read *model.LevelGain
	for i, g := range levels.Reader.Recent {
		if g.Kind == model.LevelGainRead && g.Ref.ChapterID == "c1" {
			read = &levels.Reader.Recent[i]
		}
	}
	if read == nil || read.Points != 20 || read.Ref.NovelID != nv.ID || read.Ref.NovelTitle != "月" {
		t.Fatalf("read gain %+v", read)
	}
}
