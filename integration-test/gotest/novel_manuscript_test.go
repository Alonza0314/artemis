// Novel manuscript tests: the 正文 in volumes (卷) and chapters (章). They
// belong to the `novel` area, so scripts/novel.sh runs them too.
package integrationtest

import (
	"encoding/json"
	"net/http"
	"strings"
	"sync"
	"testing"
)

type volume struct {
	ID        string `json:"id"`
	NovelID   string `json:"novelId"`
	Title     string `json:"title"`
	AIPending bool   `json:"aiPending"`
}

type chapter struct {
	ID        string `json:"id"`
	NovelID   string `json:"novelId"`
	VolumeID  string `json:"volumeId"`
	Title     string `json:"title"`
	Content   string `json:"content"`
	Status    string `json:"status"`
	WordCount int    `json:"wordCount"`
	Version   int    `json:"version"`
	AIPending bool   `json:"aiPending"`
	CreatedAt string `json:"createdAt"`
	UpdatedAt string `json:"updatedAt"`
	// review workflow (see novel_publish_test.go)
	Review                *chapterReview `json:"review"`
	PublishedAt           string         `json:"publishedAt"`
	HasUnpublishedChanges bool           `json:"hasUnpublishedChanges"`
}

type manuscriptVolume struct {
	volume
	Chapters  []chapter `json:"chapters"`
	WordCount int       `json:"wordCount"`
}

type manuscript struct {
	NovelID      string             `json:"novelId"`
	Volumes      []manuscriptVolume `json:"volumes"`
	ChapterCount int                `json:"chapterCount"`
	WordCount    int                `json:"wordCount"`
}

func novelPath(novelID, rest string) string { return "/api/me/novels/" + novelID + rest }

func createVolume(t *testing.T, token, novelID, title string) volume {
	t.Helper()
	r := Do(t, http.MethodPost, novelPath(novelID, "/volumes"), token, map[string]string{"title": title})
	Expect(t, r, http.StatusCreated, "")
	var v volume
	r.JSON(t, &v)
	return v
}

func createChapter(t *testing.T, token, novelID, volumeID, title, content string) chapter {
	t.Helper()
	r := Do(t, http.MethodPost, novelPath(novelID, "/chapters"), token, map[string]string{"volumeId": volumeID, "title": title, "content": content})
	Expect(t, r, http.StatusCreated, "")
	var c chapter
	r.JSON(t, &c)
	return c
}

func saveChapter(t *testing.T, token string, c chapter, title, content string) *Response {
	t.Helper()
	return Do(t, http.MethodPut, novelPath(c.NovelID, "/chapters/"+c.ID), token, map[string]any{
		"version": c.Version, "title": title, "content": content,
	})
}

func getManuscript(t *testing.T, token, novelID string) manuscript {
	t.Helper()
	r := Do(t, http.MethodGet, novelPath(novelID, "/manuscript"), token, nil)
	Expect(t, r, http.StatusOK, "")
	var m manuscript
	r.JSON(t, &m)
	return m
}

// toc is the manuscript as "volume:chapter,chapter|volume:..." titles.
func toc(m manuscript) string {
	parts := []string{}
	for _, v := range m.Volumes {
		titles := []string{}
		for _, c := range v.Chapters {
			titles = append(titles, c.Title)
		}
		parts = append(parts, v.Title+":"+strings.Join(titles, ","))
	}
	return strings.Join(parts, "|")
}

func orderOf(m manuscript) []map[string]any {
	out := []map[string]any{}
	for _, v := range m.Volumes {
		ids := []string{}
		for _, c := range v.Chapters {
			ids = append(ids, c.ID)
		}
		out = append(out, map[string]any{"id": v.ID, "chapterIds": ids})
	}
	return out
}

func TestNovelManuscriptVolumesAndChapters(t *testing.T) {
	author := newAuthor(t, "writer")
	nv := createNovel(t, author.Token, "manuscript")
	if m := getManuscript(t, author.Token, nv.ID); len(m.Volumes) != 0 || m.ChapterCount != 0 || m.WordCount != 0 || m.Volumes == nil {
		t.Fatalf("new manuscript %+v", m)
	}

	v1 := createVolume(t, author.Token, nv.ID, "  第一卷 月夜  ")
	if v1.Title != "第一卷 月夜" || v1.NovelID != nv.ID {
		t.Fatalf("volume %+v", v1)
	}
	v2 := createVolume(t, author.Token, nv.ID, "")
	content := "　　林月推開書閣的門。\n\n　　月光灑落 in the hall."
	c1 := createChapter(t, author.Token, nv.ID, v1.ID, "第一章 滿月", content)
	if c1.Content != content || c1.Version != 1 || c1.Status != "draft" || c1.VolumeID != v1.ID {
		t.Fatalf("chapter %+v", c1)
	}
	// word count: characters without whitespace (full-width spaces are whitespace too)
	want := len([]rune(strings.Join(strings.Fields(strings.ReplaceAll(content, "　", " ")), "")))
	if c1.WordCount != want {
		t.Fatalf("wordCount %d, want %d", c1.WordCount, want)
	}
	c2 := createChapter(t, author.Token, nv.ID, v1.ID, "第二章", "")
	c3 := createChapter(t, author.Token, nv.ID, v2.ID, "", "abc")

	m := getManuscript(t, author.Token, nv.ID)
	if got := toc(m); got != "第一卷 月夜:第一章 滿月,第二章|:" {
		t.Fatalf("toc %q", got)
	}
	if m.ChapterCount != 3 || m.WordCount != want+3 || m.Volumes[0].WordCount != want {
		t.Fatalf("totals %+v", m)
	}
	if strings.Contains(string(mustJSON(t, m)), "林月推開") {
		t.Fatal("the manuscript must not include chapter content")
	}
	if got := getNovel(t, author.Token, nv.ID); got.ChapterCount != 3 || got.WordCount != want+3 {
		t.Fatalf("novel counts %d chapters, %d words", got.ChapterCount, got.WordCount)
	}

	// save: version, content kept exactly; a sent status is ignored (only
	// the review workflow changes it)
	r := Do(t, http.MethodPut, novelPath(c2.NovelID, "/chapters/"+c2.ID), author.Token, map[string]any{
		"version": c2.Version, "title": "第二章 遇見白狐", "content": "白狐說話了。", "status": "published",
	})
	Expect(t, r, http.StatusOK, "")
	var saved chapter
	r.JSON(t, &saved)
	if saved.Version != 2 || saved.Status != "draft" || saved.WordCount != 6 {
		t.Fatalf("saved %+v", saved)
	}
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c2.ID), author.Token, nil)
	Expect(t, r, http.StatusOK, "")

	// rename and delete volumes
	r = Do(t, http.MethodPut, novelPath(nv.ID, "/volumes/"+v2.ID), author.Token, map[string]string{"title": "第二卷"})
	Expect(t, r, http.StatusOK, "")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/volumes/"+v2.ID), author.Token, nil), http.StatusConflict, "VOLUME_NOT_EMPTY")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+c3.ID), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c3.ID), author.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/volumes/"+v2.ID), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/volumes/"+v2.ID), author.Token, map[string]string{"title": "x"}), http.StatusNotFound, "VOLUME_NOT_FOUND")
	if got := toc(getManuscript(t, author.Token, nv.ID)); got != "第一卷 月夜:第一章 滿月,第二章 遇見白狐" {
		t.Fatalf("toc after deletes %q", got)
	}
	_ = c1
}

func mustJSON(t *testing.T, v any) []byte {
	t.Helper()
	b, err := json.Marshal(v)
	if err != nil {
		t.Fatal(err)
	}
	return b
}

func TestNovelManuscriptReorder(t *testing.T) {
	author := newAuthor(t, "reorderer")
	nv := createNovel(t, author.Token, "reorder")
	a := createVolume(t, author.Token, nv.ID, "A")
	b := createVolume(t, author.Token, nv.ID, "B")
	a1 := createChapter(t, author.Token, nv.ID, a.ID, "a1", "")
	a2 := createChapter(t, author.Token, nv.ID, a.ID, "a2", "")
	b1 := createChapter(t, author.Token, nv.ID, b.ID, "b1", "")

	// swap the volumes, move a2 to the front of B
	r := Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{"volumes": []map[string]any{
		{"id": b.ID, "chapterIds": []string{a2.ID, b1.ID}},
		{"id": a.ID, "chapterIds": []string{a1.ID}},
	}})
	Expect(t, r, http.StatusOK, "")
	var m manuscript
	r.JSON(t, &m)
	if got := toc(m); got != "B:a2,b1|A:a1" {
		t.Fatalf("toc %q", got)
	}
	if m.Volumes[0].Chapters[0].VolumeID != b.ID {
		t.Fatal("moved chapter keeps its old volumeId")
	}
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+a2.ID), author.Token, nil)
	var moved chapter
	r.JSON(t, &moved)
	if moved.VolumeID != b.ID {
		t.Fatalf("moved chapter %+v", moved)
	}
	// a new chapter goes at the end of its volume
	createChapter(t, author.Token, nv.ID, a.ID, "a3", "")
	if got := toc(getManuscript(t, author.Token, nv.ID)); got != "B:a2,b1|A:a1,a3" {
		t.Fatalf("toc %q", got)
	}

	cur := orderOf(getManuscript(t, author.Token, nv.ID))
	for name, order := range map[string][]map[string]any{
		"missing chapter":   {{"id": b.ID, "chapterIds": []string{a2.ID}}, {"id": a.ID, "chapterIds": []string{a1.ID}}},
		"missing volume":    {{"id": b.ID, "chapterIds": []string{a2.ID, b1.ID, a1.ID}}},
		"duplicate chapter": {{"id": b.ID, "chapterIds": []string{a2.ID, b1.ID, a1.ID}}, {"id": a.ID, "chapterIds": []string{a1.ID}}},
		"unknown chapter":   append(cur, map[string]any{"id": "nope", "chapterIds": []string{}}),
	} {
		t.Run(name, func(t *testing.T) {
			Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{"volumes": order}), http.StatusConflict, "MANUSCRIPT_ORDER_MISMATCH")
		})
	}
	Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{}), http.StatusBadRequest, "INVALID_REQUEST")
	if got := toc(getManuscript(t, author.Token, nv.ID)); got != "B:a2,b1|A:a1,a3" {
		t.Fatalf("refused orders changed the toc: %q", got)
	}
}

func TestNovelManuscriptValidationAndConflicts(t *testing.T) {
	author := newAuthor(t, "chapterval")
	nv := createNovel(t, author.Token, "validation")
	other := newAuthor(t, "chaptervalother")
	theirs := createVolume(t, other.Token, createNovel(t, other.Token, "theirs").ID, "theirs")
	v := createVolume(t, author.Token, nv.ID, "v")
	c := createChapter(t, author.Token, nv.ID, v.ID, "c", "")

	check := func(t *testing.T, r *Response, code, field string) {
		t.Helper()
		Expect(t, r, http.StatusBadRequest, code)
		var e struct {
			Field string `json:"field"`
		}
		r.JSON(t, &e)
		if e.Field != field {
			t.Fatalf("field %q, want %q", e.Field, field)
		}
	}
	check(t, Do(t, http.MethodPost, novelPath(nv.ID, "/volumes"), author.Token, map[string]string{"title": strings.Repeat("卷", 101)}), "INVALID_VOLUME", "title")
	check(t, Do(t, http.MethodPost, novelPath(nv.ID, "/chapters"), author.Token, map[string]string{"volumeId": v.ID, "title": strings.Repeat("章", 101)}), "INVALID_CHAPTER", "title")
	check(t, Do(t, http.MethodPost, novelPath(nv.ID, "/chapters"), author.Token, map[string]string{"volumeId": theirs.ID, "title": "x"}), "INVALID_CHAPTER", "volumeId")
	check(t, Do(t, http.MethodPost, novelPath(nv.ID, "/chapters"), author.Token, map[string]string{"volumeId": v.ID, "title": "x", "content": strings.Repeat("字", 100001)}), "INVALID_CHAPTER", "content")
	// exactly at the limits is fine
	Expect(t, saveChapter(t, author.Token, c, strings.Repeat("章", 100), strings.Repeat("字", 100000)), http.StatusOK, "")

	// stale version: refused before validation, nothing changes
	Expect(t, saveChapter(t, author.Token, c, strings.Repeat("章", 101), ""), http.StatusConflict, "CHAPTER_CONFLICT")
	r := Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil)
	var cur chapter
	r.JSON(t, &cur)
	if cur.Version != 2 || cur.WordCount != 100000 {
		t.Fatalf("chapter after conflict %+v", cur)
	}

	// concurrent saves of one version: exactly one wins
	results := make([]*Response, 4)
	var wg sync.WaitGroup
	for i := range results {
		wg.Go(func() { results[i] = saveChapter(t, author.Token, cur, "race", "race") })
	}
	wg.Wait()
	ok := 0
	for _, r := range results {
		if r.Status == http.StatusOK {
			ok++
		} else if r.Status != http.StatusConflict || r.ErrorCode() != "CHAPTER_CONFLICT" {
			t.Fatalf("unexpected %d %s", r.Status, r.Body)
		}
	}
	if ok != 1 {
		t.Fatalf("%d concurrent saves succeeded, want 1", ok)
	}
}

func TestNovelManuscriptIsPrivateAndGoesWithTheNovel(t *testing.T) {
	owner := newAuthor(t, "msowner")
	other := newAuthor(t, "msother")
	reader := Register(t, UniqueName("msreader"), "password")
	nv := createNovel(t, owner.Token, "private manuscript")
	v := createVolume(t, owner.Token, nv.ID, "v")
	c := createChapter(t, owner.Token, nv.ID, v.ID, "c", "secret")

	for _, req := range []struct {
		method, path string
		body         any
	}{
		{http.MethodGet, novelPath(nv.ID, "/manuscript"), nil},
		{http.MethodPut, novelPath(nv.ID, "/manuscript/order"), map[string]any{"volumes": []any{}}},
		{http.MethodPost, novelPath(nv.ID, "/volumes"), map[string]string{"title": "x"}},
		{http.MethodPut, novelPath(nv.ID, "/volumes/"+v.ID), map[string]string{"title": "x"}},
		{http.MethodDelete, novelPath(nv.ID, "/volumes/"+v.ID), nil},
		{http.MethodPost, novelPath(nv.ID, "/chapters"), map[string]string{"volumeId": v.ID, "title": "x"}},
		{http.MethodGet, novelPath(nv.ID, "/chapters/"+c.ID), nil},
		{http.MethodPut, novelPath(nv.ID, "/chapters/"+c.ID), map[string]any{"version": 1, "title": "x", "content": "x", "status": "draft"}},
		{http.MethodDelete, novelPath(nv.ID, "/chapters/"+c.ID), nil},
	} {
		Expect(t, Do(t, req.method, req.path, other.Token, req.body), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, req.method, req.path, reader.Token, req.body), http.StatusForbidden, "NOT_AUTHOR")
	}
	if got := toc(getManuscript(t, owner.Token, nv.ID)); got != "v:c" {
		t.Fatalf("others changed the manuscript: %q", got)
	}

	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, owner.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c.ID), owner.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelManuscriptHistory(t *testing.T) {
	author := newAuthor(t, "mshistory")
	nv := createNovel(t, author.Token, "history")
	v := createVolume(t, author.Token, nv.ID, "第一卷")
	c := createChapter(t, author.Token, nv.ID, v.ID, "第一章", "原稿")
	r := saveChapter(t, author.Token, c, "第一章", "改壞了")
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)

	page := listRevisions(t, author.Token, nv.ID, "")
	findRevision(t, page, "volume", v.ID, "create")
	findRevision(t, page, "chapter", c.ID, "create")
	upd := findRevision(t, page, "chapter", c.ID, "update")
	full := getRevision(t, author.Token, nv.ID, upd.ID)
	var before chapter
	if err := json.Unmarshal(full.Before, &before); err != nil || before.Content != "原稿" {
		t.Fatalf("chapter revision before %s", full.Before)
	}
	Expect(t, restoreRevision(t, author.Token, nv.ID, upd.ID), http.StatusOK, "")
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil)
	var back chapter
	r.JSON(t, &back)
	if back.Content != "原稿" {
		t.Fatalf("restored chapter %+v", back)
	}

	// a deleted chapter comes back with its id, in its volume
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil), http.StatusNoContent, "")
	del := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "chapter", c.ID, "delete")
	Expect(t, restoreRevision(t, author.Token, nv.ID, del.ID), http.StatusOK, "")
	if got := toc(getManuscript(t, author.Token, nv.ID)); got != "第一卷:第一章" {
		t.Fatalf("toc after restoring the deleted chapter %q", got)
	}

	// reordering is recorded and can be undone
	c2 := createChapter(t, author.Token, nv.ID, v.ID, "第二章", "")
	Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{"volumes": []map[string]any{
		{"id": v.ID, "chapterIds": []string{c2.ID, c.ID}},
	}}), http.StatusOK, "")
	order := findRevision(t, listRevisions(t, author.Token, nv.ID, ""), "manuscript", nv.ID, "update")
	Expect(t, restoreRevision(t, author.Token, nv.ID, order.ID), http.StatusOK, "")
	if got := toc(getManuscript(t, author.Token, nv.ID)); got != "第一卷:第一章,第二章" {
		t.Fatalf("toc after undoing the reorder %q", got)
	}
}

func TestNovelManuscriptIsBackedUp(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "msbackup")
	nv := createNovel(t, author.Token, "backed up manuscript")
	v := createVolume(t, author.Token, nv.ID, "卷")
	c := createChapter(t, author.Token, nv.ID, v.ID, "章", "留下來的內文")

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil), http.StatusNoContent, "")

	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts map[string]int `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts["volumes"] < 1 || resp.Counts["chapters"] < 1 {
		t.Fatalf("restore counts %v", resp.Counts)
	}
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got chapter
	r.JSON(t, &got)
	if got.Content != "留下來的內文" {
		t.Fatalf("restored chapter %+v", got)
	}
}
