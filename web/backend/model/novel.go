package model

import (
	"encoding/json"
	"time"
)

// NovelStatus is the publication status of a novel. Keep in sync with
// NovelStatus in web/openapi.yaml.
type NovelStatus string

const (
	NovelStatusDraft       NovelStatus = "draft"
	NovelStatusSerializing NovelStatus = "serializing"
	NovelStatusCompleted   NovelStatus = "completed"
	NovelStatusHiatus      NovelStatus = "hiatus"
)

// Valid reports whether s is one of the known statuses.
func (s NovelStatus) Valid() bool {
	switch s {
	case NovelStatusDraft, NovelStatusSerializing, NovelStatusCompleted, NovelStatusHiatus:
		return true
	}
	return false
}

// RequestCreateNovel is the body of POST /api/me/novels (CreateNovelRequest).
type RequestCreateNovel struct {
	Title string `json:"title"`
}

// RequestNovel is the body of PUT /api/me/novels/{novelId} (NovelInput).
// Genres are plain strings so an unknown genre is a validation error
// (INVALID_NOVEL), not a malformed body.
type RequestNovel struct {
	Title    string      `json:"title"`
	Synopsis string      `json:"synopsis"`
	Genres   []string    `json:"genres"`
	Tags     []string    `json:"tags"`
	Status   NovelStatus `json:"status"`
}

// Novel is the author's view of a novel. Genres and Tags are never nil.
type Novel struct {
	ID             string      `json:"id"`
	AuthorID       string      `json:"authorId"`
	Title          string      `json:"title"`
	Synopsis       string      `json:"synopsis"`
	Genres         []string    `json:"genres"`
	Tags           []string    `json:"tags"`
	Status         NovelStatus `json:"status"`
	CharacterCount int         `json:"characterCount"`
	// AiPending: the AI changed the novel's info and the author has not seen
	// it yet; AiPendingCount: every AI mark of the novel (info, notes,
	// characters, outline nodes, volumes, chapters)
	AiPending      bool `json:"aiPending"`
	AiPendingCount int  `json:"aiPendingCount"`
	HasCover       bool `json:"hasCover"`
	// CoverUpdatedAt is nil without a cover
	CoverUpdatedAt *time.Time `json:"coverUpdatedAt,omitempty"`
	ChapterCount   int        `json:"chapterCount"`
	// WordCount counts the runes of every chapter's content, whitespace not
	// counted
	WordCount int `json:"wordCount"`
	// ListedAt is when the novel first appeared in explore (its first 10
	// chapters published), nil before; it is never unset
	ListedAt *time.Time `json:"listedAt,omitempty"`
	// PublishedChapterCount is the number of chapters readers can read
	PublishedChapterCount int       `json:"publishedChapterCount"`
	CreatedAt             time.Time `json:"createdAt"`
	UpdatedAt             time.Time `json:"updatedAt"`
}

// CharacterRole is a character's role in the story. Keep in sync with
// CharacterRole in web/openapi.yaml.
type CharacterRole string

const (
	CharacterRoleProtagonist CharacterRole = "protagonist"
	CharacterRoleAntagonist  CharacterRole = "antagonist"
	CharacterRoleSupporting  CharacterRole = "supporting"
	CharacterRoleMinor       CharacterRole = "minor"
	CharacterRoleOther       CharacterRole = "other"
)

// Valid reports whether r is one of the known roles.
func (r CharacterRole) Valid() bool {
	switch r {
	case CharacterRoleProtagonist, CharacterRoleAntagonist, CharacterRoleSupporting, CharacterRoleMinor, CharacterRoleOther:
		return true
	}
	return false
}

// CharacterColor is a palette key. Keep in sync with CharacterColor in
// web/openapi.yaml.
type CharacterColor string

const (
	CharacterColorTeal   CharacterColor = "teal"
	CharacterColorSky    CharacterColor = "sky"
	CharacterColorViolet CharacterColor = "violet"
	CharacterColorRose   CharacterColor = "rose"
	CharacterColorCoral  CharacterColor = "coral"
	CharacterColorAmber  CharacterColor = "amber"
	CharacterColorLime   CharacterColor = "lime"
	CharacterColorSlate  CharacterColor = "slate"
)

// Valid reports whether c is one of the known colors.
func (c CharacterColor) Valid() bool {
	switch c {
	case CharacterColorTeal, CharacterColorSky, CharacterColorViolet, CharacterColorRose,
		CharacterColorCoral, CharacterColorAmber, CharacterColorLime, CharacterColorSlate:
		return true
	}
	return false
}

// RequestCharacter is the body of POST / PUT on characters (CharacterInput).
type RequestCharacter struct {
	Name        string         `json:"name"`
	Aliases     []string       `json:"aliases"`
	Role        CharacterRole  `json:"role"`
	Gender      string         `json:"gender"`
	Age         string         `json:"age"`
	Appearance  string         `json:"appearance"`
	Personality string         `json:"personality"`
	Background  string         `json:"background"`
	Notes       string         `json:"notes"`
	Color       CharacterColor `json:"color"`
}

// Character is one entry of a novel's character database. Aliases is never
// nil.
type Character struct {
	ID          string         `json:"id"`
	NovelID     string         `json:"novelId"`
	Name        string         `json:"name"`
	Aliases     []string       `json:"aliases"`
	Role        CharacterRole  `json:"role"`
	Gender      string         `json:"gender"`
	Age         string         `json:"age"`
	Appearance  string         `json:"appearance"`
	Personality string         `json:"personality"`
	Background  string         `json:"background"`
	Notes       string         `json:"notes"`
	Color       CharacterColor `json:"color"`
	AiPending   bool           `json:"aiPending"`
	CreatedAt   time.Time      `json:"createdAt"`
	UpdatedAt   time.Time      `json:"updatedAt"`
}

// OutlineNodeKind is the kind of an outline node. Keep in sync with
// OutlineNodeKind in web/openapi.yaml.
type OutlineNodeKind string

const (
	OutlineNodeEvent     OutlineNodeKind = "event"
	OutlineNodeWorld     OutlineNodeKind = "world"
	OutlineNodeCharacter OutlineNodeKind = "character"
	OutlineNodeNote      OutlineNodeKind = "note"
)

// Valid reports whether k is one of the known node kinds.
func (k OutlineNodeKind) Valid() bool {
	switch k {
	case OutlineNodeEvent, OutlineNodeWorld, OutlineNodeCharacter, OutlineNodeNote:
		return true
	}
	return false
}

// WorldCategory is the category of a world node. Keep in sync with
// WorldCategory in web/openapi.yaml.
type WorldCategory string

const (
	WorldCategoryLocation WorldCategory = "location"
	WorldCategoryFaction  WorldCategory = "faction"
	WorldCategoryItem     WorldCategory = "item"
	WorldCategoryRule     WorldCategory = "rule"
	WorldCategoryOther    WorldCategory = "other"
)

// Valid reports whether c is one of the known categories.
func (c WorldCategory) Valid() bool {
	switch c {
	case WorldCategoryLocation, WorldCategoryFaction, WorldCategoryItem, WorldCategoryRule, WorldCategoryOther:
		return true
	}
	return false
}

// OutlineEdgeKind is the kind of an outline edge. Keep in sync with
// OutlineEdgeKind in web/openapi.yaml.
type OutlineEdgeKind string

const (
	OutlineEdgeTimeline  OutlineEdgeKind = "timeline"
	OutlineEdgeBranch    OutlineEdgeKind = "branch"
	OutlineEdgeCharacter OutlineEdgeKind = "character"
	OutlineEdgeRelation  OutlineEdgeKind = "relation"
)

// Valid reports whether k is one of the known edge kinds.
func (k OutlineEdgeKind) Valid() bool {
	switch k {
	case OutlineEdgeTimeline, OutlineEdgeBranch, OutlineEdgeCharacter, OutlineEdgeRelation:
		return true
	}
	return false
}

// OutlineNode is one node of the outline graph. TimeLabel, Category,
// CharacterID and CharacterIDs are only set for the kinds they apply to and
// are omitted from JSON when empty, except that an event node always carries
// characterIds (as [] when empty).
type OutlineNode struct {
	ID           string          `json:"id"`
	Kind         OutlineNodeKind `json:"kind"`
	X            float64         `json:"x"`
	Y            float64         `json:"y"`
	Title        string          `json:"title"`
	Summary      string          `json:"summary"`
	TimeLabel    string          `json:"timeLabel,omitempty"`
	Category     WorldCategory   `json:"category,omitempty"`
	CharacterID  string          `json:"characterId,omitempty"`
	CharacterIDs []string        `json:"characterIds,omitempty"`
}

// MarshalJSON writes characterIds as [] for event nodes without characters
// and leaves it out for the other kinds.
func (n OutlineNode) MarshalJSON() ([]byte, error) {
	type plain OutlineNode
	out := struct {
		plain
		CharacterIDs *[]string `json:"characterIds,omitempty"`
	}{plain: plain(n)}
	switch {
	case n.Kind == OutlineNodeEvent && len(n.CharacterIDs) == 0:
		empty := []string{}
		out.CharacterIDs = &empty
	case len(n.CharacterIDs) > 0:
		out.CharacterIDs = &n.CharacterIDs
	}
	return json.Marshal(out)
}

// OutlineEdge is one edge of the outline graph. CharacterID is only set for
// character edges.
type OutlineEdge struct {
	ID          string          `json:"id"`
	Source      string          `json:"source"`
	Target      string          `json:"target"`
	Kind        OutlineEdgeKind `json:"kind"`
	Label       string          `json:"label"`
	CharacterID string          `json:"characterId,omitempty"`
}

// RequestOutline is the body of PUT /api/me/novels/{novelId}/outline
// (OutlineInput).
type RequestOutline struct {
	Version int           `json:"version"`
	Nodes   []OutlineNode `json:"nodes"`
	Edges   []OutlineEdge `json:"edges"`
}

// Outline is a novel's outline graph. Nodes and Edges are never nil;
// UpdatedAt is the zero time for a never-saved outline.
type Outline struct {
	NovelID string `json:"novelId"`
	Version int    `json:"version"`
	// AiPendingNodeIDs are the nodes the AI created or changed that the
	// author has not seen yet; never nil
	AiPendingNodeIDs []string      `json:"aiPendingNodeIds"`
	Nodes            []OutlineNode `json:"nodes"`
	Edges            []OutlineEdge `json:"edges"`
	UpdatedAt        time.Time     `json:"updatedAt"`
}

// RequestCreateNote is the body of POST /api/me/novels/{novelId}/notes
// (CreateNoteRequest).
type RequestCreateNote struct {
	Title   string `json:"title"`
	Content string `json:"content"`
}

// RequestNote is the body of PUT /api/me/novels/{novelId}/notes/{noteId}
// (NoteInput). Version is the version the edit is based on.
type RequestNote struct {
	Version int    `json:"version"`
	Title   string `json:"title"`
	Content string `json:"content"`
	Pinned  bool   `json:"pinned"`
}

// NoteSummary is a note in the list, without its content.
type NoteSummary struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	Title     string    `json:"title"`
	Excerpt   string    `json:"excerpt"`
	Pinned    bool      `json:"pinned"`
	AiPending bool      `json:"aiPending"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// Note is one note (隨筆) of a novel; Content is Markdown.
type Note struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Pinned    bool      `json:"pinned"`
	AiPending bool      `json:"aiPending"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
