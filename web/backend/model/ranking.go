package model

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
