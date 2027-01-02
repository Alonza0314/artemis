package model

import "time"

// BackupCounts is the number of records per data type in a backup.
type BackupCounts struct {
	Users          int `json:"users"`
	AuthorProfiles int `json:"authorProfiles"`
	Novels         int `json:"novels"`
	Characters     int `json:"characters"`
	Outlines       int `json:"outlines"`
	Notes          int `json:"notes"`
	AiTokens       int `json:"aiTokens"`
	Revisions      int `json:"revisions"`
	AiPending      int `json:"aiPending"`
	Covers         int `json:"covers"`
	Volumes        int `json:"volumes"`
	Chapters       int `json:"chapters"`
	Submissions    int `json:"submissions"`

	ReadingProgress int `json:"readingProgress"`
	Activity        int `json:"activity"`
	LevelCredits    int `json:"levelCredits"`
	ShelfGroups     int `json:"shelfGroups"`
	ShelfEntries    int `json:"shelfEntries"`
	Comments        int `json:"comments"`
	Ratings         int `json:"ratings"`

	AnalyticsDays       int `json:"analyticsDays"`
	AnalyticsMemberDays int `json:"analyticsMemberDays"`
}

// RestoreResponse answers a successful restore.
type RestoreResponse struct {
	Message string `json:"message"`
	// when the restored backup was taken
	CreatedAt time.Time    `json:"createdAt"`
	Counts    BackupCounts `json:"counts"`
}
