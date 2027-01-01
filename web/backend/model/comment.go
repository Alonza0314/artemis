package model

import "time"

// Comment is one comment as a signed-in member sees it. AuthorName is the
// writer's public name: the pen name when the novel's author wrote it
// (IsNovelAuthor), else their public display name; "" when they have none
// (the UI shows a neutral placeholder). Usernames are never shown.
type Comment struct {
	ID            string     `json:"id"`
	ParentID      string     `json:"parentId,omitempty"`
	AuthorName    string     `json:"authorName"`
	IsNovelAuthor bool       `json:"isNovelAuthor"`
	IsMine        bool       `json:"isMine"`
	CanDelete     bool       `json:"canDelete"`
	Content       string     `json:"content"`
	CreatedAt     time.Time  `json:"createdAt"`
	EditedAt      *time.Time `json:"editedAt,omitempty"`
	// Replies of a top-level comment, oldest first; empty for a reply
	Replies []Comment `json:"replies"`
}

// CommentPage is one page of a thread's top-level comments, newest first,
// each with its replies. Total counts the top-level comments, CommentCount
// every comment of the thread (replies included).
type CommentPage struct {
	Items        []Comment `json:"items"`
	Total        int       `json:"total"`
	CommentCount int       `json:"commentCount"`
	Page         int       `json:"page"`
	PageSize     int       `json:"pageSize"`
}

type RequestComment struct {
	Content  string `json:"content"`
	ParentID string `json:"parentId,omitempty"`
}

type RequestUpdateComment struct {
	Content string `json:"content"`
}
