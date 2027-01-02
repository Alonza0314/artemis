package internal

import (
	"backend/model"
	"encoding/json"
	"fmt"
	"net/http"
	"testing"
)

func ratingPath(novelID string) string { return publicNovelPath(novelID) + "/rating" }

func rate(t *testing.T, b *backend, token, novelID string, stars int) model.NovelRating {
	t.Helper()
	w := doRequest(t, b, http.MethodPut, ratingPath(novelID), token, model.RequestRating{Stars: stars})
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.NovelRating](t, w)
}

func novelRanking(t *testing.T, b *backend, token, board string) model.NovelRankingPage {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/rankings/novels?board="+board, token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.NovelRankingPage](t, w)
}

func TestRatings(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "rwriter")
	reviewer := newReviewer(t, b, "rrev")
	novel, chapters := listedNovel(t, b, author, reviewer, 10)
	reader := register(t, b, "rreader", "password")

	detail := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil))
	if r := detail.Rating; r.Count != 0 || r.Average != 0 || len(r.Stars) != 5 || r.MyRating != 0 || r.CanRate {
		t.Fatalf("before reading: %+v", r)
	}
	// reading first
	expectStatus(t, doRequest(t, b, http.MethodPut, ratingPath(novel.ID), reader.Token, model.RequestRating{Stars: 5}), http.StatusForbidden, model.ErrCodeRatingNeedsReading)
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	detail = decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil))
	if !detail.Rating.CanRate {
		t.Fatalf("after reading: %+v", detail.Rating)
	}
	for _, stars := range []int{0, 6} {
		expectStatus(t, doRequest(t, b, http.MethodPut, ratingPath(novel.ID), reader.Token, model.RequestRating{Stars: stars}), http.StatusBadRequest, model.ErrCodeInvalidRating)
	}
	r := rate(t, b, reader.Token, novel.ID, 4)
	if r.Count != 1 || r.Average != 4 || r.MyRating != 4 || r.Stars[3] != 1 || !r.CanRate {
		t.Fatalf("rated: %+v", r)
	}
	r = rate(t, b, reader.Token, novel.ID, 3)
	if r.Count != 1 || r.Average != 3 || r.MyRating != 3 || r.Stars[3] != 0 || r.Stars[2] != 1 {
		t.Fatalf("changed: %+v", r)
	}
	// the author sees it but cannot rate
	detail = decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), author.Token, nil))
	if detail.Rating.CanRate || detail.Rating.MyRating != 0 || detail.RatingCount != 1 || detail.RatingAverage != 3 {
		t.Fatalf("author's view: %+v", detail)
	}
	expectStatus(t, doRequest(t, b, http.MethodPut, ratingPath(novel.ID), author.Token, model.RequestRating{Stars: 5}), http.StatusForbidden, model.ErrCodeCannotRateOwnNovel)
	expectStatus(t, doRequest(t, b, http.MethodPut, ratingPath("ghost"), reader.Token, model.RequestRating{Stars: 5}), http.StatusNotFound, model.ErrCodeNovelNotFound)
	// explore cards carry the average
	page := decode[model.PublicNovelPage](t, doRequest(t, b, http.MethodGet, "/api/novels", reader.Token, nil))
	if len(page.Items) != 1 || page.Items[0].RatingAverage != 3 || page.Items[0].RatingCount != 1 {
		t.Fatalf("explore: %+v", page.Items)
	}
	// removing
	w := doRequest(t, b, http.MethodDelete, ratingPath(novel.ID), reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if r := decode[model.NovelRating](t, w); r.Count != 0 || r.MyRating != 0 {
		t.Fatalf("removed: %+v", r)
	}
	expectStatus(t, doRequest(t, b, http.MethodDelete, ratingPath(novel.ID), reader.Token, nil), http.StatusOK, "")
}

func TestRatingRanking(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "rkwriter")
	reviewer := newReviewer(t, b, "rkrev")
	a, aCh := listedNovel(t, b, author, reviewer, 10)
	c, cCh := listedNovel(t, b, author, reviewer, 10)
	d, dCh := listedNovel(t, b, author, reviewer, 10)
	var readers []model.AuthResponse
	for i := range 4 {
		r := register(t, b, fmt.Sprintf("rk%d", i), "password")
		for _, x := range []struct{ n, ch string }{{a.ID, aCh[0].ID}, {c.ID, cCh[0].ID}, {d.ID, dCh[0].ID}} {
			expectStatus(t, doRequest(t, b, http.MethodPost, readPath(x.n, x.ch), r.Token, nil), http.StatusNoContent, "")
		}
		readers = append(readers, r)
	}
	// a: 5,4,4 (4.33, 3 ratings); c: 5,4,4,4 (4.25); d: 5,5 (too few)
	for i, s := range []int{5, 4, 4} {
		rate(t, b, readers[i].Token, a.ID, s)
	}
	for i, s := range []int{5, 4, 4, 4} {
		rate(t, b, readers[i].Token, c.ID, s)
	}
	rate(t, b, readers[0].Token, d.ID, 5)
	rate(t, b, readers[1].Token, d.ID, 5)
	got := novelRanking(t, b, readers[0].Token, "rating")
	if got.Board != model.NovelRankingBoardRating || got.Total != 2 || got.Items[0].NovelID != a.ID || got.Items[0].RatingAverage != 4.33 ||
		got.Items[0].RatingCount != 3 || got.Items[1].NovelID != c.ID || got.Items[1].Rank != 2 || got.Items[1].RatingAverage != 4.25 {
		t.Fatalf("rating board: %+v", got)
	}
	// equal averages: more ratings first, a shared rank only when both are equal
	rate(t, b, readers[3].Token, a.ID, 4) // a: 5,4,4,4 like c
	got = novelRanking(t, b, readers[0].Token, "rating")
	if got.Items[0].Rank != 1 || got.Items[1].Rank != 1 || got.Items[0].NovelID != a.ID {
		t.Fatalf("tie: %+v", got)
	}
	rate(t, b, readers[2].Token, d.ID, 5)
	if got = novelRanking(t, b, readers[0].Token, "rating"); got.Total != 3 || got.Items[0].NovelID != d.ID || got.Items[0].RatingAverage != 5 {
		t.Fatalf("with d: %+v", got)
	}
	// the readers board still works and carries the rating too
	if rd := novelRanking(t, b, readers[0].Token, "readers"); rd.Total != 3 || rd.Items[0].ReaderCount != 4 || rd.Items[0].RatingCount == 0 {
		t.Fatalf("readers board: %+v", rd)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/rankings/novels?board=stars", readers[0].Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
}

func TestBackupRatingsRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "rbwriter")
	reviewer := newReviewer(t, b, "rbrev")
	reader := register(t, b, "rbreader", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 10)
	expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	rate(t, b, reader.Token, novel.ID, 4)

	data := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, data)
	var manifest struct {
		Counts struct {
			Ratings *int `json:"ratings"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.Ratings == nil || *manifest.Counts.Ratings != 1 {
		t.Fatalf("manifest %s", files["manifest.json"])
	}
	rate(t, b, reader.Token, novel.ID, 1)
	expectStatus(t, restoreBackup(t, b, admin.Token, data), http.StatusOK, "")
	reader = login(t, b, "rbreader", "password")
	detail := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil))
	if detail.Rating.MyRating != 4 || detail.Rating.Count != 1 {
		t.Fatalf("restored: %+v", detail.Rating)
	}

	tampered := func(body string, count int) []byte {
		m := map[string]any{}
		_ = json.Unmarshal(files["manifest.json"], &m)
		m["counts"].(map[string]any)["ratings"] = count
		mb, _ := json.Marshal(m)
		var entries []zipEntry
		for n, d := range files {
			switch n {
			case "data/ratings.json":
				d = []byte(body)
			case "manifest.json":
				d = mb
			}
			entries = append(entries, zipEntry{n, d})
		}
		return makeZip(t, entries...)
	}
	var ratings []map[string]any
	_ = json.Unmarshal(files["data/ratings.json"], &ratings)
	with := func(k string, v any) string {
		c := map[string]any{}
		for key, val := range ratings[0] {
			c[key] = val
		}
		c[k] = v
		out, _ := json.Marshal([]any{c})
		return string(out)
	}
	dup, _ := json.Marshal([]any{ratings[0], ratings[0]})
	for name, tc := range map[string]struct {
		body  string
		count int
	}{
		"six stars":     {with("stars", 6), 1},
		"unknown user":  {with("userId", "ghost"), 1},
		"unknown novel": {with("novelId", "ghost"), 1},
		"duplicate":     {string(dup), 2},
		"count":         {string(files["data/ratings.json"]), 2},
	} {
		w := restoreBackup(t, b, admin.Token, tampered(tc.body, tc.count))
		expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidBackup)
		_ = name
	}
}
