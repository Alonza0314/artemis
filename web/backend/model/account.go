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
	// HasPassword is false for an account made through Google sign-in until
	// the member sets a password
	HasPassword bool `json:"hasPassword"`
}

type RequestRegister struct {
	Username    string `json:"username"`
	Password    string `json:"password"`
	DisplayName string `json:"displayName"`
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
