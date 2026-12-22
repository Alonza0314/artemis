package model

import "time"

// AuthProviders lists the sign-in methods besides the password.
type AuthProviders struct {
	Google bool `json:"google"`
}

// AuthRedirect is where the browser goes next (Google's sign-in page).
type AuthRedirect struct {
	URL string `json:"url"`
}

// GoogleSignup is the Google account waiting to become a new account
// (GET /api/auth/google/signup).
type GoogleSignup struct {
	Email string `json:"email"`
}

// RequestGoogleSignup creates the account of a waiting Google sign-up: the
// member picks the username (and optionally a display name) themselves.
type RequestGoogleSignup struct {
	Username    string `json:"username"`
	DisplayName string `json:"displayName"`
}

// LinkedAccount is a sign-in linked to the signed-in account.
type LinkedAccount struct {
	Email    string    `json:"email"`
	LinkedAt time.Time `json:"linkedAt"`
}

// SignInMethods are the ways the signed-in member can sign in.
type SignInMethods struct {
	HasPassword bool           `json:"hasPassword"`
	Google      *LinkedAccount `json:"google"`
}
