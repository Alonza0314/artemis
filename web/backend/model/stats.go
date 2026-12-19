package model

import "time"

// UserStats answers GET /api/me/stats. Author is nil unless the member has
// the author area turned on.
type UserStats struct {
	Reader ReaderStats  `json:"reader"`
	Author *AuthorStats `json:"author,omitempty"`
}

// ReaderStats are a member's reading statistics.
type ReaderStats struct {
	NovelsRead      int                   `json:"novelsRead"`
	ChaptersRead    int                   `json:"chaptersRead"`
	WordsRead       int                   `json:"wordsRead"`
	ReadingDays     int                   `json:"readingDays"`
	CurrentStreak   int                   `json:"currentStreak"`
	LongestStreak   int                   `json:"longestStreak"`
	ContinueReading []ContinueReadingItem `json:"continueReading"`
	Daily           []DailyReading        `json:"daily"`
}

// ContinueReadingItem is one recently read listed novel.
type ContinueReadingItem struct {
	NovelID               string     `json:"novelId"`
	Title                 string     `json:"title"`
	AuthorName            string     `json:"authorName"`
	HasCover              bool       `json:"hasCover"`
	CoverUpdatedAt        *time.Time `json:"coverUpdatedAt,omitempty"`
	LastChapterID         string     `json:"lastChapterId"`
	LastChapterTitle      string     `json:"lastChapterTitle"`
	NextChapterID         string     `json:"nextChapterId,omitempty"`
	ChaptersRead          int        `json:"chaptersRead"`
	PublishedChapterCount int        `json:"publishedChapterCount"`
	LastReadAt            time.Time  `json:"lastReadAt"`
	// where 繼續閱讀 opens (see ReadingResume); absent when there is nowhere
	// to continue (everything read)
	ResumeChapterID string  `json:"resumeChapterId,omitempty"`
	ResumeProgress  float64 `json:"resumeProgress,omitempty"`
}

// ReadingResume is where a member continues a novel: a published chapter
// and how far down it to scroll (0..1 of its text, 0 = the top). It is the
// saved position (the chapter last open, how far down), or the top of the
// next published chapter when that one was finished (progress >= 0.97);
// without a usable position, the top of the next unread chapter.
type ReadingResume struct {
	ChapterID    string  `json:"chapterId"`
	ChapterTitle string  `json:"chapterTitle"`
	Progress     float64 `json:"progress"`
}

// SaveReadingPositionRequest is the body of PUT
// /api/novels/{novelId}/position. Progress is required, 0..1.
type SaveReadingPositionRequest struct {
	ChapterID string   `json:"chapterId"`
	Progress  *float64 `json:"progress"`
}

// DailyReading is one day of a reader's daily series.
type DailyReading struct {
	Date         string `json:"date"`
	WordsRead    int    `json:"wordsRead"`
	ChaptersRead int    `json:"chaptersRead"`
}

// DailyWriting is one day of an author's daily series.
type DailyWriting struct {
	Date         string `json:"date"`
	WordsWritten int    `json:"wordsWritten"`
}

// AuthorStats are an author's writing statistics.
type AuthorStats struct {
	NovelCount            int          `json:"novelCount"`
	ListedNovelCount      int          `json:"listedNovelCount"`
	ChapterCount          int          `json:"chapterCount"`
	PublishedChapterCount int          `json:"publishedChapterCount"`
	TotalWords            int          `json:"totalWords"`
	PublishedWords        int          `json:"publishedWords"`
	WordsWrittenToday     int          `json:"wordsWrittenToday"`
	WordsWrittenThisWeek  int          `json:"wordsWrittenThisWeek"`
	WordsWrittenThisMonth int          `json:"wordsWrittenThisMonth"`
	WritingDays           int          `json:"writingDays"`
	CurrentStreak         int          `json:"currentStreak"`
	LongestStreak         int          `json:"longestStreak"`
	NoteCount             int          `json:"noteCount"`
	CharacterCount        int          `json:"characterCount"`
	Review                ReviewCounts `json:"review"`
	Readers               ReaderCounts `json:"readers"`
	// distinct other members with any of the author's novels on their shelf
	ShelvedBy int            `json:"shelvedBy"`
	TopNovels []TopNovel     `json:"topNovels"`
	Daily     []DailyWriting `json:"daily"`
}

// ReviewCounts are an author's chapters by review status.
type ReviewCounts struct {
	Pending  int `json:"pending"`
	Rejected int `json:"rejected"`
	Approved int `json:"approved"`
}

// ReaderCounts are the other members reading an author's listed novels.
type ReaderCounts struct {
	UniqueReaders int `json:"uniqueReaders"`
	ChapterReads  int `json:"chapterReads"`
}

// TopNovel is one of an author's most read novels.
type TopNovel struct {
	NovelID      string `json:"novelId"`
	Title        string `json:"title"`
	Readers      int    `json:"readers"`
	ChapterReads int    `json:"chapterReads"`
	// other members with it on their shelf
	ShelfCount int `json:"shelfCount"`
}
