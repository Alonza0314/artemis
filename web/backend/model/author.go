package model

import "time"

// Genre is a genre an author can list. Keep in sync with Genre in
// web/openapi.yaml.
type Genre string

const (
	GenreFantasy    Genre = "fantasy"
	GenreScifi      Genre = "scifi"
	GenreWuxia      Genre = "wuxia"
	GenreXianxia    Genre = "xianxia"
	GenreRomance    Genre = "romance"
	GenreMystery    Genre = "mystery"
	GenreHorror     Genre = "horror"
	GenreHistory    Genre = "history"
	GenreUrban      Genre = "urban"
	GenreCampus     Genre = "campus"
	GenreLightnovel Genre = "lightnovel"
	GenreOther      Genre = "other"
)

// Valid reports whether g is one of the known genres.
func (g Genre) Valid() bool {
	switch g {
	case GenreFantasy, GenreScifi, GenreWuxia, GenreXianxia, GenreRomance, GenreMystery,
		GenreHorror, GenreHistory, GenreUrban, GenreCampus, GenreLightnovel, GenreOther:
		return true
	}
	return false
}

// AuthorLink is one external link on an author profile.
type AuthorLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

// RequestAuthorProfile is the body of PUT /api/me/author/profile
// (AuthorProfileInput). Genres are plain strings so an unknown genre is a
// validation error (INVALID_AUTHOR_PROFILE), not a malformed body.
type RequestAuthorProfile struct {
	PenName      string       `json:"penName"`
	Bio          string       `json:"bio"`
	Genres       []string     `json:"genres"`
	Announcement string       `json:"announcement"`
	ContactEmail string       `json:"contactEmail"`
	Links        []AuthorLink `json:"links"`
}

// AuthorProfile is the author's own view of their profile. Genres and Links
// are never nil, so they serialize as [] when empty.
type AuthorProfile struct {
	UserID       string       `json:"userId"`
	PenName      string       `json:"penName"`
	Bio          string       `json:"bio"`
	Genres       []string     `json:"genres"`
	Announcement string       `json:"announcement"`
	ContactEmail string       `json:"contactEmail"`
	Links        []AuthorLink `json:"links"`
	CreatedAt    time.Time    `json:"createdAt"`
	UpdatedAt    time.Time    `json:"updatedAt"`
}

// PublicAuthorProfile is what readers see. Genres and Links are never nil.
type PublicAuthorProfile struct {
	UserID       string       `json:"userId"`
	PenName      string       `json:"penName"`
	Bio          string       `json:"bio"`
	Genres       []string     `json:"genres"`
	Announcement string       `json:"announcement"`
	ContactEmail string       `json:"contactEmail"`
	Links        []AuthorLink `json:"links"`
	// the account's createdAt
	MemberSince time.Time `json:"memberSince"`
	// the author's level (author track); reader levels show only on the reader ranking
	AuthorLevel LevelSummary `json:"authorLevel"`
}
