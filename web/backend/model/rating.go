package model

// NovelRating is the star rating of a novel (1 to 5 stars, one per member)
// as the signed-in member sees it.
type NovelRating struct {
	// Average of every rating, rounded to two decimals; 0 without ratings
	Average float64 `json:"average"`
	Count   int     `json:"count"`
	// Stars[i] is how many members gave i+1 stars (always 5 entries)
	Stars []int `json:"stars"`
	// MyRating is the member's own rating, 0 when they have none
	MyRating int `json:"myRating"`
	// CanRate: not the novel's author, and has read at least one chapter
	CanRate bool `json:"canRate"`
}

// RequestRating is the body of PUT /api/novels/{novelId}/rating.
type RequestRating struct {
	Stars int `json:"stars"`
}
