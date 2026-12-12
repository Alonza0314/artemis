package model

import "time"

type RequestSetRole struct {
	AdminRole AdminRole `json:"adminRole" binding:"required"`
}

type RequestSetStatus struct {
	// pointer so a missing field is told apart from false
	Disabled *bool `json:"disabled" binding:"required"`
}

type ReviewItem struct {
	ID        string    `json:"id"`
	Kind      string    `json:"kind"`
	Title     string    `json:"title"`
	CreatedAt time.Time `json:"createdAt"`
}

type ReviewQueue struct {
	Items []ReviewItem `json:"items"`
}
