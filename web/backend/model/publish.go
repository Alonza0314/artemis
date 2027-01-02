package model

import "time"

// SubmissionStatus is the state of a review submission (SubmissionStatus in
// web/openapi.yaml): pending while any item waits for a reviewer, closed
// once every item is decided or the author withdrew it.
type SubmissionStatus string

const (
	SubmissionStatusPending SubmissionStatus = "pending"
	SubmissionStatusClosed  SubmissionStatus = "closed"
)

// RequestSubmission is the body of POST /api/me/novels/{novelId}/submissions
// (SubmissionRequest).
type RequestSubmission struct {
	ChapterIDs []string `json:"chapterIds"`
}

// RequestPublishChapters is the body of POST
// /api/me/novels/{novelId}/chapters/publish (PublishChaptersRequest).
type RequestPublishChapters struct {
	ChapterIDs []string `json:"chapterIds"`
}

// SubmissionItem is one chapter of a submission. ChapterTitle and WordCount
// are as submitted.
type SubmissionItem struct {
	ChapterID    string         `json:"chapterId"`
	ChapterTitle string         `json:"chapterTitle"`
	WordCount    int            `json:"wordCount"`
	Decision     ReviewDecision `json:"decision"`
	Feedback     string         `json:"feedback"`
	ReviewerName string         `json:"reviewerName,omitempty"`
	DecidedAt    *time.Time     `json:"decidedAt,omitempty"`
}

// Submission is one batch of chapters sent to review (送審). Items are in
// manuscript order at submit time and never nil.
type Submission struct {
	ID         string           `json:"id"`
	NovelID    string           `json:"novelId"`
	NovelTitle string           `json:"novelTitle"`
	AuthorName string           `json:"authorName"`
	Status     SubmissionStatus `json:"status"`
	CreatedAt  time.Time        `json:"createdAt"`
	ClosedAt   *time.Time       `json:"closedAt,omitempty"`
	Items      []SubmissionItem `json:"items"`
}

// ReviewNovel is what a reviewer sees of the submitted novel.
type ReviewNovel struct {
	ID             string      `json:"id"`
	Title          string      `json:"title"`
	Synopsis       string      `json:"synopsis"`
	Genres         []string    `json:"genres"`
	Tags           []string    `json:"tags"`
	Status         NovelStatus `json:"status"`
	AuthorName     string      `json:"authorName"`
	HasCover       bool        `json:"hasCover"`
	CoverUpdatedAt *time.Time  `json:"coverUpdatedAt,omitempty"`
	ListedAt       *time.Time  `json:"listedAt,omitempty"`
}

// ReviewSubmissionItem is a submission item with the chapter as it is now
// (pending chapters are locked, so that is what was submitted).
// ChapterExists is false when the chapter was deleted since (only possible
// for decided or withdrawn items); Title, Content and the volume are empty
// then.
type ReviewSubmissionItem struct {
	SubmissionItem
	ChapterExists bool   `json:"chapterExists"`
	Title         string `json:"title"`
	Content       string `json:"content"`
	VolumeID      string `json:"volumeId"`
	VolumeTitle   string `json:"volumeTitle"`
}

// ReviewSubmission is the reviewer's view of a submission. OwnNovel is true
// when the reviewer wrote the novel (they cannot decide on it).
type ReviewSubmission struct {
	ID        string                 `json:"id"`
	Status    SubmissionStatus       `json:"status"`
	CreatedAt time.Time              `json:"createdAt"`
	ClosedAt  *time.Time             `json:"closedAt,omitempty"`
	OwnNovel  bool                   `json:"ownNovel"`
	Novel     ReviewNovel            `json:"novel"`
	Items     []ReviewSubmissionItem `json:"items"`
}

// RequestReviewDecision is one decision of RequestReviewDecisions.
type RequestReviewDecision struct {
	ChapterID string         `json:"chapterId"`
	Decision  ReviewDecision `json:"decision"`
	Feedback  string         `json:"feedback"`
}

// RequestReviewDecisions is the body of POST
// /api/admin/review/submissions/{submissionId}/decisions
// (ReviewDecisionsRequest).
type RequestReviewDecisions struct {
	Decisions []RequestReviewDecision `json:"decisions"`
}

// PublicNovel is a listed novel as readers see it in explore.
type PublicNovel struct {
	ID                    string      `json:"id"`
	Title                 string      `json:"title"`
	Synopsis              string      `json:"synopsis"`
	Genres                []string    `json:"genres"`
	Tags                  []string    `json:"tags"`
	Status                NovelStatus `json:"status"`
	AuthorID              string      `json:"authorId"`
	AuthorName            string      `json:"authorName"`
	HasCover              bool        `json:"hasCover"`
	CoverUpdatedAt        *time.Time  `json:"coverUpdatedAt,omitempty"`
	PublishedChapterCount int         `json:"publishedChapterCount"`
	PublishedWordCount    int         `json:"publishedWordCount"`
	ReaderCount           int         `json:"readerCount"`
	// distinct members who have it on their shelf
	ShelfCount int `json:"shelfCount"`
	// the average star rating (two decimals, 0 without ratings) and how
	// many members rated it
	RatingAverage   float64    `json:"ratingAverage"`
	RatingCount     int        `json:"ratingCount"`
	ListedAt        time.Time  `json:"listedAt"`
	LastPublishedAt *time.Time `json:"lastPublishedAt,omitempty"`
	// the author's level (author track)
	AuthorLevel LevelSummary `json:"authorLevel"`
}

// PublicNovelPage is one page of GET /api/novels.
type PublicNovelPage struct {
	Items    []PublicNovel `json:"items"`
	Total    int           `json:"total"`
	Page     int           `json:"page"`
	PageSize int           `json:"pageSize"`
}

// PublicChapterSummary is a published chapter in a reader's table of
// contents.
type PublicChapterSummary struct {
	ID          string    `json:"id"`
	Title       string    `json:"title"`
	WordCount   int       `json:"wordCount"`
	PublishedAt time.Time `json:"publishedAt"`
	// Read reports whether the signed-in member has read the chapter
	Read bool `json:"read"`
}

// PublicVolume is a volume with its published chapters in reading order.
type PublicVolume struct {
	ID       string                 `json:"id"`
	Title    string                 `json:"title"`
	Chapters []PublicChapterSummary `json:"chapters"`
}

// PublicNovelDetail is a listed novel with its published table of contents
// (volumes without published chapters left out).
type PublicNovelDetail struct {
	PublicNovel
	Volumes []PublicVolume `json:"volumes"`
	// whether the signed-in member has it on their shelf, and in which
	// group (empty = ungrouped)
	InShelf      bool   `json:"inShelf"`
	ShelfGroupID string `json:"shelfGroupId,omitempty"`
	// where the signed-in member continues reading; absent when they have
	// not started it, or have nowhere left to continue
	Resume *ReadingResume `json:"resume,omitempty"`
	// the star rating with the member's own
	Rating NovelRating `json:"rating"`
}

// PublicChapter is the published copy of a chapter with its neighbours in
// reading order (published chapters only).
type PublicChapter struct {
	ID            string    `json:"id"`
	NovelID       string    `json:"novelId"`
	VolumeID      string    `json:"volumeId"`
	VolumeTitle   string    `json:"volumeTitle"`
	Title         string    `json:"title"`
	Content       string    `json:"content"`
	WordCount     int       `json:"wordCount"`
	PublishedAt   time.Time `json:"publishedAt"`
	PrevChapterID string    `json:"prevChapterId,omitempty"`
	NextChapterID string    `json:"nextChapterId,omitempty"`
}
