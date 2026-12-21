package integrationtest

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"testing"
)

// ---- platform analytics: POST /api/analytics/beacon, GET /api/admin/analytics[/live] ----

const (
	analyticsPhoneUA = "Mozilla/5.0 (iPhone; CPU iPhone OS 18_0 like Mac OS X) AppleWebKit/605.1.15 (KHTML, like Gecko) Version/18.0 Mobile/15E148 Safari/604.1"
	analyticsBotUA   = "Mozilla/5.0 (compatible; Googlebot/2.1; +http://www.google.com/bot.html)"
)

type analyticsReport struct {
	Days int    `json:"days"`
	From string `json:"from"`
	To   string `json:"to"`
	Now  struct {
		Online        int `json:"online"`
		Reading       int `json:"reading"`
		DailyActive   int `json:"dailyActive"`
		MonthlyActive int `json:"monthlyActive"`
		Members       int `json:"members"`
		ListedNovels  int `json:"listedNovels"`
	} `json:"now"`
	Totals struct {
		PageViews        int `json:"pageViews"`
		Visitors         int `json:"visitors"`
		Sessions         int `json:"sessions"`
		NewMembers       int `json:"newMembers"`
		ChaptersRead     int `json:"chaptersRead"`
		ChaptersOpened   int `json:"chaptersOpened"`
		ChaptersFinished int `json:"chaptersFinished"`
		ShelfAdds        int `json:"shelfAdds"`
		NovelsCreated    int `json:"novelsCreated"`
	} `json:"totals"`
	Daily []struct {
		Date      string `json:"date"`
		PageViews int    `json:"pageViews"`
	} `json:"daily"`
	Hours     []json.RawMessage `json:"hours"`
	Retention []struct {
		Day int `json:"day"`
	} `json:"retention"`
}

type analyticsLive struct {
	Online  int `json:"online"`
	Minutes []struct {
		PageViews int `json:"pageViews"`
		Online    int `json:"online"`
	} `json:"minutes"`
}

// beacon posts a beacon with a browser's User-Agent.
func beacon(t *testing.T, token, userAgent string, body any) *Response {
	t.Helper()
	data, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	return send(t, http.MethodPost, "/api/analytics/beacon", token, map[string]string{"Content-Type": "application/json", "User-Agent": userAgent}, data)
}

func getAnalytics(t *testing.T, token string, days int) analyticsReport {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/admin/analytics?days="+strconv.Itoa(days), token, nil)
	Expect(t, r, http.StatusOK, "")
	var a analyticsReport
	r.JSON(t, &a)
	return a
}

func TestAnalyticsCountsMembersOnly(t *testing.T) {
	admin := AdminToken(t)
	_, nv, chapters := listedStatsNovel(t, "analytics", 10)
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("analyticsreader"), "password")
	before := getAnalytics(t, admin, 7)

	entry := map[string]any{"kind": "view", "page": "home"}
	Expect(t, beacon(t, reader.Token, analyticsPhoneUA, entry), http.StatusNoContent, "")
	Expect(t, beacon(t, reader.Token, analyticsPhoneUA, map[string]any{"kind": "view", "page": "read", "novelId": nv.ID, "chapterId": chapters[0].ID}), http.StatusNoContent, "")
	Expect(t, beacon(t, reader.Token, analyticsPhoneUA, map[string]any{"kind": "ping", "page": "read"}), http.StatusNoContent, "")
	// counted elsewhere: a first read, a finished chapter, a shelf add
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, savePosition(t, reader.Token, nv.ID, position(chapters[0].ID, 1)), http.StatusNoContent, "")
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)
	// accepted but never counted: staff and bots
	Expect(t, beacon(t, reviewer.Token, analyticsPhoneUA, entry), http.StatusNoContent, "")
	Expect(t, beacon(t, admin, analyticsPhoneUA, entry), http.StatusNoContent, "")
	Expect(t, beacon(t, reader.Token, analyticsBotUA, entry), http.StatusNoContent, "")

	after := getAnalytics(t, admin, 7)
	d, b := after.Totals, before.Totals
	if d.PageViews-b.PageViews != 2 || d.Visitors-b.Visitors != 1 || d.Sessions-b.Sessions != 1 {
		t.Fatalf("traffic: before %+v, after %+v", b, d)
	}
	if d.ChaptersRead-b.ChaptersRead != 1 || d.ChaptersOpened-b.ChaptersOpened != 1 || d.ChaptersFinished-b.ChaptersFinished != 1 || d.ShelfAdds-b.ShelfAdds != 1 {
		t.Fatalf("reading: before %+v, after %+v", b, d)
	}
	if after.Now.Online < 1 || after.Now.Reading < 1 || after.Now.DailyActive < 1 || after.Now.ListedNovels < 1 {
		t.Fatalf("now %+v", after.Now)
	}
	if len(after.Daily) != 7 || after.Daily[6].PageViews < 2 || len(after.Hours) == 0 || len(after.Retention) != 3 {
		t.Fatalf("series: %d days, %d hours, %d retention", len(after.Daily), len(after.Hours), len(after.Retention))
	}
	r := Do(t, http.MethodGet, "/api/admin/analytics/live", admin, nil)
	Expect(t, r, http.StatusOK, "")
	var live analyticsLive
	r.JSON(t, &live)
	if live.Online < 1 || len(live.Minutes) != 24*60 || live.Minutes[len(live.Minutes)-1].Online < 1 {
		t.Fatalf("live: online %d, %d minutes", live.Online, len(live.Minutes))
	}
}

func TestAnalyticsPermissionsAndErrors(t *testing.T) {
	admin := AdminToken(t)
	member := Register(t, UniqueName("analyticsmember"), "password")
	reviewer := newReviewer(t)
	for _, path := range []string{"/api/admin/analytics", "/api/admin/analytics/live"} {
		Expect(t, Do(t, http.MethodGet, path, member.Token, nil), http.StatusForbidden, "FORBIDDEN")
		Expect(t, Do(t, http.MethodGet, path, reviewer.Token, nil), http.StatusForbidden, "FORBIDDEN")
		Expect(t, Do(t, http.MethodGet, path, "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	}
	for _, q := range []string{"6", "366", "x"} {
		Expect(t, Do(t, http.MethodGet, "/api/admin/analytics?days="+q, admin, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
	if a := getAnalytics(t, admin, 365); a.Days != 365 || len(a.Daily) != 365 {
		t.Fatalf("365 days: %d %d", a.Days, len(a.Daily))
	}
	r := Do(t, http.MethodGet, "/api/admin/analytics", admin, nil)
	Expect(t, r, http.StatusOK, "")
	var def analyticsReport
	r.JSON(t, &def)
	if def.Days != 30 || len(def.Daily) != 30 {
		t.Fatalf("default: %d days", def.Days)
	}

	for _, body := range []any{
		map[string]any{"kind": "click", "page": "home"},
		map[string]any{"kind": "view", "page": "nowhere"},
		map[string]any{"kind": "view"},
		"not an object",
	} {
		Expect(t, beacon(t, member.Token, analyticsPhoneUA, body), http.StatusBadRequest, "INVALID_REQUEST")
	}
	Expect(t, beacon(t, "", analyticsPhoneUA, map[string]any{"kind": "view", "page": "home"}), http.StatusUnauthorized, "UNAUTHORIZED")
	// a CSRF header is required like on every POST
	r = send(t, http.MethodPost, "/api/analytics/beacon", strings.Split(member.Token, "|")[0], map[string]string{"Content-Type": "application/json", "User-Agent": analyticsPhoneUA}, []byte(`{"kind":"view","page":"home"}`))
	Expect(t, r, http.StatusForbidden, "CSRF_FAILED")
}

func TestAnalyticsBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	reader := Register(t, UniqueName("analyticsbackup"), "password")
	Expect(t, beacon(t, reader.Token, analyticsPhoneUA, map[string]any{"kind": "view", "page": "explore"}), http.StatusNoContent, "")
	want := getAnalytics(t, admin, 7).Totals.PageViews

	backup := download(t, admin)
	files := readZip(t, backup)
	for _, name := range []string{"data/analytics_days.json", "data/analytics_members.json"} {
		if len(files[name]) == 0 {
			t.Fatalf("backup without %s", name)
		}
	}
	var manifest struct {
		Counts struct {
			AnalyticsDays       *int `json:"analyticsDays"`
			AnalyticsMemberDays *int `json:"analyticsMemberDays"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.AnalyticsDays == nil || *manifest.Counts.AnalyticsDays < 1 ||
		manifest.Counts.AnalyticsMemberDays == nil || *manifest.Counts.AnalyticsMemberDays < 1 {
		t.Fatalf("manifest %s", files["manifest.json"])
	}

	// traffic after the backup is undone by the restore
	Expect(t, beacon(t, reader.Token, analyticsPhoneUA, map[string]any{"kind": "view", "page": "explore"}), http.StatusNoContent, "")
	if got := getAnalytics(t, admin, 7).Totals.PageViews; got != want+1 {
		t.Fatalf("before the restore: %d page views, want %d", got, want+1)
	}
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup), http.StatusOK, "")
	if got := getAnalytics(t, AdminToken(t), 7).Totals.PageViews; got != want {
		t.Fatalf("after the restore: %d page views, want %d", got, want)
	}
}
