package model

import "time"

// AdminRole is a user's platform admin role.
type AdminRole string

const (
	AdminRoleNone     AdminRole = "none"
	AdminRoleReviewer AdminRole = "reviewer"
	AdminRoleManager  AdminRole = "manager"
)

// Valid reports whether r is one of the known roles.
func (r AdminRole) Valid() bool {
	switch r {
	case AdminRoleNone, AdminRoleReviewer, AdminRoleManager:
		return true
	}
	return false
}

// User is the public view of an account. It never carries the password hash.
type User struct {
	ID          string    `json:"id"`
	Username    string    `json:"username"`
	DisplayName string    `json:"displayName"`
	IsAuthor    bool      `json:"isAuthor"`
	AdminRole   AdminRole `json:"adminRole"`
	Disabled    bool      `json:"disabled"`
	CreatedAt   time.Time `json:"createdAt"`
	// TermsVersion is the version of the terms the member accepted, ""
	// if none; the app asks again when it is not LegalInfo.Version
	TermsVersion string `json:"termsVersion"`
}

type RequestRegister struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
	// AcceptTerms must be true: the member agrees to the current terms of
	// service and privacy policy (TERMS_NOT_ACCEPTED otherwise)
	AcceptTerms bool `json:"acceptTerms"`
}

type RequestLogin struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type AuthResponse struct {
	Message string `json:"message"`
	// Token is the issued JWT; it goes into the HttpOnly session cookie,
	// never into the response body
	Token string `json:"-"`
	// RefreshToken goes into the HttpOnly refresh cookie, never into the
	// body
	RefreshToken string `json:"-"`
	User         User   `json:"user"`
}

type RequestUpdateProfile struct {
	DisplayName string `json:"displayName"`
}

type RequestChangePassword struct {
	CurrentPassword string `json:"currentPassword"`
	NewPassword     string `json:"newPassword"`
}
