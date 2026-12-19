package internal

import (
	"backend/model"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
)

func submissionsPath(novelID string) string    { return novelPath(novelID) + "/submissions" }
func submissionPath(novelID, id string) string { return submissionsPath(novelID) + "/" + id }
func publishPath(novelID string) string        { return chaptersPath(novelID) + "/publish" }
func reviewSubmissionPath(id string) string    { return "/api/admin/review/submissions/" + id }
func reviewDecisionsPath(id string) string     { return reviewSubmissionPath(id) + "/decisions" }
func publicNovelPath(id string) string         { return "/api/novels/" + id }
func publicChapterPath(novelID, id string) string {
	return publicNovelPath(novelID) + "/chapters/" + id
}

// newReviewer registers username and makes it a reviewer.
func newReviewer(t *testing.T, b *backend, username string) model.AuthResponse {
	t.Helper()
	admin := login(t, b, "admin", "0000")
	r := register(t, b, username, "password")
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+r.User.ID+"/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleReviewer}), http.StatusOK, "")
	return r
}

// novelWithChapters creates a novel with one volume and n chapters with text.
func novelWithChapters(t *testing.T, b *backend, token string, n int) (model.Novel, []model.Chapter) {
	t.Helper()
	novel := createNovel(t, b, token, "上架小說")
	v := createVolume(t, b, token, novel.ID, "第一卷")
	chapters := make([]model.Chapter, n)
	for i := range n {
		chapters[i] = createChapter(t, b, token, novel.ID, v.ID, fmt.Sprintf("第%d章", i+1), fmt.Sprintf("內容 %d", i+1))
	}
	return novel, chapters
}

func ids(chapters []model.Chapter) []string {
	out := make([]string, len(chapters))
	for i, c := range chapters {
		out[i] = c.ID
	}
	return out
}

func submit(t *testing.T, b *backend, token, novelID string, chapterIDs []string) *model.Submission {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, submissionsPath(novelID), token, map[string]any{"chapterIds": chapterIDs})
	if w.Code != http.StatusCreated {
		return nil
	}
	s := decode[model.Submission](t, w)
	return &s
}

func approveAll(chapterIDs []string) map[string]any {
	d := make([]map[string]string, len(chapterIDs))
	for i, id := range chapterIDs {
		d[i] = map[string]string{"chapterId": id, "decision": "approved"}
	}
	return map[string]any{"decisions": d}
}

func TestPublishWorkflow(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	reviewer := newReviewer(t, b, "rev")
	// others see the display name, or nothing while it is the username
	expectStatus(t, doRequest(t, b, http.MethodPatch, "/api/me", reviewer.Token, model.RequestUpdateProfile{DisplayName: "審稿員"}), http.StatusOK, "")
	reader := register(t, b, "reader", "password")
	novel, chapters := novelWithChapters(t, b, author.Token, 11)
	first := ids(chapters[:10])

	// first-10 rule and submittable checks
	w := doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": first[:9]})
	expectStatus(t, w, http.StatusConflict, model.ErrCodeFirstChaptersTogether)
	w = doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": append(append([]string{}, first...), chapters[10].ID)})
	expectStatus(t, w, http.StatusConflict, model.ErrCodeFirstChaptersTogether)
	expectStatus(t, doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": []string{}}), http.StatusBadRequest, model.ErrCodeInvalidSubmission)
	expectStatus(t, doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": []string{first[0], first[0]}}), http.StatusBadRequest, model.ErrCodeInvalidSubmission)
	w = doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": []string{"ghost"}})
	expectInvalidCode(t, w, http.StatusConflict, model.ErrCodeChapterNotSubmittable, "ghost")
	// an empty chapter among the first 10 cannot be submitted
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, first[3], 1, "第4章", "  \n", ""), http.StatusOK, "")
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": first}),
		http.StatusConflict, model.ErrCodeChapterNotSubmittable, first[3])
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, first[3], 2, "第4章", "內容 4", ""), http.StatusOK, "")

	sub := submit(t, b, author.Token, novel.ID, first)
	if sub == nil || len(sub.Items) != 10 || sub.Items[0].ChapterID != first[0] || sub.Status != model.SubmissionStatusPending || sub.AuthorName != "" {
		t.Fatalf("submission %+v", sub)
	}
	// pending chapters are locked
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, first[0], 1, "x", "y", ""), http.StatusConflict, model.ErrCodeChapterInReview)
	expectStatus(t, doRequest(t, b, http.MethodDelete, chapterPath(novel.ID, first[0]), author.Token, nil), http.StatusConflict, model.ErrCodeChapterInReview)

	// review boundaries
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/review/queue", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	q := decode[model.ReviewQueue](t, doRequest(t, b, http.MethodGet, "/api/admin/review/queue", reviewer.Token, nil))
	if len(q.Items) != 1 || q.Items[0].ID != sub.ID || q.Items[0].ChapterCount != 10 || q.Items[0].Kind != "chapters" || q.Items[0].OwnNovel {
		t.Fatalf("queue %+v", q)
	}
	detail := decode[model.ReviewSubmission](t, doRequest(t, b, http.MethodGet, reviewSubmissionPath(sub.ID), reviewer.Token, nil))
	if len(detail.Items) != 10 || detail.Items[0].Content != "內容 1" || detail.Items[0].VolumeTitle != "第一卷" || detail.Novel.AuthorName != "" {
		t.Fatalf("detail %+v", detail)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, reviewSubmissionPath("ghost"), reviewer.Token, nil), http.StatusNotFound, model.ErrCodeSubmissionNotFound)
	expectStatus(t, doRequest(t, b, http.MethodGet, reviewSubmissionPath(sub.ID)+"/cover", reviewer.Token, nil), http.StatusNotFound, model.ErrCodeCoverNotFound)

	// validation
	reject := func(id, feedback string) map[string]any {
		return map[string]any{"decisions": []map[string]string{{"chapterId": id, "decision": "rejected", "feedback": feedback}}}
	}
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, reject(first[0], "  ")), http.StatusBadRequest, model.ErrCodeInvalidReview, "feedback")
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, reject("ghost", "x")), http.StatusBadRequest, model.ErrCodeInvalidReview, "chapterId")
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, map[string]any{"decisions": []any{}}), http.StatusBadRequest, model.ErrCodeInvalidReview, "decisions")

	// reject one with feedback, approve the rest
	w = doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, reject(first[2], "  加強衝突  "))
	expectStatus(t, w, http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, reject(first[2], "again")), http.StatusConflict, model.ErrCodeReviewItemDecided)
	rest := append(append([]string{}, first[:2]...), first[3:]...)
	detail = decode[model.ReviewSubmission](t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, approveAll(rest)))
	if detail.Status != model.SubmissionStatusClosed {
		t.Fatalf("closed %+v", detail.Status)
	}
	rejected := getChapter(t, b, author.Token, novel.ID, first[2])
	if rejected.Status != model.ChapterStatusRejected || rejected.Review == nil || rejected.Review.Feedback != "加強衝突" || rejected.Review.ReviewerName != "審稿員" {
		t.Fatalf("rejected chapter %+v", rejected)
	}

	// publishing needs all first 10 approved
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": first}), http.StatusConflict, model.ErrCodeChapterNotApproved, first[2])
	expectStatus(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": rest}), http.StatusConflict, model.ErrCodeFirstChaptersTogether)

	// editing a rejected chapter keeps it rejected; resubmit just that one
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, first[2], 1, "第3章", "更好的內容", ""), http.StatusOK, "")
	if c := getChapter(t, b, author.Token, novel.ID, first[2]); c.Status != model.ChapterStatusRejected {
		t.Fatalf("edited rejected %+v", c)
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, submissionsPath(novel.ID), author.Token, map[string]any{"chapterIds": first}), http.StatusConflict, model.ErrCodeChapterNotSubmittable)
	sub2 := submit(t, b, author.Token, novel.ID, []string{first[2]})
	if sub2 == nil {
		t.Fatal("resubmit refused")
	}
	// withdraw and submit again
	wd := decode[model.Submission](t, doRequest(t, b, http.MethodDelete, submissionPath(novel.ID, sub2.ID), author.Token, nil))
	if wd.Status != model.SubmissionStatusClosed || wd.Items[0].Decision != model.ReviewDecisionWithdrawn {
		t.Fatalf("withdrawn %+v", wd)
	}
	if c := getChapter(t, b, author.Token, novel.ID, first[2]); c.Status != model.ChapterStatusRejected {
		t.Fatalf("after withdraw %+v", c)
	}
	expectStatus(t, doRequest(t, b, http.MethodDelete, submissionPath(novel.ID, sub2.ID), author.Token, nil), http.StatusConflict, model.ErrCodeSubmissionClosed)
	sub3 := submit(t, b, author.Token, novel.ID, []string{first[2]})
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub3.ID), reviewer.Token, approveAll([]string{first[2]})), http.StatusOK, "")

	// not listed yet: readers see nothing
	expectStatus(t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	m := decode[model.Manuscript](t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": first}))
	if m.Volumes[0].Chapters[0].Status != model.ChapterStatusPublished || m.Volumes[0].Chapters[0].PublishedAt == nil {
		t.Fatalf("published manuscript %+v", m.Volumes[0].Chapters[0])
	}
	if n := getNovel(t, b, author.Token, novel.ID); n.ListedAt == nil || n.PublishedChapterCount != 10 {
		t.Fatalf("listed novel %+v", n)
	}

	// explore and reading
	page := decode[model.PublicNovelPage](t, doRequest(t, b, http.MethodGet, "/api/novels?q=%E4%B8%8A%E6%9E%B6", reader.Token, nil))
	if page.Total != 1 || page.Items[0].ID != novel.ID || page.Items[0].PublishedChapterCount != 10 || page.Items[0].AuthorName != "" {
		t.Fatalf("explore %+v", page)
	}
	// the author's username is not a public name, so it finds nothing
	if p := decode[model.PublicNovelPage](t, doRequest(t, b, http.MethodGet, "/api/novels?q=WRITER", reader.Token, nil)); p.Total != 0 || p.Items == nil {
		t.Fatalf("explore by username %+v", p)
	}
	if p := decode[model.PublicNovelPage](t, doRequest(t, b, http.MethodGet, "/api/novels?q=nothing", reader.Token, nil)); p.Total != 0 || p.Items == nil {
		t.Fatalf("explore miss %+v", p)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/novels?pageSize=51", reader.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/novels?page=x", reader.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	pd := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), reader.Token, nil))
	if len(pd.Volumes) != 1 || len(pd.Volumes[0].Chapters) != 10 {
		t.Fatalf("public detail %+v", pd)
	}
	ch := decode[model.PublicChapter](t, doRequest(t, b, http.MethodGet, publicChapterPath(novel.ID, first[0]), reader.Token, nil))
	if ch.PrevChapterID != "" || ch.NextChapterID != first[1] || ch.Content != "內容 1" || ch.VolumeTitle != "第一卷" {
		t.Fatalf("public chapter %+v", ch)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, publicChapterPath(novel.ID, chapters[10].ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeChapterNotFound)

	// editing a published chapter: back to draft, readers keep the old text
	expectStatus(t, putChapter(t, b, author.Token, novel.ID, first[0], 1, "第1章", "改寫", ""), http.StatusOK, "")
	if c := getChapter(t, b, author.Token, novel.ID, first[0]); c.Status != model.ChapterStatusDraft || !c.HasUnpublishedChanges || c.PublishedAt == nil {
		t.Fatalf("edited published %+v", c)
	}
	if ch := decode[model.PublicChapter](t, doRequest(t, b, http.MethodGet, publicChapterPath(novel.ID, first[0]), reader.Token, nil)); ch.Content != "內容 1" {
		t.Fatalf("reader sees %q", ch.Content)
	}
	// after listing, any chapters can be submitted
	if s := submit(t, b, author.Token, novel.ID, []string{first[0], chapters[10].ID}); s == nil {
		t.Fatal("submit after listing refused")
	}

	// own novel: a reviewer who is the author cannot decide
	revAuthor := newAuthorUser(t, b, "revauthor")
	admin := login(t, b, "admin", "0000")
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+revAuthor.User.ID+"/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleReviewer}), http.StatusOK, "")
	own, ownChapters := novelWithChapters(t, b, revAuthor.Token, 10)
	ownSub := submit(t, b, revAuthor.Token, own.ID, ids(ownChapters))
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(ownSub.ID), revAuthor.Token, approveAll(ids(ownChapters))), http.StatusForbidden, model.ErrCodeReviewOwnNovel)
	if d := decode[model.ReviewSubmission](t, doRequest(t, b, http.MethodGet, reviewSubmissionPath(ownSub.ID), revAuthor.Token, nil)); !d.OwnNovel {
		t.Fatal("ownNovel not set")
	}
	// a manager may review their own novel
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/author", admin.Token, nil), http.StatusOK, "")
	mine, myChapters := novelWithChapters(t, b, admin.Token, 10)
	mySub := submit(t, b, admin.Token, mine.ID, ids(myChapters))
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(mySub.ID), admin.Token, approveAll(ids(myChapters))), http.StatusOK, "")
	// the author's submissions list
	subs := decode[[]model.Submission](t, doRequest(t, b, http.MethodGet, submissionsPath(novel.ID), author.Token, nil))
	if len(subs) != 4 || subs[len(subs)-1].ID != sub.ID {
		t.Fatalf("submissions %+v", subs)
	}
	// another author cannot see them
	expectStatus(t, doRequest(t, b, http.MethodGet, submissionsPath(novel.ID), revAuthor.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
}

// expectInvalidCode checks status, code and field of an error response.
func expectInvalidCode(t *testing.T, w *httptest.ResponseRecorder, status int, code model.ErrorCode, field string) {
	t.Helper()
	var e model.ErrorResponse
	if err := json.Unmarshal(w.Body.Bytes(), &e); err != nil || w.Code != status || e.Code != code || e.Field != field {
		t.Fatalf("want %d %s field %q, got %d %s", status, code, field, w.Code, w.Body.String())
	}
}

func TestBackupSubmissionsRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "writer")
	reviewer := newReviewer(t, b, "rev")
	novel, chapters := novelWithChapters(t, b, author.Token, 12)
	first := ids(chapters[:10])
	sub := submit(t, b, author.Token, novel.ID, first)
	expectStatus(t, doRequest(t, b, http.MethodPost, reviewDecisionsPath(sub.ID), reviewer.Token, approveAll(first)), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodPost, publishPath(novel.ID), author.Token, map[string]any{"chapterIds": first}), http.StatusOK, "")
	pending := submit(t, b, author.Token, novel.ID, []string{chapters[10].ID})

	data := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, data)
	var manifest struct {
		Counts struct {
			Submissions *int `json:"submissions"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.Submissions == nil || *manifest.Counts.Submissions != 2 {
		t.Fatalf("manifest %s", files["manifest.json"])
	}
	// changes after the backup are undone by the restore
	expectStatus(t, doRequest(t, b, http.MethodDelete, submissionPath(novel.ID, pending.ID), author.Token, nil), http.StatusOK, "")
	expectStatus(t, restoreBackup(t, b, admin.Token, data), http.StatusOK, "")
	author = login(t, b, "writer", "password")
	subs := decode[[]model.Submission](t, doRequest(t, b, http.MethodGet, submissionsPath(novel.ID), author.Token, nil))
	if len(subs) != 2 || subs[0].ID != pending.ID || subs[0].Status != model.SubmissionStatusPending {
		t.Fatalf("restored submissions %+v", subs)
	}
	if c := getChapter(t, b, author.Token, novel.ID, chapters[10].ID); c.Status != model.ChapterStatusPending {
		t.Fatalf("restored pending chapter %+v", c)
	}
	if p := decode[model.PublicNovelDetail](t, doRequest(t, b, http.MethodGet, publicNovelPath(novel.ID), author.Token, nil)); p.PublishedChapterCount != 10 {
		t.Fatalf("restored public novel %+v", p.PublicNovel)
	}

	// invalid workflow data is refused; a legacy "done" status reads as draft
	type records = []map[string]any
	load := func(name string) records {
		var r records
		if err := json.Unmarshal(files[name], &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	enc := func(v any) []byte { out, _ := json.Marshal(v); return out }
	backup := func(name string, content []byte) []byte {
		var entries []zipEntry
		for n, d := range files {
			if n == name {
				d = content
			}
			entries = append(entries, zipEntry{n, d})
		}
		return makeZip(t, entries...)
	}
	chapterIndex := func(r records, id string) int {
		for i, c := range r {
			if c["id"] == id {
				return i
			}
		}
		t.Fatalf("chapter %s not in backup", id)
		return -1
	}
	for name, edit := range map[string]func() (string, []byte){
		"pending item of a draft chapter": func() (string, []byte) {
			r := load("data/chapters.json")
			r[chapterIndex(r, chapters[10].ID)]["status"] = "draft"
			return "data/chapters.json", enc(r)
		},
		"pending chapter without submission": func() (string, []byte) {
			r := load("data/chapters.json")
			r[chapterIndex(r, chapters[11].ID)]["status"] = "pending"
			return "data/chapters.json", enc(r)
		},
		"published without publishedAt": func() (string, []byte) {
			r := load("data/chapters.json")
			delete(r[chapterIndex(r, first[0])], "publishedAt")
			return "data/chapters.json", enc(r)
		},
		"unknown status": func() (string, []byte) {
			r := load("data/chapters.json")
			r[chapterIndex(r, chapters[11].ID)]["status"] = "finished"
			return "data/chapters.json", enc(r)
		},
		"submission of a missing novel": func() (string, []byte) {
			r := load("data/submissions.json")
			r[0]["novelId"] = "ghost"
			return "data/submissions.json", enc(r)
		},
		"closed with a pending item": func() (string, []byte) {
			r := load("data/submissions.json")
			for _, s := range r {
				s["status"] = "closed"
				s["closedAt"] = s["createdAt"]
			}
			return "data/submissions.json", enc(r)
		},
	} {
		t.Run(name, func(t *testing.T) {
			file, content := edit()
			expectStatus(t, restoreBackup(t, b, admin.Token, backup(file, content)), http.StatusBadRequest, model.ErrCodeInvalidBackup)
		})
	}
	r := load("data/chapters.json")
	r[chapterIndex(r, chapters[11].ID)]["status"] = "done"
	expectStatus(t, restoreBackup(t, b, admin.Token, backup("data/chapters.json", enc(r))), http.StatusOK, "")
	author = login(t, b, "writer", "password")
	if c := getChapter(t, b, author.Token, novel.ID, chapters[11].ID); c.Status != model.ChapterStatusDraft {
		t.Fatalf("legacy done read as %s", c.Status)
	}
}
