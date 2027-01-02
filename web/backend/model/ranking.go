package model

import "time"

// RankingEntry is one row of a ranking: the rank, the public name and the
// level summary, nothing else. Usernames and (for readers) user ids are
// never part of it.
type RankingEntry struct {
	// Rank is shared by equal points (1, 2, 2, 4)
	Rank int `json:"rank"`
	// Name is the pen name (authors) or the display name (readers); "" when
	// the member has no public name (a display name equal to the username)
	Name  string       `json:"name"`
	Level LevelSummary `json:"level"`
	// AuthorID links the author ranking to the public author page; empty on
	// the reader ranking
	AuthorID string `json:"authorId,omitempty"`
	// IsMe marks the signed-in member's own row
	IsMe bool `json:"isMe"`
}

// RankingMe is where the signed-in member stands on a ranking.
type RankingMe struct {
	// Rank is nil (left out) when the member is not on the board
	Rank  *int         `json:"rank,omitempty"`
	Level LevelSummary `json:"level"`
}

// RankingPage answers GET /api/rankings/authors and /api/rankings/readers.
type RankingPage struct {
	Track    LevelTrack     `json:"track"`
	Items    []RankingEntry `json:"items"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Me       RankingMe      `json:"me"`
}

// NovelRankingBoard is one board of 書月榜 (the novel ranking). Keep in sync
// with NovelRankingBoard in web/openapi.yaml.
type NovelRankingBoard string

const (
	// NovelRankingBoardReaders is 最多人讀: novels by distinct readers
	NovelRankingBoardReaders NovelRankingBoard = "readers"
	// NovelRankingBoardRating is 評分最高: novels by average star rating
	NovelRankingBoardRating NovelRankingBoard = "rating"
)

// NovelRankingEntry is one row of 書月榜: the rank, what the row shows of
// the novel (title, cover, the author's public name) and the board's
// value. Never a username.
type NovelRankingEntry struct {
	// Rank is shared by equal values (1, 2, 2, 4)
	Rank    int    `json:"rank"`
	NovelID string `json:"novelId"`
	Title   string `json:"title"`
	// AuthorName is the pen name, else the public display name; "" when the
	// author has no public name
	AuthorName     string     `json:"authorName"`
	HasCover       bool       `json:"hasCover"`
	CoverUpdatedAt *time.Time `json:"coverUpdatedAt,omitempty"`
	// ReaderCount is the members who read at least one chapter (the
	// readers board's value)
	ReaderCount int `json:"readerCount"`
	// RatingAverage (two decimals, 0 without ratings) and RatingCount are
	// the rating board's values
	RatingAverage float64 `json:"ratingAverage"`
	RatingCount   int     `json:"ratingCount"`
}

// NovelRankingPage answers GET /api/rankings/novels.
type NovelRankingPage struct {
	Board    NovelRankingBoard   `json:"board"`
	Items    []NovelRankingEntry `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}
