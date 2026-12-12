package context

import (
	"backend/model"
	"errors"
	"fmt"
	"slices"
	"time"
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
)

// MaxCharactersPerNovel is the most characters a novel can have; CreateCharacter
// enforces it in its write transaction.
const MaxCharactersPerNovel = 500

// MaxNotesPerNovel is the most notes a novel can have; CreateNote enforces it
// in its write transaction.
const MaxNotesPerNovel = 1000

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

	// CharacterCount is derived, not stored: the DB fills it in on every
	// novel it returns (from the same transaction) and ignores it on writes.
	// It is not part of a Snapshot.
	CharacterCount int `json:"-"`
}

// ToModel returns the author's view of n. Genres and Tags are never nil.
func (n *NovelRecord) ToModel() model.Novel {
	return model.Novel{
		ID:             n.ID,
		AuthorID:       n.AuthorID,
		Title:          n.Title,
		Synopsis:       n.Synopsis,
		Genres:         nonNil(n.Genres),
		Tags:           nonNil(n.Tags),
		Status:         n.Status,
		CharacterCount: n.CharacterCount,
		CreatedAt:      n.CreatedAt,
		UpdatedAt:      n.UpdatedAt,
	}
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
// CharacterIDs are never nil.
func (o *OutlineRecord) ToModel() model.Outline {
	nodes := make([]model.OutlineNode, len(o.Nodes))
	for i, n := range o.Nodes {
		if n.Kind == model.OutlineNodeEvent {
			n.CharacterIDs = nonNil(n.CharacterIDs)
		}
		nodes[i] = n
	}
	return model.Outline{
		NovelID:   o.NovelID,
		Version:   o.Version,
		Nodes:     nodes,
		Edges:     nonNil(o.Edges),
		UpdatedAt: o.UpdatedAt,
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

	// Novels. Every novel the DB returns has CharacterCount filled in. Every
	// write that touches a novel's characters, outline or notes also sets the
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
	// UpdateNovel loads the novel, lets mutate change it and stores the result
	// in one write transaction. An error from mutate aborts the update and is
	// returned as is (so mutate can refuse a novel the caller does not own).
	// ErrNovelNotFound when there is no such novel; ErrImmutableField when
	// mutate changes ID, AuthorID or CreatedAt. mutate sets UpdatedAt.
	UpdateNovel(id string, mutate func(n *NovelRecord) error) (*NovelRecord, error)
	// DeleteNovel removes the novel, all its characters, its outline and all
	// its notes in one write transaction. ErrNovelNotFound when there is no such novel.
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
	// UpdatedAt is set to now. ErrNovelNotFound / ErrCharacterNotFound when
	// either does not exist.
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
	// UpdatedAt is now. Validation of the shape is the caller's job.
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
	// DeleteNote removes the note and sets the novel's UpdatedAt to now, in one
	// write transaction. ErrNovelNotFound / ErrNoteNotFound when either does
	// not exist.
	DeleteNote(novelID, id string, now time.Time) error

	// Snapshot returns all data, read in one read transaction so it is
	// consistent. Users are ordered like ListUsers, author profiles by UserID
	// ascending (byte order), novels by ID, characters by NovelID then like
	// ListCharacters, outlines by NovelID, notes by NovelID then CreatedAt
	// ascending then ID; no slice is ever nil.
	Snapshot() (*Snapshot, error)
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
	// rules, versions and the note limit are the caller's job.
	Restore(s *Snapshot) error
}

// newDb opens the storage selected by db.type in config.yaml.
func newDb(dbType, dbPath string) (DbIf, error) {
	switch dbType {
	case "bbolt":
		return newBboltDb(dbPath)
	}
	return nil, fmt.Errorf("unsupported db type: %s", dbType)
}
