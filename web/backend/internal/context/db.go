package context

import (
	"backend/model"
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"strings"
	"time"
	"unicode"
)

var (
	ErrUserNotFound      = errors.New("user not found")
	ErrUsernameTaken     = errors.New("username taken")
	ErrLastManager       = errors.New("at least one enabled manager must remain")
	ErrUsernameImmutable = errors.New("username cannot be changed")
	ErrDuplicateUserID   = errors.New("duplicate user id")

	ErrAuthorProfileNotFound  = errors.New("author profile not found")
	ErrPenNameTaken           = errors.New("pen name taken")
	ErrDuplicateAuthorProfile = errors.New("duplicate author profile")
	ErrOrphanAuthorProfile    = errors.New("author profile of an unknown user")

	ErrNovelNotFound      = errors.New("novel not found")
	ErrCharacterNotFound  = errors.New("character not found")
	ErrTooManyCharacters  = errors.New("too many characters in the novel")
	ErrOutlineConflict    = errors.New("outline version conflict")
	ErrUnknownCharacter   = errors.New("outline references an unknown character")
	ErrImmutableField     = errors.New("id, owner or createdAt cannot be changed")
	ErrDuplicateNovel     = errors.New("duplicate novel id")
	ErrDuplicateCharacter = errors.New("duplicate character id")
	ErrDuplicateOutline   = errors.New("duplicate outline")
	ErrOrphanNovel        = errors.New("novel of an unknown user")
	ErrOrphanCharacter    = errors.New("character of an unknown novel")
	ErrOrphanOutline      = errors.New("outline of an unknown novel")
	ErrInvalidOutlineRef  = errors.New("outline has a dangling or ambiguous reference")

	ErrNoteNotFound  = errors.New("note not found")
	ErrTooManyNotes  = errors.New("too many notes in the novel")
	ErrNoteConflict  = errors.New("note version conflict")
	ErrDuplicateNote = errors.New("duplicate note id")
	ErrOrphanNote    = errors.New("note of an unknown novel")

	ErrCoverNotFound  = errors.New("cover not found")
	ErrDuplicateCover = errors.New("duplicate cover")
	ErrOrphanCover    = errors.New("cover of an unknown novel")

	// ErrDbInUse: the database is open in another process (the server);
	// newDb answers it instead of waiting
	ErrDbInUse = errors.New("the database is in use")

	ErrVolumeNotFound          = errors.New("volume not found")
	ErrTooManyVolumes          = errors.New("too many volumes in the novel")
	ErrVolumeNotEmpty          = errors.New("volume still has chapters")
	ErrDuplicateVolume         = errors.New("duplicate volume id")
	ErrOrphanVolume            = errors.New("volume of an unknown novel")
	ErrChapterNotFound         = errors.New("chapter not found")
	ErrTooManyChapters         = errors.New("too many chapters in the novel")
	ErrChapterConflict         = errors.New("chapter version conflict")
	ErrDuplicateChapter        = errors.New("duplicate chapter id")
	ErrOrphanChapter           = errors.New("chapter of an unknown novel or volume")
	ErrManuscriptOrderMismatch = errors.New("manuscript order does not match the stored volumes and chapters")
	ErrChapterInReview         = errors.New("chapter is in review")

	ErrSubmissionNotFound    = errors.New("submission not found")
	ErrSubmissionClosed      = errors.New("submission is closed")
	ErrEmptySubmission       = errors.New("submission without chapters")
	ErrChapterNotSubmittable = errors.New("chapter cannot be submitted")
	ErrChapterNotApproved    = errors.New("chapter is not approved")
	ErrReviewItemNotFound    = errors.New("chapter is not in the submission")
	ErrReviewItemDecided     = errors.New("submission item is not pending")
	ErrInvalidReviewDecision = errors.New("decision must be approved or rejected")
	ErrDuplicateSubmission   = errors.New("duplicate submission id")
	ErrOrphanSubmission      = errors.New("submission of an unknown novel")

	ErrApiTokenNotFound  = errors.New("api token not found")
	ErrTooManyApiTokens  = errors.New("too many api tokens")
	ErrApiTokenHashTaken = errors.New("api token hash taken")
	ErrDuplicateApiToken = errors.New("duplicate api token id")
	ErrOrphanApiToken    = errors.New("api token of an unknown user")

	ErrRevisionNotFound   = errors.New("revision not found")
	ErrDuplicateRevision  = errors.New("duplicate revision id or seq")
	ErrOrphanRevision     = errors.New("revision of an unknown novel")
	ErrDuplicateAIPending = errors.New("duplicate ai mark")
	ErrOrphanAIPending    = errors.New("ai mark of an unknown novel")

	ErrDuplicateReadingProgress = errors.New("duplicate reading progress")
	ErrOrphanReadingProgress    = errors.New("reading progress of an unknown user or novel")
	ErrReadingProgressNotFound  = errors.New("reading progress not found")
	ErrDuplicateActivity        = errors.New("duplicate daily activity")
	ErrOrphanActivity           = errors.New("daily activity of an unknown user")

	ErrInvalidLevelTrack    = errors.New("unknown level track")
	ErrDuplicateLevelCredit = errors.New("duplicate level credit")
	ErrOrphanLevelCredit    = errors.New("level credit of an unknown user")

	ErrShelfGroupNotFound  = errors.New("shelf group not found")
	ErrShelfGroupExists    = errors.New("shelf group name taken")
	ErrTooManyShelfGroups  = errors.New("too many shelf groups")
	ErrShelfEntryNotFound  = errors.New("shelf entry not found")
	ErrTooManyShelfEntries = errors.New("too many shelf entries")
	ErrShelfOrderMismatch  = errors.New("shelf group order does not match the groups")
	ErrDuplicateShelfGroup = errors.New("duplicate shelf group")
	ErrDuplicateShelfEntry = errors.New("duplicate shelf entry")
	ErrOrphanShelfGroup    = errors.New("shelf group of an unknown user")
	ErrOrphanShelfEntry    = errors.New("shelf entry of an unknown user, novel or group")
	ErrCommentNotFound     = errors.New("comment not found")
	ErrInvalidCommentReply = errors.New("a reply must answer a comment of the same thread that is no reply itself")
	ErrDuplicateComment    = errors.New("duplicate comment")
	ErrOrphanComment       = errors.New("comment of an unknown user, novel, chapter or parent")

	ErrRatingNotFound  = errors.New("rating not found")
	ErrInvalidRating   = errors.New("a rating is 1 to 5 stars")
	ErrDuplicateRating = errors.New("duplicate rating")
	ErrOrphanRating    = errors.New("rating of an unknown user or novel")

	ErrInvalidAnalyticsDay         = errors.New("invalid analytics day")
	ErrDuplicateAnalyticsDay       = errors.New("duplicate analytics day")
	ErrOrphanAnalyticsMemberDay    = errors.New("analytics member day of an unknown user")
	ErrDuplicateAnalyticsMemberDay = errors.New("duplicate analytics member day")

	ErrMaintenanceNotFound = errors.New("no maintenance lock is set")
)

// MaxShelfGroupsPerUser is the most shelf groups a member can have;
// CreateShelfGroup enforces it in its write transaction.
const MaxShelfGroupsPerUser = 50

// MaxShelfEntriesPerUser is the most novels a member can have on their
// shelf; PutShelfEntry enforces it in its write transaction.
const MaxShelfEntriesPerUser = 2000

// MaxActivityDaysPerUser is the most daily activity records kept per user;
// RecordChapterRead and AddWordsWritten prune the oldest beyond it in their
// write transaction.
const MaxActivityDaysPerUser = 400

// MaxApiTokensPerUser is the most AI access tokens a user can have;
// CreateApiToken enforces it in its write transaction.
const MaxApiTokensPerUser = 20

// MaxRevisionsPerNovel is the most revisions kept per novel; AddRevision
// prunes the oldest beyond it in its write transaction.
const MaxRevisionsPerNovel = 500

// MaxCharactersPerNovel is the most characters a novel can have; CreateCharacter
// enforces it in its write transaction.
const MaxCharactersPerNovel = 500

// MaxNotesPerNovel is the most notes a novel can have; CreateNote enforces it
// in its write transaction.
const MaxNotesPerNovel = 1000

// MaxVolumesPerNovel is the most volumes a novel can have; CreateVolume
// enforces it in its write transaction.
const MaxVolumesPerNovel = 100

// MaxChaptersPerNovel is the most chapters a novel can have; CreateChapter
// enforces it in its write transaction.
const MaxChaptersPerNovel = 2000

// UnknownCharacterError is returned (wrapping ErrUnknownCharacter) when an
// outline references a character the novel does not have. ElementID is the
// id of the first offending node (checked first, in order) or edge.
type UnknownCharacterError struct {
	ElementID   string
	CharacterID string
}

func (e *UnknownCharacterError) Error() string {
	return fmt.Sprintf("%v: %s references %s", ErrUnknownCharacter, e.ElementID, e.CharacterID)
}

func (e *UnknownCharacterError) Unwrap() error { return ErrUnknownCharacter }

// Snapshot is the whole content of the storage, independent of the database
// that holds it. A backup taken from one DbIf can be restored into another.
// A new data type becomes a new field here (and in Snapshot / Restore of every
// implementation).
type Snapshot struct {
	Users          []*UserRecord
	AuthorProfiles []*AuthorProfileRecord
	Novels         []*NovelRecord
	Characters     []*CharacterRecord
	Outlines       []*OutlineRecord
	Notes          []*NoteRecord
	ApiTokens      []*ApiTokenRecord
	Revisions      []*RevisionRecord
	AIPending      []*AIPendingRecord
	Covers         []*CoverRecord
	Volumes        []*VolumeRecord
	Chapters       []*ChapterRecord
	Submissions    []*SubmissionRecord
	// reading statistics
	ReadingProgress []*ReadingProgressRecord
	Activity        []*DailyActivityRecord
	// levels; the per-(user, track) totals are derived from the credits
	LevelCredits []*LevelCreditRecord
	// bookshelves
	ShelfGroups  []*ShelfGroupRecord
	ShelfEntries []*ShelfEntryRecord
	// comments on novels and chapters
	Comments []*CommentRecord
	// star ratings of novels
	Ratings []*RatingRecord
	// platform analytics: the daily totals and who was active on which day;
	// the minute and hour points are operational and not part of it
	AnalyticsDays       []*AnalyticsDayRecord
	AnalyticsMemberDays []*AnalyticsMemberDayRecord

	// CoverData, when set, returns the image of the cover of novelID, so
	// cover images need not all be in memory at once. ViewSnapshot sets it
	// (its Covers come without Data); Restore uses it instead of each
	// CoverRecord.Data when set. Snapshot never sets it.
	CoverData func(novelID string) ([]byte, error) `json:"-"`
}

// UserRecord is a user as stored in the DB, password hash included.
// Map it to model.User before it leaves the backend.
type UserRecord struct {
	ID           string          `json:"id"`
	Username     string          `json:"username"`
	DisplayName  string          `json:"displayName"`
	PasswordHash string          `json:"passwordHash"`
	IsAuthor     bool            `json:"isAuthor"`
	AdminRole    model.AdminRole `json:"adminRole"`
	Disabled     bool            `json:"disabled"`
	CreatedAt    time.Time       `json:"createdAt"`
	// TokenVersion is bumped to revoke every sign-in token issued before
	// (password change, sign out of every device, disabling). Tokens carry
	// it as a claim; records from before it existed read as 0.
	TokenVersion int64 `json:"tokenVersion"`
	// TermsVersion is the version of the terms of service and privacy
	// policy the member accepted (see docs/legal.md), TermsAcceptedAt
	// when; empty for records from before the legal pages and for the
	// seeded manager until they accept
	TermsVersion    string     `json:"termsVersion,omitempty"`
	TermsAcceptedAt *time.Time `json:"termsAcceptedAt,omitempty"`
}

// IsEnabledManager reports whether u counts toward the "at least one enabled
// manager" invariant.
func (u *UserRecord) IsEnabledManager() bool {
	return u.AdminRole == model.AdminRoleManager && !u.Disabled
}

// ToModel returns the public view of u (no password hash).
func (u *UserRecord) ToModel() model.User {
	return model.User{
		ID:          u.ID,
		Username:    u.Username,
		DisplayName: u.DisplayName,
		IsAuthor:    u.IsAuthor,
		AdminRole:   u.AdminRole,
		Disabled:    u.Disabled,
		CreatedAt:   u.CreatedAt,

		TermsVersion: u.TermsVersion,
	}
}

// AuthorProfileRecord is an author's profile as stored in the DB, one per
// user (keyed by UserID). Map it to model.AuthorProfile before it leaves the
// backend. Values are stored as the processor validated them (trimmed).
type AuthorProfileRecord struct {
	UserID       string             `json:"userId"`
	PenName      string             `json:"penName"`
	Bio          string             `json:"bio"`
	Genres       []string           `json:"genres"`
	Announcement string             `json:"announcement"`
	ContactEmail string             `json:"contactEmail"`
	Links        []model.AuthorLink `json:"links"`
	CreatedAt    time.Time          `json:"createdAt"`
	UpdatedAt    time.Time          `json:"updatedAt"`
}

// nonNil returns s, or an empty slice when s is nil, so it serializes as [].
func nonNil[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// ToModel returns the author's own view of p. Genres and Links are never nil.
func (p *AuthorProfileRecord) ToModel() model.AuthorProfile {
	return model.AuthorProfile{
		UserID:       p.UserID,
		PenName:      p.PenName,
		Bio:          p.Bio,
		Genres:       nonNil(p.Genres),
		Announcement: p.Announcement,
		ContactEmail: p.ContactEmail,
		Links:        nonNil(p.Links),
		CreatedAt:    p.CreatedAt,
		UpdatedAt:    p.UpdatedAt,
	}
}

// ToPublicModel returns what readers see of p; memberSince is the account's
// createdAt. Genres and Links are never nil.
func (p *AuthorProfileRecord) ToPublicModel(memberSince time.Time) model.PublicAuthorProfile {
	return model.PublicAuthorProfile{
		UserID:       p.UserID,
		PenName:      p.PenName,
		Bio:          p.Bio,
		Genres:       nonNil(p.Genres),
		Announcement: p.Announcement,
		ContactEmail: p.ContactEmail,
		Links:        nonNil(p.Links),
		MemberSince:  memberSince,
	}
}

// NovelRecord is a novel as stored in the DB. AuthorID (its creator) owns it
// and never changes. Values are stored as the processor validated them.
type NovelRecord struct {
	ID        string            `json:"id"`
	AuthorID  string            `json:"authorId"`
	Title     string            `json:"title"`
	Synopsis  string            `json:"synopsis"`
	Genres    []string          `json:"genres"`
	Tags      []string          `json:"tags"`
	Status    model.NovelStatus `json:"status"`
	CreatedAt time.Time         `json:"createdAt"`
	UpdatedAt time.Time         `json:"updatedAt"`
	// ListedAt is when the novel was listed in explore (zero before);
	// PublishChapters sets it, nothing unsets it
	ListedAt time.Time `json:"listedAt,omitzero"`

	// The fields below are derived, not stored: the DB fills them in on
	// every novel it returns (from the same transaction) and ignores them on
	// writes. They are not part of a Snapshot. CoverUpdatedAt is the zero
	// time without a cover; WordCount is the sum of the chapters' WordCount.
	// PublishedChapterCount / PublishedWordCount count the chapters with a
	// published copy (and its word count); LastPublishedAt is the latest
	// PublishedAt among them (zero without any).
	CharacterCount        int       `json:"-"`
	HasCover              bool      `json:"-"`
	CoverUpdatedAt        time.Time `json:"-"`
	ChapterCount          int       `json:"-"`
	WordCount             int       `json:"-"`
	PublishedChapterCount int       `json:"-"`
	PublishedWordCount    int       `json:"-"`
	LastPublishedAt       time.Time `json:"-"`
}

// ToModel returns the author's view of n. Genres and Tags are never nil.
func (n *NovelRecord) ToModel() model.Novel {
	m := model.Novel{
		ID:             n.ID,
		AuthorID:       n.AuthorID,
		Title:          n.Title,
		Synopsis:       n.Synopsis,
		Genres:         nonNil(n.Genres),
		Tags:           nonNil(n.Tags),
		Status:         n.Status,
		CharacterCount: n.CharacterCount,
		HasCover:       n.HasCover,
		ChapterCount:   n.ChapterCount,
		WordCount:      n.WordCount,
		CreatedAt:      n.CreatedAt,
		UpdatedAt:      n.UpdatedAt,

		PublishedChapterCount: n.PublishedChapterCount,
	}
	if n.HasCover {
		at := n.CoverUpdatedAt
		m.CoverUpdatedAt = &at
	}
	if !n.ListedAt.IsZero() {
		at := n.ListedAt
		m.ListedAt = &at
	}
	return m
}

// CharacterRecord is one character of a novel as stored in the DB.
type CharacterRecord struct {
	ID          string               `json:"id"`
	NovelID     string               `json:"novelId"`
	Name        string               `json:"name"`
	Aliases     []string             `json:"aliases"`
	Role        model.CharacterRole  `json:"role"`
	Gender      string               `json:"gender"`
	Age         string               `json:"age"`
	Appearance  string               `json:"appearance"`
	Personality string               `json:"personality"`
	Background  string               `json:"background"`
	Notes       string               `json:"notes"`
	Color       model.CharacterColor `json:"color"`
	CreatedAt   time.Time            `json:"createdAt"`
	UpdatedAt   time.Time            `json:"updatedAt"`
}

// ToModel returns the public view of c. Aliases is never nil.
func (c *CharacterRecord) ToModel() model.Character {
	return model.Character{
		ID:          c.ID,
		NovelID:     c.NovelID,
		Name:        c.Name,
		Aliases:     nonNil(c.Aliases),
		Role:        c.Role,
		Gender:      c.Gender,
		Age:         c.Age,
		Appearance:  c.Appearance,
		Personality: c.Personality,
		Background:  c.Background,
		Notes:       c.Notes,
		Color:       c.Color,
		CreatedAt:   c.CreatedAt,
		UpdatedAt:   c.UpdatedAt,
	}
}

// OutlineRecord is a novel's outline graph, one per novel (keyed by
// NovelID). A novel whose outline was never saved has none stored; GetOutline
// then returns an empty record with Version 0 and a zero UpdatedAt.
type OutlineRecord struct {
	NovelID   string              `json:"novelId"`
	Version   int                 `json:"version"`
	Nodes     []model.OutlineNode `json:"nodes"`
	Edges     []model.OutlineEdge `json:"edges"`
	UpdatedAt time.Time           `json:"updatedAt"`
}

// ToModel returns the public view of o. Nodes, Edges and every event node's
// CharacterIDs are never nil; AiPendingNodeIDs is empty (the processor fills
// it in).
func (o *OutlineRecord) ToModel() model.Outline {
	nodes := make([]model.OutlineNode, len(o.Nodes))
	for i, n := range o.Nodes {
		if n.Kind == model.OutlineNodeEvent {
			n.CharacterIDs = nonNil(n.CharacterIDs)
		}
		nodes[i] = n
	}
	return model.Outline{
		NovelID:          o.NovelID,
		Version:          o.Version,
		AiPendingNodeIDs: []string{},
		Nodes:            nodes,
		Edges:            nonNil(o.Edges),
		UpdatedAt:        o.UpdatedAt,
	}
}

// NoteRecord is one note (隨筆) of a novel as stored in the DB. Title is
// stored trimmed, Content (Markdown) exactly as the author sent it. Version
// starts at 1 and is incremented by every UpdateNote.
type NoteRecord struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	Title     string    `json:"title"`
	Content   string    `json:"content"`
	Pinned    bool      `json:"pinned"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ToModel returns the public view of n, content included.
func (n *NoteRecord) ToModel() model.Note {
	return model.Note{
		ID:        n.ID,
		NovelID:   n.NovelID,
		Title:     n.Title,
		Content:   n.Content,
		Pinned:    n.Pinned,
		Version:   n.Version,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
}

// CoverRecord is a novel's cover image, one per novel (keyed by NovelID),
// stored as uploaded. ContentType is image/jpeg, image/png or image/webp, as
// the processor detected it from Data.
type CoverRecord struct {
	NovelID     string    `json:"novelId"`
	ContentType string    `json:"contentType"`
	Data        []byte    `json:"-"`
	UpdatedAt   time.Time `json:"updatedAt"`
}

// VolumeRecord is one volume (卷) of a novel's manuscript as stored in the DB.
// Title is stored trimmed. Position orders the novel's volumes (ascending;
// the DB assigns it).
type VolumeRecord struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	Title     string    `json:"title"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ToModel returns the public view of v; AiPending is false (the processor
// fills it in).
func (v *VolumeRecord) ToModel() model.Volume {
	return model.Volume{
		ID:        v.ID,
		NovelID:   v.NovelID,
		Title:     v.Title,
		CreatedAt: v.CreatedAt,
		UpdatedAt: v.UpdatedAt,
	}
}

// ChapterRecord is one chapter (章) of a novel as stored in the DB. It belongs
// to the volume VolumeID of the same novel; Position orders the chapters of
// one volume (ascending; the DB assigns it). Title is stored trimmed, Content
// (plain text) exactly as sent. Version starts at 1 and is incremented by
// every UpdateChapter.
type ChapterRecord struct {
	ID        string              `json:"id"`
	NovelID   string              `json:"novelId"`
	VolumeID  string              `json:"volumeId"`
	Position  int                 `json:"position"`
	Title     string              `json:"title"`
	Content   string              `json:"content"`
	Status    model.ChapterStatus `json:"status"`
	Version   int                 `json:"version"`
	CreatedAt time.Time           `json:"createdAt"`
	UpdatedAt time.Time           `json:"updatedAt"`
	// Review is the latest reviewer decision (nil before the first)
	Review *ChapterReviewRecord `json:"review,omitempty"`
	// the published copy readers see: PublishedAt is zero when the chapter
	// was never published (PublishedTitle / PublishedContent are empty then)
	PublishedTitle   string    `json:"publishedTitle,omitempty"`
	PublishedContent string    `json:"publishedContent,omitempty"`
	PublishedAt      time.Time `json:"publishedAt,omitzero"`

	// WordCount is derived, not trusted: the DB computes it from Content
	// (CountWords) on every write and fills it in on every chapter it
	// returns, also when Content is left out. It is not part of a Snapshot.
	// PublishedWordCount (CountWords of PublishedContent) and
	// HasUnpublishedChanges (a published copy whose title or content differ
	// from Title / Content) are derived the same way; ListChapters leaves
	// out PublishedContent like Content but still fills them in.
	WordCount             int  `json:"-"`
	PublishedWordCount    int  `json:"-"`
	HasUnpublishedChanges bool `json:"-"`
}

// ChapterReviewRecord is the latest reviewer decision on a chapter as
// stored: the reviewer by id (the processor shows a public name).
type ChapterReviewRecord struct {
	SubmissionID string               `json:"submissionId"`
	Decision     model.ReviewDecision `json:"decision"`
	Feedback     string               `json:"feedback"`
	ReviewerID   string               `json:"reviewerId"`
	DecidedAt    time.Time            `json:"decidedAt"`
}

// IsPublished reports whether c has a published copy.
func (c *ChapterRecord) IsPublished() bool { return !c.PublishedAt.IsZero() }

// deriveChapterFields computes the derived published fields of c from its
// stored fields (Content and PublishedContent must be loaded).
func deriveChapterFields(c *ChapterRecord) {
	c.WordCount = CountWords(c.Content)
	c.PublishedWordCount, c.HasUnpublishedChanges = 0, false
	if c.IsPublished() {
		c.PublishedWordCount = CountWords(c.PublishedContent)
		c.HasUnpublishedChanges = c.Title != c.PublishedTitle || c.Content != c.PublishedContent
	}
}

// SubmissionRecord is one batch of chapters sent to review as stored. Items
// are in the novel's manuscript order at submit time. Status is pending
// while any item is pending, closed afterwards (ClosedAt set).
type SubmissionRecord struct {
	ID        string                 `json:"id"`
	NovelID   string                 `json:"novelId"`
	Status    model.SubmissionStatus `json:"status"`
	CreatedAt time.Time              `json:"createdAt"`
	ClosedAt  time.Time              `json:"closedAt,omitzero"`
	Items     []SubmissionItemRecord `json:"items"`
}

// SubmissionItemRecord is one chapter of a submission. ChapterTitle and
// WordCount are copied at submit time; PrevStatus is the chapter's status
// before it was submitted (it goes back to it on withdraw). ReviewerID,
// Feedback and DecidedAt are set by a decision (DecidedAt also by withdraw).
type SubmissionItemRecord struct {
	ChapterID    string               `json:"chapterId"`
	ChapterTitle string               `json:"chapterTitle"`
	WordCount    int                  `json:"wordCount"`
	PrevStatus   model.ChapterStatus  `json:"prevStatus"`
	Decision     model.ReviewDecision `json:"decision"`
	Feedback     string               `json:"feedback,omitempty"`
	ReviewerID   string               `json:"reviewerId,omitempty"`
	DecidedAt    time.Time            `json:"decidedAt,omitzero"`
}

// HasPending reports whether any item of s is still pending.
func (s *SubmissionRecord) HasPending() bool {
	for _, it := range s.Items {
		if it.Decision == model.ReviewDecisionPending {
			return true
		}
	}
	return false
}

// ReviewDecisionInput is one decision of a DecideSubmission call: Decision
// is approved or rejected.
type ReviewDecisionInput struct {
	ChapterID string
	Decision  model.ReviewDecision
	Feedback  string
}

// submissionNewestFirst orders submissions by CreatedAt descending, then ID
// descending. Shared by every DbIf implementation.
func submissionNewestFirst(a, b *SubmissionRecord) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.After(b.CreatedAt)
	}
	return a.ID > b.ID
}

// checkSnapshotSubmissions checks the submissions of s for Restore: novel
// among s.Novels, ids unique. Shared by every DbIf implementation.
func checkSnapshotSubmissions(s *Snapshot) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	ids := make(map[string]struct{}, len(s.Submissions))
	for i, sub := range s.Submissions {
		if sub == nil {
			return fmt.Errorf("submission %d is nil", i)
		}
		if _, ok := novels[sub.NovelID]; !ok {
			return fmt.Errorf("%w: submission %s of novel %s", ErrOrphanSubmission, sub.ID, sub.NovelID)
		}
		if _, dup := ids[sub.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateSubmission, sub.ID)
		}
		ids[sub.ID] = struct{}{}
	}
	return nil
}

// CountWords is the word count of a chapter: the runes of content that are
// not whitespace (unicode.IsSpace).
func CountWords(content string) int {
	n := 0
	for _, r := range content {
		if !unicode.IsSpace(r) {
			n++
		}
	}
	return n
}

// ToSummary returns the table-of-contents view of c (no content, AiPending
// false, the review's ReviewerName empty: the processor fills them in). A
// legacy "done" status reads as draft.
func (c *ChapterRecord) ToSummary() model.ChapterSummary {
	s := model.ChapterSummary{
		ID:                    c.ID,
		NovelID:               c.NovelID,
		VolumeID:              c.VolumeID,
		Title:                 c.Title,
		Status:                c.Status.Normalize(),
		WordCount:             c.WordCount,
		Version:               c.Version,
		CreatedAt:             c.CreatedAt,
		UpdatedAt:             c.UpdatedAt,
		HasUnpublishedChanges: c.HasUnpublishedChanges,
	}
	if c.Review != nil {
		s.Review = &model.ChapterReview{
			SubmissionID: c.Review.SubmissionID,
			Decision:     c.Review.Decision,
			Feedback:     c.Review.Feedback,
			DecidedAt:    c.Review.DecidedAt,
		}
	}
	if c.IsPublished() {
		at := c.PublishedAt
		s.PublishedAt = &at
	}
	return s
}

// ToModel returns the public view of c, content included (AiPending false).
func (c *ChapterRecord) ToModel() model.Chapter {
	return model.Chapter{ChapterSummary: c.ToSummary(), Content: c.Content}
}

// VolumeOrder is one volume of a ReorderManuscript call with the ids of the
// chapters it should hold, in order.
type VolumeOrder struct {
	VolumeID   string
	ChapterIDs []string
}

// volumeLess orders volumes by Position, then ID. Shared by every DbIf
// implementation.
func volumeLess(a, b *VolumeRecord) bool {
	if a.Position != b.Position {
		return a.Position < b.Position
	}
	return a.ID < b.ID
}

// sortChapters orders chapters by the Position of their volume (volumes not
// in vols last), then Position, then ID. Shared by every DbIf implementation.
func sortChapters(chapters []*ChapterRecord, vols []*VolumeRecord) {
	rank := make(map[string]int, len(vols))
	for i, v := range vols {
		rank[v.ID] = i
	}
	r := func(id string) int {
		if i, ok := rank[id]; ok {
			return i
		}
		return len(vols)
	}
	sort.SliceStable(chapters, func(i, j int) bool {
		a, b := chapters[i], chapters[j]
		if ra, rb := r(a.VolumeID), r(b.VolumeID); ra != rb {
			return ra < rb
		}
		if a.VolumeID != b.VolumeID {
			return a.VolumeID < b.VolumeID
		}
		if a.Position != b.Position {
			return a.Position < b.Position
		}
		return a.ID < b.ID
	})
}

// checkManuscriptOrder checks that order names every volume of vols exactly
// once and every chapter of chapters exactly once (ErrManuscriptOrderMismatch
// otherwise) and returns the new position and volume of every chapter and
// the new position of every volume. Shared by every DbIf implementation.
func checkManuscriptOrder(order []VolumeOrder, vols []*VolumeRecord, chapters []*ChapterRecord) (volPos map[string]int, chapVol map[string]string, chapPos map[string]int, err error) {
	known := make(map[string]struct{}, len(vols))
	for _, v := range vols {
		known[v.ID] = struct{}{}
	}
	knownChapters := make(map[string]struct{}, len(chapters))
	for _, c := range chapters {
		knownChapters[c.ID] = struct{}{}
	}
	if len(order) != len(vols) {
		return nil, nil, nil, ErrManuscriptOrderMismatch
	}
	volPos = make(map[string]int, len(order))
	chapVol = make(map[string]string, len(chapters))
	chapPos = make(map[string]int, len(chapters))
	for i, vo := range order {
		if _, ok := known[vo.VolumeID]; !ok {
			return nil, nil, nil, ErrManuscriptOrderMismatch
		}
		if _, dup := volPos[vo.VolumeID]; dup {
			return nil, nil, nil, ErrManuscriptOrderMismatch
		}
		volPos[vo.VolumeID] = i
		for j, id := range vo.ChapterIDs {
			if _, ok := knownChapters[id]; !ok {
				return nil, nil, nil, ErrManuscriptOrderMismatch
			}
			if _, dup := chapVol[id]; dup {
				return nil, nil, nil, ErrManuscriptOrderMismatch
			}
			chapVol[id], chapPos[id] = vo.VolumeID, j
		}
	}
	if len(chapVol) != len(chapters) {
		return nil, nil, nil, ErrManuscriptOrderMismatch
	}
	return volPos, chapVol, chapPos, nil
}

// checkSnapshotManuscript checks covers, volumes and chapters of s for
// Restore: covers of known novels, at most one per novel; volumes of known
// novels with ids unique per novel; chapters of known novels with ids unique
// per novel whose volume is a volume of the same novel. Shared by every DbIf
// implementation.
func checkSnapshotManuscript(s *Snapshot) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	covers := make(map[string]struct{}, len(s.Covers))
	for i, c := range s.Covers {
		if c == nil {
			return fmt.Errorf("cover %d is nil", i)
		}
		if _, ok := novels[c.NovelID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanCover, c.NovelID)
		}
		if _, dup := covers[c.NovelID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateCover, c.NovelID)
		}
		covers[c.NovelID] = struct{}{}
	}
	type key struct{ novel, id string }
	vols := make(map[key]struct{}, len(s.Volumes))
	for i, v := range s.Volumes {
		if v == nil {
			return fmt.Errorf("volume %d is nil", i)
		}
		if _, ok := novels[v.NovelID]; !ok {
			return fmt.Errorf("%w: volume %s of novel %s", ErrOrphanVolume, v.ID, v.NovelID)
		}
		if _, dup := vols[key{v.NovelID, v.ID}]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateVolume, v.ID)
		}
		vols[key{v.NovelID, v.ID}] = struct{}{}
	}
	chapters := make(map[key]struct{}, len(s.Chapters))
	for i, c := range s.Chapters {
		if c == nil {
			return fmt.Errorf("chapter %d is nil", i)
		}
		if _, ok := novels[c.NovelID]; !ok {
			return fmt.Errorf("%w: chapter %s of novel %s", ErrOrphanChapter, c.ID, c.NovelID)
		}
		if _, ok := vols[key{c.NovelID, c.VolumeID}]; !ok {
			return fmt.Errorf("%w: chapter %s of volume %s", ErrOrphanChapter, c.ID, c.VolumeID)
		}
		if _, dup := chapters[key{c.NovelID, c.ID}]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateChapter, c.ID)
		}
		chapters[key{c.NovelID, c.ID}] = struct{}{}
	}
	return nil
}

// ReadingProgressRecord is how far one member has read one listed novel of
// another member, as stored: one record per (UserID, NovelID). Chapters maps
// every chapter the member has read to when it was last read and its
// published word count the first time it was read (a re-read updates ReadAt
// only). LastChapterID / LastReadAt are the latest read; FirstReadAt the
// first (all zero while nothing is read).
//
// PositionChapterID / PositionProgress / PositionAt are where the member
// last left off: the chapter they last had open and how far down it they
// were (0..1 of its text), saved while reading (SaveReadingPosition). A
// record may hold only a position and no read chapter yet (HasReads false):
// such a record never counts as reading anywhere (statistics, readers,
// levels), it only tells where to resume.
type ReadingProgressRecord struct {
	UserID            string                          `json:"userId"`
	NovelID           string                          `json:"novelId"`
	Chapters          map[string]ReadingChapterRecord `json:"chapters"`
	LastChapterID     string                          `json:"lastChapterId"`
	FirstReadAt       time.Time                       `json:"firstReadAt"`
	LastReadAt        time.Time                       `json:"lastReadAt"`
	PositionChapterID string                          `json:"positionChapterId,omitempty"`
	PositionProgress  float64                         `json:"positionProgress,omitempty"`
	PositionAt        time.Time                       `json:"positionAt,omitzero"`
}

// HasReads reports whether the member read at least one chapter: only such
// records count as reading (a position alone does not).
func (r *ReadingProgressRecord) HasReads() bool {
	return len(r.Chapters) > 0
}

// HasPosition reports whether a resume position is saved.
func (r *ReadingProgressRecord) HasPosition() bool {
	return r.PositionChapterID != ""
}

// ReadingPosition is one SaveReadingPosition call: UserID left ChapterID of
// NovelID at Progress (0..1) at At.
type ReadingPosition struct {
	UserID    string
	NovelID   string
	ChapterID string
	Progress  float64
	At        time.Time
}

// ReadingChapterRecord is one read chapter of a ReadingProgressRecord.
type ReadingChapterRecord struct {
	ReadAt time.Time `json:"readAt"`
	Words  int       `json:"words"`
}

// Words is the sum of the words of every read chapter.
func (r *ReadingProgressRecord) Words() int {
	total := 0
	for _, c := range r.Chapters {
		total += c.Words
	}
	return total
}

// DailyActivityRecord is what one member did on one day, as stored: one
// record per (UserID, Date). Date is YYYY-MM-DD in the server's local time
// (the caller picks it). WordsWritten is the growth of the member's own
// chapters saved by themselves (not the AI); WordsRead / ChaptersRead count
// chapters read for the first time; ReadingDay is set by any recorded read,
// re-reads included.
type DailyActivityRecord struct {
	UserID       string `json:"userId"`
	Date         string `json:"date"`
	WordsWritten int    `json:"wordsWritten"`
	WordsRead    int    `json:"wordsRead"`
	ChaptersRead int    `json:"chaptersRead"`
	ReadingDay   bool   `json:"readingDay"`
}

// ChapterRead is one RecordChapterRead call: UserID read chapter ChapterID
// (Words published words) of NovelID at At, on day Date (YYYY-MM-DD).
type ChapterRead struct {
	UserID    string
	NovelID   string
	ChapterID string
	Words     int
	At        time.Time
	Date      string
}

// readingProgressLess orders a user's reading progress by LastReadAt
// descending, then NovelID. Shared by every DbIf implementation.
func readingProgressLess(a, b *ReadingProgressRecord) bool {
	if !a.LastReadAt.Equal(b.LastReadAt) {
		return a.LastReadAt.After(b.LastReadAt)
	}
	return a.NovelID < b.NovelID
}

// checkSnapshotReading checks the reading progress and daily activity of s
// for Restore: user among s.Users (and novel among s.Novels), one record per
// (user, novel) / (user, date). Shared by every DbIf implementation.
func checkSnapshotReading(s *Snapshot, userIDs map[string]struct{}) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	type key struct{ a, b string }
	seen := make(map[key]struct{}, len(s.ReadingProgress))
	for i, r := range s.ReadingProgress {
		if r == nil {
			return fmt.Errorf("reading progress %d is nil", i)
		}
		if _, ok := userIDs[r.UserID]; !ok {
			return fmt.Errorf("%w: user %s", ErrOrphanReadingProgress, r.UserID)
		}
		if _, ok := novels[r.NovelID]; !ok {
			return fmt.Errorf("%w: novel %s", ErrOrphanReadingProgress, r.NovelID)
		}
		k := key{r.UserID, r.NovelID}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: user %s novel %s", ErrDuplicateReadingProgress, r.UserID, r.NovelID)
		}
		seen[k] = struct{}{}
	}
	days := make(map[key]struct{}, len(s.Activity))
	for i, a := range s.Activity {
		if a == nil {
			return fmt.Errorf("daily activity %d is nil", i)
		}
		if _, ok := userIDs[a.UserID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanActivity, a.UserID)
		}
		k := key{a.UserID, a.Date}
		if _, dup := days[k]; dup {
			return fmt.Errorf("%w: user %s date %s", ErrDuplicateActivity, a.UserID, a.Date)
		}
		days[k] = struct{}{}
	}
	return nil
}

// LevelCreditRecord is one source of 月光 points of a member on one level
// track, as stored: one record per (UserID, Track, Key). Key names the
// source ("read:<chapterId>", "rday:<date>", ...; see docs/levels.md);
// NovelID is the novel it is about, when any, so the member's history can
// show its title. Points only grow (RaiseLevelCredits keeps the maximum);
// CreatedAt is when the credit was first raised, UpdatedAt when it last grew.
type LevelCreditRecord struct {
	UserID    string           `json:"userId"`
	Track     model.LevelTrack `json:"track"`
	Key       string           `json:"key"`
	NovelID   string           `json:"novelId,omitempty"`
	Points    int64            `json:"points"`
	CreatedAt time.Time        `json:"createdAt"`
	UpdatedAt time.Time        `json:"updatedAt"`
}

// LevelRaise is one credit of a RaiseLevelCredits call: raise the credit
// (UserID, Track, Key) to at least Points at At.
type LevelRaise struct {
	UserID  string
	Track   model.LevelTrack
	Key     string
	NovelID string
	Points  int64
	At      time.Time
}

// LevelTotal is the points of one member on one track (ListLevelTotals).
// ReachedAt is when the total last grew: the newest UpdatedAt among the
// member's credits on the track.
type LevelTotal struct {
	UserID    string
	Points    int64
	ReachedAt time.Time
}

// levelCreditSnapshotLess is the order of Snapshot.LevelCredits: UserID,
// Track, Key.
func levelCreditSnapshotLess(a, b *LevelCreditRecord) bool {
	if a.UserID != b.UserID {
		return a.UserID < b.UserID
	}
	if a.Track != b.Track {
		return a.Track < b.Track
	}
	return a.Key < b.Key
}

// checkSnapshotLevels checks the level credits of s for Restore: user among
// s.Users, a known track, one credit per (user, track, key). Shared by every
// DbIf implementation.
func checkSnapshotLevels(s *Snapshot, userIDs map[string]struct{}) error {
	type key struct {
		user  string
		track model.LevelTrack
		key   string
	}
	seen := make(map[key]struct{}, len(s.LevelCredits))
	for i, c := range s.LevelCredits {
		if c == nil {
			return fmt.Errorf("level credit %d is nil", i)
		}
		if _, ok := userIDs[c.UserID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanLevelCredit, c.UserID)
		}
		if !c.Track.Valid() {
			return fmt.Errorf("%w: %q", ErrInvalidLevelTrack, c.Track)
		}
		k := key{c.UserID, c.Track, c.Key}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: user %s %s %s", ErrDuplicateLevelCredit, c.UserID, c.Track, c.Key)
		}
		seen[k] = struct{}{}
	}
	return nil
}

// ShelfGroupRecord is one group of a member's bookshelf, as stored. ID is
// unique among all groups; Name is unique per member case-insensitively.
// Position orders a member's groups (0, 1, ...).
type ShelfGroupRecord struct {
	ID        string    `json:"id"`
	UserID    string    `json:"userId"`
	Name      string    `json:"name"`
	Position  int       `json:"position"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// ShelfEntryRecord is one novel on a member's bookshelf, as stored: one
// record per (UserID, NovelID). GroupID is one of the member's groups, or
// empty for ungrouped. AddedAt is when it was put on the shelf, UpdatedAt
// when it last moved.
type ShelfEntryRecord struct {
	UserID    string    `json:"userId"`
	NovelID   string    `json:"novelId"`
	GroupID   string    `json:"groupId,omitempty"`
	AddedAt   time.Time `json:"addedAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// MaintenanceRecord is the maintenance lock for a version update: the
// platform locks itself at StartsAt (in the past = locked now). There is at
// most one. It is operational state, not platform data: it is NOT part of
// Snapshot, so backups never carry it and Restore never touches it
// (restoring a backup neither locks nor unlocks the platform).
type MaintenanceRecord struct {
	StartsAt time.Time `json:"startsAt"`
	Message  string    `json:"message"`
	// the manager who set it, by id and display name at the time
	ScheduledByID   string    `json:"scheduledById"`
	ScheduledByName string    `json:"scheduledByName"`
	UpdatedAt       time.Time `json:"updatedAt"`
}

// shelfGroupLess orders a member's groups: Position, then ID. Shared by
// every DbIf implementation.
func shelfGroupLess(a, b *ShelfGroupRecord) bool {
	if a.Position != b.Position {
		return a.Position < b.Position
	}
	return a.ID < b.ID
}

// shelfEntryLess orders a member's entries: AddedAt descending, then
// NovelID. Shared by every DbIf implementation.
func shelfEntryLess(a, b *ShelfEntryRecord) bool {
	if !a.AddedAt.Equal(b.AddedAt) {
		return a.AddedAt.After(b.AddedAt)
	}
	return a.NovelID < b.NovelID
}

// checkSnapshotShelf checks the bookshelves of s for Restore: every group
// belongs to a user among s.Users, group ids are unique, names unique per
// user case-insensitively; every entry belongs to a user among s.Users and
// a novel among s.Novels, its group (when set) is a group of the same user,
// one entry per (user, novel). Shared by every DbIf implementation.
func checkSnapshotShelf(s *Snapshot, userIDs map[string]struct{}) error {
	novelIDs := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		if n != nil {
			novelIDs[n.ID] = struct{}{}
		}
	}
	type key struct{ a, b string }
	groupOwner := make(map[string]string, len(s.ShelfGroups))
	names := make(map[key]struct{}, len(s.ShelfGroups))
	for i, g := range s.ShelfGroups {
		if g == nil {
			return fmt.Errorf("shelf group %d is nil", i)
		}
		if _, ok := userIDs[g.UserID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanShelfGroup, g.UserID)
		}
		if _, dup := groupOwner[g.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateShelfGroup, g.ID)
		}
		groupOwner[g.ID] = g.UserID
		k := key{g.UserID, shelfGroupNameKey(g.Name)}
		if _, dup := names[k]; dup {
			return fmt.Errorf("%w: user %s name %q", ErrDuplicateShelfGroup, g.UserID, g.Name)
		}
		names[k] = struct{}{}
	}
	seen := make(map[key]struct{}, len(s.ShelfEntries))
	for i, e := range s.ShelfEntries {
		if e == nil {
			return fmt.Errorf("shelf entry %d is nil", i)
		}
		if _, ok := userIDs[e.UserID]; !ok {
			return fmt.Errorf("%w: user %s", ErrOrphanShelfEntry, e.UserID)
		}
		if _, ok := novelIDs[e.NovelID]; !ok {
			return fmt.Errorf("%w: novel %s", ErrOrphanShelfEntry, e.NovelID)
		}
		if e.GroupID != "" && groupOwner[e.GroupID] != e.UserID {
			return fmt.Errorf("%w: group %s", ErrOrphanShelfEntry, e.GroupID)
		}
		k := key{e.UserID, e.NovelID}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: user %s novel %s", ErrDuplicateShelfEntry, e.UserID, e.NovelID)
		}
		seen[k] = struct{}{}
	}
	return nil
}

// AnalyticsGranularity is the length of one AnalyticsPointRecord.
type AnalyticsGranularity string

const (
	AnalyticsMinute AnalyticsGranularity = "minute"
	AnalyticsHour   AnalyticsGranularity = "hour"
)

// AnalyticsPointRecord is the platform traffic of one minute or one hour,
// as stored. Time is its start in UTC (truncated to the minute or hour).
// Operational: not part of a Snapshot, untouched by Restore.
type AnalyticsPointRecord struct {
	Time time.Time `json:"time"`
	// page views in it
	PageViews int `json:"pageViews"`
	// hour: distinct members with any activity in it
	Members int `json:"members,omitempty"`
	// minute: members online (active in the last 5 minutes) at its end, and
	// how many of them were on a chapter
	Online  int `json:"online,omitempty"`
	Reading int `json:"reading,omitempty"`
	// hour: seconds spent on the site, and on chapters
	ActiveSeconds  int64 `json:"activeSeconds,omitempty"`
	ReadingSeconds int64 `json:"readingSeconds,omitempty"`
}

// AnalyticsDayRecord is the platform traffic and activity of one day
// (YYYY-MM-DD, server-local), as stored; one record per date. Counts are
// final once the day is over. The maps count by page kind, referrer
// category / host, device, browser and novel id.
type AnalyticsDayRecord struct {
	Date string `json:"date"`

	PageViews      int   `json:"pageViews"`
	Visitors       int   `json:"visitors"`
	Sessions       int   `json:"sessions"`
	ActiveSeconds  int64 `json:"activeSeconds"`
	ReadingSeconds int64 `json:"readingSeconds"`
	PeakOnline     int   `json:"peakOnline"`

	NewMembers       int `json:"newMembers"`
	ChaptersRead     int `json:"chaptersRead"`
	ChaptersOpened   int `json:"chaptersOpened"`
	ChaptersFinished int `json:"chaptersFinished"`
	WordsWritten     int `json:"wordsWritten"`
	ActiveReaders    int `json:"activeReaders"`
	ActiveAuthors    int `json:"activeAuthors"`
	ShelfAdds        int `json:"shelfAdds"`
	NovelsCreated    int `json:"novelsCreated"`
}

// AnalyticsMemberDayRecord is what one member did on one day, for the
// platform analytics: visited the site, read a chapter, wrote words. One
// record per (date, user).
type AnalyticsMemberDayRecord struct {
	Date    string `json:"date"`
	UserID  string `json:"userId"`
	Visited bool   `json:"visited,omitempty"`
	Read    bool   `json:"read,omitempty"`
	Wrote   bool   `json:"wrote,omitempty"`
}

// MaxAnalyticsMemberDays is how many days of AnalyticsMemberDayRecord are
// kept; older ones are pruned.
const MaxAnalyticsMemberDays = 400

// validAnalyticsDate tells whether d is a YYYY-MM-DD date.
func validAnalyticsDate(d string) bool {
	_, err := time.Parse("2006-01-02", d)
	return err == nil
}

// checkSnapshotAnalytics checks the analytics of s for Restore: valid,
// unique day dates; member days of users among s.Users, one per (date,
// user). Shared by every DbIf implementation.
func checkSnapshotAnalytics(s *Snapshot, userIDs map[string]struct{}) error {
	dates := make(map[string]struct{}, len(s.AnalyticsDays))
	for i, d := range s.AnalyticsDays {
		if d == nil {
			return fmt.Errorf("analytics day %d is nil", i)
		}
		if !validAnalyticsDate(d.Date) {
			return fmt.Errorf("%w: %q", ErrInvalidAnalyticsDay, d.Date)
		}
		if _, dup := dates[d.Date]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateAnalyticsDay, d.Date)
		}
		dates[d.Date] = struct{}{}
	}
	type key struct{ date, user string }
	seen := make(map[key]struct{}, len(s.AnalyticsMemberDays))
	for i, m := range s.AnalyticsMemberDays {
		if m == nil {
			return fmt.Errorf("analytics member day %d is nil", i)
		}
		if !validAnalyticsDate(m.Date) {
			return fmt.Errorf("%w: %q", ErrInvalidAnalyticsDay, m.Date)
		}
		if _, ok := userIDs[m.UserID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanAnalyticsMemberDay, m.UserID)
		}
		k := key{m.Date, m.UserID}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: user %s date %s", ErrDuplicateAnalyticsMemberDay, m.UserID, m.Date)
		}
		seen[k] = struct{}{}
	}
	return nil
}

// shelfGroupNameKey is the case-insensitive form of a group name used for
// the uniqueness rule.
func shelfGroupNameKey(name string) string { return strings.ToLower(name) }

// ApiTokenRecord is an AI access token (personal access token for the MCP
// endpoint) as stored in the DB. Only the SHA-256 hex of the secret is
// stored (TokenHash, unique); Prefix is the secret's first characters. A
// token with AllNovels false grants exactly NovelIDs (an empty list grants
// nothing).
type ApiTokenRecord struct {
	ID         string     `json:"id"`
	UserID     string     `json:"userId"`
	Name       string     `json:"name"`
	Prefix     string     `json:"prefix"`
	TokenHash  string     `json:"tokenHash"`
	AllNovels  bool       `json:"allNovels"`
	NovelIDs   []string   `json:"novelIds"`
	CreatedAt  time.Time  `json:"createdAt"`
	ExpiresAt  *time.Time `json:"expiresAt,omitempty"`
	LastUsedAt *time.Time `json:"lastUsedAt,omitempty"`
}

// AllowsNovel reports whether the token may access novelID.
func (t *ApiTokenRecord) AllowsNovel(novelID string) bool {
	return t.AllNovels || slices.Contains(t.NovelIDs, novelID)
}

// ToModel returns the owner's view of t (no hash). NovelIDs is never nil.
func (t *ApiTokenRecord) ToModel() model.AiToken {
	return model.AiToken{
		ID:         t.ID,
		Name:       t.Name,
		Prefix:     t.Prefix,
		AllNovels:  t.AllNovels,
		NovelIDs:   nonNil(t.NovelIDs),
		CreatedAt:  t.CreatedAt,
		ExpiresAt:  t.ExpiresAt,
		LastUsedAt: t.LastUsedAt,
	}
}

// RevisionRecord is one entry of a novel's change history. Seq is assigned
// by AddRevision: it increases per novel and is never reused, even after
// pruning. TargetID is the novel id for the novel and outline targets.
// Before / After hold the item's API model as JSON (model.Novel, model.Note,
// model.Character, model.Outline); nil means none (Before of a create, After
// of a delete). TokenID, TokenName and SessionID are set for the AI only.
type RevisionRecord struct {
	ID        string                  `json:"id"`
	NovelID   string                  `json:"novelId"`
	Seq       int64                   `json:"seq"`
	Target    model.RevisionTarget    `json:"target"`
	TargetID  string                  `json:"targetId"`
	Action    model.RevisionAction    `json:"action"`
	ActorKind model.RevisionActorKind `json:"actorKind"`
	TokenID   string                  `json:"tokenId,omitempty"`
	TokenName string                  `json:"tokenName,omitempty"`
	SessionID string                  `json:"sessionId,omitempty"`
	Summary   string                  `json:"summary"`
	Before    json.RawMessage         `json:"before,omitempty"`
	After     json.RawMessage         `json:"after,omitempty"`
	CreatedAt time.Time               `json:"createdAt"`
	UpdatedAt time.Time               `json:"updatedAt"`
}

// ToSummary returns the history entry of r, without the snapshots.
func (r *RevisionRecord) ToSummary() model.RevisionSummary {
	return model.RevisionSummary{
		ID:       r.ID,
		NovelID:  r.NovelID,
		Seq:      r.Seq,
		Target:   r.Target,
		TargetID: r.TargetID,
		Action:   r.Action,
		Actor: model.RevisionActor{
			Kind:      r.ActorKind,
			TokenID:   r.TokenID,
			TokenName: r.TokenName,
		},
		SessionID: r.SessionID,
		Summary:   r.Summary,
		CreatedAt: r.CreatedAt,
		UpdatedAt: r.UpdatedAt,
	}
}

// ToModel returns r with its snapshots.
func (r *RevisionRecord) ToModel() model.Revision {
	return model.Revision{RevisionSummary: r.ToSummary(), Before: r.Before, After: r.After}
}

// RevisionQuery filters ListRevisions. Zero values mean no bound / any:
// AfterSeq and BeforeSeq are exclusive seq bounds, Limit <= 0 means no limit.
type RevisionQuery struct {
	AfterSeq  int64
	BeforeSeq int64
	Limit     int
	ActorKind model.RevisionActorKind
	SessionID string
}

// AIPendingTarget is what an AI mark is on. Keep the outline-node kind apart
// from model.RevisionTarget: the outline is marked per node.
type AIPendingTarget string

const (
	AIPendingNovel       AIPendingTarget = "novel"
	AIPendingNote        AIPendingTarget = "note"
	AIPendingCharacter   AIPendingTarget = "character"
	AIPendingOutlineNode AIPendingTarget = "outlineNode"
	AIPendingVolume      AIPendingTarget = "volume"
	AIPendingChapter     AIPendingTarget = "chapter"
)

// Valid reports whether t is one of the known targets.
func (t AIPendingTarget) Valid() bool {
	switch t {
	case AIPendingNovel, AIPendingNote, AIPendingCharacter, AIPendingOutlineNode,
		AIPendingVolume, AIPendingChapter:
		return true
	}
	return false
}

// AIPendingItem is one AI mark ("the AI changed this, the author has not seen
// it") of a novel: TargetID is the novel id (novel info), a note id, a
// character id, an outline node id, a volume id or a chapter id.
type AIPendingItem struct {
	Target   AIPendingTarget `json:"target"`
	TargetID string          `json:"targetId"`
}

// AIPendingRecord is an AI mark with its novel, as in a Snapshot.
type AIPendingRecord struct {
	NovelID  string          `json:"novelId"`
	Target   AIPendingTarget `json:"target"`
	TargetID string          `json:"targetId"`
}

// aiPendingLess orders marks by Target, then TargetID. Shared by every DbIf
// implementation.
func aiPendingLess(a, b AIPendingItem) bool {
	if a.Target != b.Target {
		return a.Target < b.Target
	}
	return a.TargetID < b.TargetID
}

// apiTokenLess orders tokens by CreatedAt ascending, then ID. Shared by every
// DbIf implementation.
func apiTokenLess(a, b *ApiTokenRecord) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.Before(b.CreatedAt)
	}
	return a.ID < b.ID
}

// revisionMerges reports whether r may be merged into latest by AddRevision
// (see there). Shared by every DbIf implementation.
func revisionMerges(latest, r *RevisionRecord, mergeSince time.Time) bool {
	return !mergeSince.IsZero() &&
		latest.Target == r.Target && latest.TargetID == r.TargetID &&
		latest.ActorKind == r.ActorKind && latest.TokenID == r.TokenID &&
		latest.Action == model.RevisionActionUpdate && r.Action == model.RevisionActionUpdate &&
		!latest.UpdatedAt.Before(mergeSince)
}

// revisionMatches reports whether r passes the filters of q.
func revisionMatches(r *RevisionRecord, q RevisionQuery) bool {
	return (q.AfterSeq <= 0 || r.Seq > q.AfterSeq) &&
		(q.BeforeSeq <= 0 || r.Seq < q.BeforeSeq) &&
		(q.ActorKind == "" || r.ActorKind == q.ActorKind) &&
		(q.SessionID == "" || r.SessionID == q.SessionID)
}

// checkSnapshotAI checks the AI data in s for Restore: tokens of known users
// with unique ids and hashes, revisions and marks of known novels without
// duplicates. Shared by every DbIf implementation.
func checkSnapshotAI(s *Snapshot, userIDs map[string]struct{}) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	tokenIDs := make(map[string]struct{}, len(s.ApiTokens))
	hashes := make(map[string]struct{}, len(s.ApiTokens))
	for i, t := range s.ApiTokens {
		if t == nil {
			return fmt.Errorf("api token %d is nil", i)
		}
		if _, ok := userIDs[t.UserID]; !ok {
			return fmt.Errorf("%w: token %s of user %s", ErrOrphanApiToken, t.ID, t.UserID)
		}
		if _, dup := tokenIDs[t.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateApiToken, t.ID)
		}
		tokenIDs[t.ID] = struct{}{}
		if _, dup := hashes[t.TokenHash]; dup {
			return fmt.Errorf("%w: token %s", ErrApiTokenHashTaken, t.ID)
		}
		hashes[t.TokenHash] = struct{}{}
	}
	type revKey struct{ novel, id string }
	type seqKey struct {
		novel string
		seq   int64
	}
	revIDs := make(map[revKey]struct{}, len(s.Revisions))
	revSeqs := make(map[seqKey]struct{}, len(s.Revisions))
	for i, r := range s.Revisions {
		if r == nil {
			return fmt.Errorf("revision %d is nil", i)
		}
		if _, ok := novels[r.NovelID]; !ok {
			return fmt.Errorf("%w: revision %s of novel %s", ErrOrphanRevision, r.ID, r.NovelID)
		}
		if _, dup := revIDs[revKey{r.NovelID, r.ID}]; dup {
			return fmt.Errorf("%w: id %s", ErrDuplicateRevision, r.ID)
		}
		revIDs[revKey{r.NovelID, r.ID}] = struct{}{}
		if _, dup := revSeqs[seqKey{r.NovelID, r.Seq}]; dup {
			return fmt.Errorf("%w: novel %s seq %d", ErrDuplicateRevision, r.NovelID, r.Seq)
		}
		revSeqs[seqKey{r.NovelID, r.Seq}] = struct{}{}
	}
	marks := make(map[AIPendingRecord]struct{}, len(s.AIPending))
	for i, m := range s.AIPending {
		if m == nil {
			return fmt.Errorf("ai mark %d is nil", i)
		}
		if _, ok := novels[m.NovelID]; !ok {
			return fmt.Errorf("%w: novel %s", ErrOrphanAIPending, m.NovelID)
		}
		if _, dup := marks[*m]; dup {
			return fmt.Errorf("%w: novel %s %s %s", ErrDuplicateAIPending, m.NovelID, m.Target, m.TargetID)
		}
		marks[*m] = struct{}{}
	}
	return nil
}

// noteListLess is the order of ListNotes: pinned first, then UpdatedAt
// descending, then ID ascending. Shared by every DbIf implementation.
func noteListLess(a, b *NoteRecord) bool {
	if a.Pinned != b.Pinned {
		return a.Pinned
	}
	if !a.UpdatedAt.Equal(b.UpdatedAt) {
		return a.UpdatedAt.After(b.UpdatedAt)
	}
	return a.ID < b.ID
}

// noteSnapshotLess is the order of Snapshot.Notes: NovelID, then CreatedAt
// ascending, then ID. Shared by every DbIf implementation.
func noteSnapshotLess(a, b *NoteRecord) bool {
	if a.NovelID != b.NovelID {
		return a.NovelID < b.NovelID
	}
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.Before(b.CreatedAt)
	}
	return a.ID < b.ID
}

// removeCharacterFromOutline drops character id from o: its character nodes,
// every edge touching one of them, its character edges and its id in event
// nodes' CharacterIDs. It reports whether anything changed; it does not touch
// Version or UpdatedAt. Shared by every DbIf implementation.
func removeCharacterFromOutline(o *OutlineRecord, id string) bool {
	changed := false
	removed := map[string]struct{}{}
	nodes := make([]model.OutlineNode, 0, len(o.Nodes))
	for _, n := range o.Nodes {
		if n.Kind == model.OutlineNodeCharacter && n.CharacterID == id {
			removed[n.ID] = struct{}{}
			changed = true
			continue
		}
		if n.Kind == model.OutlineNodeEvent && slices.Contains(n.CharacterIDs, id) {
			n.CharacterIDs = slices.DeleteFunc(slices.Clone(n.CharacterIDs), func(c string) bool { return c == id })
			changed = true
		}
		nodes = append(nodes, n)
	}
	edges := make([]model.OutlineEdge, 0, len(o.Edges))
	for _, e := range o.Edges {
		_, src := removed[e.Source]
		_, dst := removed[e.Target]
		if src || dst || (e.Kind == model.OutlineEdgeCharacter && e.CharacterID == id) {
			changed = true
			continue
		}
		edges = append(edges, e)
	}
	o.Nodes, o.Edges = nodes, edges
	return changed
}

// outlineCharacterRefs calls check for every character reference of o, nodes
// first and in order, then edges; check returns an error to stop.
func outlineCharacterRefs(o *OutlineRecord, check func(elementID, characterID string) error) error {
	for _, n := range o.Nodes {
		if n.CharacterID != "" {
			if err := check(n.ID, n.CharacterID); err != nil {
				return err
			}
		}
		for _, c := range n.CharacterIDs {
			if err := check(n.ID, c); err != nil {
				return err
			}
		}
	}
	for _, e := range o.Edges {
		if e.CharacterID != "" {
			if err := check(e.ID, e.CharacterID); err != nil {
				return err
			}
		}
	}
	return nil
}

// checkSnapshotNovels checks the referential integrity of the novel data in s
// for Restore: unique ids, no orphans (characters, outlines and notes of a
// novel not in s), and outlines whose node ids are unique,
// whose edges connect existing nodes and whose character references are
// characters of the same novel. Shared by every DbIf implementation.
func checkSnapshotNovels(s *Snapshot, userIDs map[string]struct{}) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for i, n := range s.Novels {
		if n == nil {
			return fmt.Errorf("novel %d is nil", i)
		}
		if _, dup := novels[n.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateNovel, n.ID)
		}
		if _, ok := userIDs[n.AuthorID]; !ok {
			return fmt.Errorf("%w: novel %s of user %s", ErrOrphanNovel, n.ID, n.AuthorID)
		}
		novels[n.ID] = struct{}{}
	}
	characters := make(map[string]map[string]struct{}, len(s.Novels))
	for i, c := range s.Characters {
		if c == nil {
			return fmt.Errorf("character %d is nil", i)
		}
		if _, ok := novels[c.NovelID]; !ok {
			return fmt.Errorf("%w: character %s of novel %s", ErrOrphanCharacter, c.ID, c.NovelID)
		}
		if characters[c.NovelID] == nil {
			characters[c.NovelID] = map[string]struct{}{}
		}
		if _, dup := characters[c.NovelID][c.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateCharacter, c.ID)
		}
		characters[c.NovelID][c.ID] = struct{}{}
	}
	outlines := make(map[string]struct{}, len(s.Outlines))
	for i, o := range s.Outlines {
		if o == nil {
			return fmt.Errorf("outline %d is nil", i)
		}
		if _, ok := novels[o.NovelID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanOutline, o.NovelID)
		}
		if _, dup := outlines[o.NovelID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateOutline, o.NovelID)
		}
		outlines[o.NovelID] = struct{}{}

		nodeIDs := make(map[string]struct{}, len(o.Nodes))
		for _, n := range o.Nodes {
			if _, dup := nodeIDs[n.ID]; dup {
				return fmt.Errorf("%w: outline %s has node %s twice", ErrInvalidOutlineRef, o.NovelID, n.ID)
			}
			nodeIDs[n.ID] = struct{}{}
		}
		for _, e := range o.Edges {
			_, src := nodeIDs[e.Source]
			_, dst := nodeIDs[e.Target]
			if !src || !dst {
				return fmt.Errorf("%w: outline %s edge %s", ErrInvalidOutlineRef, o.NovelID, e.ID)
			}
		}
		chars := characters[o.NovelID]
		if err := outlineCharacterRefs(o, func(elementID, characterID string) error {
			if _, ok := chars[characterID]; !ok {
				return fmt.Errorf("%w: outline %s: %s references character %s", ErrInvalidOutlineRef, o.NovelID, elementID, characterID)
			}
			return nil
		}); err != nil {
			return err
		}
	}
	notes := make(map[string]map[string]struct{}, len(s.Novels))
	for i, n := range s.Notes {
		if n == nil {
			return fmt.Errorf("note %d is nil", i)
		}
		if _, ok := novels[n.NovelID]; !ok {
			return fmt.Errorf("%w: note %s of novel %s", ErrOrphanNote, n.ID, n.NovelID)
		}
		if notes[n.NovelID] == nil {
			notes[n.NovelID] = map[string]struct{}{}
		}
		if _, dup := notes[n.NovelID][n.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateNote, n.ID)
		}
		notes[n.NovelID][n.ID] = struct{}{}
	}
	return nil
}

// DbIf is the whole storage layer. The processor only talks to storage
// through it (via SystemContext), so the database is chosen by db.type in
// config.yaml alone. To add a database:
//
//  1. implement DbIf in one file, e.g. dbPostgres.go
//  2. add its db.type to newDb below
//  3. add it to dbFactories in db_test.go; the contract tests there must pass
//
// The behaviors documented on each method (case-insensitive usernames, the
// last-manager rule, ordering) are part of the contract, not bbolt details.
type DbIf interface {
	Release() error

	// CreateUser stores a new user. The username is unique case-insensitively;
	// ErrUsernameTaken when another user already has it.
	CreateUser(u *UserRecord) error
	// GetUserByID returns ErrUserNotFound when there is no such user.
	GetUserByID(id string) (*UserRecord, error)
	// GetUserByUsername looks the username up case-insensitively;
	// ErrUserNotFound when there is no such user.
	GetUserByUsername(username string) (*UserRecord, error)
	// ListUsers returns all users ordered by CreatedAt ascending.
	ListUsers() ([]*UserRecord, error)
	// UpdateUser loads the user, lets mutate change it and stores the result,
	// all in one write transaction. An error from mutate aborts the update and
	// is returned as is. The update is refused with ErrLastManager when it
	// would leave no enabled manager, and with ErrUsernameImmutable when it
	// changes the ID or username.
	UpdateUser(id string, mutate func(u *UserRecord) error) (*UserRecord, error)

	// GetAuthorProfile returns the profile of the user with id userID;
	// ErrAuthorProfileNotFound when that user has none (or does not exist).
	// It does not look at the user's isAuthor flag: turning the author area
	// off keeps the profile.
	GetAuthorProfile(userID string) (*AuthorProfileRecord, error)
	// PutAuthorProfile creates or replaces the profile of p.UserID (an
	// upsert) in one write transaction and returns the stored record.
	//
	// Timestamps: the caller sets p.UpdatedAt. p.CreatedAt is ignored: the
	// stored profile's CreatedAt is kept, and on the first save it becomes
	// p.UpdatedAt.
	//
	// Pen names are unique case-insensitively across all profiles; the check
	// and the write happen in the same transaction, so of two concurrent saves
	// of one pen name exactly one wins. ErrPenNameTaken when another user's
	// profile has it; re-saving one's own pen name (in any casing) is fine,
	// and changing it frees the old one. ErrUserNotFound when the user does
	// not exist. Validation of the values is the caller's job.
	PutAuthorProfile(p *AuthorProfileRecord) (*AuthorProfileRecord, error)

	// Novels. Every novel the DB returns has its derived fields filled in
	// (CharacterCount, HasCover, CoverUpdatedAt, ChapterCount, WordCount),
	// from the same transaction. Every write that touches a novel's
	// characters, outline, notes, cover, volumes or chapters also sets the
	// novel's UpdatedAt, in the same transaction. Ownership (AuthorID) is
	// checked by the caller; the DB only refuses to change it. Validation of
	// the values is the caller's job.

	// CreateNovel stores a new novel. ErrUserNotFound when n.AuthorID is not a
	// user; an error when the id is taken.
	CreateNovel(n *NovelRecord) error
	// GetNovel returns ErrNovelNotFound when there is no such novel.
	GetNovel(id string) (*NovelRecord, error)
	// ListNovelsByAuthor returns the novels of authorID ordered by UpdatedAt
	// descending, then ID ascending; never nil.
	ListNovelsByAuthor(authorID string) ([]*NovelRecord, error)
	// ListListedNovels returns every novel with a ListedAt (derived fields
	// filled in), ordered by ID; never nil.
	ListListedNovels() ([]*NovelRecord, error)
	// UpdateNovel loads the novel, lets mutate change it and stores the result
	// in one write transaction. An error from mutate aborts the update and is
	// returned as is (so mutate can refuse a novel the caller does not own).
	// ErrNovelNotFound when there is no such novel; ErrImmutableField when
	// mutate changes ID, AuthorID or CreatedAt. mutate sets UpdatedAt; its
	// changes to ListedAt are overwritten (only PublishChapters sets it).
	UpdateNovel(id string, mutate func(n *NovelRecord) error) (*NovelRecord, error)
	// DeleteNovel removes the novel, all its characters, its outline, all its
	// notes, its cover, all its volumes and chapters, its submissions, its
	// revisions (and revision seq counter), its AI marks, every member's
	// reading progress of it and every member's shelf entry of it in one
	// write transaction (the daily activity stays: it is history).
	// ErrNovelNotFound when there is no such novel.
	DeleteNovel(id string) error

	// ListCharacters returns the characters of novelID ordered by CreatedAt
	// ascending, then ID; never nil. ErrNovelNotFound when there is no such
	// novel.
	ListCharacters(novelID string) ([]*CharacterRecord, error)
	// CreateCharacter stores a new character of c.NovelID and sets the novel's
	// UpdatedAt to c.UpdatedAt, in one write transaction. The caller sets
	// c.CreatedAt and c.UpdatedAt. ErrNovelNotFound when the novel does not
	// exist, ErrTooManyCharacters when it already has MaxCharactersPerNovel
	// (counted in the same transaction, so concurrent creates cannot exceed
	// it); an error when the id is taken.
	CreateCharacter(c *CharacterRecord) error
	// UpdateCharacter loads the character, lets mutate change it and stores
	// the result, setting the novel's UpdatedAt to the character's new
	// UpdatedAt, in one write transaction. An error from mutate is returned as
	// is. ErrNovelNotFound / ErrCharacterNotFound when either does not exist;
	// ErrImmutableField when mutate changes ID, NovelID or CreatedAt.
	UpdateCharacter(novelID, id string, mutate func(c *CharacterRecord) error) (*CharacterRecord, error)
	// DeleteCharacter removes the character and, in the same write
	// transaction, every reference to it from the novel's outline: its
	// character nodes and every edge touching them, its character edges and
	// its id in event nodes' CharacterIDs. When the outline changed, its
	// Version is incremented and its UpdatedAt set to now. The novel's
	// UpdatedAt is set to now. The character's AI mark and the AI marks of
	// the outline nodes removed with it are removed too. ErrNovelNotFound /
	// ErrCharacterNotFound when either does not exist.
	DeleteCharacter(novelID, id string, now time.Time) error

	// GetOutline returns the outline of novelID; a never-saved outline is an
	// empty record (Version 0, empty Nodes and Edges, zero UpdatedAt).
	// ErrNovelNotFound when there is no such novel.
	GetOutline(novelID string) (*OutlineRecord, error)
	// PutOutline replaces the outline of novelID in one write transaction:
	// ErrNovelNotFound when the novel does not exist; ErrOutlineConflict when
	// expectedVersion is not the stored version (0 for a never-saved
	// outline); an *UnknownCharacterError (wrapping ErrUnknownCharacter) when
	// a node's CharacterID / CharacterIDs or an edge's CharacterID is not a
	// character of this novel. These checks run in the write transaction, so
	// of concurrent saves of one version exactly one wins, and a concurrent
	// DeleteCharacter can never leave a dangling reference. On success the
	// stored Version is expectedVersion+1, UpdatedAt is now, and the novel's
	// UpdatedAt is now; the AI marks of nodes that are no longer in the
	// outline are removed. Validation of the shape is the caller's job.
	PutOutline(novelID string, expectedVersion int, nodes []model.OutlineNode, edges []model.OutlineEdge, now time.Time) (*OutlineRecord, error)

	// ListNotes returns the notes of novelID, content included, pinned first,
	// then UpdatedAt descending, then ID ascending; never nil.
	// ErrNovelNotFound when there is no such novel.
	ListNotes(novelID string) ([]*NoteRecord, error)
	// GetNote returns note id of novelID. ErrNovelNotFound / ErrNoteNotFound
	// when either does not exist (a note of another novel is not found).
	GetNote(novelID, id string) (*NoteRecord, error)
	// CreateNote stores a new note of n.NovelID and sets the novel's UpdatedAt
	// to n.UpdatedAt, in one write transaction. The caller sets every field
	// (Version 1, CreatedAt, UpdatedAt). ErrNovelNotFound when the novel does
	// not exist, ErrTooManyNotes when it already has MaxNotesPerNovel (counted
	// in the same transaction, so concurrent creates cannot exceed it); an
	// error when the id is taken.
	CreateNote(n *NoteRecord) error
	// UpdateNote loads the note, checks that its Version is expectedVersion
	// (ErrNoteConflict otherwise, and nothing changes), lets mutate change it
	// and stores the result with Version expectedVersion+1, setting the
	// novel's UpdatedAt to the note's new UpdatedAt, all in one write
	// transaction; so of concurrent updates of one version exactly one wins.
	// mutate sets UpdatedAt; a change it makes to Version is overwritten. An
	// error from mutate is returned as is. ErrNovelNotFound / ErrNoteNotFound
	// when either does not exist; ErrImmutableField when mutate changes ID,
	// NovelID or CreatedAt.
	UpdateNote(novelID, id string, expectedVersion int, mutate func(n *NoteRecord) error) (*NoteRecord, error)
	// DeleteNote removes the note and its AI mark and sets the novel's
	// UpdatedAt to now, in one write transaction. ErrNovelNotFound /
	// ErrNoteNotFound when either does not exist.
	DeleteNote(novelID, id string, now time.Time) error

	// Covers. Validation of the image is the caller's job.

	// GetCover returns the cover of novelID with its Data. ErrNovelNotFound /
	// ErrCoverNotFound when the novel or its cover does not exist.
	GetCover(novelID string) (*CoverRecord, error)
	// PutCover creates or replaces the cover of c.NovelID and sets the novel's
	// UpdatedAt to c.UpdatedAt, in one write transaction. ErrNovelNotFound
	// when the novel does not exist.
	PutCover(c *CoverRecord) error
	// DeleteCover removes the cover of novelID and sets the novel's UpdatedAt
	// to now, in one write transaction. ErrNovelNotFound / ErrCoverNotFound
	// when the novel or its cover does not exist.
	DeleteCover(novelID string, now time.Time) error

	// Manuscript: volumes and chapters. Validation of the values is the
	// caller's job; every write below sets the novel's UpdatedAt in the same
	// transaction.

	// ListVolumes returns the volumes of novelID ordered by Position, then
	// ID; never nil. ErrNovelNotFound when there is no such novel.
	ListVolumes(novelID string) ([]*VolumeRecord, error)
	// GetVolume returns volume id of novelID. ErrNovelNotFound /
	// ErrVolumeNotFound when either does not exist (a volume of another novel
	// is not found).
	GetVolume(novelID, id string) (*VolumeRecord, error)
	// CreateVolume stores a new volume of v.NovelID after the novel's last
	// volume (it sets v.Position) and sets the novel's UpdatedAt to
	// v.UpdatedAt, in one write transaction. The caller sets ID, Title,
	// CreatedAt and UpdatedAt. ErrNovelNotFound when the novel does not
	// exist, ErrTooManyVolumes when it already has MaxVolumesPerNovel
	// (counted in the same transaction); an error when the id is taken.
	CreateVolume(v *VolumeRecord) error
	// UpdateVolume loads the volume, lets mutate change it and stores the
	// result, setting the novel's UpdatedAt to the volume's new UpdatedAt, in
	// one write transaction. mutate sets UpdatedAt; a change it makes to
	// Position is ignored. An error from mutate is returned as is.
	// ErrNovelNotFound / ErrVolumeNotFound when either does not exist;
	// ErrImmutableField when mutate changes ID, NovelID or CreatedAt.
	UpdateVolume(novelID, id string, mutate func(v *VolumeRecord) error) (*VolumeRecord, error)
	// DeleteVolume removes the volume and its AI mark and sets the novel's
	// UpdatedAt to now, in one write transaction. ErrVolumeNotEmpty (and
	// nothing changes) when a chapter is still in it, checked in the same
	// transaction. ErrNovelNotFound / ErrVolumeNotFound when either does not
	// exist.
	DeleteVolume(novelID, id string, now time.Time) error

	// ListChapters returns the chapters of novelID WITHOUT their Content and
	// PublishedContent (both ""; the derived fields are filled in), ordered by the Position of their volume,
	// then Position, then ID; never nil. ErrNovelNotFound when there is no
	// such novel.
	ListChapters(novelID string) ([]*ChapterRecord, error)
	// GetChapter returns chapter id of novelID with its Content and
	// PublishedContent.
	// ErrNovelNotFound / ErrChapterNotFound when either does not exist (a
	// chapter of another novel is not found).
	GetChapter(novelID, id string) (*ChapterRecord, error)
	// CreateChapter stores a new chapter of c.NovelID after the last chapter
	// of volume c.VolumeID (it sets c.Position and c.WordCount) and sets the
	// novel's UpdatedAt to c.UpdatedAt, in one write transaction. The caller
	// sets ID, VolumeID, Title, Content, Version (1), CreatedAt and
	// UpdatedAt; a new chapter is always a draft without review or published
	// copy (the DB resets Status, Review and the Published fields). ErrNovelNotFound when the novel does not exist,
	// ErrVolumeNotFound when c.VolumeID is not a volume of the novel,
	// ErrTooManyChapters when it already has MaxChaptersPerNovel (counted in
	// the same transaction); an error when the id is taken.
	CreateChapter(c *ChapterRecord) error
	// UpdateChapter loads the chapter, checks that its Version is
	// expectedVersion (ErrChapterConflict otherwise, and nothing changes),
	// lets mutate change it and stores the result with Version
	// expectedVersion+1, setting the novel's UpdatedAt to the chapter's new
	// UpdatedAt, all in one write transaction. mutate sets UpdatedAt; changes
	// it makes to Version, Position or WordCount are overwritten (moving a
	// chapter is ReorderManuscript), and so are its changes to Review and
	// the published copy (only the workflow methods change those). Content is
	// kept exactly. A pending chapter (in review) is locked: ErrChapterInReview
	// before mutate is called (checked after the version). An error from
	// mutate is returned as is. ErrNovelNotFound / ErrChapterNotFound when
	// either does not exist; ErrImmutableField when mutate changes ID,
	// NovelID, VolumeID or CreatedAt, or sets Status to anything but its
	// stored value or draft.
	UpdateChapter(novelID, id string, expectedVersion int, mutate func(c *ChapterRecord) error) (*ChapterRecord, error)
	// DeleteChapter removes the chapter (with its published copy) and its AI
	// mark and sets the novel's UpdatedAt to now, in one write transaction.
	// ErrNovelNotFound / ErrChapterNotFound when either does not exist;
	// ErrChapterInReview when the chapter is pending.
	DeleteChapter(novelID, id string, now time.Time) error
	// ReorderManuscript puts the volumes of novelID in the order of order and
	// every chapter into the volume that lists it, at its index there,
	// rewriting Position (0, 1, ...) and VolumeID, and sets the novel's
	// UpdatedAt to now, in one write transaction. order must name every
	// volume of the novel exactly once and every chapter of the novel
	// exactly once, checked in the same transaction: ErrManuscriptOrderMismatch
	// (and nothing changes) otherwise. Volumes' and chapters' UpdatedAt and
	// Version are kept. ErrNovelNotFound when there is no such novel.
	ReorderManuscript(novelID string, order []VolumeOrder, now time.Time) error

	// ---- review and publishing ----

	// CreateSubmission stores s as a new pending submission of s.NovelID and
	// puts its chapters in review, in one write transaction. The caller sets
	// ID, NovelID, CreatedAt and one item per chapter with ChapterID; the DB
	// sets Status (pending), orders the items in the novel's manuscript order
	// and fills in each item's ChapterTitle, WordCount, PrevStatus (the
	// chapter's status) and Decision (pending), and sets every chapter's
	// Status to pending (Version and UpdatedAt are kept). check, when not
	// nil, is called first with the novel and its chapters (like
	// ListChapters, from the same transaction); its error is returned as is
	// and nothing changes. ErrNovelNotFound when the novel does not exist,
	// ErrEmptySubmission without items, ErrChapterNotFound for an item that
	// is not a chapter of the novel and ErrChapterNotSubmittable for one whose
	// chapter is not draft or rejected (also a chapter listed twice); nothing
	// changes then.
	CreateSubmission(s *SubmissionRecord, check func(n *NovelRecord, chapters []*ChapterRecord) error) error
	// GetSubmission returns submission id. ErrSubmissionNotFound when there is
	// no such submission.
	GetSubmission(id string) (*SubmissionRecord, error)
	// ListSubmissions returns the submissions of novelID, newest first
	// (CreatedAt descending, then ID descending); never nil. ErrNovelNotFound
	// when there is no such novel.
	ListSubmissions(novelID string) ([]*SubmissionRecord, error)
	// ListPendingSubmissions returns every pending submission, oldest first
	// (CreatedAt ascending, then ID ascending); never nil.
	ListPendingSubmissions() ([]*SubmissionRecord, error)
	// WithdrawSubmission closes submission id of novelID, in one write
	// transaction: its pending items become withdrawn (DecidedAt now) and
	// their chapters, while still pending, go back to the item's PrevStatus;
	// ClosedAt is now. ErrSubmissionNotFound when there is no such submission
	// of novelID, ErrSubmissionClosed when it is closed already.
	WithdrawSubmission(novelID, id string, now time.Time) (*SubmissionRecord, error)
	// DecideSubmission applies decisions to submission id, in one write
	// transaction: each item gets the decision, feedback, reviewerID and
	// DecidedAt now, and its chapter gets Status approved / rejected and a
	// Review with the same values (Version and UpdatedAt are kept). When no
	// item is pending afterwards the submission closes (ClosedAt now).
	// All-or-nothing: ErrSubmissionNotFound when there is no such
	// submission, ErrInvalidReviewDecision for a decision that is not
	// approved or rejected, ErrReviewItemNotFound for a chapter that is not
	// in the submission, ErrReviewItemDecided for an item that is not pending
	// (a chapter decided twice in one call included), ErrChapterNotFound when
	// the chapter of a pending item is gone.
	DecideSubmission(id, reviewerID string, decisions []ReviewDecisionInput, now time.Time) (*SubmissionRecord, error)
	// PublishChapters publishes chapterIDs of novelID, in one write
	// transaction: each chapter gets Status published and a published copy of
	// its Title and Content with PublishedAt now (Version and UpdatedAt are
	// kept). check, when not nil, is called first with the novel and its
	// chapters (like ListChapters, from the same transaction); its error is
	// returned as is and nothing changes; when it returns list = true and the
	// novel has no ListedAt yet, ListedAt becomes now. ErrNovelNotFound when
	// the novel does not exist, ErrChapterNotFound for an id that is not a
	// chapter of the novel, ErrChapterNotApproved for a chapter that is not
	// approved (also one listed twice); nothing changes then.
	PublishChapters(novelID string, chapterIDs []string, now time.Time, check func(n *NovelRecord, chapters []*ChapterRecord) (list bool, err error)) error

	// AI access tokens. Validation of the values is the caller's job.

	// CreateApiToken stores a new token of t.UserID in one write transaction.
	// ErrUserNotFound when the user does not exist; ErrTooManyApiTokens when
	// the user already has MaxApiTokensPerUser (counted in the same
	// transaction); ErrApiTokenHashTaken when another token has t.TokenHash;
	// an error when the id is taken.
	CreateApiToken(t *ApiTokenRecord) error
	// GetApiTokenByHash returns the token whose TokenHash is hash;
	// ErrApiTokenNotFound when there is none.
	GetApiTokenByHash(hash string) (*ApiTokenRecord, error)
	// ListApiTokens returns the tokens of userID ordered by CreatedAt
	// ascending, then ID; never nil.
	ListApiTokens(userID string) ([]*ApiTokenRecord, error)
	// DeleteApiToken removes token id of userID (and its hash) in one write
	// transaction; ErrApiTokenNotFound when there is none (also when the
	// token belongs to another user).
	DeleteApiToken(userID, id string) error
	// TouchApiToken sets the LastUsedAt of token id of userID to at;
	// ErrApiTokenNotFound when there is none.
	TouchApiToken(userID, id string, at time.Time) error

	// Revisions (change history), per novel.

	// AddRevision stores r in one write transaction and returns the stored
	// revision. ErrNovelNotFound when r.NovelID does not exist. When
	// mergeSince is not zero and the novel's latest revision (highest Seq)
	// has the same Target, TargetID, ActorKind and TokenID, both actions are
	// update and its UpdatedAt is not before mergeSince, that revision is
	// updated in place (After, Summary and UpdatedAt from r; ID, Seq, Before,
	// CreatedAt and the rest kept) and returned. Otherwise r is stored with
	// the novel's next Seq (r.Seq is ignored; a seq is never reused, even
	// after pruning or a merge). Then the oldest revisions beyond
	// MaxRevisionsPerNovel are removed, in the same transaction. The caller
	// sets ID, CreatedAt and UpdatedAt.
	AddRevision(r *RevisionRecord, mergeSince time.Time) (*RevisionRecord, error)
	// ListRevisions returns the revisions of novelID that match q, newest
	// (highest Seq) first, at most q.Limit of them (never nil), plus the
	// novel's highest Seq whatever the filters (0 when it has no revision)
	// and whether more matching revisions exist beyond the limit.
	// ErrNovelNotFound when there is no such novel.
	ListRevisions(novelID string, q RevisionQuery) (items []*RevisionRecord, latestSeq int64, hasMore bool, err error)
	// GetRevision returns revision id of novelID. ErrNovelNotFound /
	// ErrRevisionNotFound when either does not exist.
	GetRevision(novelID, id string) (*RevisionRecord, error)

	// AI marks, per novel; stored apart from the items, so marking never
	// changes an item's version or UpdatedAt.

	// SetAIPending adds (pending true) or removes (pending false) the marks
	// items of novelID in one write transaction; adding an existing mark or
	// removing a missing one is fine. ErrNovelNotFound when there is no such
	// novel.
	SetAIPending(novelID string, items []AIPendingItem, pending bool) error
	// ListAIPending returns the marks of novelID ordered by Target, then
	// TargetID; never nil. ErrNovelNotFound when there is no such novel.
	ListAIPending(novelID string) ([]AIPendingItem, error)
	// ClearAIPending removes every mark of novelID. ErrNovelNotFound when
	// there is no such novel.
	ClearAIPending(novelID string) error

	// Reading statistics. The caller checks that the novel is listed, the
	// chapter published and the reader not its author; dates are YYYY-MM-DD
	// strings picked by the caller.

	// RecordChapterRead records that r.UserID read r.ChapterID of r.NovelID,
	// in one write transaction: the (user, novel) progress is created when
	// missing (FirstReadAt r.At, also when the progress held only a position
	// so far; the position is kept); the chapter's ReadAt and the progress's
	// LastChapterID / LastReadAt become r.ChapterID / r.At. firstRead is true
	// when the member had not read the chapter before: then the chapter keeps
	// r.Words and the day r.Date gets WordsRead += r.Words and ChaptersRead
	// += 1; a re-read keeps the stored words and adds nothing. Either way the
	// day is a ReadingDay. Then the user's oldest days beyond
	// MaxActivityDaysPerUser are removed. ErrUserNotFound /
	// ErrNovelNotFound when either does not exist.
	RecordChapterRead(r ChapterRead) (firstRead bool, err error)
	// AddWordsWritten adds words to the WordsWritten of userID on day date in
	// one write transaction (creating the day when missing) and removes the
	// user's oldest days beyond MaxActivityDaysPerUser; words <= 0 changes
	// nothing. ErrUserNotFound when the user does not exist.
	AddWordsWritten(userID, date string, words int) error
	// SaveReadingPosition sets the position of the (p.UserID, p.NovelID)
	// progress to p.ChapterID / p.Progress / p.At in one write transaction,
	// creating a position-only progress (no read chapters, zero read times)
	// when missing; read chapters and daily activity are left alone.
	// ErrUserNotFound / ErrNovelNotFound when either does not exist.
	SaveReadingPosition(p ReadingPosition) error
	// GetReadingProgress returns the progress of userID in novelID (also a
	// position-only one); ErrReadingProgressNotFound when there is none.
	GetReadingProgress(userID, novelID string) (*ReadingProgressRecord, error)
	// ListReadingProgressByUser returns the progress of userID, LastReadAt
	// descending, then NovelID; never nil. Position-only records are
	// included (callers counting reading skip them, see HasReads).
	ListReadingProgressByUser(userID string) ([]*ReadingProgressRecord, error)
	// ListReadingProgressByNovel returns every member's progress of novelID
	// ordered by UserID; never nil (also for an unknown novel).
	// Position-only records are included, like ListReadingProgressByUser.
	ListReadingProgressByNovel(novelID string) ([]*ReadingProgressRecord, error)
	// CountNovelReaders returns, for each of novelIDs, how many members have
	// read at least one chapter of it (position-only progress does not
	// count; 0 for a novel without any, or unknown), read in one
	// transaction.
	CountNovelReaders(novelIDs []string) (map[string]int, error)
	// ListDailyActivity returns the kept days of userID, Date ascending;
	// never nil.
	ListDailyActivity(userID string) ([]*DailyActivityRecord, error)

	// Levels. A credit only ever grows: raising it to fewer points than it
	// has changes nothing, so every source can be raised again safely.

	// RaiseLevelCredits raises every credit of raises in one write
	// transaction (all or nothing): a missing credit is created with Points
	// (CreatedAt = UpdatedAt = At); an existing one with fewer points gets
	// Points and UpdatedAt At (NovelID is kept when the raise has none); one
	// with as many or more is left alone. The (user, track) total grows by
	// the difference in the same transaction. deltas[i] is what raises[i]
	// added (raising one credit twice in a call counts its growth once).
	// Points <= 0 changes nothing. ErrUserNotFound when a user does not
	// exist, ErrInvalidLevelTrack for an unknown track.
	RaiseLevelCredits(raises []LevelRaise) (deltas []int64, err error)
	// GetLevelTotals returns the points of userID per track, the sum of
	// their credits; a track without any is missing. Never nil, also for an
	// unknown user.
	GetLevelTotals(userID string) (map[model.LevelTrack]int64, error)
	// ListRecentLevelCredits returns at most limit credits of userID on
	// track, UpdatedAt descending, then Key; never nil.
	ListRecentLevelCredits(userID string, track model.LevelTrack, limit int) ([]*LevelCreditRecord, error)
	// ListLevelTotals returns the total of every member with more than 0
	// points on track (the rankings), UserID ascending; never nil.
	// ErrInvalidLevelTrack for an unknown track.
	ListLevelTotals(track model.LevelTrack) ([]LevelTotal, error)

	// Bookshelves: every member's own groups and shelved novels. Whether a
	// novel may be shelved (listed, visible) and the name rules are the
	// caller's job.

	// ListShelfGroups returns the groups of userID ordered by Position, then
	// ID; never nil.
	ListShelfGroups(userID string) ([]*ShelfGroupRecord, error)
	// CreateShelfGroup stores a new group of g.UserID at the end (Position
	// becomes the number of groups the user had) in one write transaction;
	// the caller sets ID, Name, CreatedAt and UpdatedAt. ErrUserNotFound when
	// the user does not exist, ErrShelfGroupExists when another group of
	// the user has the name (case-insensitively), ErrTooManyShelfGroups
	// when the user has MaxShelfGroupsPerUser already; an error when the id
	// is taken.
	CreateShelfGroup(g *ShelfGroupRecord) error
	// RenameShelfGroup sets the name and UpdatedAt of group groupID of
	// userID and returns it. ErrShelfGroupNotFound when the user has no such
	// group, ErrShelfGroupExists when another of their groups has the name
	// (renaming a group to its own name in another casing is fine).
	RenameShelfGroup(userID, groupID, name string, now time.Time) (*ShelfGroupRecord, error)
	// DeleteShelfGroup removes group groupID of userID in one write
	// transaction: its entries become ungrouped (GroupID "", UpdatedAt now)
	// and the remaining groups are renumbered 0, 1, ... in their order.
	// ErrShelfGroupNotFound when the user has no such group.
	DeleteShelfGroup(userID, groupID string, now time.Time) error
	// ReorderShelfGroups sets the positions of userID's groups to their
	// index in groupIDs and returns the groups in the new order. groupIDs
	// must hold every group of the user exactly once, else
	// ErrShelfOrderMismatch and nothing changes.
	ReorderShelfGroups(userID string, groupIDs []string) ([]*ShelfGroupRecord, error)
	// PutShelfEntry adds e.NovelID to the shelf of e.UserID in group
	// e.GroupID ("" = ungrouped), or moves it there when it is on the shelf
	// already, in one write transaction, and returns the stored entry and
	// whether it was added. A new entry gets AddedAt = UpdatedAt =
	// e.UpdatedAt; a moved one keeps AddedAt and gets UpdatedAt only when
	// its group changes. ErrUserNotFound / ErrNovelNotFound when either does
	// not exist, ErrShelfGroupNotFound when the group is not one of the
	// user's, ErrTooManyShelfEntries when adding would exceed
	// MaxShelfEntriesPerUser.
	PutShelfEntry(e *ShelfEntryRecord) (stored *ShelfEntryRecord, added bool, err error)
	// GetShelfEntry returns the entry of novelID on userID's shelf;
	// ErrShelfEntryNotFound when it is not there.
	GetShelfEntry(userID, novelID string) (*ShelfEntryRecord, error)
	// DeleteShelfEntry takes novelID off userID's shelf;
	// ErrShelfEntryNotFound when it is not there.
	DeleteShelfEntry(userID, novelID string) error
	// ListShelfEntries returns the entries of userID ordered by AddedAt
	// descending, then NovelID; never nil.
	ListShelfEntries(userID string) ([]*ShelfEntryRecord, error)
	// ListNovelShelvers returns the ids of the members who have novelID on
	// their shelf, ascending; never nil (also for an unknown novel).
	ListNovelShelvers(novelID string) ([]string, error)
	// CountNovelShelves returns, for each of novelIDs, how many members have
	// it on their shelf (0 for none or an unknown novel), read in one
	// transaction.
	CountNovelShelves(novelIDs []string) (map[string]int, error)

	// Comments: every thread is one novel (ChapterID "") or one chapter of
	// it. A reply answers a top-level comment of the same thread (one level
	// only). Who may see, write, edit or delete a comment, and the content
	// rules, are the caller's job. Deleting a novel or a chapter deletes its
	// comments.

	// CreateComment stores c; the caller sets every field (UpdatedAt =
	// CreatedAt). ErrUserNotFound / ErrNovelNotFound / ErrChapterNotFound
	// when its user, novel or chapter (when set) does not exist,
	// ErrCommentNotFound when ParentID is set and no comment,
	// ErrInvalidCommentReply when the parent is of another thread or a reply
	// itself; an error when the id is taken.
	CreateComment(c *CommentRecord) error
	// GetComment returns comment id; ErrCommentNotFound when there is none.
	GetComment(id string) (*CommentRecord, error)
	// UpdateCommentContent sets the content of comment id, with UpdatedAt =
	// now, and returns it; ErrCommentNotFound when there is none.
	UpdateCommentContent(id, content string, now time.Time) (*CommentRecord, error)
	// DeleteComment removes comment id and, for a top-level comment, its
	// replies, in one write transaction, and returns how many comments it
	// removed; ErrCommentNotFound when there is none.
	DeleteComment(id string) (int, error)
	// ListComments returns the comments of one thread (chapterID "" = the
	// novel's own), replies included, ordered by CreatedAt, then ID; never
	// nil (also for an unknown novel or chapter).
	ListComments(novelID, chapterID string) ([]*CommentRecord, error)
	// CountComments returns how many comments each thread of novelID has,
	// replies included, keyed by chapter id ("" = the novel's own); threads
	// without comments are missing. Never nil.
	CountComments(novelID string) (map[string]int, error)

	// Ratings: one star rating (1 to 5) per member and novel. Who may rate
	// is the caller's job. Deleting a novel deletes its ratings.

	// PutRating stores the rating of r.UserID for r.NovelID, replacing the
	// member's earlier one (its CreatedAt is kept; UpdatedAt = r.UpdatedAt),
	// and returns it with whether it is new. ErrInvalidRating for stars
	// outside 1..5, ErrUserNotFound / ErrNovelNotFound when the user or the
	// novel does not exist.
	PutRating(r *RatingRecord) (*RatingRecord, bool, error)
	// GetRating returns the rating of userID for novelID;
	// ErrRatingNotFound when there is none.
	GetRating(novelID, userID string) (*RatingRecord, error)
	// DeleteRating removes the rating of userID for novelID;
	// ErrRatingNotFound when there is none.
	DeleteRating(novelID, userID string) error
	// SummarizeRatings returns, for each of novelIDs with ratings, their
	// count and the count of each star value, read in one transaction;
	// novels without ratings (or unknown) are missing. Never nil.
	SummarizeRatings(novelIDs []string) (map[string]RatingSummary, error)

	// PutAnalyticsPoint stores the point of granularity g at r.Time
	// (truncated to its minute or hour, in UTC), replacing one there; an
	// error for a nil record, a zero Time or an unknown granularity.
	PutAnalyticsPoint(g AnalyticsGranularity, r *AnalyticsPointRecord) error
	// ListAnalyticsPoints returns the points of g with from <= Time < to,
	// Time ascending; never nil.
	ListAnalyticsPoints(g AnalyticsGranularity, from, to time.Time) ([]*AnalyticsPointRecord, error)
	// PruneAnalyticsPoints removes the points of g with Time < before.
	PruneAnalyticsPoints(g AnalyticsGranularity, before time.Time) error
	// PutAnalyticsDay stores the record of r.Date, replacing one there;
	// ErrInvalidAnalyticsDay when the date is not YYYY-MM-DD.
	PutAnalyticsDay(r *AnalyticsDayRecord) error
	// ListAnalyticsDays returns the records with from <= Date <= to, Date
	// ascending; never nil.
	ListAnalyticsDays(from, to string) ([]*AnalyticsDayRecord, error)
	// PutAnalyticsMemberDay stores what r.UserID did on r.Date, merged with
	// a stored record of the same date and user (each flag stays set once
	// set). ErrInvalidAnalyticsDay for a bad date, ErrUserNotFound for an
	// unknown user.
	PutAnalyticsMemberDay(r *AnalyticsMemberDayRecord) error
	// ListAnalyticsMemberDays returns the records with from <= Date <= to,
	// ordered by Date, then UserID; never nil.
	ListAnalyticsMemberDays(from, to string) ([]*AnalyticsMemberDayRecord, error)
	// PruneAnalyticsMemberDays removes the records with Date < before.
	PruneAnalyticsMemberDays(before string) error

	// GetMaintenance returns the maintenance lock; ErrMaintenanceNotFound
	// when none is set.
	GetMaintenance() (*MaintenanceRecord, error)
	// PutMaintenance sets the maintenance lock, replacing any previous one;
	// an error for a nil record or a zero StartsAt. The record survives a
	// restart and is untouched by Restore.
	PutMaintenance(m *MaintenanceRecord) error
	// ClearMaintenance removes the maintenance lock; idempotent (no error
	// when none is set).
	ClearMaintenance() error

	// Snapshot returns all data, read in one read transaction so it is
	// consistent. Users are ordered like ListUsers, author profiles by UserID
	// ascending (byte order), novels by ID, characters by NovelID then like
	// ListCharacters, outlines by NovelID, notes by NovelID then CreatedAt
	// ascending then ID, api tokens by UserID then like ListApiTokens,
	// revisions by NovelID then Seq ascending, AI marks by NovelID then like
	// ListAIPending, covers by NovelID, volumes by NovelID then like
	// ListVolumes, chapters by NovelID then like ListChapters (with Content
	// and PublishedContent), submissions by NovelID then CreatedAt ascending
	// then ID, reading progress by UserID then NovelID, daily activity by
	// UserID then Date, level credits by UserID, Track, Key, shelf groups
	// by UserID then like ListShelfGroups, shelf entries by UserID then
	// NovelID; no slice is ever nil.
	Snapshot() (*Snapshot, error)
	// ViewSnapshot calls fn with the same data as Snapshot, read in one
	// read transaction that stays open until fn returns, except that the
	// covers come without Data: s.CoverData(novelID) returns the image of
	// one cover from that same transaction (ErrCoverNotFound for a novel
	// without a cover in s), so a backup can be written one cover at a
	// time and still be consistent. s, and every slice s.CoverData
	// returns, are valid only until fn returns and must not be modified;
	// s.CoverData must not be called after that. fn's error is returned as
	// is. Writes may wait while fn runs, so fn should not block on anything
	// but its own output.
	ViewSnapshot(fn func(s *Snapshot) error) error
	// Restore replaces all data with s in one write transaction: data not in
	// s is gone afterwards, and the username and pen-name indexes are rebuilt
	// from s. A nil s.AuthorProfiles means no profiles. It is all-or-nothing:
	// on any error nothing changes. It is refused with ErrDuplicateUserID when
	// two users share an ID, with ErrUsernameTaken when two usernames are
	// equal case-insensitively, with ErrDuplicateAuthorProfile when two
	// profiles share a UserID, with ErrOrphanAuthorProfile when a profile's
	// UserID is not among s.Users and with ErrPenNameTaken when two pen names
	// are equal case-insensitively. Nil s.Novels / s.Characters / s.Outlines
	// mean none. Novel data is refused with ErrDuplicateNovel,
	// ErrDuplicateCharacter (two characters of one novel share an ID),
	// ErrDuplicateOutline (two outlines of one novel), ErrOrphanNovel (author
	// not among s.Users), ErrOrphanCharacter / ErrOrphanOutline (novel not
	// among s.Novels) and ErrInvalidOutlineRef (duplicate node ids, an edge
	// to a missing node, or a character reference that is not a character of
	// the same novel). Other validation (roles, the last-manager rule, field
	// rules, the character limit, ...) is the caller's job. Nil s.Notes means
	// none; notes are refused with ErrOrphanNote (novel not among s.Novels)
	// and ErrDuplicateNote (two notes of one novel share an ID). Note field
	// rules, versions and the note limit are the caller's job. Nil
	// s.ApiTokens / s.Revisions / s.AIPending mean none; tokens are refused
	// with ErrOrphanApiToken (user not among s.Users), ErrDuplicateApiToken
	// and ErrApiTokenHashTaken, revisions with ErrOrphanRevision (novel not
	// among s.Novels) and ErrDuplicateRevision (two revisions of one novel
	// share an ID or a Seq), AI marks with ErrOrphanAIPending and
	// ErrDuplicateAIPending. Each novel's revision seq counter is rebuilt as
	// its highest restored Seq. Nil s.Covers / s.Volumes / s.Chapters mean
	// none; covers are refused with ErrOrphanCover (novel not among
	// s.Novels) and ErrDuplicateCover (two covers of one novel), volumes with
	// ErrOrphanVolume and ErrDuplicateVolume (two volumes of one novel share
	// an ID), chapters with ErrOrphanChapter (novel not among s.Novels, or
	// volume not a volume of the same novel) and ErrDuplicateChapter.
	// Positions are stored as given; the chapters' derived fields are
	// computed. Nil s.Submissions means none; submissions are refused with
	// ErrOrphanSubmission (novel not among s.Novels) and
	// ErrDuplicateSubmission. Nil s.ReadingProgress / s.Activity mean none;
	// reading progress is refused with ErrOrphanReadingProgress (user not
	// among s.Users or novel not among s.Novels) and
	// ErrDuplicateReadingProgress (two records of one user and novel), daily
	// activity with ErrOrphanActivity and ErrDuplicateActivity (two records
	// of one user and date); MaxActivityDaysPerUser is not applied. Nil
	// s.LevelCredits means none; credits are refused with
	// ErrOrphanLevelCredit (user not among s.Users), ErrInvalidLevelTrack
	// and ErrDuplicateLevelCredit (two credits of one user, track and key);
	// the totals are recomputed from the credits. Nil s.ShelfGroups /
	// s.ShelfEntries mean none; groups are refused with ErrOrphanShelfGroup
	// (user not among s.Users) and ErrDuplicateShelfGroup (two groups share
	// an ID, or two groups of one user a name case-insensitively), entries
	// with ErrOrphanShelfEntry (user not among s.Users, novel not among
	// s.Novels, or group not a group of the same user) and
	// ErrDuplicateShelfEntry (two entries of one user and novel); positions
	// are stored as given and the shelf limits are not applied. Nil
	// s.AnalyticsDays / s.AnalyticsMemberDays mean none; days are refused
	// with ErrInvalidAnalyticsDay (date not YYYY-MM-DD) and
	// ErrDuplicateAnalyticsDay, member days with ErrInvalidAnalyticsDay,
	// ErrOrphanAnalyticsMemberDay (user not among s.Users) and
	// ErrDuplicateAnalyticsMemberDay (two records of one date and user).
	// The minute and hour points are operational: Restore leaves them
	// alone. Field rules
	// and limits are the caller's job. When s.CoverData is set, each
	// cover's image comes from s.CoverData(c.NovelID) (c.Data is ignored),
	// called once per cover, one at a time, after the checks above; Restore
	// keeps only a bounded amount of image data in memory, however many
	// covers there are. An error from s.CoverData aborts the restore (it is
	// wrapped, so errors.Is works) and nothing changes.
	Restore(s *Snapshot) error
}

// newDb opens the storage selected by db.type in config.yaml. It answers
// ErrDbInUse (wrapped) when another process holds the database open.
func newDb(dbType, dbPath string) (DbIf, error) {
	switch dbType {
	case "bbolt":
		return newBboltDb(dbPath)
	}
	return nil, fmt.Errorf("unsupported db type: %s", dbType)
}

// CommentRecord is one comment, as stored. ChapterID "" is a comment on the
// novel itself; ParentID "" a top-level comment, else the top-level comment
// of the same thread it answers. UpdatedAt after CreatedAt means edited.
type CommentRecord struct {
	ID        string    `json:"id"`
	NovelID   string    `json:"novelId"`
	ChapterID string    `json:"chapterId,omitempty"`
	ParentID  string    `json:"parentId,omitempty"`
	UserID    string    `json:"userId"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// commentLess orders the comments of a thread: CreatedAt, then ID.
func commentLess(a, b *CommentRecord) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.Before(b.CreatedAt)
	}
	return a.ID < b.ID
}

// checkSnapshotComments checks the comments of s for Restore: ids unique,
// every comment of a user, a novel and (when set) a chapter of that novel in
// s, every reply answering a top-level comment of the same thread.
func checkSnapshotComments(s *Snapshot, userIDs map[string]struct{}) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	type key struct{ novel, chapter string }
	chapters := make(map[key]struct{}, len(s.Chapters))
	for _, c := range s.Chapters {
		chapters[key{c.NovelID, c.ID}] = struct{}{}
	}
	byID := make(map[string]*CommentRecord, len(s.Comments))
	for i, c := range s.Comments {
		if c == nil || c.ID == "" {
			return fmt.Errorf("%w: comment %d has no id", ErrOrphanComment, i)
		}
		if _, dup := byID[c.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateComment, c.ID)
		}
		byID[c.ID] = c
		if _, ok := userIDs[c.UserID]; !ok {
			return fmt.Errorf("%w: user %s", ErrOrphanComment, c.UserID)
		}
		if _, ok := novels[c.NovelID]; !ok {
			return fmt.Errorf("%w: novel %s", ErrOrphanComment, c.NovelID)
		}
		if c.ChapterID != "" {
			if _, ok := chapters[key{c.NovelID, c.ChapterID}]; !ok {
				return fmt.Errorf("%w: chapter %s", ErrOrphanComment, c.ChapterID)
			}
		}
	}
	for _, c := range s.Comments {
		if c.ParentID == "" {
			continue
		}
		parent, ok := byID[c.ParentID]
		if !ok {
			return fmt.Errorf("%w: parent %s", ErrOrphanComment, c.ParentID)
		}
		if parent.ParentID != "" || parent.NovelID != c.NovelID || parent.ChapterID != c.ChapterID {
			return fmt.Errorf("%w: comment %s", ErrInvalidCommentReply, c.ID)
		}
	}
	return nil
}

// RatingRecord is the star rating (1 to 5) one member gave one novel.
type RatingRecord struct {
	NovelID   string    `json:"novelId"`
	UserID    string    `json:"userId"`
	Stars     int       `json:"stars"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}

// MinRatingStars and MaxRatingStars bound RatingRecord.Stars.
const (
	MinRatingStars = 1
	MaxRatingStars = 5
)

// RatingSummary sums the ratings of one novel: Stars[i] is how many gave
// i+1 stars.
type RatingSummary struct {
	Count int
	Stars [MaxRatingStars]int
}

// Sum is the total of every star given.
func (r RatingSummary) Sum() int {
	sum := 0
	for i, n := range r.Stars {
		sum += (i + 1) * n
	}
	return sum
}

func (r RatingSummary) add(stars int) RatingSummary {
	r.Count++
	r.Stars[stars-1]++
	return r
}

// ratingLess orders ratings: NovelID, then UserID.
func ratingLess(a, b *RatingRecord) bool {
	if a.NovelID != b.NovelID {
		return a.NovelID < b.NovelID
	}
	return a.UserID < b.UserID
}

// checkSnapshotRatings checks the ratings of s for Restore: every rating of
// a user and a novel in s, 1 to 5 stars, with times, one per user and novel.
func checkSnapshotRatings(s *Snapshot, userIDs map[string]struct{}) error {
	novels := make(map[string]struct{}, len(s.Novels))
	for _, n := range s.Novels {
		novels[n.ID] = struct{}{}
	}
	type key struct{ novel, user string }
	seen := make(map[key]struct{}, len(s.Ratings))
	for i, r := range s.Ratings {
		if r == nil {
			return fmt.Errorf("%w: rating %d is empty", ErrOrphanRating, i)
		}
		if _, ok := userIDs[r.UserID]; !ok {
			return fmt.Errorf("%w: user %s", ErrOrphanRating, r.UserID)
		}
		if _, ok := novels[r.NovelID]; !ok {
			return fmt.Errorf("%w: novel %s", ErrOrphanRating, r.NovelID)
		}
		if r.Stars < MinRatingStars || r.Stars > MaxRatingStars {
			return fmt.Errorf("%w: user %s novel %s has %d", ErrInvalidRating, r.UserID, r.NovelID, r.Stars)
		}
		if r.CreatedAt.IsZero() || r.UpdatedAt.Before(r.CreatedAt) {
			return fmt.Errorf("%w: user %s novel %s has no valid times", ErrInvalidRating, r.UserID, r.NovelID)
		}
		k := key{r.NovelID, r.UserID}
		if _, dup := seen[k]; dup {
			return fmt.Errorf("%w: user %s novel %s", ErrDuplicateRating, r.UserID, r.NovelID)
		}
		seen[k] = struct{}{}
	}
	return nil
}
