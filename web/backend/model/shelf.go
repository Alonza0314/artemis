package model

import "time"

// ShelfGroup is one group of the signed-in member's bookshelf.
type ShelfGroup struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ShelfItem is a novel on the signed-in member's bookshelf: the entry, the
// novel's public info and the member's reading progress.
type ShelfItem struct {
	NovelID string `json:"novelId"`
	// empty = ungrouped
	GroupID   string    `json:"groupId,omitempty"`
	AddedAt   time.Time `json:"addedAt"`
	UpdatedAt time.Time `json:"updatedAt"`
	// false when the novel cannot be read now (its author's account is
	// disabled); then only the title is filled in
	Available             bool         `json:"available"`
	Title                 string       `json:"title"`
	AuthorID              string       `json:"authorId"`
	AuthorName            string       `json:"authorName"`
	AuthorLevel           LevelSummary `json:"authorLevel"`
	HasCover              bool         `json:"hasCover"`
	CoverUpdatedAt        *time.Time   `json:"coverUpdatedAt,omitempty"`
	Status                NovelStatus  `json:"status"`
	Genres                []string     `json:"genres"`
	PublishedChapterCount int          `json:"publishedChapterCount"`
	LastPublishedAt       *time.Time   `json:"lastPublishedAt,omitempty"`
	// reading progress
	ChaptersRead     int        `json:"chaptersRead"`
	UnreadCount      int        `json:"unreadCount"`
	LastChapterID    string     `json:"lastChapterId,omitempty"`
	LastChapterTitle string     `json:"lastChapterTitle,omitempty"`
	LastReadAt       *time.Time `json:"lastReadAt,omitempty"`
	// the first unread chapter after the last read one, or the first
	// chapter when nothing is read yet; absent when everything is read
	NextChapterID string `json:"nextChapterId,omitempty"`
	// where 繼續閱讀 opens, like ContinueReadingItem; absent when there is
	// nowhere to continue (nothing started, or everything read)
	ResumeChapterID string  `json:"resumeChapterId,omitempty"`
	ResumeProgress  float64 `json:"resumeProgress,omitempty"`
	// max(lastReadAt, lastPublishedAt, addedAt): the order of the list
	LastActivityAt time.Time `json:"lastActivityAt"`
}

// Shelf is GET /api/me/shelf.
type Shelf struct {
	Groups  []ShelfGroup `json:"groups"`
	Entries []ShelfItem  `json:"entries"`
}

// RequestShelfEntry is the body of PUT /api/me/shelf/novels/{novelId}.
type RequestShelfEntry struct {
	// empty or missing = ungrouped
	GroupID string `json:"groupId"`
}

// RequestShelfGroup is the body of POST /api/me/shelf/groups and PUT
// /api/me/shelf/groups/{groupId}.
type RequestShelfGroup struct {
	Name string `json:"name"`
}

// RequestShelfGroupOrder is the body of PUT /api/me/shelf/groups/order.
type RequestShelfGroupOrder struct {
	GroupIDs []string `json:"groupIds"`
}
