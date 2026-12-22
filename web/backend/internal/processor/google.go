package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"net/http"
	"strings"
	"time"
)

// GoogleIdentity is a Google account as its verified ID token tells it:
// Subject is Google's stable account id (what the link is keyed on), Email
// is shown to the member only.
type GoogleIdentity struct {
	Subject string
	Email   string
}

func errGoogleLinkedElsewhere() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeGoogleLinkedElsewhere, "This Google account is linked to another account")
}

// GoogleSignIn signs in the account g is linked to. found is false (and
// the rest nil) when g is linked to no account: the caller offers to create
// one. 403 ACCOUNT_DISABLED for a disabled account.
func (p *Processor) GoogleSignIn(g GoogleIdentity) (response *model.AuthResponse, found bool, errDetail *model.ErrorDetail) {
	u, err := p.GetUserByIdentity(context.IdentityProviderGoogle, g.Subject)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, false, nil
		}
		p.ProcLog.Errorf("Failed to look up a Google sign-in: %v", err)
		return nil, false, errInternal("Failed to load user")
	}
	if u.Disabled {
		return nil, true, newError(http.StatusForbidden, model.ErrCodeAccountDisabled, "Account is disabled")
	}
	response, errDetail = p.issueToken(u, "Login successful")
	return response, true, errDetail
}

// GoogleSignup creates a new account signed in with Google only (no
// password until the member sets one), with the username the member picked.
// 409 USERNAME_TAKEN, or GOOGLE_LINKED_ELSEWHERE when g got linked to an
// account meanwhile.
func (p *Processor) GoogleSignup(g GoogleIdentity, req *model.RequestGoogleSignup) (*model.AuthResponse, *model.ErrorDetail) {
	username := strings.TrimSpace(req.Username)
	if username == "" {
		return nil, errInvalidRequest("Username must not be empty")
	}
	if strings.TrimSpace(g.Subject) == "" {
		return nil, errInternal("Google account without a subject")
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate a user id: %v", err)
		return nil, errInternal("Failed to create user")
	}
	displayName := strings.TrimSpace(req.DisplayName)
	if displayName == "" {
		displayName = username
	}
	now := time.Now().UTC()
	u := &context.UserRecord{
		ID:          id,
		Username:    username,
		DisplayName: displayName,
		AdminRole:   model.AdminRoleNone,
		CreatedAt:   now,
		Identities: []context.IdentityRecord{{
			Provider: context.IdentityProviderGoogle,
			Subject:  g.Subject,
			Email:    g.Email,
			LinkedAt: now,
		}},
	}
	if err := p.CreateUser(u); err != nil {
		switch {
		case errors.Is(err, context.ErrUsernameTaken):
			return nil, newError(http.StatusConflict, model.ErrCodeUsernameTaken, "Username is already taken")
		case errors.Is(err, context.ErrIdentityTaken):
			return nil, errGoogleLinkedElsewhere()
		}
		p.ProcLog.Errorf("Failed to store user %s: %v", username, err)
		return nil, errInternal("Failed to create user")
	}
	p.analyticsJoined(u.ID)
	p.ProcLog.Infof("User %s signed up with Google", u.ID)
	return p.issueToken(u, "Registration successful")
}

// GoogleLinkVersion is the token version of an active user, which a link
// started now must still match when Google answers (a password change or
// "sign out everywhere" in between cancels it).
func (p *Processor) GoogleLinkVersion(userID string) (int64, *model.ErrorDetail) {
	u, errDetail := p.activeUser(userID)
	if errDetail != nil {
		return 0, errDetail
	}
	return u.TokenVersion, nil
}

// LinkGoogle links g to the account userID, whose token version must still
// be tokenVersion. Linking the same Google account again is a no-op. 409
// GOOGLE_ALREADY_LINKED when the account has another Google account linked,
// GOOGLE_LINKED_ELSEWHERE when g is another account's.
func (p *Processor) LinkGoogle(userID string, tokenVersion int64, g GoogleIdentity) *model.ErrorDetail {
	if _, errDetail := p.AuthenticateUser(userID, tokenVersion); errDetail != nil {
		return errDetail
	}
	errAlready := errors.New("another Google account is linked")
	_, err := p.UpdateUser(userID, func(u *context.UserRecord) error {
		if existing := u.Identity(context.IdentityProviderGoogle); existing != nil {
			if existing.Subject == g.Subject {
				existing.Email = g.Email
				return nil
			}
			return errAlready
		}
		u.Identities = append(u.Identities, context.IdentityRecord{
			Provider: context.IdentityProviderGoogle,
			Subject:  g.Subject,
			Email:    g.Email,
			LinkedAt: time.Now().UTC(),
		})
		return nil
	})
	switch {
	case err == nil:
		p.ProcLog.Infof("User %s linked a Google account", userID)
		return nil
	case errors.Is(err, errAlready):
		return newError(http.StatusConflict, model.ErrCodeGoogleAlreadyLinked, "Another Google account is linked already")
	case errors.Is(err, context.ErrIdentityTaken):
		return errGoogleLinkedElsewhere()
	case errors.Is(err, context.ErrUserNotFound):
		return errUserNotFound()
	}
	p.ProcLog.Errorf("Failed to link Google to user %s: %v", userID, err)
	return errInternal("Failed to link the Google account")
}

// UnlinkGoogle removes the account's Google sign-in. 404 GOOGLE_NOT_LINKED
// when there is none; 409 LAST_SIGN_IN_METHOD when the account has no
// password (it could never sign in again).
func (p *Processor) UnlinkGoogle(userID string) *model.ErrorDetail {
	errNotLinked := errors.New("no Google account linked")
	errLast := errors.New("last sign-in method")
	_, err := p.UpdateUser(userID, func(u *context.UserRecord) error {
		if u.Identity(context.IdentityProviderGoogle) == nil {
			return errNotLinked
		}
		if !u.HasPassword() {
			return errLast
		}
		kept := u.Identities[:0]
		for _, id := range u.Identities {
			if id.Provider != context.IdentityProviderGoogle {
				kept = append(kept, id)
			}
		}
		u.Identities = kept
		return nil
	})
	switch {
	case err == nil:
		p.ProcLog.Infof("User %s unlinked the Google account", userID)
		return nil
	case errors.Is(err, errNotLinked):
		return newError(http.StatusNotFound, model.ErrCodeGoogleNotLinked, "No Google account is linked")
	case errors.Is(err, errLast):
		return newError(http.StatusConflict, model.ErrCodeLastSignInMethod, "Set a password before unlinking the only sign-in method")
	case errors.Is(err, context.ErrUserNotFound):
		return errUserNotFound()
	}
	p.ProcLog.Errorf("Failed to unlink Google from user %s: %v", userID, err)
	return errInternal("Failed to unlink the Google account")
}

// SignInMethods lists how the account can sign in.
func (p *Processor) SignInMethods(userID string) (*model.SignInMethods, *model.ErrorDetail) {
	u, err := p.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, errUserNotFound()
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", userID, err)
		return nil, errInternal("Failed to load user")
	}
	methods := &model.SignInMethods{HasPassword: u.HasPassword()}
	if g := u.Identity(context.IdentityProviderGoogle); g != nil {
		methods.Google = &model.LinkedAccount{Email: g.Email, LinkedAt: g.LinkedAt}
	}
	return methods, nil
}
