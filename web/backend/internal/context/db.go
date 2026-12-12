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
)

// Snapshot is the whole content of the storage, independent of the database
// that holds it. A backup taken from one DbIf can be restored into another.
// A new data type becomes a new field here (and in Snapshot / Restore of every
// implementation).
type Snapshot struct {
	Users []*UserRecord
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

	// Snapshot returns all data, read in one read transaction so it is
	// consistent. Users are ordered like ListUsers; the slice is never nil.
	Snapshot() (*Snapshot, error)
	// Restore replaces all data with s in one write transaction: data not in
	// s is gone afterwards. It is all-or-nothing: on any error nothing
	// changes. It is refused with ErrDuplicateUserID when two users share an
	// ID and with ErrUsernameTaken when two usernames are equal
	// case-insensitively. Other validation (roles, the last-manager rule, ...)
	// is the caller's job.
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
