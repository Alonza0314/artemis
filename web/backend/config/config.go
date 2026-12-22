package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"
)

type Config struct {
	Backend BackendIE `yaml:"backend" valid:"required"`
	Logger  LoggerIE  `yaml:"logger" valid:"required"`
}

type BackendIE struct {
	Username string `yaml:"username" valid:"required"`
	Password string `yaml:"password" valid:"required"`

	Port int `yaml:"port" valid:"required"`

	JWT JWTIE `yaml:"jwt" valid:"required"`

	Db DbIE `yaml:"db" valid:"required"`

	FrontendFilePath string `yaml:"frontendFilePath" valid:"required"`

	// TrustedProxies lists the reverse proxies (IPs or CIDRs) whose
	// X-Forwarded-For / X-Real-IP (client IP for the rate limits) and
	// X-Forwarded-Proto (HSTS) are believed. Empty: none, the client IP is
	// the TCP peer.
	TrustedProxies []string `yaml:"trustedProxies"`

	RateLimit RateLimitIE `yaml:"rateLimit"`

	Backup BackupIE `yaml:"backup"`

	// Google sign-in; off while ClientID is empty (see docs/accounts.md)
	Google GoogleIE `yaml:"google"`
}

// GoogleIE configures Google sign-in (OpenID Connect). The environment
// variables ARTEMIS_GOOGLE_CLIENT_ID, ARTEMIS_GOOGLE_CLIENT_SECRET and
// ARTEMIS_GOOGLE_REDIRECT_URL override the fields (see ApplyEnv), so the
// secret stays out of the config file (and out of git).
type GoogleIE struct {
	// ClientID of the OAuth client (Google Cloud console, "Web
	// application"); empty: Google sign-in is off
	ClientID     string `yaml:"clientId"`
	ClientSecret string `yaml:"clientSecret"`
	// RedirectURL is <the site's public origin>/api/auth/google/callback,
	// exactly as registered with the OAuth client
	RedirectURL string `yaml:"redirectUrl"`
	// Issuer is the OpenID Connect issuer; empty: DefaultGoogleIssuer. Only
	// the integration tests point it at a stand-in
	Issuer string `yaml:"issuer"`
}

// DefaultGoogleIssuer is Google's OpenID Connect issuer.
const DefaultGoogleIssuer = "https://accounts.google.com"

// GoogleCallbackPath is the path every RedirectURL must end with.
const GoogleCallbackPath = "/api/auth/google/callback"

// Enabled reports whether Google sign-in is configured.
func (g GoogleIE) Enabled() bool {
	return strings.TrimSpace(g.ClientID) != ""
}

// IssuerURL is Issuer, or DefaultGoogleIssuer.
func (g GoogleIE) IssuerURL() string {
	if strings.TrimSpace(g.Issuer) == "" {
		return DefaultGoogleIssuer
	}
	return strings.TrimSpace(g.Issuer)
}

// Validate checks an enabled configuration: a client secret and an absolute
// http(s) redirect URL ending with GoogleCallbackPath.
func (g GoogleIE) Validate() error {
	if !g.Enabled() {
		return nil
	}
	if strings.TrimSpace(g.ClientSecret) == "" {
		return fmt.Errorf("backend.google.clientSecret is empty (set %s)", GoogleClientSecretEnv)
	}
	u, err := url.Parse(strings.TrimSpace(g.RedirectURL))
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" || u.Path != GoogleCallbackPath || u.RawQuery != "" {
		return fmt.Errorf("backend.google.redirectUrl must be <the site's origin>%s, got %q (set %s)", GoogleCallbackPath, g.RedirectURL, GoogleRedirectURLEnv)
	}
	return nil
}

type JWTIE struct {
	// Secret signs the sign-in tokens. The environment variable
	// ARTEMIS_JWT_SECRET overrides it (see ApplyEnv); the server refuses to
	// start with a known default or a secret shorter than 32 bytes (see
	// ValidateJWTSecret).
	Secret string `yaml:"secret"`
	// ExpiresIn is the lifetime of an access token (the session cookie):
	// short, the browser renews it with the refresh token
	ExpiresIn time.Duration `yaml:"expiresIn" valid:"required"`
	// RefreshExpiresIn is the lifetime of a refresh token; every renewal
	// issues a new one, so a session ends after this long without use.
	// Missing or zero: DefaultRefreshExpiresIn
	RefreshExpiresIn time.Duration `yaml:"refreshExpiresIn"`
}

// DefaultRefreshExpiresIn is the refresh token lifetime when none is set.
const DefaultRefreshExpiresIn = 30 * 24 * time.Hour

// RefreshExpiry is RefreshExpiresIn, or its default.
func (j JWTIE) RefreshExpiry() time.Duration {
	if j.RefreshExpiresIn <= 0 {
		return DefaultRefreshExpiresIn
	}
	return j.RefreshExpiresIn
}

type DbIE struct {
	Type string `yaml:"type" valid:"required"`
	Path string `yaml:"path"`
}

// RateLimitIE configures the in-memory rate limits. A zero (or missing)
// field takes its default (see WithDefaults).
type RateLimitIE struct {
	// POST /api/login: every attempt per client IP
	LoginPerIP    int           `yaml:"loginPerIP"`
	LoginIPWindow time.Duration `yaml:"loginIPWindow"`
	// POST /api/login: failed attempts per username (case-insensitive); a
	// successful sign-in resets the count
	LoginFailuresPerUsername int           `yaml:"loginFailuresPerUsername"`
	LoginFailureWindow       time.Duration `yaml:"loginFailureWindow"`
	// POST /api/register: every attempt per client IP
	RegisterPerIP  int           `yaml:"registerPerIP"`
	RegisterWindow time.Duration `yaml:"registerWindow"`
	// POST /api/register: USERNAME_TAKEN answers per client IP, so the
	// answer can't be used to test many usernames
	RegisterTakenPerIP  int           `yaml:"registerTakenPerIP"`
	RegisterTakenWindow time.Duration `yaml:"registerTakenWindow"`
	// PUT /api/me/password: wrong current passwords per user; a successful
	// change resets the count
	PasswordFailuresPerUser int           `yaml:"passwordFailuresPerUser"`
	PasswordFailureWindow   time.Duration `yaml:"passwordFailureWindow"`
	// /mcp: rejected AI access tokens (401) per client IP
	McpFailuresPerIP int           `yaml:"mcpFailuresPerIP"`
	McpFailureWindow time.Duration `yaml:"mcpFailureWindow"`
}

// DefaultRateLimit is used for every field left at zero.
var DefaultRateLimit = RateLimitIE{
	LoginPerIP:               20,
	LoginIPWindow:            time.Minute,
	LoginFailuresPerUsername: 5,
	LoginFailureWindow:       15 * time.Minute,
	RegisterPerIP:            10,
	RegisterWindow:           time.Hour,
	RegisterTakenPerIP:       5,
	RegisterTakenWindow:      24 * time.Hour,
	PasswordFailuresPerUser:  5,
	PasswordFailureWindow:    15 * time.Minute,
	McpFailuresPerIP:         30,
	McpFailureWindow:         15 * time.Minute,
}

// WithDefaults returns r with every zero or negative field replaced by its
// DefaultRateLimit value.
func (r RateLimitIE) WithDefaults() RateLimitIE {
	d := DefaultRateLimit
	pickInt := func(v, def int) int {
		if v > 0 {
			return v
		}
		return def
	}
	pickDur := func(v, def time.Duration) time.Duration {
		if v > 0 {
			return v
		}
		return def
	}
	return RateLimitIE{
		LoginPerIP:               pickInt(r.LoginPerIP, d.LoginPerIP),
		LoginIPWindow:            pickDur(r.LoginIPWindow, d.LoginIPWindow),
		LoginFailuresPerUsername: pickInt(r.LoginFailuresPerUsername, d.LoginFailuresPerUsername),
		LoginFailureWindow:       pickDur(r.LoginFailureWindow, d.LoginFailureWindow),
		RegisterPerIP:            pickInt(r.RegisterPerIP, d.RegisterPerIP),
		RegisterWindow:           pickDur(r.RegisterWindow, d.RegisterWindow),
		RegisterTakenPerIP:       pickInt(r.RegisterTakenPerIP, d.RegisterTakenPerIP),
		RegisterTakenWindow:      pickDur(r.RegisterTakenWindow, d.RegisterTakenWindow),
		PasswordFailuresPerUser:  pickInt(r.PasswordFailuresPerUser, d.PasswordFailuresPerUser),
		PasswordFailureWindow:    pickDur(r.PasswordFailureWindow, d.PasswordFailureWindow),
		McpFailuresPerIP:         pickInt(r.McpFailuresPerIP, d.McpFailuresPerIP),
		McpFailureWindow:         pickDur(r.McpFailureWindow, d.McpFailureWindow),
	}
}

type LoggerIE struct {
	Level string `yaml:"level" valid:"required"`
}
