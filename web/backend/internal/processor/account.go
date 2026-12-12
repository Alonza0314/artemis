package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"net/http"
	"strings"

	"github.com/free-ran-ue/util"
	"golang.org/x/crypto/bcrypt"
)

// dummyHash is compared against when the username does not exist, so a login
// takes about as long whether or not the account exists.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("artemis-dummy-password"), bcrypt.DefaultCost)

func (p *Processor) issueToken(u *context.UserRecord, message string) (*model.AuthResponse, *model.ErrorDetail) {
	token, err := util.CreateJWT(p.jwtSecret, u.ID, p.jwtExpiresIn, nil)
	if err != nil {
		p.ProcLog.Errorf("Failed to create JWT for user %s: %v", u.ID, err)
		return nil, errInternal("Failed to create JWT")
	}
	return &model.AuthResponse{
		Message: message,
		Token:   token,
		User:    u.ToModel(),
	}, nil
}

func (p *Processor) Register(req *model.RequestRegister) (*model.AuthResponse, *model.ErrorDetail) {
	username := strings.TrimSpace(req.Username)
	if username == "" || strings.TrimSpace(req.Password) == "" {
		return nil, errInvalidRequest("Username and password must not be empty")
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
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.Password)) != nil {
		return nil, invalid
	}
	if u.Disabled {
		return nil, newError(http.StatusForbidden, model.ErrCodeAccountDisabled, "Account is disabled")
	}

	return p.issueToken(u, "Login successful")
}

// updateUser runs an update and maps the storage errors to API errors.
func (p *Processor) updateUser(id string, mutate func(u *context.UserRecord) error) (*model.User, *model.ErrorDetail) {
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

func (p *Processor) ChangePassword(userID string, req *model.RequestChangePassword) *model.ErrorDetail {
	if req.NewPassword == "" || strings.TrimSpace(req.NewPassword) == "" {
		return errInvalidRequest("New password must not be empty")
	}

	u, err := p.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return errUserNotFound()
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", userID, err)
		return errInternal("Failed to load user")
	}
	// 400, never 401: a wrong current password must not log the user out
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(req.CurrentPassword)) != nil {
		return newError(http.StatusBadRequest, model.ErrCodeWrongPassword, "Current password is incorrect")
	}

	hash, err := p.hashPassword(req.NewPassword)
	if err != nil {
		p.ProcLog.Errorf("Failed to hash password for user %s: %v", userID, err)
		return errInternal("Failed to change password")
	}
	_, errDetail := p.updateUser(userID, func(u *context.UserRecord) error {
		u.PasswordHash = hash
		return nil
	})
	return errDetail
}

func (p *Processor) SetAuthor(userID string, isAuthor bool) (*model.User, *model.ErrorDetail) {
	return p.updateUser(userID, func(u *context.UserRecord) error {
		u.IsAuthor = isAuthor
		return nil
	})
}
