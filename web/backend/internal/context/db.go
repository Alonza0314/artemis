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
)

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
}

func newDb(dbType, dbPath string) (DbIf, error) {
	switch dbType {
	case "bbolt":
		return newBboltDb(dbPath)
	}
	return nil, fmt.Errorf("unsupported db type: %s", dbType)
}
