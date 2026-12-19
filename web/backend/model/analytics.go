package model

import "time"

// AnalyticsBeacon is the body of POST /api/analytics/beacon: the web app
// reports a page view (kind "view", on every route change) or that the page
// is still open and visible (kind "ping", every minute).
type AnalyticsBeacon struct {
	Kind string `json:"kind"`
	// what kind of page: home, explore, novel, read, shelf, rankings,
	// profile, author, write, settings, admin, other
	Page      string `json:"page"`
	NovelID   string `json:"novelId,omitempty"`
	ChapterID string `json:"chapterId,omitempty"`
}

// PlatformAnalytics answers GET /api/admin/analytics: the platform traffic
// over the last Days days (From..To, server-local dates).
type PlatformAnalytics struct {
	Days int    `json:"days"`
	From string `json:"from"`
	To   string `json:"to"`

	Now    AnalyticsNow    `json:"now"`
	Totals AnalyticsTotals `json:"totals"`
	Daily  []AnalyticsDay  `json:"daily"`
	// hourly traffic of the last min(days, 90) days, for the weekday / hour
	// heat map (the browser places them in its own time zone)
	Hours     []AnalyticsHour      `json:"hours"`
	Retention []AnalyticsRetention `json:"retention"`
}

// AnalyticsNow is the platform right now.
type AnalyticsNow struct {
	Online  int `json:"online"`
	Reading int `json:"reading"`
	// members who visited today, in the last 7 and the last 30 days
	DailyActive   int `json:"dailyActive"`
	WeeklyActive  int `json:"weeklyActive"`
	MonthlyActive int `json:"monthlyActive"`
	Members       int `json:"members"`
	ListedNovels  int `json:"listedNovels"`
}

// AnalyticsTotals sums the range.
type AnalyticsTotals struct {
	PageViews         int     `json:"pageViews"`
	Visitors          int     `json:"visitors"`
	NewVisitors       int     `json:"newVisitors"`
	ReturningVisitors int     `json:"returningVisitors"`
	Sessions          int     `json:"sessions"`
	ActiveSeconds     int64   `json:"activeSeconds"`
	ReadingSeconds    int64   `json:"readingSeconds"`
	AvgSessionSeconds float64 `json:"avgSessionSeconds"`
	PagesPerSession   float64 `json:"pagesPerSession"`
	PeakOnline        int     `json:"peakOnline"`
	NewMembers        int     `json:"newMembers"`
	ChaptersRead      int     `json:"chaptersRead"`
	ChaptersOpened    int     `json:"chaptersOpened"`
	ChaptersFinished  int     `json:"chaptersFinished"`
	CompletionRate    float64 `json:"completionRate"`
	WordsWritten      int     `json:"wordsWritten"`
	ShelfAdds         int     `json:"shelfAdds"`
	NovelsCreated     int     `json:"novelsCreated"`
}

// AnalyticsDay is one day of the range.
type AnalyticsDay struct {
	Date           string `json:"date"`
	PageViews      int    `json:"pageViews"`
	Visitors       int    `json:"visitors"`
	Sessions       int    `json:"sessions"`
	ActiveSeconds  int64  `json:"activeSeconds"`
	ReadingSeconds int64  `json:"readingSeconds"`
	PeakOnline     int    `json:"peakOnline"`
	NewMembers     int    `json:"newMembers"`
	ChaptersRead   int    `json:"chaptersRead"`
	WordsWritten   int    `json:"wordsWritten"`
	ActiveReaders  int    `json:"activeReaders"`
	ActiveAuthors  int    `json:"activeAuthors"`
	ShelfAdds      int    `json:"shelfAdds"`
	NovelsCreated  int    `json:"novelsCreated"`
}

// AnalyticsHour is one hour of traffic.
type AnalyticsHour struct {
	Time      time.Time `json:"time"`
	PageViews int       `json:"pageViews"`
	Members   int       `json:"members"`
}

// AnalyticsRetention is the retention on one day after joining: of the
// Cohort members who joined in the range and
// whose Day-th day after joining is over, Returned visited on that day.
type AnalyticsRetention struct {
	Day      int `json:"day"`
	Cohort   int `json:"cohort"`
	Returned int `json:"returned"`
}

// AnalyticsLive answers GET /api/admin/analytics/live: who is online now and
// the last 24 hours minute by minute (oldest first, missing minutes zero;
// the last one is the minute in progress).
type AnalyticsLive struct {
	Online  int               `json:"online"`
	Reading int               `json:"reading"`
	Minutes []AnalyticsMinute `json:"minutes"`
}

// AnalyticsMinute is one minute of traffic.
type AnalyticsMinute struct {
	Time      time.Time `json:"time"`
	PageViews int       `json:"pageViews"`
	Online    int       `json:"online"`
	Reading   int       `json:"reading"`
}
