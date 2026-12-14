package processor

import (
	"backend/internal/context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"backend/model"

	"golang.org/x/crypto/bcrypt"
)

// newID returns a random 128-bit hex id (users, novels, characters).
func newID() (string, error) {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}

func (p *Processor) hashPassword(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), p.bcryptCost)
	if err != nil {
		return "", err
	}
	return string(hash), nil
}

// newUserRecord builds a user that is ready to store.
func (p *Processor) newUserRecord(username, password, displayName string, role model.AdminRole) (*context.UserRecord, error) {
	id, err := newID()
	if err != nil {
		return nil, fmt.Errorf("failed to generate user id: %v", err)
	}
	hash, err := p.hashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("failed to hash password: %v", err)
	}
	if displayName == "" {
		displayName = username
	}
	return &context.UserRecord{
		ID:           id,
		Username:     username,
		DisplayName:  displayName,
		PasswordHash: hash,
		AdminRole:    role,
		CreatedAt:    time.Now().UTC(),
	}, nil
}

// EnsureBootstrapManager creates the configured manager account when no user
// with that username exists. An existing account is left untouched.
func (p *Processor) EnsureBootstrapManager() error {
	username := strings.TrimSpace(p.username)
	if username == "" || p.password == "" {
		p.ProcLog.Warnln("No bootstrap manager configured (backend.username / backend.password)")
		return nil
	}

	if _, err := p.GetUserByUsername(username); err == nil {
		p.ProcLog.Infof("Bootstrap manager %q already exists", username)
		return nil
	} else if !errors.Is(err, context.ErrUserNotFound) {
		return fmt.Errorf("failed to look up bootstrap manager: %v", err)
	}

	u, err := p.newUserRecord(username, p.password, "", model.AdminRoleManager)
	if err != nil {
		return err
	}
	if err := p.CreateUser(u); err != nil {
		if errors.Is(err, context.ErrUsernameTaken) {
			return nil
		}
		return fmt.Errorf("failed to create bootstrap manager: %v", err)
	}
	p.ProcLog.Infof("Bootstrap manager %q created", username)
	return nil
}

// AuthenticateUser loads the user a valid JWT points to. It fails with
// 401 UNAUTHORIZED when the account is gone or disabled, or when the token
// was issued for an older token version (password changed, signed out
// everywhere, disabled since).
func (p *Processor) AuthenticateUser(id string, tokenVersion int64) (*model.User, *model.ErrorDetail) {
	u, errDetail := p.activeUser(id)
	if errDetail != nil {
		return nil, errDetail
	}
	if u.TokenVersion != tokenVersion {
		return nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Token has been revoked")
	}
	user := u.ToModel()
	return &user, nil
}

// activeUser loads an existing, enabled user: 401 UNAUTHORIZED when the
// account is gone or disabled.
func (p *Processor) activeUser(id string) (*context.UserRecord, *model.ErrorDetail) {
	u, err := p.GetUserByID(id)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Account no longer exists")
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", id, err)
		return nil, errInternal("Failed to load user")
	}
	if u.Disabled {
		return nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Account is disabled")
	}
	return u, nil
}

// WarnDefaultManagerPassword logs a loud warning when the bootstrap manager
// still signs in with backend.password from the config (e.g. "0000"): that
// password is in a file, often in git, and usually far too short.
func (p *Processor) WarnDefaultManagerPassword() {
	username := strings.TrimSpace(p.username)
	if username == "" || p.password == "" {
		return
	}
	u, err := p.GetUserByUsername(username)
	if err != nil || u.Disabled {
		return
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(p.password)) != nil {
		return
	}
	p.ProcLog.Warnf("SECURITY: the platform manager %q still signs in with backend.password from the config file. "+
		"Sign in and change the password in Settings (at least %d characters) before opening the site to anyone.", username, MinPasswordRunes)
}
