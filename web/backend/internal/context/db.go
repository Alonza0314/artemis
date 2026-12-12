package context

import (
	"backend/model"
	"errors"
	"fmt"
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
)

// Snapshot is the whole content of the storage, independent of the database
// that holds it. A backup taken from one DbIf can be restored into another.
// A new data type becomes a new field here (and in Snapshot / Restore of every
// implementation).
type Snapshot struct {
	Users          []*UserRecord
	AuthorProfiles []*AuthorProfileRecord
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

	// Snapshot returns all data, read in one read transaction so it is
	// consistent. Users are ordered like ListUsers, author profiles by UserID
	// ascending (byte order); neither slice is ever nil.
	Snapshot() (*Snapshot, error)
	// Restore replaces all data with s in one write transaction: data not in
	// s is gone afterwards, and the username and pen-name indexes are rebuilt
	// from s. A nil s.AuthorProfiles means no profiles. It is all-or-nothing:
	// on any error nothing changes. It is refused with ErrDuplicateUserID when
	// two users share an ID, with ErrUsernameTaken when two usernames are
	// equal case-insensitively, with ErrDuplicateAuthorProfile when two
	// profiles share a UserID, with ErrOrphanAuthorProfile when a profile's
	// UserID is not among s.Users and with ErrPenNameTaken when two pen names
	// are equal case-insensitively. Other validation (roles, the last-manager
	// rule, profile field rules, ...) is the caller's job.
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
