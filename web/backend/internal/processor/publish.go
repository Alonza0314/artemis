package processor

// Chapter review and publishing: the author submits chapters (送審), a
// reviewer approves or rejects them with feedback, the author publishes
// approved chapters, and listed novels appear in explore for every member.
// None of this is novel data: it records no revisions and the AI cannot do
// it (no MCP tools).

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	// firstChaptersTogether is how many chapters at the start of a novel must
	// be submitted and published together before it is listed
	firstChaptersTogether = 10
	// maxSubmissionChapters is the most chapters in one submission
	maxSubmissionChapters = 50
	// maxReviewFeedbackLen is the most runes of a reviewer's feedback
	maxReviewFeedbackLen = 2000
	// explore paging
	defaultExplorePageSize = 20
	maxExplorePageSize     = 50
)

// ---- errors ----

func errChapterNotSubmittable(chapterID, reason string) *model.ErrorDetail {
	e := newError(http.StatusConflict, model.ErrCodeChapterNotSubmittable, fmt.Sprintf("Chapter %s cannot be submitted: %s", chapterID, reason))
	e.Field = chapterID
	return e
}

func errChapterNotApproved(chapterID string) *model.ErrorDetail {
	e := newError(http.StatusConflict, model.ErrCodeChapterNotApproved, fmt.Sprintf("Chapter %s is not approved", chapterID))
	e.Field = chapterID
	return e
}

func errFirstChaptersTogether(detail string) *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeFirstChaptersTogether, detail)
}

func errInvalidSubmission(detail string) *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeInvalidSubmission, "Invalid submission: "+detail)
}

func errSubmissionNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeSubmissionNotFound, "Submission not found")
}

func errInvalidReview(field, detail string) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidReview, "Invalid review: "+detail)
	e.Field = field
	return e
}

// detailError carries an ErrorDetail out of a DB check callback.
type detailError struct{ d *model.ErrorDetail }

func (e *detailError) Error() string { return e.d.Detail }

// publishStoreError maps a storage error of a workflow operation.
func (p *Processor) publishStoreError(err error, what string) *model.ErrorDetail {
	var de *detailError
	switch {
	case errors.As(err, &de):
		return de.d
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrSubmissionNotFound):
		return errSubmissionNotFound()
	case errors.Is(err, context.ErrSubmissionClosed):
		return newError(http.StatusConflict, model.ErrCodeSubmissionClosed, "The submission is closed already")
	case errors.Is(err, context.ErrChapterNotSubmittable), errors.Is(err, context.ErrEmptySubmission):
		return newError(http.StatusConflict, model.ErrCodeChapterNotSubmittable, "A chapter cannot be submitted; reload the manuscript")
	case errors.Is(err, context.ErrChapterNotApproved):
		return newError(http.StatusConflict, model.ErrCodeChapterNotApproved, "A chapter is not approved; reload the manuscript")
	case errors.Is(err, context.ErrReviewItemNotFound):
		return errInvalidReview("chapterId", "a chapter is not in the submission")
	case errors.Is(err, context.ErrInvalidReviewDecision):
		return errInvalidReview("decision", "decision must be approved or rejected")
	case errors.Is(err, context.ErrReviewItemDecided):
		return newError(http.StatusConflict, model.ErrCodeReviewItemDecided, "A chapter of the submission was decided or withdrawn already; reload it")
	case errors.Is(err, context.ErrChapterNotFound):
		return errChapterNotFound()
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// ---- public names ----

// nameCache resolves users to the name others see, loading each user once
// per request.
type nameCache struct {
	p      *Processor
	users  map[string]*context.UserRecord
	names  map[string]string
	levels map[string]model.LevelSummary
}

func (p *Processor) newNameCache() *nameCache {
	return &nameCache{p: p, users: map[string]*context.UserRecord{}, names: map[string]string{}, levels: map[string]model.LevelSummary{}}
}

// authorLevel is the author-track level of userID, loaded once.
func (nc *nameCache) authorLevel(userID string) model.LevelSummary {
	if l, ok := nc.levels[userID]; ok {
		return l
	}
	l := nc.p.authorLevelOf(userID)
	nc.levels[userID] = l
	return l
}

// user returns userID, nil when it does not exist.
func (nc *nameCache) user(userID string) *context.UserRecord {
	if u, ok := nc.users[userID]; ok {
		return u
	}
	u, err := nc.p.GetUserByID(userID)
	if err != nil {
		if !errors.Is(err, context.ErrUserNotFound) {
			nc.p.ProcLog.Warnf("Failed to load user %s: %v", userID, err)
		}
		u = nil
	}
	nc.users[userID] = u
	return u
}

// name is the public name of userID: the pen name of their author profile,
// else their public display name ("" for an unknown user or one without a
// public name). Usernames, ids and emails are never shown to other members.
func (nc *nameCache) name(userID string) string {
	if userID == "" {
		return ""
	}
	if n, ok := nc.names[userID]; ok {
		return n
	}
	name := ""
	if u := nc.user(userID); u != nil {
		name = publicDisplayName(u)
		if prof, err := nc.p.GetAuthorProfile(userID); err == nil && strings.TrimSpace(prof.PenName) != "" {
			name = prof.PenName
		}
	}
	nc.names[userID] = name
	return name
}

// publicDisplayName is the display name of u as other members see it: ""
// when it is empty or the same as the username (case-insensitively; the
// display name defaults to the username), since a username is half of a
// sign-in and is never shown to others. The UI shows a neutral placeholder
// for "".
func publicDisplayName(u *context.UserRecord) string {
	d := strings.TrimSpace(u.DisplayName)
	if d == "" || strings.EqualFold(d, strings.TrimSpace(u.Username)) {
		return ""
	}
	return d
}

// ---- models ----

// chapterSummary is the author's table-of-contents view of c with the
// reviewer's public name (AiPending false).
func (p *Processor) chapterSummary(c *context.ChapterRecord, names *nameCache) model.ChapterSummary {
	s := c.ToSummary()
	if s.Review != nil && c.Review != nil {
		if names == nil {
			names = p.newNameCache()
		}
		s.Review.ReviewerName = names.name(c.Review.ReviewerID)
	}
	return s
}

// chapterModel is the author's view of c with its content.
func (p *Processor) chapterModel(c *context.ChapterRecord, names *nameCache) model.Chapter {
	return model.Chapter{ChapterSummary: p.chapterSummary(c, names), Content: c.Content}
}

func timePtr(t time.Time) *time.Time {
	if t.IsZero() {
		return nil
	}
	return &t
}

func (p *Processor) submissionModel(s *context.SubmissionRecord, n *context.NovelRecord, names *nameCache) model.Submission {
	m := model.Submission{
		ID: s.ID, NovelID: s.NovelID, Status: s.Status, CreatedAt: s.CreatedAt, ClosedAt: timePtr(s.ClosedAt),
		Items: make([]model.SubmissionItem, 0, len(s.Items)),
	}
	if n != nil {
		m.NovelTitle, m.AuthorName = n.Title, names.name(n.AuthorID)
	}
	for _, it := range s.Items {
		m.Items = append(m.Items, model.SubmissionItem{
			ChapterID: it.ChapterID, ChapterTitle: it.ChapterTitle, WordCount: it.WordCount,
			Decision: it.Decision, Feedback: it.Feedback, ReviewerName: names.name(it.ReviewerID),
			DecidedAt: timePtr(it.DecidedAt),
		})
	}
	return m
}

func pendingItems(s *context.SubmissionRecord) int {
	n := 0
	for _, it := range s.Items {
		if it.Decision == model.ReviewDecisionPending {
			n++
		}
	}
	return n
}

// ---- author: submissions and publishing ----

// checkChapterIDs checks a list of chapter ids of a workflow request: not
// empty, at most limit, no duplicates; bad answers its error.
func checkChapterIDs(ids []string, limit int, bad func(detail string) *model.ErrorDetail) *model.ErrorDetail {
	if len(ids) == 0 {
		return bad("chapterIds must name at least one chapter")
	}
	if len(ids) > limit {
		return bad(fmt.Sprintf("at most %d chapters at once", limit))
	}
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		if _, dup := seen[id]; dup {
			return bad(fmt.Sprintf("chapter %s is listed twice", id))
		}
		seen[id] = struct{}{}
	}
	return nil
}

// SubmitMyChapters sends req.ChapterIDs of novelID (owned by userID) to
// review. Every chapter must be draft or rejected with content (409
// CHAPTER_NOT_SUBMITTABLE); before the novel is listed the submission must be
// exactly the chapters among the first 10 that are not approved or published
// yet, and the novel needs at least 10 chapters (409 FIRST_CHAPTERS_TOGETHER).
// At most 50 chapters (400 INVALID_SUBMISSION).
func (p *Processor) SubmitMyChapters(userID, novelID string, req *model.RequestSubmission) (*model.Submission, *model.ErrorDetail) {
	n, errDetail := p.ownedNovel(userID, novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	if errDetail := checkChapterIDs(req.ChapterIDs, maxSubmissionChapters, errInvalidSubmission); errDetail != nil {
		return nil, errDetail
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate submission id: %v", err)
		return nil, errInternal("Failed to create submission")
	}
	sub := &context.SubmissionRecord{ID: id, NovelID: novelID, CreatedAt: time.Now().UTC()}
	for _, cid := range req.ChapterIDs {
		sub.Items = append(sub.Items, context.SubmissionItemRecord{ChapterID: cid})
	}
	err = p.CreateSubmission(sub, func(n *context.NovelRecord, chapters []*context.ChapterRecord) error {
		if d := checkSubmittable(n, chapters, req.ChapterIDs); d != nil {
			return &detailError{d}
		}
		return nil
	})
	if err != nil {
		return nil, p.publishStoreError(err, "create submission")
	}
	m := p.submissionModel(sub, n, p.newNameCache())
	return &m, nil
}

// checkSubmittable applies the submission rules to ids against the novel's
// chapters (in manuscript order).
func checkSubmittable(n *context.NovelRecord, chapters []*context.ChapterRecord, ids []string) *model.ErrorDetail {
	if n.ListedAt.IsZero() && len(chapters) < firstChaptersTogether {
		return errFirstChaptersTogether(fmt.Sprintf(
			"The first %d chapters are reviewed together: the novel has %d chapters, write at least %d before submitting",
			firstChaptersTogether, len(chapters), firstChaptersTogether))
	}
	byID := make(map[string]*context.ChapterRecord, len(chapters))
	for _, c := range chapters {
		byID[c.ID] = c
	}
	for _, id := range ids {
		c, ok := byID[id]
		switch {
		case !ok:
			return errChapterNotSubmittable(id, "it is not a chapter of this novel")
		case c.Status.Normalize() != model.ChapterStatusDraft && c.Status != model.ChapterStatusRejected:
			return errChapterNotSubmittable(id, fmt.Sprintf("it is %s (only draft or rejected chapters can be submitted)", c.Status))
		case c.WordCount == 0:
			return errChapterNotSubmittable(id, "it has no content")
		}
	}
	if n.ListedAt.IsZero() {
		want := map[string]struct{}{}
		for _, c := range chapters[:firstChaptersTogether] {
			if c.Status != model.ChapterStatusApproved && c.Status != model.ChapterStatusPublished {
				want[c.ID] = struct{}{}
			}
		}
		same := len(want) == len(ids)
		for _, id := range ids {
			if _, ok := want[id]; !ok {
				same = false
			}
		}
		if !same {
			return errFirstChaptersTogether(fmt.Sprintf(
				"Before the novel is listed, the first %d chapters are reviewed together: submit exactly those of them that are not approved or published yet",
				firstChaptersTogether))
		}
	}
	return nil
}

// ListMySubmissions returns the submissions of novelID (owned by userID),
// newest first.
func (p *Processor) ListMySubmissions(userID, novelID string) ([]model.Submission, *model.ErrorDetail) {
	n, errDetail := p.ownedNovel(userID, novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	subs, err := p.ListSubmissions(novelID)
	if err != nil {
		return nil, p.publishStoreError(err, "load submissions")
	}
	names := p.newNameCache()
	out := make([]model.Submission, 0, len(subs))
	for _, s := range subs {
		out = append(out, p.submissionModel(s, n, names))
	}
	return out, nil
}

// WithdrawMySubmission closes submissionID of novelID (owned by userID): its
// pending chapters go back to the status they had before.
func (p *Processor) WithdrawMySubmission(userID, novelID, submissionID string) (*model.Submission, *model.ErrorDetail) {
	n, errDetail := p.ownedNovel(userID, novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	sub, err := p.WithdrawSubmission(novelID, submissionID, time.Now().UTC())
	if err != nil {
		return nil, p.publishStoreError(err, "withdraw submission")
	}
	m := p.submissionModel(sub, n, p.newNameCache())
	return &m, nil
}

// PublishMyChapters publishes the approved req.ChapterIDs of novelID (owned
// by userID). Before the novel is listed the request must include every one
// of the first 10 chapters that is not published yet (409
// FIRST_CHAPTERS_TOGETHER); then the novel is listed.
func (p *Processor) PublishMyChapters(userID, novelID string, req *model.RequestPublishChapters) (*model.Manuscript, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	if errDetail := checkChapterIDs(req.ChapterIDs, context.MaxChaptersPerNovel, errInvalidRequest); errDetail != nil {
		return nil, errDetail
	}
	err := p.PublishChapters(novelID, req.ChapterIDs, time.Now().UTC(), func(n *context.NovelRecord, chapters []*context.ChapterRecord) (bool, error) {
		byID := make(map[string]*context.ChapterRecord, len(chapters))
		for _, c := range chapters {
			byID[c.ID] = c
		}
		requested := make(map[string]struct{}, len(req.ChapterIDs))
		for _, id := range req.ChapterIDs {
			if c, ok := byID[id]; !ok || c.Status != model.ChapterStatusApproved {
				return false, &detailError{errChapterNotApproved(id)}
			}
			requested[id] = struct{}{}
		}
		if !n.ListedAt.IsZero() {
			return false, nil
		}
		together := errFirstChaptersTogether(fmt.Sprintf(
			"Before the novel is listed, the first %d chapters are published together: publish all of them that are not published yet",
			firstChaptersTogether))
		if len(chapters) < firstChaptersTogether {
			return false, &detailError{together}
		}
		for _, c := range chapters[:firstChaptersTogether] {
			if _, ok := requested[c.ID]; !ok && c.Status != model.ChapterStatusPublished {
				return false, &detailError{together}
			}
		}
		return true, nil
	})
	if err != nil {
		return nil, p.publishStoreError(err, "publish chapters")
	}
	p.creditPublished(userID, novelID, req.ChapterIDs)
	return p.manuscriptModel(novelID)
}

// ---- review ----

// GetReviewQueue returns the pending submissions, oldest first.
func (p *Processor) GetReviewQueue(reviewerID string) (*model.ReviewQueue, *model.ErrorDetail) {
	subs, err := p.ListPendingSubmissions()
	if err != nil {
		return nil, p.publishStoreError(err, "load the review queue")
	}
	names := p.newNameCache()
	q := &model.ReviewQueue{Items: make([]model.ReviewItem, 0, len(subs))}
	for _, s := range subs {
		n, err := p.GetNovel(s.NovelID)
		if err != nil {
			p.ProcLog.Warnf("Review queue: submission %s of missing novel %s: %v", s.ID, s.NovelID, err)
			continue
		}
		q.Items = append(q.Items, model.ReviewItem{
			ID: s.ID, Kind: model.ReviewItemKindChapters, NovelID: n.ID, Title: n.Title,
			AuthorName: names.name(n.AuthorID), ChapterCount: pendingItems(s), OwnNovel: n.AuthorID == reviewerID,
			CreatedAt: s.CreatedAt,
		})
	}
	return q, nil
}

// reviewSubmission loads submissionID with its novel.
func (p *Processor) reviewSubmission(submissionID string) (*context.SubmissionRecord, *context.NovelRecord, *model.ErrorDetail) {
	s, err := p.GetSubmission(submissionID)
	if err != nil {
		return nil, nil, p.publishStoreError(err, "load submission")
	}
	n, err := p.GetNovel(s.NovelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, nil, errSubmissionNotFound()
		}
		return nil, nil, p.publishStoreError(err, "load submission")
	}
	return s, n, nil
}

func (p *Processor) reviewSubmissionModel(reviewerID string, s *context.SubmissionRecord, n *context.NovelRecord) (*model.ReviewSubmission, *model.ErrorDetail) {
	names := p.newNameCache()
	vols, err := p.ListVolumes(n.ID)
	if err != nil {
		return nil, p.manuscriptStoreError(err, "load volumes")
	}
	volTitles := make(map[string]string, len(vols))
	for _, v := range vols {
		volTitles[v.ID] = v.Title
	}
	base := p.submissionModel(s, n, names)
	m := &model.ReviewSubmission{
		ID: s.ID, Status: s.Status, CreatedAt: s.CreatedAt, ClosedAt: base.ClosedAt, OwnNovel: n.AuthorID == reviewerID,
		Novel: model.ReviewNovel{
			ID: n.ID, Title: n.Title, Synopsis: n.Synopsis, Genres: nonNilStrings(n.Genres), Tags: nonNilStrings(n.Tags),
			Status: n.Status, AuthorName: base.AuthorName, HasCover: n.HasCover, ListedAt: timePtr(n.ListedAt),
		},
		Items: make([]model.ReviewSubmissionItem, 0, len(s.Items)),
	}
	if n.HasCover {
		m.Novel.CoverUpdatedAt = timePtr(n.CoverUpdatedAt)
	}
	for i, it := range base.Items {
		item := model.ReviewSubmissionItem{SubmissionItem: it}
		c, err := p.GetChapter(n.ID, s.Items[i].ChapterID)
		switch {
		case err == nil:
			item.ChapterExists, item.Title, item.Content = true, c.Title, c.Content
			item.VolumeID, item.VolumeTitle = c.VolumeID, volTitles[c.VolumeID]
		case !errors.Is(err, context.ErrChapterNotFound):
			return nil, p.manuscriptStoreError(err, "load chapter")
		}
		m.Items = append(m.Items, item)
	}
	return m, nil
}

func nonNilStrings(s []string) []string {
	if s == nil {
		return []string{}
	}
	return s
}

// GetReviewSubmission returns submissionID (pending or closed) for the
// reviewer reviewerID: the novel, and every item with the chapter's current
// text.
func (p *Processor) GetReviewSubmission(reviewerID, submissionID string) (*model.ReviewSubmission, *model.ErrorDetail) {
	s, n, errDetail := p.reviewSubmission(submissionID)
	if errDetail != nil {
		return nil, errDetail
	}
	return p.reviewSubmissionModel(reviewerID, s, n)
}

// GetReviewCover returns the cover of the novel of submissionID.
func (p *Processor) GetReviewCover(submissionID string) (*context.CoverRecord, *model.ErrorDetail) {
	_, n, errDetail := p.reviewSubmission(submissionID)
	if errDetail != nil {
		return nil, errDetail
	}
	c, err := p.GetCover(n.ID)
	if err != nil {
		return nil, p.coverStoreError(err, "load cover")
	}
	return c, nil
}

// DecideReviewSubmission applies the decisions of req to submissionID as
// reviewer: 403 REVIEW_OWN_NOVEL when a reviewer decides on their own novel
// (a manager may: managers run the platform and can review anything);
// rejecting needs
// feedback (1..2000 characters after trimming, 400 INVALID_REVIEW field
// feedback); a chapter not in the submission is INVALID_REVIEW field
// chapterId; an item that is not pending 409 REVIEW_ITEM_DECIDED.
func (p *Processor) DecideReviewSubmission(reviewer *model.User, submissionID string, req *model.RequestReviewDecisions) (*model.ReviewSubmission, *model.ErrorDetail) {
	reviewerID := reviewer.ID
	s, n, errDetail := p.reviewSubmission(submissionID)
	if errDetail != nil {
		return nil, errDetail
	}
	if n.AuthorID == reviewerID && reviewer.AdminRole != model.AdminRoleManager {
		return nil, newError(http.StatusForbidden, model.ErrCodeReviewOwnNovel, "You cannot review your own novel")
	}
	if len(req.Decisions) == 0 {
		return nil, errInvalidReview("decisions", "decisions must name at least one chapter")
	}
	inSubmission := make(map[string]struct{}, len(s.Items))
	for _, it := range s.Items {
		inSubmission[it.ChapterID] = struct{}{}
	}
	seen := make(map[string]struct{}, len(req.Decisions))
	decisions := make([]context.ReviewDecisionInput, 0, len(req.Decisions))
	for _, d := range req.Decisions {
		if _, ok := inSubmission[d.ChapterID]; !ok {
			return nil, errInvalidReview("chapterId", fmt.Sprintf("chapter %q is not in the submission", d.ChapterID))
		}
		if _, dup := seen[d.ChapterID]; dup {
			return nil, errInvalidReview("chapterId", fmt.Sprintf("chapter %s is decided twice", d.ChapterID))
		}
		seen[d.ChapterID] = struct{}{}
		if d.Decision != model.ReviewDecisionApproved && d.Decision != model.ReviewDecisionRejected {
			return nil, errInvalidReview("decision", fmt.Sprintf("decision must be approved or rejected, got %q", d.Decision))
		}
		feedback := strings.TrimSpace(d.Feedback)
		if d.Decision == model.ReviewDecisionRejected && feedback == "" {
			return nil, errInvalidReview("feedback", "a rejection needs feedback telling the author what to change")
		}
		if runeLen(feedback) > maxReviewFeedbackLen {
			return nil, errInvalidReview("feedback", fmt.Sprintf("feedback must be at most %d characters", maxReviewFeedbackLen))
		}
		decisions = append(decisions, context.ReviewDecisionInput{ChapterID: d.ChapterID, Decision: d.Decision, Feedback: feedback})
	}
	now := time.Now().UTC()
	updated, err := p.DecideSubmission(submissionID, reviewerID, decisions, now)
	if err != nil {
		return nil, p.publishStoreError(err, "save the review")
	}
	p.creditApproved(n, decisions, now)
	return p.reviewSubmissionModel(reviewerID, updated, n)
}

// ---- explore and reading ----

// PublicNovelQuery filters and pages GET /api/novels.
type PublicNovelQuery struct {
	Page, PageSize int
	Genre, Q       string
	AuthorID       string
}

// NormalizePublicNovelQuery fills in the paging defaults and checks the
// limits (400 INVALID_REQUEST).
func NormalizePublicNovelQuery(q *PublicNovelQuery) *model.ErrorDetail {
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = defaultExplorePageSize
	}
	if q.Page < 1 {
		return errInvalidRequest("page must be at least 1")
	}
	if q.PageSize < 1 || q.PageSize > maxExplorePageSize {
		return errInvalidRequest(fmt.Sprintf("pageSize must be between 1 and %d", maxExplorePageSize))
	}
	q.Q, q.Genre, q.AuthorID = strings.TrimSpace(q.Q), strings.TrimSpace(q.Genre), strings.TrimSpace(q.AuthorID)
	return nil
}

// visibleToReaders reports whether the listed novel n can be read: its
// author's account exists and is enabled.
func visibleToReaders(n *context.NovelRecord, names *nameCache) bool {
	if n.ListedAt.IsZero() {
		return false
	}
	u := names.user(n.AuthorID)
	return u != nil && !u.Disabled
}

func publicNovelModel(n *context.NovelRecord, names *nameCache) model.PublicNovel {
	m := model.PublicNovel{
		ID: n.ID, Title: n.Title, Synopsis: n.Synopsis, Genres: nonNilStrings(n.Genres), Tags: nonNilStrings(n.Tags),
		Status: n.Status, AuthorID: n.AuthorID, AuthorName: names.name(n.AuthorID), HasCover: n.HasCover,
		PublishedChapterCount: n.PublishedChapterCount, PublishedWordCount: n.PublishedWordCount,
		ListedAt: n.ListedAt, LastPublishedAt: timePtr(n.LastPublishedAt), AuthorLevel: names.authorLevel(n.AuthorID),
	}
	if n.HasCover {
		m.CoverUpdatedAt = timePtr(n.CoverUpdatedAt)
	}
	return m
}

// fillReaderCounts sets the ReaderCount, ShelfCount, RatingAverage and
// RatingCount of novels; a failure is logged and leaves them 0, so explore
// still works.
func (p *Processor) fillReaderCounts(novels []model.PublicNovel) {
	if len(novels) == 0 {
		return
	}
	ids := make([]string, len(novels))
	for i, n := range novels {
		ids[i] = n.ID
	}
	if counts, err := p.CountNovelReaders(ids); err != nil {
		p.ProcLog.Warnf("Failed to count readers: %v", err)
	} else {
		for i := range novels {
			novels[i].ReaderCount = counts[novels[i].ID]
		}
	}
	if counts, err := p.CountNovelShelves(ids); err != nil {
		p.ProcLog.Warnf("Failed to count shelves: %v", err)
	} else {
		for i := range novels {
			novels[i].ShelfCount = counts[novels[i].ID]
		}
	}
	if sums, err := p.SummarizeRatings(ids); err != nil {
		p.ProcLog.Warnf("Failed to summarize ratings: %v", err)
	} else {
		for i := range novels {
			s := sums[novels[i].ID]
			novels[i].RatingAverage, novels[i].RatingCount = ratingAverage(s), s.Count
		}
	}
}

// ListPublicNovels returns a page of the listed novels of enabled authors,
// most recently published first, filtered by genre, author and q (a
// case-insensitive substring of the title or the author's name). q must have
// been normalized.
func (p *Processor) ListPublicNovels(q PublicNovelQuery) (*model.PublicNovelPage, *model.ErrorDetail) {
	recs, err := p.ListListedNovels()
	if err != nil {
		p.ProcLog.Errorf("Failed to list listed novels: %v", err)
		return nil, errInternal("Failed to load novels")
	}
	names := p.newNameCache()
	needle := strings.ToLower(q.Q)
	matches := make([]*context.NovelRecord, 0, len(recs))
	for _, n := range recs {
		if !visibleToReaders(n, names) {
			continue
		}
		if q.AuthorID != "" && n.AuthorID != q.AuthorID {
			continue
		}
		if q.Genre != "" && !slices.Contains(n.Genres, q.Genre) {
			continue
		}
		if needle != "" && !strings.Contains(strings.ToLower(n.Title), needle) &&
			!strings.Contains(strings.ToLower(names.name(n.AuthorID)), needle) {
			continue
		}
		matches = append(matches, n)
	}
	sort.SliceStable(matches, func(i, j int) bool {
		a, b := matches[i], matches[j]
		if !a.LastPublishedAt.Equal(b.LastPublishedAt) {
			return a.LastPublishedAt.After(b.LastPublishedAt)
		}
		return a.ID < b.ID
	})
	page := &model.PublicNovelPage{Items: []model.PublicNovel{}, Total: len(matches), Page: q.Page, PageSize: q.PageSize}
	start := (q.Page - 1) * q.PageSize
	for i := start; i < len(matches) && i < start+q.PageSize; i++ {
		page.Items = append(page.Items, publicNovelModel(matches[i], names))
	}
	p.fillReaderCounts(page.Items)
	return page, nil
}

// listedNovel returns novelID if readers can see it; 404 NOVEL_NOT_FOUND
// otherwise (unknown, not listed, or its author disabled).
func (p *Processor) listedNovel(novelID string, names *nameCache) (*context.NovelRecord, *model.ErrorDetail) {
	n, err := p.GetNovel(novelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to load novel %s: %v", novelID, err)
		return nil, errInternal("Failed to load novel")
	}
	if !visibleToReaders(n, names) {
		return nil, errNovelNotFound()
	}
	return n, nil
}

// GetPublicNovel returns the listed novel novelID with its published table
// of contents and whether userID has it on their shelf.
func (p *Processor) GetPublicNovel(userID, novelID string) (*model.PublicNovelDetail, *model.ErrorDetail) {
	names := p.newNameCache()
	n, errDetail := p.listedNovel(novelID, names)
	if errDetail != nil {
		return nil, errDetail
	}
	vols, chapters, errDetail := p.loadManuscript(novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	d := &model.PublicNovelDetail{PublicNovel: publicNovelModel(n, names), Volumes: []model.PublicVolume{}}
	counts := []model.PublicNovel{d.PublicNovel}
	p.fillReaderCounts(counts)
	d.ReaderCount, d.ShelfCount = counts[0].ReaderCount, counts[0].ShelfCount
	if d.Rating, errDetail = p.novelRating(userID, n); errDetail != nil {
		return nil, errDetail
	}
	d.RatingAverage, d.RatingCount = d.Rating.Average, d.Rating.Count
	switch e, err := p.GetShelfEntry(userID, novelID); {
	case err == nil:
		d.InShelf, d.ShelfGroupID = true, e.GroupID
	case !errors.Is(err, context.ErrShelfEntryNotFound):
		p.ProcLog.Errorf("Failed to load the shelf entry of %s: %v", novelID, err)
		return nil, errInternal("Failed to load novel")
	}
	var progress *context.ReadingProgressRecord
	d.Resume, progress = p.readingResume(userID, novelID, chapters)
	index := make(map[string]int, len(vols))
	all := make([]model.PublicVolume, len(vols))
	for i, v := range vols {
		index[v.ID] = i
		all[i] = model.PublicVolume{ID: v.ID, Title: v.Title, Chapters: []model.PublicChapterSummary{}}
	}
	for _, c := range chapters {
		i, ok := index[c.VolumeID]
		if !ok || !c.IsPublished() {
			continue
		}
		all[i].Chapters = append(all[i].Chapters, model.PublicChapterSummary{
			ID: c.ID, Title: c.PublishedTitle, WordCount: c.PublishedWordCount, PublishedAt: c.PublishedAt,
			Read: chapterFinished(progress, c.ID),
		})
	}
	for _, v := range all {
		if len(v.Chapters) > 0 {
			d.Volumes = append(d.Volumes, v)
		}
	}
	return d, nil
}

// GetPublicChapter returns the published copy of chapterID of the listed
// novel novelID with the previous and next published chapters; 404
// CHAPTER_NOT_FOUND when it is not published.
func (p *Processor) GetPublicChapter(novelID, chapterID string) (*model.PublicChapter, *model.ErrorDetail) {
	if _, errDetail := p.listedNovel(novelID, p.newNameCache()); errDetail != nil {
		return nil, errDetail
	}
	c, err := p.GetChapter(novelID, chapterID)
	if err != nil {
		return nil, p.manuscriptStoreError(err, "load chapter")
	}
	if !c.IsPublished() {
		return nil, errChapterNotFound()
	}
	vols, chapters, errDetail := p.loadManuscript(novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	out := &model.PublicChapter{
		ID: c.ID, NovelID: novelID, VolumeID: c.VolumeID, Title: c.PublishedTitle, Content: c.PublishedContent,
		WordCount: c.PublishedWordCount, PublishedAt: c.PublishedAt,
	}
	for _, v := range vols {
		if v.ID == c.VolumeID {
			out.VolumeTitle = v.Title
		}
	}
	published := make([]*context.ChapterRecord, 0, len(chapters))
	for _, ch := range chapters {
		if ch.IsPublished() {
			published = append(published, ch)
		}
	}
	for i, ch := range published {
		if ch.ID != chapterID {
			continue
		}
		if i > 0 {
			out.PrevChapterID = published[i-1].ID
		}
		if i+1 < len(published) {
			out.NextChapterID = published[i+1].ID
		}
	}
	return out, nil
}

// GetPublicCover returns the cover of the listed novel novelID.
func (p *Processor) GetPublicCover(novelID string) (*context.CoverRecord, *model.ErrorDetail) {
	if _, errDetail := p.listedNovel(novelID, p.newNameCache()); errDetail != nil {
		return nil, errDetail
	}
	c, err := p.GetCover(novelID)
	if err != nil {
		return nil, p.coverStoreError(err, "load cover")
	}
	return c, nil
}
