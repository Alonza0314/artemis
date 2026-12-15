package internal

import (
	"backend/model"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func myLevels(t *testing.T, b *backend, token string) model.UserLevels {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/me/levels", token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.UserLevels](t, w)
}

func TestLevelsEarnedThroughTheWorkflow(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "lvwriter")
	reviewer := newReviewer(t, b, "lvrev")
	reader := register(t, b, "lvreader", "password")

	novel := createNovel(t, b, author.Token, "月光")
	v := createVolume(t, b, author.Token, novel.ID, "卷一")
	chapters := make([]model.Chapter, 10)
	for i := range chapters {
		chapters[i] = createChapter(t, b, author.Token, novel.ID, v.ID, fmt.Sprintf("第%d章", i+1), strings.Repeat("月", 200))
	}
	// writing today is a writing day: 20
	if l := myLevels(t, b, author.Token); l.Author == nil || l.Author.Points != 20 || l.Reader.Points != 0 {
		t.Fatalf("after writing %+v", l)
	}
	if l := myLevels(t, b, reader.Token); l.Author != nil || l.Reader.Points != 0 || l.Reader.Headline != (model.LevelHeadline{Tier: model.LevelTierNewMoon}) {
		t.Fatalf("new reader %+v", l)
	}

	// approve 10 x 50, publish 10 x 200/10, listed 500
	first := ids(chapters)
	sub := submit(t, b, author.Token, novel.ID, first)
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, approveAll(first)), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": first}), http.StatusOK, "")
	l := myLevels(t, b, author.Token)
	if l.Author.Points != 20+500+200+500 || l.Author.Moons != 12 || l.Author.Tiers != (model.LevelTiers{NewMoon: 2, LastQuarter: 1}) {
		t.Fatalf("after publishing %+v", l.Author)
	}
	if l.Author.Headline != (model.LevelHeadline{Tier: model.LevelTierLastQuarter, Count: 1}) || l.Author.Progress != (model.LevelProgress{Points: 20, PerMoon: 100}) {
		t.Fatalf("headline / progress %+v %+v", l.Author.Headline, l.Author.Progress)
	}
	if len(l.Author.Recent) == 0 || l.Author.Recent[0].Ref == nil {
		t.Fatalf("recent %+v", l.Author.Recent)
	}

	// a first read: 200/20 + a reading day for the reader, a new reader for the author
	for range 2 {
		expectStatus(t, doRequest(t, b, http.MethodPost, readPath(novel.ID, chapters[0].ID), reader.Token, nil), http.StatusNoContent, "")
	}
	if l := myLevels(t, b, reader.Token); l.Reader.Points != 10+20 || l.Author != nil {
		t.Fatalf("reader after reading %+v", l)
	}
	if l := myLevels(t, b, author.Token); l.Author.Points != 1220+30 {
		t.Fatalf("author after a reader %+v", l.Author)
	}

	// the public novel carries the author's level
	w := doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if d := decode[model.PublicNovelDetail](t, w); d.AuthorLevel.Points != 1250 {
		t.Fatalf("public novel level %+v", d.AuthorLevel)
	}

	// a longer republish adds only the growth; approval is not counted again
	c := getChapter(t, b, author.Token, novel.ID, chapters[0].ID)
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, c.ID, c.Version, c.Title, strings.Repeat("月", 300), "draft"), http.StatusOK, "")
	sub = submit(t, b, author.Token, novel.ID, []string{c.ID})
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, approveAll([]string{c.ID})), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": []string{c.ID}}), http.StatusOK, "")
	if l := myLevels(t, b, author.Token); l.Author.Points != 1250+10 {
		t.Fatalf("after republishing %+v", l.Author)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me/levels", "", nil), http.StatusUnauthorized, "")
}
