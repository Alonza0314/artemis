package processor

import (
	"backend/internal/context"
	"backend/model"
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestRankings(t *testing.T) {
	p := newTestProcessor(t)
	base := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	raise := func(userID string, track model.LevelTrack, key string, points int64, at time.Time) {
		t.Helper()
		if _, err := p.RaiseLevelCredits([]context.LevelRaise{{UserID: userID, Track: track, Key: key, Points: points, At: at}}); err != nil {
			t.Fatal(err)
		}
	}
	reader := func(username, displayName string) *model.User {
		t.Helper()
		u := mustRegister(t, p, username, "password")
		if displayName != "" {
			if _, errDetail := p.UpdateProfile(u.ID, &model.RequestUpdateProfile{DisplayName: displayName}); errDetail != nil {
				t.Fatal(errDetail)
			}
		}
		return u
	}
	author := func(username, penName string) *model.User {
		t.Helper()
		u := mustRegister(t, p, username, "password")
		if _, errDetail := p.SetAuthor(u.ID, true); errDetail != nil {
			t.Fatal(errDetail)
		}
		if penName != "" {
			if _, errDetail := p.SaveMyAuthorProfile(u.ID, &model.RequestAuthorProfile{PenName: penName}); errDetail != nil {
				t.Fatal(errDetail)
			}
		}
		return u
	}
	rk := model.LevelTrackReader
	ak := model.LevelTrackAuthor

	// readers: a and b tie on points, a reached them first; c has fewer;
	// d's display name is their username (not public); e is disabled;
	// f has no points
	a, b, c := reader("acct_a", "小安"), reader("acct_b", "阿貝"), reader("acct_c", "小西")
	d, e, f := reader("acct_d", ""), reader("acct_e", "停用者"), reader("acct_f", "零分")
	raise(a.ID, rk, "rday:1", 300, base)
	raise(b.ID, rk, "rday:1", 300, base.Add(time.Hour))
	raise(c.ID, rk, "rday:1", 120, base)
	raise(d.ID, rk, "rday:1", 400, base)
	raise(e.ID, rk, "rday:1", 999, base)
	admin, err := p.GetUserByUsername(testAdminName)
	if err != nil {
		t.Fatal(err)
	}
	if _, errDetail := p.AdminSetUserStatus(admin.ID, e.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}

	page, errDetail := p.GetRanking(b.ID, rk, RankingQuery{Page: 1, PageSize: 50})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	type row struct {
		rank int
		name string
		me   bool
	}
	var got []row
	for _, it := range page.Items {
		got = append(got, row{it.Rank, it.Name, it.IsMe})
		if it.AuthorID != "" {
			t.Fatalf("reader row with an id: %+v", it)
		}
	}
	want := []row{{1, "", false}, {2, "小安", false}, {2, "阿貝", true}, {4, "小西", false}}
	if len(got) != len(want) || page.Total != 4 {
		t.Fatalf("reader ranking %+v", got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("reader ranking %+v, want %+v", got, want)
		}
	}
	if page.Items[1].Level.Points != 300 || page.Items[1].Level.Moons != 3 || page.Me.Rank == nil || *page.Me.Rank != 2 || page.Me.Level.Points != 300 {
		t.Fatalf("levels / me: %+v", page)
	}
	// not on the board: no rank, own level still there
	page, _ = p.GetRanking(f.ID, rk, RankingQuery{Page: 1, PageSize: 50})
	if page.Me.Rank != nil || page.Me.Level.Points != 0 {
		t.Fatalf("me without points %+v", page.Me)
	}
	// paging
	page, _ = p.GetRanking(a.ID, rk, RankingQuery{Page: 2, PageSize: 3})
	if len(page.Items) != 1 || page.Items[0].Name != "小西" || page.Total != 4 || page.Me.Rank == nil || *page.Me.Rank != 2 {
		t.Fatalf("page 2 %+v", page)
	}
	// no username anywhere
	data, _ := json.Marshal(page)
	for _, u := range []*model.User{a, b, c, d, e, f} {
		if strings.Contains(string(data), u.Username) {
			t.Fatalf("username %s in %s", u.Username, data)
		}
	}

	// authors: only the author area on and a pen name; named by the pen name
	w1, w2 := author("acct_w1", "月下筆"), author("acct_w2", "")
	w3 := author("acct_w3", "停筆者")
	raise(w1.ID, ak, "wday:1", 50, base)
	raise(w2.ID, ak, "wday:1", 80, base)
	raise(w3.ID, ak, "wday:1", 90, base)
	if _, errDetail := p.SetAuthor(w3.ID, false); errDetail != nil {
		t.Fatal(errDetail)
	}
	page, _ = p.GetRanking(w1.ID, ak, RankingQuery{Page: 1, PageSize: 50})
	if len(page.Items) != 1 || page.Items[0].Name != "月下筆" || page.Items[0].AuthorID != w1.ID || !page.Items[0].IsMe || page.Me.Rank == nil || *page.Me.Rank != 1 {
		t.Fatalf("author ranking %+v", page)
	}
	page, _ = p.GetRanking(w2.ID, ak, RankingQuery{Page: 1, PageSize: 50})
	if page.Me.Rank != nil || page.Me.Level.Points != 80 {
		t.Fatalf("author without a profile %+v", page.Me)
	}
}

func TestRankingTop100(t *testing.T) {
	p := newTestProcessor(t)
	base := time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)
	var last *model.User
	for i := range maxRankingEntries + 5 {
		u := mustRegister(t, p, "top"+strings.Repeat("x", i%3)+string(rune('a'+i%26))+time.Duration(i).String(), "password")
		if _, err := p.RaiseLevelCredits([]context.LevelRaise{{UserID: u.ID, Track: model.LevelTrackReader, Key: "rday:1", Points: int64(1000 - i), At: base}}); err != nil {
			t.Fatal(err)
		}
		last = u
	}
	page, _ := p.GetRanking(last.ID, model.LevelTrackReader, RankingQuery{Page: 2, PageSize: 50})
	if page.Total != maxRankingEntries || len(page.Items) != 50 || page.Items[49].Rank != maxRankingEntries || page.Me.Rank != nil {
		t.Fatalf("top 100: total %d, %d items, me %v", page.Total, len(page.Items), page.Me.Rank)
	}
	if errDetail := NormalizeRankingQuery(&RankingQuery{PageSize: 51}); errDetail == nil {
		t.Fatal("pageSize 51 accepted")
	}
	q := RankingQuery{}
	if errDetail := NormalizeRankingQuery(&q); errDetail != nil || q.Page != 1 || q.PageSize != 50 {
		t.Fatalf("defaults %+v %v", q, errDetail)
	}
}
