package mcp

import (
	"backend/internal/context"
	"backend/internal/processor"
	"backend/model"
	gocontext "context"
	"strings"
	"testing"

	sdk "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestManuscriptTools(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "月下")
	c := env.connect(env.token(author.ID, nil))

	var empty manuscriptOut
	c.ok("get_manuscript", map[string]any{"novelId": nv.ID}, &empty)
	if empty.Manuscript.NovelID != nv.ID || empty.Manuscript.Volumes == nil || len(empty.Manuscript.Volumes) != 0 {
		t.Fatalf("empty manuscript %+v", empty)
	}

	var v1, v2 volumeOut
	c.ok("create_volume", map[string]any{"novelId": nv.ID, "title": " 第一卷 "}, &v1)
	c.ok("create_volume", map[string]any{"novelId": nv.ID}, &v2)
	if v1.Volume.Title != "第一卷" || !v1.Volume.AiPending || v2.Volume.Title != "" {
		t.Fatalf("volumes %+v %+v", v1, v2)
	}
	c.fails("create_volume", map[string]any{"novelId": nv.ID, "title": strings.Repeat("x", 101)}, model.ErrCodeInvalidVolume)
	var renamed volumeOut
	c.ok("update_volume", map[string]any{"novelId": nv.ID, "volumeId": v2.Volume.ID, "title": "第二卷"}, &renamed)
	if renamed.Volume.Title != "第二卷" {
		t.Fatalf("renamed %+v", renamed)
	}
	c.fails("update_volume", map[string]any{"novelId": nv.ID, "volumeId": "ghost", "title": "x"}, model.ErrCodeVolumeNotFound)

	var ch1, ch2 chapterOut
	c.ok("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v1.Volume.ID, "title": "開端", "content": "月光如水。\n\n他抬頭。"}, &ch1)
	if ch1.Chapter.Status != model.ChapterStatusDraft || ch1.Chapter.Version != 1 || ch1.Chapter.WordCount != 9 || !ch1.Chapter.AiPending {
		t.Fatalf("chapter %+v", ch1)
	}
	c.ok("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v1.Volume.ID}, &ch2)
	c.fails("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": "ghost"}, model.ErrCodeInvalidChapter)
	r := c.fails("create_chapter", map[string]any{"novelId": nv.ID, "volumeId": v1.Volume.ID, "content": strings.Repeat("字", 100001)}, model.ErrCodeInvalidChapter)
	if !strings.Contains(r.text, "(field: content)") {
		t.Fatalf("field missing: %s", r.text)
	}

	var got chapterOut
	c.ok("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch1.Chapter.ID}, &got)
	if got.Chapter.Content != "月光如水。\n\n他抬頭。" {
		t.Fatalf("get %+v", got)
	}
	c.fails("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": "ghost"}, model.ErrCodeChapterNotFound)

	// partial update keeps the title; a stale version is a conflict
	var upd chapterOut
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch1.Chapter.ID, "version": 1, "content": "新的文字"}, &upd)
	if upd.Chapter.Title != "開端" || upd.Chapter.Content != "新的文字" || upd.Chapter.Version != 2 || upd.Chapter.Status != model.ChapterStatusDraft {
		t.Fatalf("update %+v", upd)
	}
	r = c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch1.Chapter.ID, "version": 1, "title": "x"}, model.ErrCodeChapterConflict)
	if !strings.Contains(r.text, "get_chapter") {
		t.Fatalf("hint missing: %s", r.text)
	}
	c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch1.Chapter.ID, "version": 2, "status": "finished"}, model.ErrCodeInvalidChapter)

	// reorder: move ch1 to volume 2, put volume 2 first
	var m manuscriptOut
	c.ok("reorder_manuscript", map[string]any{"novelId": nv.ID, "volumes": []map[string]any{
		{"id": v2.Volume.ID, "chapterIds": []string{ch1.Chapter.ID}},
		{"id": v1.Volume.ID, "chapterIds": []string{ch2.Chapter.ID}},
	}}, &m)
	if len(m.Manuscript.Volumes) != 2 || m.Manuscript.Volumes[0].ID != v2.Volume.ID || m.Manuscript.Volumes[0].Chapters[0].ID != ch1.Chapter.ID ||
		m.Manuscript.ChapterCount != 2 || m.Manuscript.WordCount != 4 || m.Manuscript.Volumes[0].WordCount != 4 {
		t.Fatalf("reordered %+v", m)
	}
	c.fails("reorder_manuscript", map[string]any{"novelId": nv.ID, "volumes": []map[string]any{
		{"id": v2.Volume.ID, "chapterIds": []string{ch1.Chapter.ID}},
	}}, model.ErrCodeManuscriptOrderMismatch)

	c.fails("delete_volume", map[string]any{"novelId": nv.ID, "volumeId": v1.Volume.ID}, model.ErrCodeVolumeNotEmpty)
	var del deletedOut
	c.ok("delete_chapter", map[string]any{"novelId": nv.ID, "chapterId": ch2.Chapter.ID}, &del)
	c.ok("delete_volume", map[string]any{"novelId": nv.ID, "volumeId": v1.Volume.ID}, &del)
	if !del.Deleted {
		t.Fatal("not deleted")
	}

	var overview overviewOut
	c.ok("get_novel_overview", map[string]any{"novelId": nv.ID}, &overview)
	if overview.Manuscript.VolumeCount != 1 || overview.Manuscript.ChapterCount != 1 || overview.Manuscript.WordCount != 4 ||
		overview.Novel.ChapterCount != 1 || overview.Novel.WordCount != 4 {
		t.Fatalf("overview %+v", overview.Manuscript)
	}

	// everything is recorded as the AI and marked
	page, _ := env.proc.ListMyRevisions(author.ID, nv.ID, contextRevisionQuery())
	targets := map[model.RevisionTarget]int{}
	for _, r := range page.Items {
		if r.Target == model.RevisionTargetNovel {
			continue // the author created the novel
		}
		if r.Actor.Kind != model.RevisionActorAI {
			t.Fatalf("revision by %s: %+v", r.Actor.Kind, r)
		}
		targets[r.Target]++
	}
	if targets[model.RevisionTargetVolume] != 4 || targets[model.RevisionTargetChapter] != 4 || targets[model.RevisionTargetManuscript] != 1 {
		t.Fatalf("revision targets %v", targets)
	}
	ms, _ := env.proc.GetMyManuscript(author.ID, nv.ID)
	if !ms.Volumes[0].AiPending || !ms.Volumes[0].Chapters[0].AiPending {
		t.Fatalf("marks %+v", ms)
	}
	// the author's save clears the chapter mark
	if _, errDetail := env.proc.UpdateMyChapter(processor.AuthorActor(author.ID), nv.ID, ch1.Chapter.ID,
		&model.RequestChapter{Version: 2, Title: "t", Content: "c"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	if ch, _ := env.proc.GetMyChapter(author.ID, nv.ID, ch1.Chapter.ID); ch.AiPending {
		t.Fatal("mark not cleared by the author's save")
	}
}

func TestManuscriptToolsScope(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	other, _ := env.user("other", true)
	a, b := env.novel(author.ID, "A"), env.novel(author.ID, "B")
	theirs := env.novel(other.ID, "theirs")
	vol, _ := env.proc.CreateMyVolume(processor.AuthorActor(author.ID), b.ID, &model.RequestVolume{Title: "v"})
	ch, _ := env.proc.CreateMyChapter(processor.AuthorActor(author.ID), b.ID, &model.RequestCreateChapter{VolumeID: vol.ID, Title: "c"})

	scoped := env.connect(env.token(author.ID, []string{a.ID}))
	for _, id := range []string{b.ID, theirs.ID} {
		scoped.fails("get_manuscript", map[string]any{"novelId": id}, model.ErrCodeNovelNotFound)
		scoped.fails("get_chapter", map[string]any{"novelId": id, "chapterId": ch.ID}, model.ErrCodeNovelNotFound)
		scoped.fails("create_volume", map[string]any{"novelId": id}, model.ErrCodeNovelNotFound)
		scoped.fails("update_chapter", map[string]any{"novelId": id, "chapterId": ch.ID, "version": 1, "content": "x"}, model.ErrCodeNovelNotFound)
		scoped.fails("delete_chapter", map[string]any{"novelId": id, "chapterId": ch.ID}, model.ErrCodeNovelNotFound)
		scoped.fails("delete_volume", map[string]any{"novelId": id, "volumeId": vol.ID}, model.ErrCodeNovelNotFound)
		scoped.fails("reorder_manuscript", map[string]any{"novelId": id, "volumes": []map[string]any{}}, model.ErrCodeNovelNotFound)
	}
	full := env.connect(env.token(author.ID, nil))
	full.fails("get_manuscript", map[string]any{"novelId": theirs.ID}, model.ErrCodeNovelNotFound)
	// a chapter of novel B is not found under novel A
	full.fails("get_chapter", map[string]any{"novelId": a.ID, "chapterId": ch.ID}, model.ErrCodeChapterNotFound)
	if got, _ := env.proc.GetMyChapter(author.ID, b.ID, ch.ID); got.Version != 1 || got.Content != "" {
		t.Fatalf("chapter changed: %+v", got)
	}
}

func TestDraftChapterPrompt(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	nv := env.novel(author.ID, "prompted")
	other := env.novel(author.ID, "other")
	c := env.connect(env.token(author.ID, []string{nv.ID}))

	res, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: "draft_chapter",
		Arguments: map[string]string{"novelId": nv.ID, "chapterId": "chap-1"}})
	if err != nil {
		t.Fatal(err)
	}
	text := res.Messages[0].Content.(*sdk.TextContent).Text
	for _, want := range []string{nv.ID, "chap-1", "update_chapter", "get_manuscript", "draft"} {
		if !strings.Contains(text, want) {
			t.Fatalf("prompt lacks %q: %s", want, text)
		}
	}
	if _, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: "draft_chapter",
		Arguments: map[string]string{"novelId": nv.ID}}); err == nil {
		t.Fatal("a prompt without chapterId must fail")
	}
	if _, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: "draft_chapter",
		Arguments: map[string]string{"novelId": other.ID, "chapterId": "x"}}); err == nil {
		t.Fatal("a novel outside the scope must fail")
	}
}

func contextRevisionQuery() context.RevisionQuery { return context.RevisionQuery{Limit: 100} }

func TestManuscriptToolsReviewWorkflow(t *testing.T) {
	env := newTestEnv(t)
	author, _ := env.user("writer", true)
	reviewer, _ := env.user("rev", false)
	// others see the display name, never the username
	if _, errDetail := env.proc.UpdateProfile(reviewer.ID, &model.RequestUpdateProfile{DisplayName: "審稿員"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	nv := env.novel(author.ID, "月下")
	actor := processor.AuthorActor(author.ID)
	vol, _ := env.proc.CreateMyVolume(actor, nv.ID, &model.RequestVolume{Title: "v"})
	var ids []string
	for i := range 10 {
		ch, errDetail := env.proc.CreateMyChapter(actor, nv.ID, &model.RequestCreateChapter{VolumeID: vol.ID, Title: "c", Content: strings.Repeat("字", i+1)})
		if errDetail != nil {
			t.Fatal(errDetail)
		}
		ids = append(ids, ch.ID)
	}
	sub, errDetail := env.proc.SubmitMyChapters(author.ID, nv.ID, &model.RequestSubmission{ChapterIDs: ids})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	c := env.connect(env.token(author.ID, nil))

	// a pending chapter is locked, with a hint to withdraw
	r := c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[0], "version": 1, "content": "AI"}, model.ErrCodeChapterInReview)
	if !strings.Contains(r.text, "withdraw") {
		t.Fatalf("hint missing: %s", r.text)
	}
	c.fails("delete_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[0]}, model.ErrCodeChapterInReview)
	// the status cannot be set any more
	c.fails("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[1], "version": 1, "status": "published"}, model.ErrCodeInvalidChapter)

	if _, errDetail := env.proc.DecideReviewSubmission(reviewer, sub.ID, &model.RequestReviewDecisions{Decisions: []model.RequestReviewDecision{
		{ChapterID: ids[0], Decision: model.ReviewDecisionApproved}, {ChapterID: ids[1], Decision: model.ReviewDecisionRejected, Feedback: "更多細節"},
	}}); errDetail != nil {
		t.Fatal(errDetail)
	}
	// the AI sees the feedback; editing a rejected chapter keeps it rejected,
	// editing an approved one sends it back to draft
	var got chapterOut
	c.ok("get_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[1]}, &got)
	if got.Chapter.Status != model.ChapterStatusRejected || got.Chapter.Review == nil || got.Chapter.Review.Feedback != "更多細節" || got.Chapter.Review.ReviewerName != "審稿員" {
		t.Fatalf("rejected chapter %+v", got.Chapter)
	}
	var upd chapterOut
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[1], "version": 1, "content": "改寫"}, &upd)
	if upd.Chapter.Status != model.ChapterStatusRejected {
		t.Fatalf("edited rejected %+v", upd.Chapter)
	}
	c.ok("update_chapter", map[string]any{"novelId": nv.ID, "chapterId": ids[0], "version": 1, "content": "改寫"}, &upd)
	if upd.Chapter.Status != model.ChapterStatusDraft {
		t.Fatalf("edited approved %+v", upd.Chapter)
	}

	res, err := c.session.GetPrompt(gocontext.Background(), &sdk.GetPromptParams{Name: "revise_from_review", Arguments: map[string]string{"novelId": nv.ID}})
	if err != nil {
		t.Fatal(err)
	}
	text := res.Messages[0].Content.(*sdk.TextContent).Text
	for _, want := range []string{nv.ID, "rejected", "review.feedback", "update_chapter"} {
		if !strings.Contains(text, want) {
			t.Fatalf("prompt lacks %q: %s", want, text)
		}
	}
}
