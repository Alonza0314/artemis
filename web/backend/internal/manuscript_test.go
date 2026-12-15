package internal

import (
	sysctx "backend/internal/context"
	"backend/internal/processor"
	"backend/model"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func coverPath(novelID string) string          { return novelPath(novelID) + "/cover" }
func manuscriptPath(novelID string) string     { return novelPath(novelID) + "/manuscript" }
func orderPath(novelID string) string          { return manuscriptPath(novelID) + "/order" }
func volumesPath(novelID string) string        { return novelPath(novelID) + "/volumes" }
func volumePath(novelID, id string) string     { return volumesPath(novelID) + "/" + id }
func chaptersPath(novelID string) string       { return novelPath(novelID) + "/chapters" }
func chapterPath(novelID, id string) string    { return chaptersPath(novelID) + "/" + id }
func revisionPath(novelID, id string) string   { return revisionsPath(novelID) + "/" + id }
func restorePath(novelID, revID string) string { return revisionPath(novelID, revID) + "/restore" }

// a 1x1 lossless WebP
var tinyWebP = []byte("RIFF\x1a\x00\x00\x00WEBPVP8L\x0d\x00\x00\x00\x2f\x00\x00\x00\x10\x07\x10\x11\x11\x88\x88\xfe\x07\x00")

func pngBytes(t *testing.T, w, h int) []byte {
	t.Helper()
	img := image.NewRGBA(image.Rect(0, 0, w, h))
	img.Set(0, 0, color.RGBA{R: 27, G: 163, B: 150, A: 255})
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func jpegBytes(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, image.NewRGBA(image.Rect(0, 0, 4, 3)), nil); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func uploadCover(t *testing.T, b *backend, token, novelID, field string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile(field, "cover.png")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPut, coverPath(novelID), &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func getCover(b *backend, token, novelID, ifNoneMatch string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, coverPath(novelID), nil)
	req.Header.Set("Authorization", "Bearer "+token)
	if ifNoneMatch != "" {
		req.Header.Set("If-None-Match", ifNoneMatch)
	}
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func createVolume(t *testing.T, b *backend, token, novelID, title string) model.Volume {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, volumesPath(novelID), token, map[string]string{"title": title})
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Volume](t, w)
}

func createChapter(t *testing.T, b *backend, token, novelID, volumeID, title, content string) model.Chapter {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, chaptersPath(novelID), token, map[string]string{"volumeId": volumeID, "title": title, "content": content})
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Chapter](t, w)
}

func getChapter(t *testing.T, b *backend, token, novelID, id string) model.Chapter {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, chapterPath(novelID, id), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.Chapter](t, w)
}

func putChapter(t *testing.T, b *backend, token, novelID, id string, version int, title, content, status string) *httptest.ResponseRecorder {
	t.Helper()
	return doRequest(t, b, http.MethodPut, chapterPath(novelID, id), token, map[string]any{
		"version": version, "title": title, "content": content, "status": status,
	})
}

func getManuscript(t *testing.T, b *backend, token, novelID string) model.Manuscript {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, manuscriptPath(novelID), token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.Manuscript](t, w)
}

// tocOf renders a manuscript as "volume:chapter,chapter|volume:..."
func tocOf(m model.Manuscript) string {
	parts := make([]string, len(m.Volumes))
	for i, v := range m.Volumes {
		titles := make([]string, len(v.Chapters))
		for j, c := range v.Chapters {
			titles[j] = c.Title
		}
		parts[i] = v.Title + ":" + strings.Join(titles, ",")
	}
	return strings.Join(parts, "|")
}

func orderOf(m model.Manuscript) map[string]any {
	vols := []map[string]any{}
	for _, v := range m.Volumes {
		ids := []string{}
		for _, c := range v.Chapters {
			ids = append(ids, c.ID)
		}
		vols = append(vols, map[string]any{"id": v.ID, "chapterIds": ids})
	}
	return map[string]any{"volumes": vols}
}

// aiActor returns an AI actor of the author (through a new token).
func aiActor(t *testing.T, b *backend, userID string) processor.Actor {
	t.Helper()
	created, errDetail := b.Processor.CreateMyAiToken(userID, &model.RequestCreateAiToken{Name: "agent", AllNovels: true})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	_, tok, errDetail := b.Processor.AuthenticateAiToken(created.Secret)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	return processor.AIActor(tok)
}

func TestManuscriptRoutesRequireAuthorAndOwnership(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	bob := newAuthorUser(t, b, "bob")
	n := createNovel(t, b, author.Token, "Mine")
	v := createVolume(t, b, author.Token, n.ID, "v")
	c := createChapter(t, b, author.Token, n.ID, v.ID, "c", "text")
	expectStatus(t, uploadCover(t, b, author.Token, n.ID, "file", pngBytes(t, 2, 2)), http.StatusOK, "")
	before := getNovel(t, b, author.Token, n.ID)

	for _, id := range []string{n.ID, "missing"} {
		requests := []struct {
			method, path string
			body         any
		}{
			{http.MethodGet, coverPath(id), nil},
			{http.MethodDelete, coverPath(id), nil},
			{http.MethodGet, manuscriptPath(id), nil},
			{http.MethodPut, orderPath(id), map[string]any{"volumes": []any{}}},
			{http.MethodPost, volumesPath(id), map[string]string{"title": "x"}},
			// an invalid body still answers 404, not 400
			{http.MethodPost, volumesPath(id), map[string]string{"title": strings.Repeat("x", 101)}},
			{http.MethodPut, volumePath(id, v.ID), map[string]string{"title": "x"}},
			{http.MethodDelete, volumePath(id, v.ID), nil},
			{http.MethodPost, chaptersPath(id), map[string]string{"volumeId": v.ID, "title": "x"}},
			{http.MethodGet, chapterPath(id, c.ID), nil},
			// a stale version still answers 404, not 409
			{http.MethodPut, chapterPath(id, c.ID), map[string]any{"version": 9, "title": "x", "content": "", "status": "draft"}},
			{http.MethodDelete, chapterPath(id, c.ID), nil},
		}
		for _, r := range requests {
			if id == n.ID {
				expectStatus(t, doRequest(t, b, r.method, r.path, "", r.body), http.StatusUnauthorized, model.ErrCodeUnauthorized)
				expectStatus(t, doRequest(t, b, r.method, r.path, reader.Token, r.body), http.StatusForbidden, model.ErrCodeNotAuthor)
			}
			expectStatus(t, doRequest(t, b, r.method, r.path, bob.Token, r.body), http.StatusNotFound, model.ErrCodeNovelNotFound)
		}
		expectStatus(t, uploadCover(t, b, bob.Token, id, "file", pngBytes(t, 2, 2)), http.StatusNotFound, model.ErrCodeNovelNotFound)
		// even without a file
		expectStatus(t, uploadCover(t, b, bob.Token, id, "other", nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	}
	expectStatus(t, uploadCover(t, b, "", n.ID, "file", pngBytes(t, 2, 2)), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, uploadCover(t, b, reader.Token, n.ID, "file", pngBytes(t, 2, 2)), http.StatusForbidden, model.ErrCodeNotAuthor)

	// the author's chapter id under bob's own novel is just an unknown chapter
	bobsNovel := createNovel(t, b, bob.Token, "Bob's")
	expectStatus(t, doRequest(t, b, http.MethodGet, chapterPath(bobsNovel.ID, c.ID), bob.Token, nil), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPut, volumePath(bobsNovel.ID, v.ID), bob.Token, map[string]string{"title": "x"}), http.StatusNotFound, model.ErrCodeVolumeNotFound)
	// and his chapter cannot go into the author's volume
	expectInvalid(t, doRequest(t, b, http.MethodPost, chaptersPath(bobsNovel.ID), bob.Token, map[string]string{"volumeId": v.ID, "title": "x"}),
		model.ErrCodeInvalidChapter, "volumeId")

	after := getNovel(t, b, author.Token, n.ID)
	if !after.UpdatedAt.Equal(before.UpdatedAt) || !after.HasCover || after.ChapterCount != 1 {
		t.Fatalf("the author's novel changed: %+v", after)
	}
	if got := getChapter(t, b, author.Token, n.ID, c.ID); got.Version != 1 || got.Title != "c" {
		t.Fatalf("chapter changed: %+v", got)
	}
}

func TestCoverUploadAndServe(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")

	w := doRequest(t, b, http.MethodGet, novelPath(n.ID), author.Token, nil)
	if !strings.Contains(w.Body.String(), `"hasCover":false`) || strings.Contains(w.Body.String(), "coverUpdatedAt") {
		t.Fatalf("novel without cover: %s", w.Body.String())
	}
	expectStatus(t, getCover(b, author.Token, n.ID, ""), http.StatusNotFound, model.ErrCodeCoverNotFound)
	expectStatus(t, doRequest(t, b, http.MethodDelete, coverPath(n.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeCoverNotFound)

	// refused uploads change nothing
	big := append(pngBytes(t, 2, 2), bytes.Repeat([]byte{0}, processor.MaxCoverBytes)...)
	cases := []struct {
		name    string
		field   string
		content []byte
		status  int
		code    model.ErrorCode
	}{
		{"no file", "other", pngBytes(t, 2, 2), http.StatusBadRequest, model.ErrCodeInvalidRequest},
		{"text named .png", "file", []byte("this is not an image, just text pretending to be one"), http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"empty", "file", []byte{}, http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"gif", "file", []byte("GIF89a\x01\x00\x01\x00\x00\x00\x00;"), http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"broken png", "file", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDRgarbage"), http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"too wide", "file", pngBytes(t, 5001, 1), http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"too tall", "file", pngBytes(t, 1, 5001), http.StatusBadRequest, model.ErrCodeInvalidCover},
		{"over 2 MiB", "file", big, http.StatusRequestEntityTooLarge, model.ErrCodeCoverTooLarge},
	}
	for _, tc := range cases {
		expectStatus(t, uploadCover(t, b, author.Token, n.ID, tc.field, tc.content), tc.status, tc.code)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.HasCover || !got.UpdatedAt.Equal(n.UpdatedAt) {
		t.Fatalf("refused uploads changed the novel: %+v", got)
	}

	// exactly 5000 pixels is fine; JPEG, PNG and WebP are accepted as uploaded
	for _, tc := range []struct {
		data []byte
		ct   string
	}{{pngBytes(t, 5000, 1), "image/png"}, {jpegBytes(t), "image/jpeg"}, {tinyWebP, "image/webp"}} {
		pause()
		w := uploadCover(t, b, author.Token, n.ID, "file", tc.data)
		expectStatus(t, w, http.StatusOK, "")
		novel := decode[model.Novel](t, w)
		if !novel.HasCover || novel.CoverUpdatedAt == nil || !novel.UpdatedAt.Equal(*novel.CoverUpdatedAt) || !novel.UpdatedAt.After(n.UpdatedAt) {
			t.Fatalf("novel after upload: %s", w.Body.String())
		}
		g := getCover(b, author.Token, n.ID, "")
		expectStatus(t, g, http.StatusOK, "")
		if g.Header().Get("Content-Type") != tc.ct || !bytes.Equal(g.Body.Bytes(), tc.data) ||
			g.Header().Get("Cache-Control") != "private, max-age=0, must-revalidate" || g.Header().Get("ETag") == "" {
			t.Fatalf("served %s %v", g.Header().Get("Content-Type"), g.Header())
		}
		etag := g.Header().Get("ETag")
		if nm := getCover(b, author.Token, n.ID, etag); nm.Code != http.StatusNotModified || nm.Body.Len() != 0 {
			t.Fatalf("If-None-Match: %d %q", nm.Code, nm.Body.String())
		}
		if g := getCover(b, author.Token, n.ID, `"stale"`); g.Code != http.StatusOK {
			t.Fatalf("stale etag: %d", g.Code)
		}
	}
	// covers are not in the change history
	page := decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil))
	if len(page.Items) != 1 {
		t.Fatalf("revisions: %+v", page.Items)
	}

	pause()
	before := getNovel(t, b, author.Token, n.ID)
	expectStatus(t, doRequest(t, b, http.MethodDelete, coverPath(n.ID), author.Token, nil), http.StatusNoContent, "")
	if got := getNovel(t, b, author.Token, n.ID); got.HasCover || got.CoverUpdatedAt != nil || !got.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("after delete: %+v", got)
	}
	expectStatus(t, getCover(b, author.Token, n.ID, ""), http.StatusNotFound, model.ErrCodeCoverNotFound)
}

func TestManuscriptCRUD(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")

	w := doRequest(t, b, http.MethodGet, manuscriptPath(n.ID), author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"volumes":[]`) || !strings.Contains(w.Body.String(), `"chapterCount":0`) {
		t.Fatalf("empty manuscript: %s", w.Body.String())
	}

	// volumes: title trimmed, may be empty, at most 100 characters
	pause()
	v1 := createVolume(t, b, author.Token, n.ID, "  第一卷  ")
	v2 := createVolume(t, b, author.Token, n.ID, "")
	if v1.Title != "第一卷" || v2.Title != "" || v1.AiPending || v1.NovelID != n.ID {
		t.Fatalf("volumes %+v %+v", v1, v2)
	}
	if got := getNovel(t, b, author.Token, n.ID); !got.UpdatedAt.After(n.UpdatedAt) {
		t.Fatalf("novel not bumped: %+v", got)
	}
	createVolume(t, b, author.Token, n.ID, strings.Repeat("卷", 100))
	expectInvalid(t, doRequest(t, b, http.MethodPost, volumesPath(n.ID), author.Token, map[string]string{"title": strings.Repeat("卷", 101)}), model.ErrCodeInvalidVolume, "title")
	expectStatus(t, doRequest(t, b, http.MethodPost, volumesPath(n.ID), author.Token, "not an object"), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	w = doRequest(t, b, http.MethodPut, volumePath(n.ID, v2.ID), author.Token, map[string]string{"title": " 第二卷 "})
	expectStatus(t, w, http.StatusOK, "")
	if got := decode[model.Volume](t, w); got.Title != "第二卷" || !got.UpdatedAt.After(v2.UpdatedAt) {
		t.Fatalf("renamed: %s", w.Body.String())
	}
	expectInvalid(t, doRequest(t, b, http.MethodPut, volumePath(n.ID, v2.ID), author.Token, map[string]string{"title": strings.Repeat("x", 101)}), model.ErrCodeInvalidVolume, "title")
	expectStatus(t, doRequest(t, b, http.MethodPut, volumePath(n.ID, "ghost"), author.Token, map[string]string{"title": "x"}), http.StatusNotFound, model.ErrCodeVolumeNotFound)

	// chapters: title trimmed, content kept exactly, draft, version 1
	content := "\n  第一段　月光如水。\n\n\t第二段 \r\n"
	c1 := createChapter(t, b, author.Token, n.ID, v1.ID, "  開端 ", content)
	if c1.Title != "開端" || c1.Content != content || c1.Status != model.ChapterStatusDraft || c1.Version != 1 ||
		c1.WordCount != sysctx.CountWords(content) || c1.WordCount != 11 || c1.VolumeID != v1.ID {
		t.Fatalf("chapter %+v", c1)
	}
	w = doRequest(t, b, http.MethodPost, chaptersPath(n.ID), author.Token, map[string]string{"volumeId": v1.ID, "title": ""})
	expectStatus(t, w, http.StatusCreated, "")
	c2 := decode[model.Chapter](t, w)
	if c2.Content != "" || !strings.Contains(w.Body.String(), `"content":""`) {
		t.Fatalf("chapter without content: %s", w.Body.String())
	}
	c3 := createChapter(t, b, author.Token, n.ID, v2.ID, "三", "abc")

	for _, tc := range []struct {
		body  map[string]string
		field string
	}{
		{map[string]string{"volumeId": v1.ID, "title": strings.Repeat("章", 101)}, "title"},
		{map[string]string{"volumeId": v1.ID, "title": "", "content": strings.Repeat("字", 100001)}, "content"},
		{map[string]string{"volumeId": "", "title": ""}, "volumeId"},
		{map[string]string{"volumeId": "ghost", "title": ""}, "volumeId"},
	} {
		expectInvalid(t, doRequest(t, b, http.MethodPost, chaptersPath(n.ID), author.Token, tc.body), model.ErrCodeInvalidChapter, tc.field)
	}
	createChapter(t, b, author.Token, n.ID, v2.ID, strings.Repeat("章", 100), strings.Repeat("字", 100000))

	m := getManuscript(t, b, author.Token, n.ID)
	if tocOf(m) != "第一卷:開端,|第二卷:三,"+strings.Repeat("章", 100)+"|"+strings.Repeat("卷", 100)+":" {
		t.Fatalf("toc: %s", tocOf(m))
	}
	if m.ChapterCount != 4 || m.WordCount != 11+3+100000 || m.Volumes[0].WordCount != 11 || m.Volumes[1].WordCount != 100003 {
		t.Fatalf("counts %+v", m)
	}
	w = doRequest(t, b, http.MethodGet, manuscriptPath(n.ID), author.Token, nil)
	if strings.Contains(w.Body.String(), "月光") || strings.Contains(w.Body.String(), `"content"`) {
		t.Fatalf("manuscript carries content: %.300s", w.Body.String())
	}
	if got := getNovel(t, b, author.Token, n.ID); got.ChapterCount != 4 || got.WordCount != 100014 {
		t.Fatalf("novel counts %+v", got)
	}

	// update: conflict before validation, then validation, then version + 1
	expectStatus(t, putChapter(t, b, author.Token, n.ID, c1.ID, 2, strings.Repeat("x", 101), "", "nope"), http.StatusConflict, model.ErrCodeChapterConflict)
	expectInvalid(t, putChapter(t, b, author.Token, n.ID, c1.ID, 1, strings.Repeat("x", 101), "", "draft"), model.ErrCodeInvalidChapter, "title")
	expectInvalid(t, putChapter(t, b, author.Token, n.ID, c1.ID, 1, "", strings.Repeat("x", 100001), "draft"), model.ErrCodeInvalidChapter, "content")
	w = putChapter(t, b, author.Token, n.ID, c1.ID, 1, " 改 ", "新 文字\n", "done")
	expectStatus(t, w, http.StatusOK, "")
	upd := decode[model.Chapter](t, w)
	if upd.Title != "改" || upd.Content != "新 文字\n" || upd.Status != model.ChapterStatusDraft || upd.Version != 2 || upd.WordCount != 3 || upd.VolumeID != v1.ID {
		t.Fatalf("updated %+v", upd)
	}
	expectStatus(t, putChapter(t, b, author.Token, n.ID, c1.ID, 1, "x", "", "draft"), http.StatusConflict, model.ErrCodeChapterConflict)
	expectStatus(t, putChapter(t, b, author.Token, n.ID, "ghost", 1, "x", "", "draft"), http.StatusNotFound, model.ErrCodeChapterNotFound)
	if got := getChapter(t, b, author.Token, n.ID, c1.ID); got.Version != 2 || got.Content != "新 文字\n" {
		t.Fatalf("stored %+v", got)
	}

	// delete: a volume with chapters is refused
	expectStatus(t, doRequest(t, b, http.MethodDelete, volumePath(n.ID, v1.ID), author.Token, nil), http.StatusConflict, model.ErrCodeVolumeNotEmpty)
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c1.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c1.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c2.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, volumePath(n.ID, v1.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, volumePath(n.ID, v1.ID), author.Token, nil), http.StatusNotFound, model.ErrCodeVolumeNotFound)
	if got := getNovel(t, b, author.Token, n.ID); got.ChapterCount != 2 || got.WordCount != 100003 {
		t.Fatalf("novel counts after deletes %+v", got)
	}
	_ = c3

	// deleting the novel removes everything
	expectStatus(t, uploadCover(t, b, author.Token, n.ID, "file", pngBytes(t, 1, 1)), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, novelPath(n.ID), author.Token, nil), http.StatusNoContent, "")
	snap, err := b.Processor.Snapshot()
	if err != nil || len(snap.Covers) != 0 || len(snap.Volumes) != 0 || len(snap.Chapters) != 0 {
		t.Fatalf("left over after novel delete: %+v %v", snap, err)
	}
}

func TestManuscriptOrder(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	other := createNovel(t, b, author.Token, "Other")
	v1 := createVolume(t, b, author.Token, n.ID, "v1")
	v2 := createVolume(t, b, author.Token, n.ID, "v2")
	a := createChapter(t, b, author.Token, n.ID, v1.ID, "a", "")
	bb := createChapter(t, b, author.Token, n.ID, v1.ID, "b", "")
	c := createChapter(t, b, author.Token, n.ID, v2.ID, "c", "")
	ov := createVolume(t, b, author.Token, other.ID, "ov")
	oc := createChapter(t, b, author.Token, other.ID, ov.ID, "oc", "")

	pause()
	before := getNovel(t, b, author.Token, n.ID)
	w := doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, map[string]any{"volumes": []map[string]any{
		{"id": v2.ID, "chapterIds": []string{bb.ID, c.ID}},
		{"id": v1.ID, "chapterIds": []string{a.ID}},
	}})
	expectStatus(t, w, http.StatusOK, "")
	if got := decode[model.Manuscript](t, w); tocOf(got) != "v2:b,c|v1:a" {
		t.Fatalf("reordered: %s", tocOf(got))
	}
	if got := getChapter(t, b, author.Token, n.ID, bb.ID); got.VolumeID != v2.ID || got.Version != 1 {
		t.Fatalf("moved chapter %+v", got)
	}
	if got := getNovel(t, b, author.Token, n.ID); !got.UpdatedAt.After(before.UpdatedAt) {
		t.Fatalf("novel not bumped")
	}
	// new chapters and volumes go to the end
	createChapter(t, b, author.Token, n.ID, v2.ID, "d", "")
	createVolume(t, b, author.Token, n.ID, "v3")
	if got := tocOf(getManuscript(t, b, author.Token, n.ID)); got != "v2:b,c,d|v1:a|v3:" {
		t.Fatalf("toc: %s", got)
	}

	cur := getManuscript(t, b, author.Token, n.ID)
	ids := func(vi int) []string {
		out := []string{}
		for _, ch := range cur.Volumes[vi].Chapters {
			out = append(out, ch.ID)
		}
		return out
	}
	full := func(first []string) map[string]any {
		return map[string]any{"volumes": []map[string]any{
			{"id": cur.Volumes[0].ID, "chapterIds": first},
			{"id": cur.Volumes[1].ID, "chapterIds": ids(1)},
			{"id": cur.Volumes[2].ID, "chapterIds": []string{}},
		}}
	}
	for name, body := range map[string]any{
		"missing chapter":     full(ids(0)[1:]),
		"duplicate chapter":   full(append(ids(0), ids(0)[0])),
		"other novel chapter": full(append(ids(0), oc.ID)),
		"unknown chapter":     full(append(ids(0), "ghost")),
		"missing volume": map[string]any{"volumes": []map[string]any{
			{"id": cur.Volumes[0].ID, "chapterIds": ids(0)}, {"id": cur.Volumes[1].ID, "chapterIds": ids(1)},
		}},
		"other novel volume": map[string]any{"volumes": []map[string]any{
			{"id": cur.Volumes[0].ID, "chapterIds": ids(0)}, {"id": cur.Volumes[1].ID, "chapterIds": ids(1)}, {"id": ov.ID, "chapterIds": []string{}},
		}},
	} {
		w := doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, body)
		if w.Code != http.StatusConflict {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
		expectStatus(t, w, http.StatusConflict, model.ErrCodeManuscriptOrderMismatch)
	}
	for _, body := range []any{map[string]any{}, map[string]any{"volumes": "x"}, "x"} {
		expectStatus(t, doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, body), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	if got := tocOf(getManuscript(t, b, author.Token, n.ID)); got != "v2:b,c,d|v1:a|v3:" {
		t.Fatalf("refused orders changed the manuscript: %s", got)
	}
	// an unchanged order records nothing
	revs := decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil)).LatestSeq
	expectStatus(t, doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, orderOf(cur)), http.StatusOK, "")
	if got := decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil)).LatestSeq; got != revs {
		t.Fatalf("no-op reorder recorded a revision")
	}
}

func TestManuscriptLimits(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	first := createVolume(t, b, author.Token, n.ID, "first")
	// seed through the storage to keep the test fast
	for i := range sysctx.MaxVolumesPerNovel - 1 {
		if err := b.Processor.CreateVolume(&sysctx.VolumeRecord{ID: fmt.Sprintf("v%d", i), NovelID: n.ID, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	expectInvalid(t, doRequest(t, b, http.MethodPost, volumesPath(n.ID), author.Token, map[string]string{"title": "x"}), model.ErrCodeInvalidVolume, "novel")
	createChapter(t, b, author.Token, n.ID, first.ID, "c", "")
	for i := range sysctx.MaxChaptersPerNovel - 1 {
		if err := b.Processor.CreateChapter(&sysctx.ChapterRecord{ID: fmt.Sprintf("c%d", i), NovelID: n.ID, VolumeID: first.ID,
			Status: model.ChapterStatusDraft, Version: 1, CreatedAt: time.Now(), UpdatedAt: time.Now()}); err != nil {
			t.Fatal(err)
		}
	}
	expectInvalid(t, doRequest(t, b, http.MethodPost, chaptersPath(n.ID), author.Token, map[string]string{"volumeId": first.ID, "title": "x"}), model.ErrCodeInvalidChapter, "novel")
	if got := getNovel(t, b, author.Token, n.ID); got.ChapterCount != sysctx.MaxChaptersPerNovel {
		t.Fatalf("chapters: %d", got.ChapterCount)
	}
	// the full order of a full novel is accepted
	m := getManuscript(t, b, author.Token, n.ID)
	expectStatus(t, doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, orderOf(m)), http.StatusOK, "")
}

func TestManuscriptRevisionsAndRestore(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	v1 := createVolume(t, b, author.Token, n.ID, "v1")
	c := createChapter(t, b, author.Token, n.ID, v1.ID, "c", "one")
	expectStatus(t, putChapter(t, b, author.Token, n.ID, c.ID, 1, "c", "two", "draft"), http.StatusOK, "")
	// a second author save within the window merges
	expectStatus(t, putChapter(t, b, author.Token, n.ID, c.ID, 2, "c2", "three", "done"), http.StatusOK, "")

	page := decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil))
	if len(page.Items) != 4 || page.Items[0].Target != model.RevisionTargetChapter || page.Items[0].Action != model.RevisionActionUpdate ||
		page.Items[0].Summary != "c2" || page.Items[1].Action != model.RevisionActionCreate || page.Items[2].Target != model.RevisionTargetVolume {
		t.Fatalf("revisions %+v", page.Items)
	}
	full := decode[model.Revision](t, doRequest(t, b, http.MethodGet, revisionPath(n.ID, page.Items[0].ID), author.Token, nil))
	if !strings.Contains(string(full.Before), `"content":"one"`) || !strings.Contains(string(full.After), `"content":"three"`) {
		t.Fatalf("snapshots %s / %s", full.Before, full.After)
	}

	// restore the update: content back, version + 1
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, page.Items[0].ID), author.Token, nil), http.StatusOK, "")
	if got := getChapter(t, b, author.Token, n.ID, c.ID); got.Content != "one" || got.Title != "c" || got.Status != model.ChapterStatusDraft || got.Version != 4 {
		t.Fatalf("restored %+v", got)
	}

	// delete the chapter and the volume, then restore the chapter's delete:
	// the volume is gone, so a new untitled volume is made for it
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, volumePath(n.ID, v1.ID), author.Token, nil), http.StatusNoContent, "")
	page = decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil))
	volDelete, chapDelete := page.Items[0], page.Items[1]
	if volDelete.Target != model.RevisionTargetVolume || chapDelete.Target != model.RevisionTargetChapter || chapDelete.Action != model.RevisionActionDelete {
		t.Fatalf("delete revisions %+v", page.Items[:2])
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, chapDelete.ID), author.Token, nil), http.StatusOK, "")
	m := getManuscript(t, b, author.Token, n.ID)
	if tocOf(m) != ":c" || m.Volumes[0].ID == v1.ID || m.Volumes[0].Chapters[0].ID != c.ID || m.WordCount != 3 {
		t.Fatalf("recreated in a new volume: %+v", m)
	}
	// restoring the volume's delete recreates it with its id at the end;
	// a recreated chapter goes back into its volume when it exists
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, volDelete.ID), author.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, chapDelete.ID), author.Token, nil), http.StatusOK, "")
	m = getManuscript(t, b, author.Token, n.ID)
	if tocOf(m) != ":|v1:c" || m.Volumes[1].ID != v1.ID {
		t.Fatalf("restored volume: %s", tocOf(m))
	}

	// restoring a volume's create deletes it only when empty
	page = decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?limit=100", author.Token, nil))
	var volCreate string
	for _, r := range page.Items {
		if r.Target == model.RevisionTargetVolume && r.TargetID == v1.ID && r.Action == model.RevisionActionCreate {
			volCreate = r.ID
		}
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, volCreate), author.Token, nil), http.StatusBadRequest, model.ErrCodeRevisionNotRestorable)
	empty := m.Volumes[0]
	expectStatus(t, doRequest(t, b, http.MethodPut, orderPath(n.ID), author.Token, map[string]any{"volumes": []map[string]any{
		{"id": v1.ID, "chapterIds": []string{c.ID}}, {"id": empty.ID, "chapterIds": []string{}},
	}}), http.StatusOK, "")

	// rename and restore the rename
	expectStatus(t, doRequest(t, b, http.MethodPut, volumePath(n.ID, v1.ID), author.Token, map[string]string{"title": "renamed"}), http.StatusOK, "")
	page = decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID), author.Token, nil))
	rename, reorder := page.Items[0], page.Items[1]
	if rename.Target != model.RevisionTargetVolume || reorder.Target != model.RevisionTargetManuscript || reorder.TargetID != n.ID {
		t.Fatalf("revisions %+v", page.Items[:2])
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, rename.ID), author.Token, nil), http.StatusOK, "")
	if got := tocOf(getManuscript(t, b, author.Token, n.ID)); got != "v1:c|:" {
		t.Fatalf("after rename restore: %s", got)
	}

	// restore the order: best effort with a chapter added since
	extra := createChapter(t, b, author.Token, n.ID, v1.ID, "x", "")
	expectStatus(t, doRequest(t, b, http.MethodPost, restorePath(n.ID, reorder.ID), author.Token, nil), http.StatusOK, "")
	if got := tocOf(getManuscript(t, b, author.Token, n.ID)); got != ":|v1:c,x" {
		t.Fatalf("after order restore: %s", got)
	}
	_ = extra
}

func TestManuscriptAiMarksAndUndoSession(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	n := createNovel(t, b, author.Token, "N")
	mine := createVolume(t, b, author.Token, n.ID, "mine")
	kept := createChapter(t, b, author.Token, n.ID, mine.ID, "kept", "my text")
	ai := aiActor(t, b, author.User.ID)

	// the AI: a new volume with two chapters, edits the author's chapter,
	// moves it into the new volume and renames the author's volume
	v, errDetail := b.Processor.CreateMyVolume(ai, n.ID, &model.RequestVolume{Title: "ai volume"})
	if errDetail != nil || !v.AiPending {
		t.Fatalf("ai volume %+v %+v", v, errDetail)
	}
	c1, _ := b.Processor.CreateMyChapter(ai, n.ID, &model.RequestCreateChapter{VolumeID: v.ID, Title: "ai 1", Content: "x"})
	if _, errDetail := b.Processor.CreateMyChapter(ai, n.ID, &model.RequestCreateChapter{VolumeID: v.ID, Title: "ai 2"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := b.Processor.UpdateMyChapter(ai, n.ID, kept.ID, &model.RequestChapter{Version: 1, Title: "kept", Content: "ai text"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	m := getManuscript(t, b, author.Token, n.ID)
	order := orderOf(m)
	vols := order["volumes"].([]map[string]any)
	vols[1]["chapterIds"] = append(vols[1]["chapterIds"].([]string), kept.ID)
	vols[0]["chapterIds"] = []string{}
	if _, errDetail := b.Processor.ReorderMyManuscript(ai, n.ID, &model.ManuscriptOrder{Volumes: []model.ManuscriptOrderVolume{
		{ID: v.ID, ChapterIDs: vols[1]["chapterIds"].([]string)}, {ID: mine.ID, ChapterIDs: []string{}},
	}}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := b.Processor.UpdateMyVolume(ai, n.ID, mine.ID, &model.RequestVolume{Title: "ai renamed"}); errDetail != nil {
		t.Fatal(errDetail)
	}

	m = getManuscript(t, b, author.Token, n.ID)
	if tocOf(m) != "ai volume:ai 1,ai 2,kept|ai renamed:" || !m.Volumes[0].AiPending || !m.Volumes[1].AiPending || !m.Volumes[0].Chapters[2].AiPending {
		t.Fatalf("after the AI: %s %+v", tocOf(m), m)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 5 {
		t.Fatalf("aiPendingCount %d", got.AiPendingCount)
	}
	if got := getChapter(t, b, author.Token, n.ID, c1.ID); !got.AiPending {
		t.Fatalf("chapter mark: %+v", got)
	}

	// ai-review of one chapter and one volume
	expectStatus(t, doRequest(t, b, http.MethodPost, aiReviewPath(n.ID), author.Token, map[string]any{"target": "chapter", "targetId": c1.ID}), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, aiReviewPath(n.ID), author.Token, map[string]any{"target": "volume", "targetId": mine.ID}), http.StatusNoContent, "")
	for _, body := range []any{map[string]any{"target": "chapter"}, map[string]any{"target": "volume", "targetId": ""}} {
		expectStatus(t, doRequest(t, b, http.MethodPost, aiReviewPath(n.ID), author.Token, body), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 3 {
		t.Fatalf("aiPendingCount after review %d", got.AiPendingCount)
	}

	// undo the whole session: the AI volume and its chapters are gone, the
	// author's chapter and volume are back as they were
	page := decode[model.RevisionPage](t, doRequest(t, b, http.MethodGet, revisionsPath(n.ID)+"?actor=ai", author.Token, nil))
	if len(page.Items) != 6 {
		t.Fatalf("ai revisions %+v", page.Items)
	}
	w := doRequest(t, b, http.MethodPost, revisionsPath(n.ID)+"/undo-session", author.Token, map[string]any{"sessionId": page.Items[0].SessionID})
	expectStatus(t, w, http.StatusOK, "")
	if resp := decode[model.UndoSessionResponse](t, w); resp.Restored != 6 || resp.Skipped != 0 {
		t.Fatalf("undo: %s", w.Body.String())
	}
	m = getManuscript(t, b, author.Token, n.ID)
	if tocOf(m) != "mine:kept" {
		t.Fatalf("after undo: %s", tocOf(m))
	}
	if got := getChapter(t, b, author.Token, n.ID, kept.ID); got.Content != "my text" || got.AiPending {
		t.Fatalf("author's chapter: %+v", got)
	}
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 0 || got.ChapterCount != 1 {
		t.Fatalf("novel after undo: %+v", got)
	}

	// deleting clears marks
	c, _ := b.Processor.CreateMyChapter(ai, n.ID, &model.RequestCreateChapter{VolumeID: mine.ID, Title: "again"})
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(n.ID, c.ID), author.Token, nil), http.StatusNoContent, "")
	if got := getNovel(t, b, author.Token, n.ID); got.AiPendingCount != 0 {
		t.Fatalf("mark left after delete: %+v", got)
	}
}

func TestBackupManuscriptRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, _ := setupNovelData(t, b)
	expectStatus(t, uploadCover(t, b, alice.Token, novel.ID, "file", pngBytes(t, 3, 2)), http.StatusOK, "")
	v1 := createVolume(t, b, alice.Token, novel.ID, "第一卷")
	v2 := createVolume(t, b, alice.Token, novel.ID, "")
	c1 := createChapter(t, b, alice.Token, novel.ID, v1.ID, "一", "\n  月光\n\n")
	createChapter(t, b, alice.Token, novel.ID, v2.ID, "二", "abc")
	createChapter(t, b, alice.Token, novel.ID, v1.ID, "三", "")
	expectStatus(t, putChapter(t, b, alice.Token, novel.ID, c1.ID, 1, "一", "\n  月光 改\n\n", "done"), http.StatusOK, "")
	ai := aiActor(t, b, alice.User.ID)
	if _, errDetail := b.Processor.CreateMyVolume(ai, novel.ID, &model.RequestVolume{Title: "ai"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	state := func() string {
		var sb strings.Builder
		sb.WriteString(novelState(t, b, alice.Token))
		m := getManuscript(t, b, alice.Token, novel.ID)
		data, _ := json.Marshal(m)
		sb.Write(data)
		for _, v := range m.Volumes {
			for _, c := range v.Chapters {
				data, _ := json.Marshal(getChapter(t, b, alice.Token, novel.ID, c.ID))
				sb.Write(data)
			}
		}
		sb.Write(getCover(b, alice.Token, novel.ID, "").Body.Bytes())
		sb.WriteString(doRequest(t, b, http.MethodGet, revisionsPath(novel.ID)+"?limit=100", alice.Token, nil).Body.String())
		return sb.String()
	}
	before := state()

	backup := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, backup)
	var manifest struct {
		Counts model.BackupCounts `json:"counts"`
	}
	_ = json.Unmarshal(files["manifest.json"], &manifest)
	if manifest.Counts.Covers != 1 || manifest.Counts.Volumes != 3 || manifest.Counts.Chapters != 3 {
		t.Fatalf("manifest: %s", files["manifest.json"])
	}
	if !bytes.Equal(files["covers/"+novel.ID], pngBytes(t, 3, 2)) || !strings.Contains(string(files["data/covers.json"]), `"contentType": "image/png"`) {
		t.Fatalf("cover entries: %s", files["data/covers.json"])
	}
	if strings.Contains(string(files["data/chapters.json"]), "wordCount") || strings.Contains(string(files["data/novels.json"]), "chapterCount") {
		t.Fatalf("derived counts stored in the backup")
	}

	// after the backup: everything changes
	expectStatus(t, doRequest(t, b, http.MethodDelete, coverPath(novel.ID), alice.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(novel.ID, c1.ID), alice.Token, nil), http.StatusNoContent, "")
	createVolume(t, b, alice.Token, novel.ID, "later")

	w := restoreBackup(t, b, admin.Token, backup)
	expectStatus(t, w, http.StatusOK, "")
	var resp model.RestoreResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Counts.Covers != 1 || resp.Counts.Volumes != 3 || resp.Counts.Chapters != 3 {
		t.Fatalf("restore counts: %s", w.Body.String())
	}
	if after := state(); after != before {
		t.Fatalf("not restored:\n got %.2000s\nwant %.2000s", after, before)
	}
	// editing continues from the restored version
	expectStatus(t, putChapter(t, b, alice.Token, novel.ID, c1.ID, 2, "一", "x", "draft"), http.StatusOK, "")
}

func TestBackupRestoreInvalidManuscript(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, _ := setupNovelData(t, b)
	expectStatus(t, uploadCover(t, b, alice.Token, novel.ID, "file", pngBytes(t, 3, 2)), http.StatusOK, "")
	v := createVolume(t, b, alice.Token, novel.ID, "v")
	createChapter(t, b, alice.Token, novel.ID, v.ID, "c", "text")
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	before := novelState(t, b, alice.Token)

	build := func(edit func(files map[string][]byte)) []byte {
		files := map[string][]byte{}
		for k, v := range valid {
			files[k] = v
		}
		edit(files)
		var entries []zipEntry
		for k, v := range files {
			entries = append(entries, zipEntry{k, v})
		}
		return makeZip(t, entries...)
	}
	editJSON := func(name string, f func(items []map[string]any) []map[string]any) func(map[string][]byte) {
		return func(files map[string][]byte) {
			var items []map[string]any
			_ = json.Unmarshal(files[name], &items)
			files[name], _ = json.Marshal(f(items))
		}
	}
	coverKey := "covers/" + novel.ID
	cases := map[string]func(map[string][]byte){
		"cover is text": func(f map[string][]byte) { f[coverKey] = []byte("not an image at all") },
		"cover too large": func(f map[string][]byte) {
			f[coverKey] = append(pngBytes(t, 1, 1), make([]byte, processor.MaxCoverBytes)...)
		},
		"cover too wide":      func(f map[string][]byte) { f[coverKey] = pngBytes(t, 5001, 1) },
		"cover image missing": func(f map[string][]byte) { delete(f, coverKey) },
		"cover of unknown novel": editJSON("data/covers.json", func(items []map[string]any) []map[string]any {
			items[0]["novelId"] = "ghost"
			return items
		}),
		"duplicate cover": editJSON("data/covers.json", func(items []map[string]any) []map[string]any {
			return append(items, items[0])
		}),
		"volume of unknown novel": editJSON("data/volumes.json", func(items []map[string]any) []map[string]any {
			items[0]["novelId"] = "ghost"
			return items
		}),
		"volume title too long": editJSON("data/volumes.json", func(items []map[string]any) []map[string]any {
			items[0]["title"] = strings.Repeat("x", 101)
			return items
		}),
		"chapter of unknown volume": editJSON("data/chapters.json", func(items []map[string]any) []map[string]any {
			items[0]["volumeId"] = "ghost"
			return items
		}),
		"chapter bad status": editJSON("data/chapters.json", func(items []map[string]any) []map[string]any {
			items[0]["status"] = "nope"
			return items
		}),
		"chapter version 0": editJSON("data/chapters.json", func(items []map[string]any) []map[string]any {
			items[0]["version"] = 0
			return items
		}),
		"duplicate chapter": editJSON("data/chapters.json", func(items []map[string]any) []map[string]any {
			return append(items, items[0])
		}),
		"chapters without count": func(f map[string][]byte) {
			var m map[string]any
			_ = json.Unmarshal(f["manifest.json"], &m)
			delete(m["counts"].(map[string]any), "chapters")
			f["manifest.json"], _ = json.Marshal(m)
		},
	}
	for name, edit := range cases {
		w := restoreBackup(t, b, admin.Token, build(edit))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("%s: %d %s", name, w.Code, w.Body.String())
		}
		expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidBackup)
	}
	if after := novelState(t, b, alice.Token); after != before {
		t.Fatalf("refused restores changed data")
	}

	// a backup from before covers and the manuscript existed restores with none
	old := build(func(f map[string][]byte) {
		var m map[string]any
		_ = json.Unmarshal(f["manifest.json"], &m)
		for _, k := range []string{"covers", "volumes", "chapters"} {
			delete(m["counts"].(map[string]any), k)
		}
		f["manifest.json"], _ = json.Marshal(m)
		delete(f, "data/covers.json")
		delete(f, "data/volumes.json")
		delete(f, "data/chapters.json")
		delete(f, coverKey)
	})
	expectStatus(t, restoreBackup(t, b, admin.Token, old), http.StatusOK, "")
	if got := getNovel(t, b, alice.Token, novel.ID); got.HasCover || got.ChapterCount != 0 {
		t.Fatalf("old backup: %+v", got)
	}
}
