// Explore tests: the reader side (探索). Any signed-in member lists the
// novels whose first 10 chapters were published and reads their published
// chapters. scripts/explore.sh runs them on a fresh stack.
package integrationtest

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

func explore(t *testing.T, token, query string) publicNovelPage {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/novels"+query, token, nil)
	Expect(t, r, http.StatusOK, "")
	var page publicNovelPage
	r.JSON(t, &page)
	return page
}

func TestExploreListsOnlyListedNovels(t *testing.T) {
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("reader"), "password")
	author := newAuthor(t, "explorer")
	tag := UniqueName("探")

	listed, listedChapters := novelWithChapters(t, author.Token, tag+" 已上架", 10)
	Expect(t, Do(t, http.MethodPut, "/api/me/novels/"+listed.ID, author.Token, map[string]any{
		"title": tag + " 已上架", "synopsis": "簡介", "genres": []string{"fantasy"}, "tags": []string{}, "status": "serializing",
	}), http.StatusOK, "")
	listNovel(t, author.Token, reviewer.Token, listed.ID, chapterIDs(listedChapters))

	// approved but not published, and only drafts: not listed
	approved, approvedChapters := novelWithChapters(t, author.Token, tag+" 已通過", 10)
	s := mustSubmit(t, author.Token, approved.ID, chapterIDs(approvedChapters))
	Expect(t, decide(t, reviewer.Token, s.ID, approvals(chapterIDs(approvedChapters))...), http.StatusOK, "")
	draft, draftChapters := novelWithChapters(t, author.Token, tag+" 草稿", 10)

	page := explore(t, reader.Token, "?q="+url.QueryEscape(tag))
	if page.Total != 1 || len(page.Items) != 1 || page.Items[0].ID != listed.ID || page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("explore %+v", page)
	}
	item := page.Items[0]
	if item.PublishedChapterCount != 10 || item.PublishedWordCount == 0 || item.AuthorID != author.User.ID || item.AuthorName != "" ||
		len(item.Genres) != 1 || item.Genres[0] != "fantasy" {
		t.Fatalf("item %+v", item)
	}
	// unlisted novels are 404 for readers, even their own author
	for _, id := range []string{approved.ID, draft.ID, "ghost"} {
		Expect(t, Do(t, http.MethodGet, publicNovelPath(id, ""), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, http.MethodGet, publicNovelPath(id, ""), author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
		Expect(t, Do(t, http.MethodGet, publicNovelPath(id, "/cover"), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	}
	Expect(t, Do(t, http.MethodGet, publicNovelPath(draft.ID, "/chapters/"+draftChapters[0].ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, publicNovelPath(approved.ID, "/chapters/"+approvedChapters[0].ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")

	// the author has no public name yet (no pen name, display name = username):
	// the username is never shown and never matches
	if p := explore(t, reader.Token, "?q="+url.QueryEscape(author.User.Username)); p.Total != 0 {
		t.Fatalf("q by username: %+v", p)
	}
	// filters: author name in q (case-insensitive), genre, authorId
	penName := UniqueName("Explorer筆名")
	Expect(t, putProfile(t, author.Token, profileInput(penName)), http.StatusOK, "")
	if p := explore(t, reader.Token, "?q="+url.QueryEscape(strings.ToLower(penName))); p.Total != 1 || p.Items[0].AuthorName != penName {
		t.Fatalf("q by author name: %+v", p)
	}
	if p := explore(t, reader.Token, "?genre=fantasy&authorId="+author.User.ID); p.Total != 1 {
		t.Fatalf("genre + author: %+v", p)
	}
	if p := explore(t, reader.Token, "?genre=wuxia&authorId="+author.User.ID); p.Total != 0 || p.Items == nil {
		t.Fatalf("other genre: %+v", p)
	}
	if p := explore(t, reader.Token, "?authorId="+reader.User.ID); p.Total != 0 {
		t.Fatalf("other author: %+v", p)
	}
	for _, q := range []string{"?page=0", "?pageSize=51", "?pageSize=0", "?page=abc"} {
		Expect(t, Do(t, http.MethodGet, "/api/novels"+q, reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
	// explore needs a login
	Expect(t, Do(t, http.MethodGet, "/api/novels", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")

	// a disabled author's novels disappear for readers
	admin := AdminToken(t)
	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	if p := explore(t, reader.Token, "?q="+url.QueryEscape(tag)); p.Total != 0 {
		t.Fatalf("disabled author still listed: %+v", p)
	}
	Expect(t, Do(t, http.MethodGet, publicNovelPath(listed.ID, ""), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, author.User.ID, false), http.StatusOK, "")
	if p := explore(t, reader.Token, "?q="+url.QueryEscape(tag)); p.Total != 1 {
		t.Fatalf("re-enabled author not listed: %+v", p)
	}
}

func TestExplorePagingAndOrder(t *testing.T) {
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("reader"), "password")
	author := newAuthor(t, "pager")
	tag := UniqueName("頁")
	var ids []string
	for i := range 3 {
		nv, chapters := novelWithChapters(t, author.Token, fmt.Sprintf("%s %d", tag, i), 10)
		listNovel(t, author.Token, reviewer.Token, nv.ID, chapterIDs(chapters))
		ids = append(ids, nv.ID)
	}
	// most recently published first
	p1 := explore(t, reader.Token, "?pageSize=2&q="+url.QueryEscape(tag))
	p2 := explore(t, reader.Token, "?pageSize=2&page=2&q="+url.QueryEscape(tag))
	p3 := explore(t, reader.Token, "?pageSize=2&page=3&q="+url.QueryEscape(tag))
	if p1.Total != 3 || len(p1.Items) != 2 || len(p2.Items) != 1 || len(p3.Items) != 0 || p2.Page != 2 || p2.PageSize != 2 {
		t.Fatalf("pages %+v %+v %+v", p1, p2, p3)
	}
	if p1.Items[0].ID != ids[2] || p1.Items[1].ID != ids[1] || p2.Items[0].ID != ids[0] {
		t.Fatalf("order %s %s %s, want %v", p1.Items[0].ID, p1.Items[1].ID, p2.Items[0].ID, ids)
	}
}

func TestExploreReadingAcrossVolumes(t *testing.T) {
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("reader"), "password")
	author := newAuthor(t, "volumes")
	nv := createNovel(t, author.Token, UniqueName("兩卷"))
	v1 := createVolume(t, author.Token, nv.ID, "上卷")
	empty := createVolume(t, author.Token, nv.ID, "空卷")
	v2 := createVolume(t, author.Token, nv.ID, "下卷")
	var chapters []chapter
	for i := range 6 {
		chapters = append(chapters, createChapter(t, author.Token, nv.ID, v1.ID, fmt.Sprintf("上%d", i+1), "上卷內容"))
	}
	createChapter(t, author.Token, nv.ID, empty.ID, "未發布", "草稿")
	for i := range 5 {
		chapters = append(chapters, createChapter(t, author.Token, nv.ID, v2.ID, fmt.Sprintf("下%d", i+1), "下卷內容"))
	}
	// keep the draft out of the first 10: move it to the end of 下卷, leaving
	// 空卷 without chapters
	m := getManuscript(t, author.Token, nv.ID)
	unpublished := m.Volumes[1].Chapters[0].ID
	Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{"volumes": []map[string]any{
		{"id": v1.ID, "chapterIds": chapterIDs(chapters[:6])},
		{"id": empty.ID, "chapterIds": []string{}},
		{"id": v2.ID, "chapterIds": append(chapterIDs(chapters[6:]), unpublished)},
	}}), http.StatusOK, "")
	first := chapterIDs(chapters[:10])
	listNovel(t, author.Token, reviewer.Token, nv.ID, first)

	r := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var d publicNovelDetail
	r.JSON(t, &d)
	if len(d.Volumes) != 2 || d.Volumes[0].Title != "上卷" || d.Volumes[1].Title != "下卷" || len(d.Volumes[0].Chapters) != 6 || len(d.Volumes[1].Chapters) != 4 {
		t.Fatalf("toc %+v", d.Volumes)
	}
	// prev / next cross the volume boundary
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[5]), reader.Token, nil)
	var c publicChapter
	c = publicChapter{}
	r.JSON(t, &c)
	if c.NextChapterID != first[6] || c.PrevChapterID != first[4] || c.VolumeTitle != "上卷" {
		t.Fatalf("chapter 6 %+v", c)
	}
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[6]), reader.Token, nil)
	c = publicChapter{}
	r.JSON(t, &c)
	if c.PrevChapterID != first[5] || c.VolumeTitle != "下卷" || c.Title != "下1" {
		t.Fatalf("chapter 7 %+v", c)
	}
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[9]), reader.Token, nil)
	c = publicChapter{}
	r.JSON(t, &c)
	if c.NextChapterID != "" {
		t.Fatalf("last published chapter %+v", c)
	}
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+unpublished), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/ghost"), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")

	// the cover of a listed novel is public
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/cover"), reader.Token, nil), http.StatusNotFound, "COVER_NOT_FOUND")
	img := pngImage(t, 20, 30, false)
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "cover.png", img), http.StatusOK, "")
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/cover"), reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	if r.Header.Get("Content-Type") != "image/png" || len(r.Body) != len(img) {
		t.Fatalf("cover %v %d bytes", r.Header, len(r.Body))
	}
	if p := explore(t, reader.Token, "?authorId="+author.User.ID); p.Total != 1 || !p.Items[0].HasCover {
		t.Fatalf("explore after cover %+v", p)
	}
}
