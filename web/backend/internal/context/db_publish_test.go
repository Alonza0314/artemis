package context

import (
	"backend/model"
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"
)

// contract tests of review submissions and publishing. They run for every
// implementation through TestDbContract.

var subSeq, fixtureSeq int

// publishFixture is a novel with one volume and n chapters with content.
type publishFixture struct {
	novel    *NovelRecord
	volume   *VolumeRecord
	chapters []*ChapterRecord
}

func newPublishFixture(t *testing.T, db DbIf, n int) *publishFixture {
	t.Helper()
	fixtureSeq++
	a := newAuthor(t, db, fmt.Sprintf("pub%d", fixtureSeq))
	f := &publishFixture{novel: mustCreateNovel(t, db, newNovelRec(a.ID, "n"))}
	f.volume = mustCreateVolume(t, db, newVolumeRec(f.novel.ID, "v"))
	for i := range n {
		f.chapters = append(f.chapters, mustCreateChapter(t, db, newChapterRec(f.novel.ID, f.volume.ID, fmt.Sprintf("c%d", i), fmt.Sprintf("text %d", i))))
	}
	return f
}

func newSubmission(novelID string, chapterIDs ...string) *SubmissionRecord {
	subSeq++
	s := &SubmissionRecord{ID: fmt.Sprintf("sub-%04d", subSeq), NovelID: novelID, CreatedAt: novelBase.Add(time.Duration(subSeq) * time.Minute)}
	for _, id := range chapterIDs {
		s.Items = append(s.Items, SubmissionItemRecord{ChapterID: id})
	}
	return s
}

func chapterStatus(t *testing.T, db DbIf, novelID, id string) model.ChapterStatus {
	t.Helper()
	c, err := db.GetChapter(novelID, id)
	if err != nil {
		t.Fatalf("get chapter %s: %v", id, err)
	}
	return c.Status
}

var publishContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"create submission: items in manuscript order, chapters pending, refusals", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 4)
		c := f.chapters
		before := mustGetNovel(t, db, f.novel.ID)
		// the check sees the novel and the chapters in order, and can refuse
		refuse := errors.New("refused")
		var seen []string
		err := db.CreateSubmission(newSubmission(f.novel.ID, c[0].ID), func(n *NovelRecord, chapters []*ChapterRecord) error {
			for _, ch := range chapters {
				seen = append(seen, ch.ID)
			}
			if n.ID != f.novel.ID {
				t.Errorf("check novel %s", n.ID)
			}
			return refuse
		})
		if !errors.Is(err, refuse) || !reflect.DeepEqual(seen, []string{c[0].ID, c[1].ID, c[2].ID, c[3].ID}) {
			t.Fatalf("check: %v %v", err, seen)
		}
		if chapterStatus(t, db, f.novel.ID, c[0].ID) != model.ChapterStatusDraft {
			t.Fatal("refused submission changed the chapter")
		}
		s := newSubmission(f.novel.ID, c[2].ID, c[0].ID)
		if err := db.CreateSubmission(s, nil); err != nil {
			t.Fatalf("create: %v", err)
		}
		if s.Status != model.SubmissionStatusPending || len(s.Items) != 2 || s.Items[0].ChapterID != c[0].ID || s.Items[1].ChapterID != c[2].ID ||
			s.Items[0].ChapterTitle != "c0" || s.Items[0].WordCount != c[0].WordCount || s.Items[0].PrevStatus != model.ChapterStatusDraft ||
			s.Items[0].Decision != model.ReviewDecisionPending {
			t.Fatalf("stored submission %+v", s)
		}
		got, err := db.GetSubmission(s.ID)
		if err != nil || !reflect.DeepEqual(got, s) {
			t.Fatalf("get: %+v %v", got, err)
		}
		for _, id := range []string{c[0].ID, c[2].ID} {
			ch, _ := db.GetChapter(f.novel.ID, id)
			if ch.Status != model.ChapterStatusPending || ch.Version != 1 {
				t.Fatalf("chapter %s: %+v", id, ch)
			}
		}
		if after := mustGetNovel(t, db, f.novel.ID); !after.UpdatedAt.Equal(before.UpdatedAt) {
			t.Fatal("submitting bumped the novel's updatedAt")
		}
		for name, tc := range map[string]struct {
			s    *SubmissionRecord
			want error
		}{
			"pending chapter": {newSubmission(f.novel.ID, c[0].ID), ErrChapterNotSubmittable},
			"twice":           {newSubmission(f.novel.ID, c[1].ID, c[1].ID), ErrChapterNotSubmittable},
			"unknown chapter": {newSubmission(f.novel.ID, "ghost"), ErrChapterNotFound},
			"empty":           {newSubmission(f.novel.ID), ErrEmptySubmission},
			"missing novel":   {newSubmission("ghost", c[1].ID), ErrNovelNotFound},
		} {
			if err := db.CreateSubmission(tc.s, nil); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", name, err, tc.want)
			}
		}
		if chapterStatus(t, db, f.novel.ID, c[1].ID) != model.ChapterStatusDraft {
			t.Fatal("refused submission changed chapter 1")
		}
	}},
	{"pending chapters are locked; reorder still works", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 2)
		c := f.chapters
		if err := db.CreateSubmission(newSubmission(f.novel.ID, c[0].ID), nil); err != nil {
			t.Fatal(err)
		}
		called := false
		if _, err := db.UpdateChapter(f.novel.ID, c[0].ID, 1, func(r *ChapterRecord) error { called = true; return nil }); !errors.Is(err, ErrChapterInReview) || called {
			t.Fatalf("update pending: %v (mutate called %v)", err, called)
		}
		if err := db.DeleteChapter(f.novel.ID, c[0].ID, novelBase); !errors.Is(err, ErrChapterInReview) {
			t.Fatalf("delete pending: %v", err)
		}
		if err := db.ReorderManuscript(f.novel.ID, []VolumeOrder{{f.volume.ID, []string{c[1].ID, c[0].ID}}}, novelBase); err != nil {
			t.Fatalf("reorder: %v", err)
		}
		// UpdateChapter keeps the workflow fields and only lets the status
		// go to draft
		if _, err := db.UpdateChapter(f.novel.ID, c[1].ID, 1, func(r *ChapterRecord) error { r.Status = model.ChapterStatusApproved; return nil }); !errors.Is(err, ErrImmutableField) {
			t.Fatalf("status change: %v", err)
		}
		upd, err := db.UpdateChapter(f.novel.ID, c[1].ID, 1, func(r *ChapterRecord) error {
			r.Review = &ChapterReviewRecord{Decision: model.ReviewDecisionApproved}
			r.PublishedAt, r.PublishedTitle, r.PublishedContent = novelBase, "x", "y"
			return nil
		})
		if err != nil || upd.Review != nil || upd.IsPublished() || upd.PublishedTitle != "" {
			t.Fatalf("workflow fields: %+v %v", upd, err)
		}
	}},
	{"decide: approve and reject, review on the chapter, closes when done, all-or-nothing", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 3)
		c := f.chapters
		s := newSubmission(f.novel.ID, c[0].ID, c[1].ID, c[2].ID)
		if err := db.CreateSubmission(s, nil); err != nil {
			t.Fatal(err)
		}
		at := novelBase.Add(time.Hour)
		for name, tc := range map[string]struct {
			d    []ReviewDecisionInput
			want error
		}{
			"bad decision":  {[]ReviewDecisionInput{{c[0].ID, model.ReviewDecisionPending, ""}}, ErrInvalidReviewDecision},
			"not in it":     {[]ReviewDecisionInput{{c[0].ID, model.ReviewDecisionApproved, ""}, {"ghost", model.ReviewDecisionApproved, ""}}, ErrReviewItemNotFound},
			"decided twice": {[]ReviewDecisionInput{{c[0].ID, model.ReviewDecisionApproved, ""}, {c[0].ID, model.ReviewDecisionRejected, "x"}}, ErrReviewItemDecided},
			"no submission": {[]ReviewDecisionInput{{c[0].ID, model.ReviewDecisionApproved, ""}}, ErrSubmissionNotFound},
		} {
			id := s.ID
			if name == "no submission" {
				id = "ghost"
			}
			if _, err := db.DecideSubmission(id, "rev", tc.d, at); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", name, err, tc.want)
			}
		}
		if chapterStatus(t, db, f.novel.ID, c[0].ID) != model.ChapterStatusPending {
			t.Fatal("refused decision changed a chapter")
		}
		got, err := db.DecideSubmission(s.ID, "rev", []ReviewDecisionInput{
			{c[0].ID, model.ReviewDecisionApproved, ""}, {c[1].ID, model.ReviewDecisionRejected, "fix it"},
		}, at)
		if err != nil || got.Status != model.SubmissionStatusPending || got.Items[0].Decision != model.ReviewDecisionApproved ||
			got.Items[1].Feedback != "fix it" || got.Items[1].ReviewerID != "rev" || !got.Items[1].DecidedAt.Equal(at) ||
			got.Items[2].Decision != model.ReviewDecisionPending {
			t.Fatalf("decide: %+v %v", got, err)
		}
		r1, _ := db.GetChapter(f.novel.ID, c[1].ID)
		if r1.Status != model.ChapterStatusRejected || r1.Review == nil || r1.Review.Feedback != "fix it" || r1.Review.SubmissionID != s.ID ||
			r1.Review.ReviewerID != "rev" || r1.Version != 1 {
			t.Fatalf("rejected chapter: %+v", r1)
		}
		if chapterStatus(t, db, f.novel.ID, c[0].ID) != model.ChapterStatusApproved {
			t.Fatal("approved chapter")
		}
		if _, err := db.DecideSubmission(s.ID, "rev", []ReviewDecisionInput{{c[0].ID, model.ReviewDecisionRejected, "x"}}, at); !errors.Is(err, ErrReviewItemDecided) {
			t.Fatalf("decide again: %v", err)
		}
		if list, _ := db.ListPendingSubmissions(); len(list) != 1 {
			t.Fatalf("pending list: %d", len(list))
		}
		got, err = db.DecideSubmission(s.ID, "rev", []ReviewDecisionInput{{c[2].ID, model.ReviewDecisionApproved, ""}}, at.Add(time.Minute))
		if err != nil || got.Status != model.SubmissionStatusClosed || !got.ClosedAt.Equal(at.Add(time.Minute)) {
			t.Fatalf("last decision: %+v %v", got, err)
		}
		if list, _ := db.ListPendingSubmissions(); len(list) != 0 {
			t.Fatalf("pending after close: %d", len(list))
		}
	}},
	{"withdraw: chapters back to their previous status, closed, refusals", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 2)
		c := f.chapters
		first := newSubmission(f.novel.ID, c[0].ID, c[1].ID)
		if err := db.CreateSubmission(first, nil); err != nil {
			t.Fatal(err)
		}
		at := novelBase.Add(time.Hour)
		if _, err := db.DecideSubmission(first.ID, "rev", []ReviewDecisionInput{{c[0].ID, model.ReviewDecisionRejected, "no"}, {c[1].ID, model.ReviewDecisionApproved, ""}}, at); err != nil {
			t.Fatal(err)
		}
		second := newSubmission(f.novel.ID, c[0].ID)
		if err := db.CreateSubmission(second, nil); err != nil {
			t.Fatal(err)
		}
		if second.Items[0].PrevStatus != model.ChapterStatusRejected {
			t.Fatalf("prev status %+v", second.Items[0])
		}
		if _, err := db.WithdrawSubmission("other", second.ID, at); !errors.Is(err, ErrSubmissionNotFound) {
			t.Fatalf("other novel: %v", err)
		}
		if _, err := db.WithdrawSubmission(f.novel.ID, "ghost", at); !errors.Is(err, ErrSubmissionNotFound) {
			t.Fatalf("ghost: %v", err)
		}
		got, err := db.WithdrawSubmission(f.novel.ID, second.ID, at)
		if err != nil || got.Status != model.SubmissionStatusClosed || got.Items[0].Decision != model.ReviewDecisionWithdrawn || !got.ClosedAt.Equal(at) {
			t.Fatalf("withdraw: %+v %v", got, err)
		}
		if chapterStatus(t, db, f.novel.ID, c[0].ID) != model.ChapterStatusRejected {
			t.Fatal("withdrawn chapter not back to rejected")
		}
		if _, err := db.WithdrawSubmission(f.novel.ID, second.ID, at); !errors.Is(err, ErrSubmissionClosed) {
			t.Fatalf("withdraw closed: %v", err)
		}
		if _, err := db.WithdrawSubmission(f.novel.ID, first.ID, at); !errors.Is(err, ErrSubmissionClosed) {
			t.Fatalf("withdraw decided: %v", err)
		}
		list, err := db.ListSubmissions(f.novel.ID)
		if err != nil || len(list) != 2 || list[0].ID != second.ID || list[1].ID != first.ID {
			t.Fatalf("list newest first: %+v %v", list, err)
		}
		if _, err := db.ListSubmissions("ghost"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("list ghost: %v", err)
		}
		if _, err := db.GetSubmission("ghost"); !errors.Is(err, ErrSubmissionNotFound) {
			t.Fatalf("get ghost: %v", err)
		}
	}},
	{"publish: copy, counts, listing, edits keep the published copy", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 3)
		c := f.chapters
		s := newSubmission(f.novel.ID, c[0].ID, c[1].ID, c[2].ID)
		if err := db.CreateSubmission(s, nil); err != nil {
			t.Fatal(err)
		}
		if err := db.PublishChapters(f.novel.ID, []string{c[0].ID}, novelBase, nil); !errors.Is(err, ErrChapterNotApproved) {
			t.Fatalf("publish pending: %v", err)
		}
		if _, err := db.DecideSubmission(s.ID, "rev", []ReviewDecisionInput{
			{c[0].ID, model.ReviewDecisionApproved, ""}, {c[1].ID, model.ReviewDecisionApproved, ""}, {c[2].ID, model.ReviewDecisionRejected, "x"},
		}, novelBase); err != nil {
			t.Fatal(err)
		}
		at := novelBase.Add(2 * time.Hour)
		for name, tc := range map[string]struct {
			ids  []string
			want error
		}{
			"rejected": {[]string{c[0].ID, c[2].ID}, ErrChapterNotApproved},
			"twice":    {[]string{c[0].ID, c[0].ID}, ErrChapterNotApproved},
			"unknown":  {[]string{"ghost"}, ErrChapterNotFound},
		} {
			if err := db.PublishChapters(f.novel.ID, tc.ids, at, nil); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", name, err, tc.want)
			}
		}
		if err := db.PublishChapters("ghost", nil, at, nil); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("ghost novel: %v", err)
		}
		refuse := errors.New("no")
		if err := db.PublishChapters(f.novel.ID, []string{c[0].ID}, at, func(*NovelRecord, []*ChapterRecord) (bool, error) { return false, refuse }); !errors.Is(err, refuse) {
			t.Fatalf("check: %v", err)
		}
		// list = false: published but not listed
		if err := db.PublishChapters(f.novel.ID, []string{c[0].ID}, at, func(*NovelRecord, []*ChapterRecord) (bool, error) { return false, nil }); err != nil {
			t.Fatal(err)
		}
		n := mustGetNovel(t, db, f.novel.ID)
		if !n.ListedAt.IsZero() || n.PublishedChapterCount != 1 || n.PublishedWordCount != c[0].WordCount || !n.LastPublishedAt.Equal(at) {
			t.Fatalf("after first publish: %+v", n)
		}
		if listed, _ := db.ListListedNovels(); len(listed) != 0 {
			t.Fatalf("listed too early: %d", len(listed))
		}
		later := at.Add(time.Hour)
		if err := db.PublishChapters(f.novel.ID, []string{c[1].ID}, later, func(*NovelRecord, []*ChapterRecord) (bool, error) { return true, nil }); err != nil {
			t.Fatal(err)
		}
		n = mustGetNovel(t, db, f.novel.ID)
		if !n.ListedAt.Equal(later) || n.PublishedChapterCount != 2 || !n.LastPublishedAt.Equal(later) {
			t.Fatalf("after listing: %+v", n)
		}
		listed, err := db.ListListedNovels()
		if err != nil || len(listed) != 1 || listed[0].ID != f.novel.ID || listed[0].PublishedChapterCount != 2 {
			t.Fatalf("listed: %+v %v", listed, err)
		}
		// listing is sticky: UpdateNovel cannot unset it, list again keeps
		// the first time
		if upd, err := db.UpdateNovel(f.novel.ID, func(r *NovelRecord) error { r.ListedAt = time.Time{}; return nil }); err != nil || !upd.ListedAt.Equal(later) {
			t.Fatalf("update novel: %+v %v", upd, err)
		}
		p0, _ := db.GetChapter(f.novel.ID, c[0].ID)
		if p0.Status != model.ChapterStatusPublished || p0.PublishedTitle != "c0" || p0.PublishedContent != c[0].Content ||
			!p0.PublishedAt.Equal(at) || p0.PublishedWordCount != c[0].WordCount || p0.HasUnpublishedChanges || p0.Version != 1 {
			t.Fatalf("published chapter: %+v", p0)
		}
		// an edit keeps the published copy and flags the difference
		upd, err := db.UpdateChapter(f.novel.ID, c[0].ID, 1, func(r *ChapterRecord) error {
			r.Content, r.Status = "new words", model.ChapterStatusDraft
			return nil
		})
		if err != nil || upd.PublishedContent != c[0].Content || !upd.HasUnpublishedChanges || upd.Status != model.ChapterStatusDraft {
			t.Fatalf("edit published: %+v %v", upd, err)
		}
		list, _ := db.ListChapters(f.novel.ID)
		if list[0].PublishedContent != "" || list[0].PublishedTitle != "c0" || !list[0].HasUnpublishedChanges || list[0].PublishedWordCount != c[0].WordCount {
			t.Fatalf("listed chapter: %+v", list[0])
		}
		// deleting a published chapter removes it from the counts
		if err := db.DeleteChapter(f.novel.ID, c[0].ID, later); err != nil {
			t.Fatal(err)
		}
		if n := mustGetNovel(t, db, f.novel.ID); n.PublishedChapterCount != 1 || n.ListedAt.IsZero() {
			t.Fatalf("after delete: %+v", n)
		}
		// a chapter created later starts as a draft whatever the caller sets
		nc := newChapterRec(f.novel.ID, f.volume.ID, "new", "x")
		nc.Status, nc.PublishedAt, nc.Review = model.ChapterStatusPublished, later, &ChapterReviewRecord{}
		mustCreateChapter(t, db, nc)
		if got, _ := db.GetChapter(f.novel.ID, nc.ID); got.Status != model.ChapterStatusDraft || got.IsPublished() || got.Review != nil {
			t.Fatalf("new chapter: %+v", got)
		}
	}},
	{"delete novel removes its submissions; snapshot and restore of submissions", func(t *testing.T, db DbIf) {
		f := newPublishFixture(t, db, 2)
		g := newPublishFixture(t, db, 1)
		s1 := newSubmission(f.novel.ID, f.chapters[0].ID)
		s2 := newSubmission(g.novel.ID, g.chapters[0].ID)
		for _, s := range []*SubmissionRecord{s1, s2} {
			if err := db.CreateSubmission(s, nil); err != nil {
				t.Fatal(err)
			}
		}
		if _, err := db.DecideSubmission(s1.ID, "rev", []ReviewDecisionInput{{f.chapters[0].ID, model.ReviewDecisionApproved, ""}}, novelBase); err != nil {
			t.Fatal(err)
		}
		if err := db.PublishChapters(f.novel.ID, []string{f.chapters[0].ID}, novelBase, func(*NovelRecord, []*ChapterRecord) (bool, error) { return true, nil }); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot()
		if err != nil || len(snap.Submissions) != 2 {
			t.Fatalf("snapshot: %+v %v", snap.Submissions, err)
		}
		fresh := dbFactories["bbolt"](t)
		t.Cleanup(func() { _ = fresh.Release() })
		if err := fresh.Restore(snap); err != nil {
			t.Fatalf("restore: %v", err)
		}
		again, _ := fresh.Snapshot()
		if !reflect.DeepEqual(again.Submissions, snap.Submissions) || !reflect.DeepEqual(again.Chapters, snap.Chapters) ||
			!reflect.DeepEqual(again.Novels, snap.Novels) {
			t.Fatal("round trip mismatch")
		}
		if n := mustGetNovel(t, fresh, f.novel.ID); n.ListedAt.IsZero() || n.PublishedChapterCount != 1 {
			t.Fatalf("restored novel: %+v", n)
		}
		if pend, _ := fresh.ListPendingSubmissions(); len(pend) != 1 || pend[0].ID != s2.ID {
			t.Fatalf("restored pending: %+v", pend)
		}
		for name, edit := range map[string]func(s *Snapshot){
			"orphan": func(s *Snapshot) { s.Submissions[0].NovelID = "ghost" },
			"duplicate": func(s *Snapshot) {
				c := *s.Submissions[0]
				c.NovelID = s.Submissions[1].NovelID
				s.Submissions = append(s.Submissions, &c)
			},
		} {
			s, _ := db.Snapshot()
			edit(s)
			want := ErrOrphanSubmission
			if name == "duplicate" {
				want = ErrDuplicateSubmission
			}
			if err := fresh.Restore(s); !errors.Is(err, want) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		if err := db.DeleteNovel(g.novel.ID); err != nil {
			t.Fatal(err)
		}
		if _, err := db.GetSubmission(s2.ID); !errors.Is(err, ErrSubmissionNotFound) {
			t.Fatalf("submission of deleted novel: %v", err)
		}
		if snap, _ := db.Snapshot(); len(snap.Submissions) != 1 || snap.Submissions[0].ID != s1.ID {
			t.Fatalf("left over: %+v", snap.Submissions)
		}
	}},
}
