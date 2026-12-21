// Novel review and publishing tests: chapters go draft -> pending (送審) ->
// approved / rejected (by a reviewer) -> published; a novel is listed in
// explore once its first 10 chapters are published. They belong to the
// `novel` area, so scripts/novel.sh runs them.
package integrationtest

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

type chapterReview struct {
	SubmissionID string `json:"submissionId"`
	Decision     string `json:"decision"`
	Feedback     string `json:"feedback"`
	ReviewerName string `json:"reviewerName"`
	DecidedAt    string `json:"decidedAt"`
}

type submissionItem struct {
	ChapterID    string `json:"chapterId"`
	ChapterTitle string `json:"chapterTitle"`
	WordCount    int    `json:"wordCount"`
	Decision     string `json:"decision"`
	Feedback     string `json:"feedback"`
	ReviewerName string `json:"reviewerName"`
	DecidedAt    string `json:"decidedAt"`
}

type submission struct {
	ID         string           `json:"id"`
	NovelID    string           `json:"novelId"`
	NovelTitle string           `json:"novelTitle"`
	AuthorName string           `json:"authorName"`
	Status     string           `json:"status"`
	CreatedAt  string           `json:"createdAt"`
	ClosedAt   string           `json:"closedAt"`
	Items      []submissionItem `json:"items"`
}

type reviewItem struct {
	ID           string `json:"id"`
	Kind         string `json:"kind"`
	NovelID      string `json:"novelId"`
	Title        string `json:"title"`
	AuthorName   string `json:"authorName"`
	ChapterCount int    `json:"chapterCount"`
	OwnNovel     bool   `json:"ownNovel"`
}

type reviewSubmission struct {
	ID       string `json:"id"`
	Status   string `json:"status"`
	OwnNovel bool   `json:"ownNovel"`
	Novel    struct {
		ID         string   `json:"id"`
		Title      string   `json:"title"`
		Synopsis   string   `json:"synopsis"`
		Genres     []string `json:"genres"`
		AuthorName string   `json:"authorName"`
		HasCover   bool     `json:"hasCover"`
	} `json:"novel"`
	Items []struct {
		submissionItem
		ChapterExists bool   `json:"chapterExists"`
		Title         string `json:"title"`
		Content       string `json:"content"`
		VolumeTitle   string `json:"volumeTitle"`
	} `json:"items"`
}

type publicNovel struct {
	ID                    string   `json:"id"`
	Title                 string   `json:"title"`
	Genres                []string `json:"genres"`
	AuthorID              string   `json:"authorId"`
	AuthorName            string   `json:"authorName"`
	HasCover              bool     `json:"hasCover"`
	PublishedChapterCount int      `json:"publishedChapterCount"`
	PublishedWordCount    int      `json:"publishedWordCount"`
	ListedAt              string   `json:"listedAt"`
	LastPublishedAt       string   `json:"lastPublishedAt"`
}

type publicNovelPage struct {
	Items    []publicNovel `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

type publicNovelDetail struct {
	publicNovel
	Volumes []struct {
		ID       string `json:"id"`
		Title    string `json:"title"`
		Chapters []struct {
			ID          string `json:"id"`
			Title       string `json:"title"`
			WordCount   int    `json:"wordCount"`
			PublishedAt string `json:"publishedAt"`
			Read        bool   `json:"read"`
		} `json:"chapters"`
	} `json:"volumes"`
}

type publicChapter struct {
	ID            string `json:"id"`
	NovelID       string `json:"novelId"`
	VolumeID      string `json:"volumeId"`
	VolumeTitle   string `json:"volumeTitle"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	WordCount     int    `json:"wordCount"`
	PublishedAt   string `json:"publishedAt"`
	PrevChapterID string `json:"prevChapterId"`
	NextChapterID string `json:"nextChapterId"`
}

func reviewPath(rest string) string { return "/api/admin/review" + rest }

// newReviewer registers a user with a display name (authors see it with
// their review decisions) and makes them a reviewer.
func newReviewer(t *testing.T) AuthResponse {
	t.Helper()
	r := Register(t, UniqueName("reviewer"), "password")
	Expect(t, SetRole(t, AdminToken(t), r.User.ID, "reviewer"), http.StatusOK, "")
	r.User.DisplayName = UniqueName("審稿員")
	Expect(t, Do(t, http.MethodPatch, "/api/me", r.Token, map[string]string{"displayName": r.User.DisplayName}), http.StatusOK, "")
	return r
}

// novelWithChapters creates a novel with one volume holding n chapters with
// text.
func novelWithChapters(t *testing.T, token, title string, n int) (novel, []chapter) {
	t.Helper()
	nv := createNovel(t, token, title)
	v := createVolume(t, token, nv.ID, "第一卷")
	chapters := make([]chapter, n)
	for i := range n {
		chapters[i] = createChapter(t, token, nv.ID, v.ID, fmt.Sprintf("第%d章", i+1), fmt.Sprintf("第%d章的內容。", i+1))
	}
	return nv, chapters
}

func chapterIDs(chapters []chapter) []string {
	out := make([]string, len(chapters))
	for i, c := range chapters {
		out[i] = c.ID
	}
	return out
}

func submitChapters(t *testing.T, token, novelID string, ids []string) *Response {
	t.Helper()
	return Do(t, http.MethodPost, novelPath(novelID, "/submissions"), token, map[string]any{"chapterIds": ids})
}

func mustSubmit(t *testing.T, token, novelID string, ids []string) submission {
	t.Helper()
	r := submitChapters(t, token, novelID, ids)
	Expect(t, r, http.StatusCreated, "")
	var s submission
	r.JSON(t, &s)
	return s
}

type decision struct {
	ChapterID string `json:"chapterId"`
	Decision  string `json:"decision"`
	Feedback  string `json:"feedback,omitempty"`
}

func decide(t *testing.T, token, submissionID string, decisions ...decision) *Response {
	t.Helper()
	return Do(t, http.MethodPost, reviewPath("/submissions/"+submissionID+"/decisions"), token, map[string]any{"decisions": decisions})
}

func approvals(ids []string) []decision {
	out := make([]decision, len(ids))
	for i, id := range ids {
		out[i] = decision{ChapterID: id, Decision: "approved"}
	}
	return out
}

func publishChapters(t *testing.T, token, novelID string, ids []string) *Response {
	t.Helper()
	return Do(t, http.MethodPost, novelPath(novelID, "/chapters/publish"), token, map[string]any{"chapterIds": ids})
}

func getChapter(t *testing.T, token, novelID, id string) chapter {
	t.Helper()
	r := Do(t, http.MethodGet, novelPath(novelID, "/chapters/"+id), token, nil)
	Expect(t, r, http.StatusOK, "")
	var c chapter
	r.JSON(t, &c)
	return c
}

// listNovel takes the first 10 chapters of a novel through review and
// publishing, so the novel is listed in explore.
func listNovel(t *testing.T, authorToken, reviewerToken, novelID string, first []string) {
	t.Helper()
	s := mustSubmit(t, authorToken, novelID, first)
	Expect(t, decide(t, reviewerToken, s.ID, approvals(first)...), http.StatusOK, "")
	Expect(t, publishChapters(t, authorToken, novelID, first), http.StatusOK, "")
}

func publicNovelPath(novelID, rest string) string { return "/api/novels/" + novelID + rest }

func TestNovelPublishHappyPath(t *testing.T) {
	author := newAuthor(t, "publisher")
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("reader"), "password")
	title := UniqueName("上架之路")
	penName := UniqueName("上架筆名")
	Expect(t, putProfile(t, author.Token, profileInput(penName)), http.StatusOK, "")
	nv, chapters := novelWithChapters(t, author.Token, title, 11)
	first := chapterIDs(chapters[:10])

	s := mustSubmit(t, author.Token, nv.ID, first)
	if s.Status != "pending" || len(s.Items) != 10 || s.Items[0].ChapterID != first[0] || s.Items[9].ChapterID != first[9] ||
		s.Items[0].Decision != "pending" || s.NovelTitle != title || s.AuthorName != penName {
		t.Fatalf("submission %+v", s)
	}
	if c := getChapter(t, author.Token, nv.ID, first[0]); c.Status != "pending" {
		t.Fatalf("submitted chapter is %s", c.Status)
	}

	// the reviewer finds it in the queue and reads it
	r := Do(t, http.MethodGet, reviewPath("/queue"), reviewer.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var queue struct {
		Items []reviewItem `json:"items"`
	}
	r.JSON(t, &queue)
	var item *reviewItem
	for i := range queue.Items {
		if queue.Items[i].ID == s.ID {
			item = &queue.Items[i]
		}
	}
	if item == nil || item.Kind != "chapters" || item.NovelID != nv.ID || item.Title != title || item.ChapterCount != 10 || item.OwnNovel {
		t.Fatalf("queue %+v", queue.Items)
	}
	r = Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID), reviewer.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var detail reviewSubmission
	r.JSON(t, &detail)
	if detail.Novel.Title != title || len(detail.Items) != 10 || detail.Items[0].Content != "第1章的內容。" || detail.Items[0].VolumeTitle != "第一卷" ||
		!detail.Items[0].ChapterExists || detail.OwnNovel {
		t.Fatalf("detail %+v", detail)
	}

	// approve all at once: the submission closes, the chapters are approved
	r = decide(t, reviewer.Token, s.ID, approvals(first)...)
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &detail)
	if detail.Status != "closed" || detail.Items[0].Decision != "approved" || detail.Items[0].ReviewerName != reviewer.User.DisplayName {
		t.Fatalf("decided %+v", detail)
	}
	c := getChapter(t, author.Token, nv.ID, first[0])
	if c.Status != "approved" || c.Review == nil || c.Review.Decision != "approved" || c.Review.SubmissionID != s.ID || c.PublishedAt != "" {
		t.Fatalf("approved chapter %+v", c)
	}
	// approved is not visible yet
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")

	// publish the first 10: the novel is listed
	r = publishChapters(t, author.Token, nv.ID, first)
	Expect(t, r, http.StatusOK, "")
	var m manuscript
	r.JSON(t, &m)
	if m.Volumes[0].Chapters[0].Status != "published" || m.Volumes[0].Chapters[0].PublishedAt == "" || m.Volumes[0].Chapters[10].Status != "draft" {
		t.Fatalf("manuscript after publish %+v", m.Volumes[0].Chapters)
	}
	got := getNovel(t, author.Token, nv.ID)
	if got.ListedAt == "" || got.PublishedChapterCount != 10 {
		t.Fatalf("novel after publish %+v", got)
	}

	// readers find it in explore and read it in order
	r = Do(t, http.MethodGet, "/api/novels?q="+title, reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var page publicNovelPage
	r.JSON(t, &page)
	if page.Total != 1 || page.Items[0].ID != nv.ID || page.Items[0].PublishedChapterCount != 10 || page.Items[0].AuthorID != author.User.ID ||
		page.Items[0].ListedAt == "" || page.Items[0].LastPublishedAt == "" {
		t.Fatalf("explore %+v", page)
	}
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var pd publicNovelDetail
	r.JSON(t, &pd)
	if len(pd.Volumes) != 1 || len(pd.Volumes[0].Chapters) != 10 || pd.Volumes[0].Chapters[0].ID != first[0] {
		t.Fatalf("public detail %+v", pd)
	}
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[4]), reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var pc publicChapter
	pc = publicChapter{}
	r.JSON(t, &pc)
	if pc.Content != "第5章的內容。" || pc.PrevChapterID != first[3] || pc.NextChapterID != first[5] || pc.VolumeTitle != "第一卷" {
		t.Fatalf("public chapter %+v", pc)
	}
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[9]), reader.Token, nil)
	pc = publicChapter{}
	r.JSON(t, &pc)
	if pc.NextChapterID != "" || pc.PrevChapterID != first[8] {
		t.Fatalf("last chapter %+v", pc)
	}
	// the 11th chapter is a draft: not readable
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+chapters[10].ID), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")

	// after listing, later chapters go through review one by one
	s2 := mustSubmit(t, author.Token, nv.ID, []string{chapters[10].ID})
	Expect(t, decide(t, reviewer.Token, s2.ID, approvals([]string{chapters[10].ID})...), http.StatusOK, "")
	Expect(t, publishChapters(t, author.Token, nv.ID, []string{chapters[10].ID}), http.StatusOK, "")
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[9]), reader.Token, nil)
	pc = publicChapter{}
	r.JSON(t, &pc)
	if pc.NextChapterID != chapters[10].ID {
		t.Fatalf("next after publishing chapter 11: %+v", pc)
	}

	// the author's submission history, newest first
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/submissions"), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var subs []submission
	r.JSON(t, &subs)
	if len(subs) != 2 || subs[0].ID != s2.ID || subs[1].ID != s.ID || subs[1].Status != "closed" {
		t.Fatalf("submissions %+v", subs)
	}
}

func TestNovelPublishFirstChaptersRule(t *testing.T) {
	author := newAuthor(t, "firstten")
	reviewer := newReviewer(t)

	// fewer than 10 chapters cannot be submitted
	short, shortChapters := novelWithChapters(t, author.Token, "太短", 9)
	Expect(t, submitChapters(t, author.Token, short.ID, chapterIDs(shortChapters)), http.StatusConflict, "FIRST_CHAPTERS_TOGETHER")

	nv, chapters := novelWithChapters(t, author.Token, "十章", 12)
	first := chapterIDs(chapters[:10])
	Expect(t, submitChapters(t, author.Token, nv.ID, first[:9]), http.StatusConflict, "FIRST_CHAPTERS_TOGETHER")
	Expect(t, submitChapters(t, author.Token, nv.ID, append(append([]string{}, first...), chapters[10].ID)), http.StatusConflict, "FIRST_CHAPTERS_TOGETHER")
	Expect(t, submitChapters(t, author.Token, nv.ID, []string{chapters[11].ID}), http.StatusConflict, "FIRST_CHAPTERS_TOGETHER")
	Expect(t, submitChapters(t, author.Token, nv.ID, []string{}), http.StatusBadRequest, "INVALID_SUBMISSION")
	Expect(t, submitChapters(t, author.Token, nv.ID, []string{first[0], first[0]}), http.StatusBadRequest, "INVALID_SUBMISSION")
	r := submitChapters(t, author.Token, nv.ID, []string{"ghost"})
	Expect(t, r, http.StatusConflict, "CHAPTER_NOT_SUBMITTABLE")
	checkField(t, r, "ghost")

	// a blank chapter among the first 10 is not submittable
	Expect(t, saveChapter(t, author.Token, chapters[5], "第6章", " \n\n "), http.StatusOK, "")
	r = submitChapters(t, author.Token, nv.ID, first)
	Expect(t, r, http.StatusConflict, "CHAPTER_NOT_SUBMITTABLE")
	checkField(t, r, first[5])
	blank := getChapter(t, author.Token, nv.ID, first[5])
	Expect(t, saveChapter(t, author.Token, blank, "第6章", "補上內容。"), http.StatusOK, "")

	// approve 9, reject 1: publishing must wait for all 10
	s := mustSubmit(t, author.Token, nv.ID, first)
	// once pending, leaving one out is FIRST_CHAPTERS_TOGETHER, putting it in
	// again CHAPTER_NOT_SUBMITTABLE
	Expect(t, submitChapters(t, author.Token, nv.ID, first), http.StatusConflict, "CHAPTER_NOT_SUBMITTABLE")
	decisions := approvals(first)
	decisions[7] = decision{ChapterID: first[7], Decision: "rejected", Feedback: "節奏太快"}
	Expect(t, decide(t, reviewer.Token, s.ID, decisions...), http.StatusOK, "")
	approved := append(append([]string{}, first[:7]...), first[8:]...)
	Expect(t, publishChapters(t, author.Token, nv.ID, approved), http.StatusConflict, "FIRST_CHAPTERS_TOGETHER")
	r = publishChapters(t, author.Token, nv.ID, first)
	Expect(t, r, http.StatusConflict, "CHAPTER_NOT_APPROVED")
	checkField(t, r, first[7])
	Expect(t, publishChapters(t, author.Token, nv.ID, []string{chapters[11].ID}), http.StatusConflict, "CHAPTER_NOT_APPROVED")
	Expect(t, publishChapters(t, author.Token, nv.ID, []string{}), http.StatusBadRequest, "INVALID_REQUEST")
	// before listing, only the not yet approved ones of the first 10 are
	// submitted again
	Expect(t, submitChapters(t, author.Token, nv.ID, first), http.StatusConflict, "CHAPTER_NOT_SUBMITTABLE")
	s2 := mustSubmit(t, author.Token, nv.ID, []string{first[7]})
	Expect(t, decide(t, reviewer.Token, s2.ID, approvals([]string{first[7]})...), http.StatusOK, "")
	Expect(t, publishChapters(t, author.Token, nv.ID, first), http.StatusOK, "")
	if got := getNovel(t, author.Token, nv.ID); got.ListedAt == "" {
		t.Fatal("not listed after publishing the first 10")
	}
	if got := getNovel(t, author.Token, short.ID); got.ListedAt != "" || got.PublishedChapterCount != 0 {
		t.Fatalf("short novel %+v", got)
	}
}

func checkField(t *testing.T, r *Response, field string) {
	t.Helper()
	var e struct {
		Field string `json:"field"`
	}
	r.JSON(t, &e)
	if e.Field != field {
		t.Fatalf("field %q, want %q (%s)", e.Field, field, r.Body)
	}
}

func TestNovelPublishRejectWithFeedbackThenResubmit(t *testing.T) {
	author := newAuthor(t, "rejected")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "退回再送", 10)
	first := chapterIDs(chapters)
	s := mustSubmit(t, author.Token, nv.ID, first)

	// a rejection needs feedback, at most 2000 characters
	r := decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "rejected"})
	Expect(t, r, http.StatusBadRequest, "INVALID_REVIEW")
	checkField(t, r, "feedback")
	r = decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "rejected", Feedback: strings.Repeat("改", 2001)})
	Expect(t, r, http.StatusBadRequest, "INVALID_REVIEW")
	checkField(t, r, "feedback")
	r = decide(t, reviewer.Token, s.ID, decision{ChapterID: "ghost", Decision: "approved"})
	Expect(t, r, http.StatusBadRequest, "INVALID_REVIEW")
	checkField(t, r, "chapterId")
	r = decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "maybe"})
	Expect(t, r, http.StatusBadRequest, "INVALID_REVIEW")
	checkField(t, r, "decision")
	// all or nothing: a bad decision in a batch changes nothing
	Expect(t, decide(t, reviewer.Token, s.ID, decision{ChapterID: first[1], Decision: "approved"}, decision{ChapterID: first[0], Decision: "rejected"}),
		http.StatusBadRequest, "INVALID_REVIEW")
	if c := getChapter(t, author.Token, nv.ID, first[1]); c.Status != "pending" {
		t.Fatalf("refused batch changed chapter 2 to %s", c.Status)
	}

	Expect(t, decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "rejected", Feedback: "  開頭需要更多懸念。  "}), http.StatusOK, "")
	Expect(t, decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "approved"}), http.StatusConflict, "REVIEW_ITEM_DECIDED")
	r = decide(t, reviewer.Token, s.ID, approvals(first[1:])...)
	Expect(t, r, http.StatusOK, "")

	// the author reads the feedback (reviewer by name only)
	c := getChapter(t, author.Token, nv.ID, first[0])
	if c.Status != "rejected" || c.Review == nil || c.Review.Decision != "rejected" || c.Review.Feedback != "開頭需要更多懸念。" || c.Review.ReviewerName == "" {
		t.Fatalf("rejected chapter %+v", c)
	}
	if strings.Contains(string(Do(t, http.MethodGet, novelPath(nv.ID, "/chapters/"+first[0]), author.Token, nil).Body), reviewer.User.ID) {
		t.Fatal("the reviewer's id must not be shown to the author")
	}
	r = Do(t, http.MethodGet, novelPath(nv.ID, "/submissions"), author.Token, nil)
	var subs []submission
	r.JSON(t, &subs)
	if subs[0].Status != "closed" || subs[0].Items[0].Decision != "rejected" || subs[0].Items[0].Feedback != "開頭需要更多懸念。" {
		t.Fatalf("history %+v", subs[0])
	}

	// fixing it keeps it rejected (the feedback stays visible), then resubmit
	r = saveChapter(t, author.Token, c, c.Title, "加了懸念的開頭。")
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)
	if c.Status != "rejected" || c.Review == nil {
		t.Fatalf("edited rejected chapter %+v", c)
	}
	s2 := mustSubmit(t, author.Token, nv.ID, []string{first[0]})
	if s2.Items[0].WordCount != c.WordCount {
		t.Fatalf("resubmission %+v", s2)
	}
	Expect(t, decide(t, reviewer.Token, s2.ID, approvals([]string{first[0]})...), http.StatusOK, "")
	if c := getChapter(t, author.Token, nv.ID, first[0]); c.Status != "approved" || c.Review.SubmissionID != s2.ID || c.Review.Feedback != "" {
		t.Fatalf("approved after resubmit %+v", c)
	}
	Expect(t, publishChapters(t, author.Token, nv.ID, first), http.StatusOK, "")
}

func TestNovelPublishPendingChapterIsLocked(t *testing.T) {
	author := newAuthor(t, "locked")
	nv, chapters := novelWithChapters(t, author.Token, "審核中", 10)
	first := chapterIDs(chapters)
	mustSubmit(t, author.Token, nv.ID, first)
	c := getChapter(t, author.Token, nv.ID, first[0])

	Expect(t, saveChapter(t, author.Token, c, "改標題", "改內容"), http.StatusConflict, "CHAPTER_IN_REVIEW")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+c.ID), author.Token, nil), http.StatusConflict, "CHAPTER_IN_REVIEW")
	if got := getChapter(t, author.Token, nv.ID, c.ID); got.Title != c.Title || got.Content != c.Content || got.Version != c.Version {
		t.Fatalf("locked chapter changed %+v", got)
	}
	// moving it is fine
	m := getManuscript(t, author.Token, nv.ID)
	reversed := make([]string, len(first))
	for i, id := range first {
		reversed[len(first)-1-i] = id
	}
	Expect(t, Do(t, http.MethodPut, novelPath(nv.ID, "/manuscript/order"), author.Token, map[string]any{
		"volumes": []map[string]any{{"id": m.Volumes[0].ID, "chapterIds": reversed}},
	}), http.StatusOK, "")
	// restoring its creation (which deletes it) is refused too
	r := Do(t, http.MethodGet, novelPath(nv.ID, "/revisions?limit=100"), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var page struct {
		Items []struct {
			ID       string `json:"id"`
			Target   string `json:"target"`
			TargetID string `json:"targetId"`
			Action   string `json:"action"`
		} `json:"items"`
	}
	r.JSON(t, &page)
	created := ""
	for _, it := range page.Items {
		if it.Target == "chapter" && it.TargetID == c.ID && it.Action == "create" {
			created = it.ID
		}
	}
	if created == "" {
		t.Fatal("no create revision of the chapter")
	}
	Expect(t, Do(t, http.MethodPost, novelPath(nv.ID, "/revisions/"+created+"/restore"), author.Token, nil), http.StatusConflict, "CHAPTER_IN_REVIEW")
}

func TestNovelPublishEditingSendsBackToDraft(t *testing.T) {
	author := newAuthor(t, "editor")
	reviewer := newReviewer(t)
	reader := Register(t, UniqueName("reader"), "password")
	nv, chapters := novelWithChapters(t, author.Token, "改了要重審", 11)
	first := chapterIDs(chapters[:10])
	listNovel(t, author.Token, reviewer.Token, nv.ID, first)

	// an edit that changes nothing keeps the status
	c := getChapter(t, author.Token, nv.ID, first[0])
	r := saveChapter(t, author.Token, c, c.Title, c.Content)
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)
	if c.Status != "published" || c.HasUnpublishedChanges {
		t.Fatalf("unchanged save %+v", c)
	}
	// a real edit: draft again, readers keep the published text
	r = saveChapter(t, author.Token, c, c.Title, "第1章的新版本。")
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &c)
	if c.Status != "draft" || !c.HasUnpublishedChanges || c.PublishedAt == "" {
		t.Fatalf("edited published chapter %+v", c)
	}
	var pc publicChapter
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[0]), reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	pc = publicChapter{}
	r.JSON(t, &pc)
	if pc.Content != "第1章的內容。" {
		t.Fatalf("reader sees %q", pc.Content)
	}

	// an approved chapter goes back to draft too
	s := mustSubmit(t, author.Token, nv.ID, []string{first[0], chapters[10].ID})
	Expect(t, decide(t, reviewer.Token, s.ID, approvals([]string{first[0], chapters[10].ID})...), http.StatusOK, "")
	eleventh := getChapter(t, author.Token, nv.ID, chapters[10].ID)
	r = saveChapter(t, author.Token, eleventh, "第11章 改", eleventh.Content)
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &eleventh)
	if eleventh.Status != "draft" {
		t.Fatalf("edited approved chapter %+v", eleventh)
	}
	Expect(t, publishChapters(t, author.Token, nv.ID, []string{chapters[10].ID}), http.StatusConflict, "CHAPTER_NOT_APPROVED")

	// publishing the new approved version updates what readers see
	r = publishChapters(t, author.Token, nv.ID, []string{first[0]})
	Expect(t, r, http.StatusOK, "")
	r = Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[0]), reader.Token, nil)
	pc = publicChapter{}
	r.JSON(t, &pc)
	if pc.Content != "第1章的新版本。" {
		t.Fatalf("reader sees %q after republishing", pc.Content)
	}
	if c := getChapter(t, author.Token, nv.ID, first[0]); c.Status != "published" || c.HasUnpublishedChanges {
		t.Fatalf("republished %+v", c)
	}

	// deleting a published chapter removes it for readers
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+first[9]), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[9]), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	got := getNovel(t, author.Token, nv.ID)
	if got.PublishedChapterCount != 9 || got.ListedAt == "" {
		t.Fatalf("after deleting a published chapter %+v", got)
	}
}

func TestNovelPublishWithdraw(t *testing.T) {
	author := newAuthor(t, "withdrawer")
	other := newAuthor(t, "other")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "撤回", 10)
	first := chapterIDs(chapters)
	s := mustSubmit(t, author.Token, nv.ID, first)
	Expect(t, decide(t, reviewer.Token, s.ID, decision{ChapterID: first[0], Decision: "approved"}), http.StatusOK, "")

	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/submissions/"+s.ID), other.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/submissions/ghost"), author.Token, nil), http.StatusNotFound, "SUBMISSION_NOT_FOUND")
	r := Do(t, http.MethodDelete, novelPath(nv.ID, "/submissions/"+s.ID), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var closed submission
	r.JSON(t, &closed)
	if closed.Status != "closed" || closed.ClosedAt == "" || closed.Items[0].Decision != "approved" || closed.Items[1].Decision != "withdrawn" {
		t.Fatalf("withdrawn %+v", closed)
	}
	if c := getChapter(t, author.Token, nv.ID, first[0]); c.Status != "approved" {
		t.Fatalf("decided chapter is %s", c.Status)
	}
	c := getChapter(t, author.Token, nv.ID, first[1])
	if c.Status != "draft" {
		t.Fatalf("withdrawn chapter is %s", c.Status)
	}
	// editable again, and gone from the queue; decisions are refused
	Expect(t, saveChapter(t, author.Token, c, c.Title, "撤回後改寫。"), http.StatusOK, "")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/submissions/"+s.ID), author.Token, nil), http.StatusConflict, "SUBMISSION_CLOSED")
	Expect(t, decide(t, reviewer.Token, s.ID, decision{ChapterID: first[1], Decision: "approved"}), http.StatusConflict, "REVIEW_ITEM_DECIDED")
	r = Do(t, http.MethodGet, reviewPath("/queue"), reviewer.Token, nil)
	if strings.Contains(string(r.Body), s.ID) {
		t.Fatal("withdrawn submission still in the queue")
	}
	// the closed submission stays readable for reviewers
	Expect(t, Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID), reviewer.Token, nil), http.StatusOK, "")
	// submit the rest again (the approved one stays approved)
	mustSubmit(t, author.Token, nv.ID, first[1:])
}

func TestNovelPublishReviewerPermissions(t *testing.T) {
	author := newAuthor(t, "perm")
	member := Register(t, UniqueName("member"), "password")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "權限", 10)
	Expect(t, putMultipart(t, coverPath(nv.ID), author.Token, "cover.png", pngImage(t, 30, 40, false)), http.StatusOK, "")
	s := mustSubmit(t, author.Token, nv.ID, chapterIDs(chapters))

	// plain members (the author included) have no review access
	for _, token := range []string{member.Token, author.Token} {
		Expect(t, Do(t, http.MethodGet, reviewPath("/queue"), token, nil), http.StatusForbidden, "FORBIDDEN")
		Expect(t, Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID), token, nil), http.StatusForbidden, "FORBIDDEN")
		Expect(t, Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID+"/cover"), token, nil), http.StatusForbidden, "FORBIDDEN")
		Expect(t, decide(t, token, s.ID, approvals(chapterIDs(chapters))...), http.StatusForbidden, "FORBIDDEN")
	}
	// reviewers and managers do
	r := Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID+"/cover"), reviewer.Token, nil)
	Expect(t, r, http.StatusOK, "")
	if r.Header.Get("Content-Type") != "image/png" || r.Header.Get("ETag") == "" {
		t.Fatalf("cover headers %v", r.Header)
	}
	Expect(t, Do(t, http.MethodGet, reviewPath("/submissions/ghost"), reviewer.Token, nil), http.StatusNotFound, "SUBMISSION_NOT_FOUND")
	Expect(t, decide(t, reviewer.Token, "ghost", decision{ChapterID: "x", Decision: "approved"}), http.StatusNotFound, "SUBMISSION_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, reviewPath("/submissions/"+s.ID), AdminToken(t), nil), http.StatusOK, "")

	// a reviewer cannot decide on their own novel, but can read it
	Expect(t, Do(t, http.MethodPost, "/api/me/author", reviewer.Token, nil), http.StatusOK, "")
	own, ownChapters := novelWithChapters(t, reviewer.Token, "自己的", 10)
	ownSub := mustSubmit(t, reviewer.Token, own.ID, chapterIDs(ownChapters))
	r = Do(t, http.MethodGet, reviewPath("/queue"), reviewer.Token, nil)
	var queue struct {
		Items []reviewItem `json:"items"`
	}
	r.JSON(t, &queue)
	for _, it := range queue.Items {
		if it.ID == ownSub.ID && !it.OwnNovel {
			t.Fatal("own submission not marked")
		}
	}
	r = Do(t, http.MethodGet, reviewPath("/submissions/"+ownSub.ID), reviewer.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var d reviewSubmission
	r.JSON(t, &d)
	if !d.OwnNovel {
		t.Fatal("ownNovel not set in the detail")
	}
	Expect(t, decide(t, reviewer.Token, ownSub.ID, approvals(chapterIDs(ownChapters))...), http.StatusForbidden, "REVIEW_OWN_NOVEL")
	// another reviewer can
	Expect(t, decide(t, AdminToken(t), ownSub.ID, approvals(chapterIDs(ownChapters))...), http.StatusOK, "")

	// a manager runs the platform and may review their own novel
	manager := AdminToken(t)
	Expect(t, Do(t, http.MethodPost, "/api/me/author", manager, nil), http.StatusOK, "")
	mine, myChapters := novelWithChapters(t, manager, "管理員自己的", 10)
	mySub := mustSubmit(t, manager, mine.ID, chapterIDs(myChapters))
	Expect(t, decide(t, manager, mySub.ID, approvals(chapterIDs(myChapters))...), http.StatusOK, "")

	// submitting and publishing are for the novel's author only
	Expect(t, submitChapters(t, member.Token, nv.ID, chapterIDs(chapters)), http.StatusForbidden, "NOT_AUTHOR")
	Expect(t, submitChapters(t, reviewer.Token, nv.ID, chapterIDs(chapters)), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, publishChapters(t, reviewer.Token, nv.ID, chapterIDs(chapters)), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, novelPath(nv.ID, "/submissions"), reviewer.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestNovelPublishBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "backedup")
	reviewer := newReviewer(t)
	nv, chapters := novelWithChapters(t, author.Token, "備份送審", 11)
	first := chapterIDs(chapters[:10])
	listNovel(t, author.Token, reviewer.Token, nv.ID, first)
	pending := mustSubmit(t, author.Token, nv.ID, []string{chapters[10].ID})

	backup := download(t, admin)
	files := readZip(t, backup)
	if _, ok := files["data/submissions.json"]; !ok {
		t.Fatal("backup without data/submissions.json")
	}

	// changes after the backup
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/submissions/"+pending.ID), author.Token, nil), http.StatusOK, "")
	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			Submissions int `json:"submissions"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.Submissions < 2 {
		t.Fatalf("restored counts %s", r.Body)
	}

	r = Do(t, http.MethodGet, novelPath(nv.ID, "/submissions"), author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var subs []submission
	r.JSON(t, &subs)
	if len(subs) != 2 || subs[0].ID != pending.ID || subs[0].Status != "pending" || subs[1].Status != "closed" {
		t.Fatalf("restored submissions %+v", subs)
	}
	if c := getChapter(t, author.Token, nv.ID, chapters[10].ID); c.Status != "pending" {
		t.Fatalf("restored pending chapter %+v", c)
	}
	if c := getChapter(t, author.Token, nv.ID, first[0]); c.Status != "published" || c.PublishedAt == "" || c.Review == nil {
		t.Fatalf("restored published chapter %+v", c)
	}
	if got := getNovel(t, author.Token, nv.ID); got.ListedAt == "" || got.PublishedChapterCount != 10 {
		t.Fatalf("restored novel %+v", got)
	}
	Expect(t, Do(t, http.MethodGet, publicNovelPath(nv.ID, "/chapters/"+first[0]), reviewer.Token, nil), http.StatusOK, "")
	// the restored submission can still be decided
	Expect(t, decide(t, reviewer.Token, pending.ID, approvals([]string{chapters[10].ID})...), http.StatusOK, "")
}
