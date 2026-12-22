package internal

import (
	"backend/config"
	"backend/model"
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/gin-gonic/gin"
	"golang.org/x/oauth2"
)

// Google sign-in (OpenID Connect, authorization code flow with PKCE):
//
//  1. POST /api/auth/google/start (or POST /api/me/sign-in-methods/google to
//     link) answers Google's sign-in URL and sets googleStateCookie: the
//     state, nonce and PKCE verifier, signed, 10 minutes.
//  2. Google sends the browser to GET /api/auth/google/callback. It checks
//     the state against the cookie, trades the code for an ID token, checks
//     it (signature, issuer, audience, expiry, nonce) and puts the verified
//     Google account in googleResultCookie (signed, 15 minutes). Then it
//     redirects to the page /auth/google; nothing else is decided here.
//  3. That page calls POST /api/auth/google/complete: it signs in, links,
//     or answers "signup" when the Google account is new; the page then asks
//     before POST /api/auth/google/signup creates the account.
//
// Both cookies are SameSite=Lax and only sent to googleCookiePath: Google's
// redirect is a cross-site navigation, which carries no Strict cookie. So
// step 2 doesn't start the session: step 3 is a same-site request, where
// the Strict session cookies are set as for any sign-in.
const (
	googleStateCookie  = "artemis_google_state"
	googleResultCookie = "artemis_google_result"
	googleCookiePath   = "/api/auth/google"
	googleStateTTL     = 10 * time.Minute
	googleResultTTL    = 15 * time.Minute
	// googlePage is the frontend page that finishes the sign-in
	googlePage = "/auth/google"
	// googleTimeout bounds every call to Google
	googleTimeout = 10 * time.Second
)

// googleMode is what a Google sign-in was started for.
type googleMode string

const (
	googleModeSignIn googleMode = "signIn"
	googleModeLink   googleMode = "link"
)

// googleState is googleStateCookie: what the callback checks Google's
// answer against.
type googleState struct {
	State    string     `json:"s"`
	Nonce    string     `json:"n"`
	Verifier string     `json:"v"`
	Mode     googleMode `json:"m"`
	// link: the account to link to and its token version at the start
	UserID       string `json:"u,omitempty"`
	TokenVersion int64  `json:"tv,omitempty"`
}

// googleResult is googleResultCookie: a verified Google account and what
// it is for.
type googleResult struct {
	Subject      string     `json:"sub"`
	Email        string     `json:"email"`
	Mode         googleMode `json:"m"`
	UserID       string     `json:"u,omitempty"`
	TokenVersion int64      `json:"tv,omitempty"`
}

// googleClient talks to Google. The provider (its endpoints and keys) is
// discovered on first use, not at start-up, so Google being unreachable
// never keeps the server from starting; a failed discovery is retried on
// the next sign-in.
type googleClient struct {
	cfg  config.GoogleIE
	http *http.Client

	mu       sync.Mutex
	provider *oidc.Provider
}

func newGoogleClient(cfg config.GoogleIE) *googleClient {
	if !cfg.Enabled() {
		return nil
	}
	return &googleClient{cfg: cfg, http: &http.Client{Timeout: googleTimeout}}
}

func (g *googleClient) context(parent context.Context) (context.Context, context.CancelFunc) {
	ctx, cancel := context.WithTimeout(parent, googleTimeout)
	return oidc.ClientContext(ctx, g.http), cancel
}

func (g *googleClient) setup(ctx context.Context) (*oauth2.Config, *oidc.IDTokenVerifier, error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.provider == nil {
		provider, err := oidc.NewProvider(ctx, g.cfg.IssuerURL())
		if err != nil {
			return nil, nil, fmt.Errorf("discover %s: %w", g.cfg.IssuerURL(), err)
		}
		g.provider = provider
	}
	oauth := &oauth2.Config{
		ClientID:     g.cfg.ClientID,
		ClientSecret: g.cfg.ClientSecret,
		Endpoint:     g.provider.Endpoint(),
		RedirectURL:  g.cfg.RedirectURL,
		// the account id and its email; no name or picture
		Scopes: []string{oidc.ScopeOpenID, "email"},
	}
	return oauth, g.provider.Verifier(&oidc.Config{ClientID: g.cfg.ClientID}), nil
}

// authURL is Google's sign-in page for s.
func (g *googleClient) authURL(parent context.Context, s *googleState) (string, error) {
	ctx, cancel := g.context(parent)
	defer cancel()
	oauth, _, err := g.setup(ctx)
	if err != nil {
		return "", err
	}
	return oauth.AuthCodeURL(s.State,
		oidc.Nonce(s.Nonce),
		oauth2.S256ChallengeOption(s.Verifier),
		// always let the member pick the Google account
		oauth2.SetAuthURLParam("prompt", "select_account"),
	), nil
}

// exchange trades code for the verified Google account.
func (g *googleClient) exchange(parent context.Context, s *googleState, code string) (subject, email string, err error) {
	ctx, cancel := g.context(parent)
	defer cancel()
	oauth, verifier, err := g.setup(ctx)
	if err != nil {
		return "", "", err
	}
	token, err := oauth.Exchange(ctx, code, oauth2.VerifierOption(s.Verifier))
	if err != nil {
		return "", "", fmt.Errorf("exchange the code: %w", err)
	}
	raw, _ := token.Extra("id_token").(string)
	if raw == "" {
		return "", "", errors.New("no id_token in the token response")
	}
	idToken, err := verifier.Verify(ctx, raw)
	if err != nil {
		return "", "", fmt.Errorf("verify the id_token: %w", err)
	}
	if !hmac.Equal([]byte(idToken.Nonce), []byte(s.Nonce)) {
		return "", "", errors.New("the id_token's nonce does not match")
	}
	var claims struct {
		Email string `json:"email"`
	}
	if err := idToken.Claims(&claims); err != nil {
		return "", "", fmt.Errorf("read the id_token claims: %w", err)
	}
	if idToken.Subject == "" {
		return "", "", errors.New("the id_token has no subject")
	}
	return idToken.Subject, claims.Email, nil
}

// constantTimeEqual compares a and b in constant time; empty never matches.
func constantTimeEqual(a, b string) bool {
	return a != "" && b != "" && subtle.ConstantTimeCompare([]byte(a), []byte(b)) == 1
}

// randomToken is n random bytes, base64url.
func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		panic(err) // crypto/rand never fails on supported platforms
	}
	return base64.RawURLEncoding.EncodeToString(b)
}

// sealed is the signed envelope of a Google cookie.
type sealed struct {
	Purpose string          `json:"p"`
	Expires int64           `json:"e"`
	Data    json.RawMessage `json:"d"`
}

// seal signs v (HMAC with the JWT secret) for purpose, valid for ttl.
func (b *backend) seal(purpose string, ttl time.Duration, v any) (string, error) {
	data, err := json.Marshal(v)
	if err != nil {
		return "", err
	}
	payload, err := json.Marshal(sealed{Purpose: purpose, Expires: time.Now().Add(ttl).Unix(), Data: data})
	if err != nil {
		return "", err
	}
	p := base64.RawURLEncoding.EncodeToString(payload)
	return p + "." + b.sealMac(p), nil
}

func (b *backend) sealMac(payload string) string {
	mac := hmac.New(sha256.New, []byte(b.jwt.secret))
	mac.Write([]byte("google\x00" + payload))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

// unseal checks a value made by seal for purpose and not expired, and
// decodes it into v.
func (b *backend) unseal(purpose, value string, v any) bool {
	payload, sum, ok := strings.Cut(value, ".")
	if !ok || !hmac.Equal([]byte(sum), []byte(b.sealMac(payload))) {
		return false
	}
	raw, err := base64.RawURLEncoding.DecodeString(payload)
	if err != nil {
		return false
	}
	var s sealed
	if json.Unmarshal(raw, &s) != nil || s.Purpose != purpose || time.Now().Unix() > s.Expires {
		return false
	}
	return json.Unmarshal(s.Data, v) == nil
}

// setGoogleCookie sets (maxAge > 0) or deletes (maxAge < 0) a Google cookie:
// HttpOnly, SameSite=Lax (see the top of this file), googleCookiePath only.
func (b *backend) setGoogleCookie(c *gin.Context, name, value string, maxAge time.Duration) {
	b.setCookieSameSite(c, name, value, googleCookiePath, maxAge, true, http.SameSiteLaxMode)
}

// readGoogleCookie unseals the Google cookie name into v.
func (b *backend) readGoogleCookie(c *gin.Context, name string, v any) bool {
	value, err := c.Cookie(name)
	return err == nil && value != "" && b.unseal(name, value, v)
}

func errGoogleDisabled() *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusNotFound, Code: model.ErrCodeGoogleDisabled, Detail: "Google sign-in is not configured"}
}

func errGoogleFailed() *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusBadGateway, Code: model.ErrCodeGoogleFailed, Detail: "Google sign-in failed"}
}

func errGoogleExpired() *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusNotFound, Code: model.ErrCodeGoogleExpired, Detail: "No Google sign-in is waiting (it expired or was used); start again"}
}
