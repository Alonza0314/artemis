package model

import "time"

// BackupCounts is the number of records per data type in a backup.
type BackupCounts struct {
	Users          int `json:"users"`
	AuthorProfiles int `json:"authorProfiles"`
}

// RestoreResponse answers a successful restore.
type RestoreResponse struct {
	Message string `json:"message"`
	// when the restored backup was taken
	CreatedAt time.Time    `json:"createdAt"`
	Counts    BackupCounts `json:"counts"`
}
