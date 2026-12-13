package model

import "time"

type RequestSetRole struct {
	AdminRole AdminRole `json:"adminRole" binding:"required"`
}

type RequestSetStatus struct {
	// pointer so a missing field is told apart from false
	Disabled *bool `json:"disabled" binding:"required"`
}

// ReviewItemKindChapters is the kind of a review item that is a chapter
// submission.
const ReviewItemKindChapters = "chapters"

// ReviewItem is one pending submission in the review queue: ID is the
// submission id, Title the novel's title.
type ReviewItem struct {
	ID           string    `json:"id"`
	Kind         string    `json:"kind"`
	NovelID      string    `json:"novelId"`
	Title        string    `json:"title"`
	AuthorName   string    `json:"authorName"`
	ChapterCount int       `json:"chapterCount"`
	OwnNovel     bool      `json:"ownNovel"`
	CreatedAt    time.Time `json:"createdAt"`
}

type ReviewQueue struct {
	Items []ReviewItem `json:"items"`
}
