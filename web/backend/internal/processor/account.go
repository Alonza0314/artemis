package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/free-ran-ue/util"
	"golang.org/x/crypto/bcrypt"
)

// dummyHash is compared against when the username does not exist, so a login
// takes about as long whether or not the account exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("artemis-dummy-password"), bcrypt.DefaultCost)

// TokenVersionClaim is the JWT claim carrying the user's token version when
// the token was issued. A token whose version no longer matches the user's
// (password changed, signed out everywhere, disabled) is refused; a token
// without the claim (issued before it existed) counts as version 0.
const TokenVersionClaim = "tv"

// TokenTypeClaim tells the two kinds of sign-in JWT apart: an access token
// (TokenTypeAccess, the session cookie, short-lived) or a refresh token
// (TokenTypeRefresh, only good for POST /api/auth/refresh). A token without
// the claim (issued before it existed) is an access token.
const (
	TokenTypeClaim   = "typ"
	TokenTypeAccess  = "access"
	TokenTypeRefresh = "refresh"
)

// issueToken signs a new session for u: an access token and a refresh
// token, both carrying u's token version.
func (p *Processor) issueToken(u *context.UserRecord, message string) (*model.AuthResponse, *model.ErrorDetail) {
	token, err := util.CreateJWT(p.jwtSecret, u.ID, p.jwtExpiresIn, map[string]any{TokenVersionClaim: u.TokenVersion, TokenTypeClaim: TokenTypeAccess})
	if err != nil {
		p.ProcLog.Errorf("Failed to create JWT for user %s: %v", u.ID, err)
		return nil, errInternal("Failed to create JWT")
	}
	refresh, err := util.CreateJWT(p.jwtSecret, u.ID, p.jwtRefreshExpiresIn, map[string]any{TokenVersionClaim: u.TokenVersion, TokenTypeClaim: TokenTypeRefresh})
	if err != nil {
		p.ProcLog.Errorf("Failed to create refresh JWT for user %s: %v", u.ID, err)
		return nil, errInternal("Failed to create JWT")
	}
	return &model.AuthResponse{
		Message:      message,
		Token:        token,
		RefreshToken: refresh,
		User:         u.ToModel(),
	}, nil
}

// RefreshSession renews the session of a valid refresh token: the account
// must still exist, be enabled and be at the token's version (401
// UNAUTHORIZED otherwise). It issues a new access token and a new refresh
// token, so a session in use never runs out.
func (p *Processor) RefreshSession(userID string, tokenVersion int64) (*model.AuthResponse, *model.ErrorDetail) {
	u, errDetail := p.activeUser(userID)
	if errDetail != nil {
		return nil, errDetail
	}
	if u.TokenVersion != tokenVersion {
		return nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Token has been revoked")
	}
	return p.issueToken(u, "Session renewed")
}

// RefreshExpiresIn is the lifetime of refresh tokens.
func (p *Processor) RefreshExpiresIn() time.Duration {
	return p.jwtRefreshExpiresIn
}

func (p *Processor) Register(req *model.RequestRegister) (*model.AuthResponse, *model.ErrorDetail) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, errInvalidRequest("Username must not be empty")
	}
	if errDetail := validateNewPassword(req.Password, "password"); errDetail != nil {
		return nil, errDetail
	}
	p.ProcLog.Debugf("Processing register for username: %s", username)

	u, err := p.newUserRecord(username, req.Password, strings.TrimSpace(req.DisplayName), model.AdminRoleNone)
	if err != nil {
		p.ProcLog.Errorf("Failed to build user %s: %v", username, err)
		return nil, errInternal("Failed to create user")
	}
	if err := p.CreateUser(u); err != nil {
		if errors.Is(err, context.ErrUsernameTaken) {
			return nil, newError(http.StatusConflict, model.ErrCodeUsernameTaken, "Username is already taken")
		}
		p.ProcLog.Errorf("Failed to store user %s: %v", username, err)
		return nil, errInternal("Failed to create user")
	}
	p.analyticsJoined(u.ID)

	return p.issueToken(u, "Registration successful")
}

func (p *Processor) Login(req *model.RequestLogin) (*model.AuthResponse, *model.ErrorDetail) {
	username := strings.TrimSpace(req.Username)
	p.ProcLog.Debugf("Processing login for username: %s", username)

	invalid := newError(http.StatusUnauthorized, model.ErrCodeInvalidCredentials, "Invalid username or incorrect password")

	u, err := p.GetUserByUsername(username)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
			return nil, invalid
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", username, err)
		return nil, errInternal("Failed to load user")
	}
	// an account made through Google sign-in has no password: it never
	// signs in with one (compared anyway, so the time taken tells nothing)
	if !u.HasPassword() {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(req.Password))
		return nil, invalid
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, invalid
	}
	if u.Disabled {
		return nil, newError(http.StatusForbidden, model.ErrCodeAccountDisabled, "Account is disabled")
	}

	return p.issueToken(u, "Login successful")
}

// updateUserRecord runs an update and maps the storage errors to API errors.
func (p *Processor) updateUserRecord(id string, mutate func(u *context.UserRecord) error) (*context.UserRecord, *model.ErrorDetail) {
	u, err := p.UpdateUser(id, mutate)
	if err != nil {
		switch {
		case errors.Is(err, context.ErrUserNotFound):
			return nil, errUserNotFound()
		case errors.Is(err, context.ErrLastManager):
			return nil, newError(http.StatusBadRequest, model.ErrCodeLastManager, "At least one enabled manager must remain")
		}
		p.ProcLog.Errorf("Failed to update user %s: %v", id, err)
		return nil, errInternal("Failed to update user")
	}
	return u, nil
}

// updateUser is updateUserRecord returning the public view.
func (p *Processor) updateUser(id string, mutate func(u *context.UserRecord) error) (*model.User, *model.ErrorDetail) {
	u, errDetail := p.updateUserRecord(id, mutate)
	if errDetail != nil {
		return nil, errDetail
	}
	user := u.ToModel()
	return &user, nil
}

func (p *Processor) UpdateProfile(userID string, req *model.RequestUpdateProfile) (*model.User, *model.ErrorDetail) {
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		return nil, errInvalidRequest("Display name must not be empty")
	}
	return p.updateUser(userID, func(u *context.UserRecord) error {
		u.DisplayName = displayName
		return nil
	})
}

// ChangePassword sets a new password after checking the current one. It
// bumps the token version, so every token issued before (other devices) is
// refused from now on, and returns a fresh token for the caller's device.
func (p *Processor) ChangePassword(userID string, req *model.RequestChangePassword) (*model.AuthResponse, *model.ErrorDetail) {
	if errDetail := validateNewPassword(req.NewPassword, "newPassword"); errDetail != nil {
		return nil, errDetail
	}

	u, err := p.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, errUserNotFound()
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", userID, err)
		return nil, errInternal("Failed to load user")
	}
	// 400, never 401: a wrong current password must not log the user out.
	// An account made through Google sign-in has no password yet: it sets
	// its first one without a current password
	if u.HasPassword() && bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)) != nil {
		return nil, newError(http.StatusBadRequest, model.ErrCodeWrongPassword, "Current password is incorrect")
	}

	hash, err := p.hashPassword(req.NewPassword)
	if err != nil {
		p.ProcLog.Errorf("Failed to hash password for user %s: %v", userID, err)
		return nil, errInternal("Failed to change password")
	}
	updated, errDetail := p.updateUserRecord(userID, func(u *context.UserRecord) error {
		u.PasswordHash = hash
		u.TokenVersion++
		return nil
	})
	if errDetail != nil {
		return nil, errDetail
	}
	p.ProcLog.Infof("User %s changed the password; tokens before version %d are revoked", userID, updated.TokenVersion)
	return p.issueToken(updated, "Password changed")
}

// LogoutAll bumps the user's token version, so every token issued before
// (every device, the caller's too) is refused from now on, and returns a
// fresh token so the caller's device stays signed in.
func (p *Processor) LogoutAll(userID string) (*model.AuthResponse, *model.ErrorDetail) {
	updated, errDetail := p.updateUserRecord(userID, func(u *context.UserRecord) error {
		u.TokenVersion++
		return nil
	})
	if errDetail != nil {
		return nil, errDetail
	}
	p.ProcLog.Infof("User %s signed out of every device; tokens before version %d are revoked", userID, updated.TokenVersion)
	return p.issueToken(updated, "Signed out of every other device")
}

func (p *Processor) SetAuthor(userID string, isAuthor bool) (*model.User, *model.ErrorDetail) {
	return p.updateUser(userID, func(u *context.UserRecord) error {
		u.IsAuthor = isAuthor
		return nil
	})
}
