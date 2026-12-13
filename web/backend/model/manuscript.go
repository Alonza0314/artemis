package model

import "time"

// ChapterStatus is the review and publishing status of a chapter. Keep in
// sync with ChapterStatus in web/openapi.yaml. It changes only through the
// workflow (submit, review, withdraw, publish) and when an edit sends an
// approved or published chapter back to draft.
type ChapterStatus string

const (
	ChapterStatusDraft     ChapterStatus = "draft"
	ChapterStatusPending   ChapterStatus = "pending"
	ChapterStatusRejected  ChapterStatus = "rejected"
	ChapterStatusApproved  ChapterStatus = "approved"
	ChapterStatusPublished ChapterStatus = "published"

	// chapterStatusLegacyDone is the "done" status of older data, read as
	// draft
	chapterStatusLegacyDone ChapterStatus = "done"
)

// Valid reports whether s is one of the known statuses.
func (s ChapterStatus) Valid() bool {
	switch s {
	case ChapterStatusDraft, ChapterStatusPending, ChapterStatusRejected, ChapterStatusApproved, ChapterStatusPublished:
		return true
	}
	return false
}

// Normalize maps the legacy "done" and an empty status to draft; every other
// value is returned as is.
func (s ChapterStatus) Normalize() ChapterStatus {
	if s == "" || s == chapterStatusLegacyDone {
		return ChapterStatusDraft
	}
	return s
}

// ReviewDecision is a reviewer's decision on a chapter (ReviewDecision in
// web/openapi.yaml), or the state of a submission item
// (SubmissionItemDecision: also pending and withdrawn).
type ReviewDecision string

const (
	ReviewDecisionPending   ReviewDecision = "pending"
	ReviewDecisionApproved  ReviewDecision = "approved"
	ReviewDecisionRejected  ReviewDecision = "rejected"
	ReviewDecisionWithdrawn ReviewDecision = "withdrawn"
)

// ChapterReview is the latest reviewer decision on a chapter. The reviewer
// is shown by public name only.
type ChapterReview struct {
	SubmissionID string         `json:"submissionId"`
	Decision     ReviewDecision `json:"decision"`
	Feedback     string         `json:"feedback"`
	ReviewerName string         `json:"reviewerName"`
	DecidedAt    time.Time      `json:"decidedAt"`
}

// RequestVolume is the body of POST / PUT on volumes (VolumeInput).
type RequestVolume struct {
	Title string `json:"title"`
}

// Volume is one volume (卷) of a novel's manuscript.
type Volume struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	Title     string    `json:"title"`
	AiPending bool      `json:"aiPending"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// RequestCreateChapter is the body of POST /api/me/novels/{novelId}/chapters
// (CreateChapterRequest).
type RequestCreateChapter struct {
	VolumeID string `json:"volumeId"`
	Title    string `json:"title"`
	Content  string `json:"content"`
}

// RequestChapter is the body of PUT .../chapters/{chapterId} (ChapterInput).
// Version is the version the edit is based on. The status is not part of it
// (a sent status is ignored): it changes only through the workflow.
type RequestChapter struct {
	Version int    `json:"version"`
	Title   string `json:"title"`
	Content string `json:"content"`
}

// ChapterSummary is a chapter in the table of contents, without its content.
type ChapterSummary struct {
	ID       string        `json:"id"`
	NovelID  string        `json:"novelId"`
	VolumeID string        `json:"volumeId"`
	Title    string        `json:"title"`
	Status   ChapterStatus `json:"status"`
	// WordCount counts the runes of the content, whitespace not counted
	WordCount int       `json:"wordCount"`
	Version   int       `json:"version"`
	AiPending bool      `json:"aiPending"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// Review is the latest reviewer decision, absent before the first one
	Review *ChapterReview `json:"review,omitempty"`
	// PublishedAt is when the published copy readers see was published,
	// absent when the chapter was never published
	PublishedAt *time.Time `json:"publishedAt,omitempty"`
	// HasUnpublishedChanges: a published copy exists and the title or
	// content differ from it
	HasUnpublishedChanges bool `json:"hasUnpublishedChanges"`
}

// Chapter is one chapter (章) with its content (plain text).
type Chapter struct {
	ChapterSummary
	Content string `json:"content"`
}

// ManuscriptVolume is a volume in the table of contents with its chapters in
// order. Chapters is never nil.
type ManuscriptVolume struct {
	Volume
	Chapters  []ChapterSummary `json:"chapters"`
	WordCount int              `json:"wordCount"`
}

// Manuscript is the table of contents of a novel's manuscript (正文):
// volumes in order, each with its chapters in order. Volumes is never nil.
type Manuscript struct {
	NovelID      string             `json:"novelId"`
	Volumes      []ManuscriptVolume `json:"volumes"`
	ChapterCount int                `json:"chapterCount"`
	WordCount    int                `json:"wordCount"`
}

// ManuscriptOrderVolume is one volume of a ManuscriptOrder with the ids of
// its chapters in order.
type ManuscriptOrderVolume struct {
	ID         string   `json:"id"`
	ChapterIDs []string `json:"chapterIds"`
}

// ManuscriptOrder is the body of PUT .../manuscript/order and the snapshot of
// a manuscript revision: every volume once, in order, each with its chapters.
type ManuscriptOrder struct {
	Volumes []ManuscriptOrderVolume `json:"volumes"`
}
