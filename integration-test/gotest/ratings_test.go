package integrationtest

// Star ratings (評分) and the 評分最高 board of 書月榜: rating rules, the
// summary on the novel page, explore and the ranking, removing, the board's
// order and threshold, backups.

import (
	"encoding/json"
	"net/http"
	"strings"
	"testing"
)

type novelRating struct {
	Average  float64 `json:"average"`
	Count    int     `json:"count"`
	Stars    []int   `json:"stars"`
	MyRating int     `json:"myRating"`
	CanRate  bool    `json:"canRate"`
}

type ratedNovelDetail struct {
	ID            string      `json:"id"`
	RatingAverage float64     `json:"ratingAverage"`
	RatingCount   int         `json:"ratingCount"`
	Rating        novelRating `json:"rating"`
}

type ratedRankingEntry struct {
	Rank          int     `json:"rank"`
	NovelID       string  `json:"novelId"`
	ReaderCount   int     `json:"readerCount"`
	RatingAverage float64 `json:"ratingAverage"`
	RatingCount   int     `json:"ratingCount"`
}

func ratingPath(novelID string) string { return publicNovelPath(novelID, "/rating") }

func rateNovel(t *testing.T, token, novelID string, stars int) novelRating {
	t.Helper()
	r := Do(t, http.MethodPut, ratingPath(novelID), token, map[string]int{"stars": stars})
	Expect(t, r, http.StatusOK, "")
	var out novelRating
	r.JSON(t, &out)
	return out
}

func ratedNovel(t *testing.T, token, novelID string) ratedNovelDetail {
	t.Helper()
	r := Do(t, http.MethodGet, publicNovelPath(novelID, ""), token, nil)
	Expect(t, r, http.StatusOK, "")
	var d ratedNovelDetail
	r.JSON(t, &d)
	return d
}

// ratingBoard answers the whole 評分最高 board.
func ratingBoard(t *testing.T, token string) (entries []ratedRankingEntry, total int) {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/rankings/novels?board=rating&pageSize=50", token, nil)
	Expect(t, r, http.StatusOK, "")
	var p struct {
		Board string              `json:"board"`
		Items []ratedRankingEntry `json:"items"`
		Total int                 `json:"total"`
	}
	r.JSON(t, &p)
	if p.Board != "rating" {
		t.Fatalf("board %q", p.Board)
	}
	return p.Items, p.Total
}

func ratedEntryOf(entries []ratedRankingEntry, novelID string) *ratedRankingEntry {
	for i := range entries {
		if entries[i].NovelID == novelID {
			return &entries[i]
		}
	}
	return nil
}

// newReaderOf registers a member who has read the first chapter of each
// novel.
func newReaderOf(t *testing.T, prefix string, novels map[string]string) AuthResponse {
	t.Helper()
	r := Register(t, UniqueName(prefix), "password")
	for novelID, chapterID := range novels {
		Expect(t, readChapter(t, r.Token, novelID, chapterID), http.StatusNoContent, "")
	}
	return r
}

func TestRatingsRateAndRemove(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "rtrate", 11)
	reader := Register(t, UniqueName("rtreader"), "password")

	d := ratedNovel(t, reader.Token, nv.ID)
	if d.Rating.Count != 0 || d.Rating.Average != 0 || len(d.Rating.Stars) != 5 || d.Rating.MyRating != 0 || d.Rating.CanRate || d.RatingCount != 0 {
		t.Fatalf("before reading %+v", d)
	}
	// signed in only, a chapter read first, never one's own novel
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), "", map[string]int{"stars": 5}), http.StatusUnauthorized, "")
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), reader.Token, map[string]int{"stars": 5}), http.StatusForbidden, "RATING_NEEDS_READING")
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), author.Token, map[string]int{"stars": 5}), http.StatusForbidden, "CANNOT_RATE_OWN_NOVEL")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	if d = ratedNovel(t, reader.Token, nv.ID); !d.Rating.CanRate {
		t.Fatalf("after reading %+v", d.Rating)
	}
	// 1 to 5 stars
	for _, body := range []any{map[string]int{"stars": 0}, map[string]int{"stars": 6}, map[string]int{"stars": -1}, map[string]string{}} {
		r := Do(t, http.MethodPut, ratingPath(nv.ID), reader.Token, body)
		Expect(t, r, http.StatusBadRequest, "INVALID_RATING")
		if !strings.Contains(string(r.Body), `"field":"stars"`) {
			t.Fatalf("no field: %s", r.Body)
		}
	}
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), reader.Token, map[string]string{"stars": "five"}), http.StatusBadRequest, "INVALID_REQUEST")

	r := rateNovel(t, reader.Token, nv.ID, 4)
	if r.Count != 1 || r.Average != 4 || r.MyRating != 4 || r.Stars[3] != 1 || !r.CanRate {
		t.Fatalf("rated %+v", r)
	}
	// changing replaces it
	r = rateNovel(t, reader.Token, nv.ID, 2)
	if r.Count != 1 || r.Average != 2 || r.MyRating != 2 || r.Stars[3] != 0 || r.Stars[1] != 1 {
		t.Fatalf("changed %+v", r)
	}
	second := newReaderOf(t, "rtsecond", map[string]string{nv.ID: chapters[1].ID})
	if r = rateNovel(t, second.Token, nv.ID, 5); r.Count != 2 || r.Average != 3.5 || r.MyRating != 5 {
		t.Fatalf("second %+v", r)
	}
	// everyone sees the summary, only their own rating
	if d = ratedNovel(t, author.Token, nv.ID); d.Rating.Count != 2 || d.Rating.Average != 3.5 || d.Rating.MyRating != 0 || d.Rating.CanRate ||
		d.RatingAverage != 3.5 || d.RatingCount != 2 || d.Rating.Stars[1] != 1 || d.Rating.Stars[4] != 1 {
		t.Fatalf("author's view %+v", d)
	}
	// explore cards carry it too
	er := Do(t, http.MethodGet, "/api/novels?authorId="+author.User.ID, reader.Token, nil)
	Expect(t, er, http.StatusOK, "")
	var explore struct {
		Items []struct {
			ID            string  `json:"id"`
			RatingAverage float64 `json:"ratingAverage"`
			RatingCount   int     `json:"ratingCount"`
		} `json:"items"`
	}
	er.JSON(t, &explore)
	if len(explore.Items) != 1 || explore.Items[0].RatingAverage != 3.5 || explore.Items[0].RatingCount != 2 {
		t.Fatalf("explore %+v", explore.Items)
	}
	// no user ids or names in a rating
	if raw := string(Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), author.Token, nil).Body); strings.Contains(raw, reader.User.ID) || strings.Contains(raw, second.User.ID) {
		t.Fatalf("a rater leaked: %s", raw)
	}

	// removing, and removing nothing
	dr := Do(t, http.MethodDelete, ratingPath(nv.ID), reader.Token, nil)
	Expect(t, dr, http.StatusOK, "")
	var removed novelRating
	dr.JSON(t, &removed)
	if removed.Count != 1 || removed.Average != 5 || removed.MyRating != 0 || !removed.CanRate {
		t.Fatalf("removed %+v", removed)
	}
	Expect(t, Do(t, http.MethodDelete, ratingPath(nv.ID), reader.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodDelete, ratingPath(nv.ID), "", nil), http.StatusUnauthorized, "")
}

func TestRatingsOnlyListedNovels(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "rtlisted", 11)
	reader := newReaderOf(t, "rtlistedreader", map[string]string{nv.ID: chapters[0].ID})
	rateNovel(t, reader.Token, nv.ID, 5)
	draft := createNovel(t, author.Token, "未上架")
	for _, id := range []string{draft.ID, "ghost"} {
		Expect(t, Do(t, http.MethodPut, ratingPath(id), reader.Token, map[string]int{"stars": 3}), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, http.MethodDelete, ratingPath(id), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	}
	// a disabled author's novel cannot be rated; its ratings come back with it
	admin := AdminToken(t)
	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), reader.Token, map[string]int{"stars": 3}), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, author.User.ID, false), http.StatusOK, "")
	// disabling signed the author out
	author = Login(t, author.User.Username, "password")
	if d := ratedNovel(t, reader.Token, nv.ID); d.Rating.MyRating != 5 || d.Rating.Count != 1 {
		t.Fatalf("after re-enabling %+v", d.Rating)
	}
	// deleting the novel deletes its ratings
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPut, ratingPath(nv.ID), reader.Token, map[string]int{"stars": 3}), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestRatingsBoard(t *testing.T) {
	_, a, aCh := listedStatsNovel(t, "rtboarda", 10)
	_, b, bCh := listedStatsNovel(t, "rtboardb", 10)
	_, c, cCh := listedStatsNovel(t, "rtboardc", 10)
	reads := map[string]string{a.ID: aCh[0].ID, b.ID: bCh[0].ID, c.ID: cCh[0].ID}
	var readers []AuthResponse
	for range 4 {
		readers = append(readers, newReaderOf(t, "rtboardreader", reads))
	}
	// a: 5,4,4 (4.33); b: 5,4,4,4 (4.25); c: 5,5 (too few ratings)
	for i, s := range []int{5, 4, 4} {
		rateNovel(t, readers[i].Token, a.ID, s)
	}
	for i, s := range []int{5, 4, 4, 4} {
		rateNovel(t, readers[i].Token, b.ID, s)
	}
	rateNovel(t, readers[0].Token, c.ID, 5)
	rateNovel(t, readers[1].Token, c.ID, 5)

	entries, total := ratingBoard(t, readers[0].Token)
	ea, eb := ratedEntryOf(entries, a.ID), ratedEntryOf(entries, b.ID)
	if ea == nil || eb == nil || ratedEntryOf(entries, c.ID) != nil || total != len(entries) {
		t.Fatalf("board %+v", entries)
	}
	if ea.RatingAverage != 4.33 || ea.RatingCount != 3 || ea.ReaderCount != 4 || eb.RatingAverage != 4.25 || eb.RatingCount != 4 || ea.Rank >= eb.Rank {
		t.Fatalf("a %+v, b %+v", ea, eb)
	}
	for i := 1; i < len(entries); i++ {
		if entries[i].RatingAverage > entries[i-1].RatingAverage || entries[i].Rank < entries[i-1].Rank {
			t.Fatalf("board out of order %+v", entries)
		}
	}
	// a third rating puts c on top (5.0)
	rateNovel(t, readers[2].Token, c.ID, 5)
	entries, _ = ratingBoard(t, readers[0].Token)
	if ec := ratedEntryOf(entries, c.ID); ec == nil || ec.RatingAverage != 5 || ec.RatingCount != 3 || ec.Rank > ratedEntryOf(entries, a.ID).Rank {
		t.Fatalf("c %+v in %+v", ec, entries)
	}
	// equal average and count share a rank
	rateNovel(t, readers[3].Token, a.ID, 4) // a: 5,4,4,4 like b
	entries, _ = ratingBoard(t, readers[0].Token)
	if ea, eb = ratedEntryOf(entries, a.ID), ratedEntryOf(entries, b.ID); ea.Rank != eb.Rank || ea.RatingAverage != 4.25 {
		t.Fatalf("tie a %+v b %+v", ea, eb)
	}
	// removing a rating can take a novel off the board
	Expect(t, Do(t, http.MethodDelete, ratingPath(c.ID), readers[2].Token, nil), http.StatusOK, "")
	if entries, _ = ratingBoard(t, readers[0].Token); ratedEntryOf(entries, c.ID) != nil {
		t.Fatalf("c still on the board %+v", entries)
	}
	// the readers board is unchanged and carries the rating too
	p, _ := getNovelRanking(t, readers[0].Token, "?board=readers&pageSize=50")
	if p.Board != "readers" || len(p.Items) == 0 {
		t.Fatalf("readers board %+v", p)
	}
	rr := Do(t, http.MethodGet, "/api/rankings/novels?board=readers&pageSize=50", readers[0].Token, nil)
	if !strings.Contains(string(rr.Body), `"ratingAverage"`) || !strings.Contains(string(rr.Body), `"ratingCount"`) {
		t.Fatalf("readers board without rating values: %s", rr.Body)
	}
	for _, q := range []string{"?board=stars", "?board=RATING", "?board=rating&pageSize=51", "?board=rating&page=0"} {
		Expect(t, Do(t, http.MethodGet, "/api/rankings/novels"+q, readers[0].Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
	Expect(t, Do(t, http.MethodGet, "/api/rankings/novels?board=rating", "", nil), http.StatusUnauthorized, "")
}

func TestRatingsBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	_, nv, chapters := listedStatsNovel(t, "rtbackup", 10)
	readerName := UniqueName("rtbackupreader")
	reader := Register(t, readerName, "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	rateNovel(t, reader.Token, nv.ID, 4)

	backup := download(t, admin)
	files := readZip(t, backup)
	raw, ok := files["data/ratings.json"]
	if !ok {
		t.Fatal("backup without data/ratings.json")
	}
	var stored []map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("ratings.json: %v", err)
	}
	found := false
	for _, r := range stored {
		if r["novelId"] == nv.ID && r["userId"] == reader.User.ID && r["stars"] == float64(4) {
			found = true
		}
	}
	if !found {
		t.Fatalf("ratings.json lacks the rating: %s", raw)
	}
	var manifest struct {
		Counts struct {
			Ratings *int `json:"ratings"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.Ratings == nil || *manifest.Counts.Ratings != len(stored) {
		t.Fatalf("manifest counts %s", files["manifest.json"])
	}

	rateNovel(t, reader.Token, nv.ID, 1)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup), http.StatusOK, "")
	reader = Login(t, readerName, "password")
	if d := ratedNovel(t, reader.Token, nv.ID); d.Rating.MyRating != 4 {
		t.Fatalf("restored %+v", d.Rating)
	}

	entries := map[string]string{}
	for name, data := range files {
		entries[name] = string(data)
	}
	for name, mutate := range map[string]func(r map[string]any){
		"six stars":     func(r map[string]any) { r["stars"] = 6 },
		"unknown user":  func(r map[string]any) { r["userId"] = "ghost" },
		"unknown novel": func(r map[string]any) { r["novelId"] = "ghost" },
	} {
		var copied []map[string]any
		_ = json.Unmarshal(raw, &copied)
		mutate(copied[0])
		bad, _ := json.Marshal(copied)
		entries["data/ratings.json"] = string(bad)
		r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", buildZip(t, entries))
		if r.Status != http.StatusBadRequest || r.ErrorCode() != "INVALID_BACKUP" {
			t.Fatalf("%s: %d %s", name, r.Status, r.Body)
		}
	}
	if d := ratedNovel(t, reader.Token, nv.ID); d.Rating.MyRating != 4 {
		t.Fatalf("a refused restore changed the ratings %+v", d.Rating)
	}
}
