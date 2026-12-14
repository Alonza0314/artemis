package model

import "time"

// LevelTrack is one of the two independent levels of a member. Keep in sync
// with LevelTrack in web/openapi.yaml.
type LevelTrack string

const (
	LevelTrackReader LevelTrack = "reader"
	LevelTrackAuthor LevelTrack = "author"
)

// Valid reports whether t is a known track.
func (t LevelTrack) Valid() bool { return t == LevelTrackReader || t == LevelTrackAuthor }

// LevelTier is one tier of a level, in order; 10 of one make 1 of the next.
type LevelTier string

const (
	LevelTierNewMoon      LevelTier = "newMoon"      // 新月
	LevelTierLastQuarter  LevelTier = "lastQuarter"  // 下弦月
	LevelTierFirstQuarter LevelTier = "firstQuarter" // 上弦月
	LevelTierFullMoon     LevelTier = "fullMoon"     // 滿月
	LevelTierCrown        LevelTier = "crown"        // 月冠
)

// LevelGainKind is the source of a level credit, the part of its key before
// the first colon.
type LevelGainKind string

const (
	LevelGainRead       LevelGainKind = "read"
	LevelGainReadingDay LevelGainKind = "rday"
	LevelGainStreak     LevelGainKind = "rstreak"
	LevelGainPublished  LevelGainKind = "pub"
	LevelGainApproved   LevelGainKind = "approve"
	LevelGainListed     LevelGainKind = "listed"
	LevelGainReader     LevelGainKind = "reader"
	LevelGainWritingDay LevelGainKind = "wday"
)

// Valid reports whether k is a known kind.
func (k LevelGainKind) Valid() bool {
	switch k {
	case LevelGainRead, LevelGainReadingDay, LevelGainStreak, LevelGainPublished,
		LevelGainApproved, LevelGainListed, LevelGainReader, LevelGainWritingDay:
		return true
	}
	return false
}

// LevelTiers is the base-10 breakdown of a number of moons.
type LevelTiers struct {
	NewMoon      int   `json:"newMoon"`
	LastQuarter  int   `json:"lastQuarter"`
	FirstQuarter int   `json:"firstQuarter"`
	FullMoon     int   `json:"fullMoon"`
	Crown        int64 `json:"crown"`
}

// LevelHeadline is the highest non-zero tier with its count.
type LevelHeadline struct {
	Tier  LevelTier `json:"tier"`
	Count int64     `json:"count"`
}

// LevelSummary is a level without its history.
type LevelSummary struct {
	Points   int64         `json:"points"`
	Moons    int64         `json:"moons"`
	Tiers    LevelTiers    `json:"tiers"`
	Headline LevelHeadline `json:"headline"`
}

// LevelProgress is the progress toward the next 新月.
type LevelProgress struct {
	Points  int `json:"points"`
	PerMoon int `json:"perMoon"`
}

// LevelGainRef is what a gain was for.
type LevelGainRef struct {
	NovelID      string `json:"novelId,omitempty"`
	NovelTitle   string `json:"novelTitle,omitempty"`
	ChapterID    string `json:"chapterId,omitempty"`
	ChapterTitle string `json:"chapterTitle,omitempty"`
	Date         string `json:"date,omitempty"`
}

// LevelGain is one credit as the member sees it.
type LevelGain struct {
	Kind   LevelGainKind `json:"kind"`
	Points int64         `json:"points"`
	At     time.Time     `json:"at"`
	Ref    *LevelGainRef `json:"ref,omitempty"`
}

// Level is one track of the member's own levels.
type Level struct {
	LevelSummary
	Track    LevelTrack    `json:"track"`
	Progress LevelProgress `json:"progress"`
	Recent   []LevelGain   `json:"recent"`
}

// UserLevels answers GET /api/me/levels.
type UserLevels struct {
	Reader Level  `json:"reader"`
	Author *Level `json:"author,omitempty"`
}
