package config

import (
	"fmt"
	"os"
	"strings"
)

// JWTSecretEnv overrides backend.jwt.secret, so a production secret stays
// out of the config file (and out of git).
const JWTSecretEnv = "ARTEMIS_JWT_SECRET"

// MinJWTSecretBytes is the shortest secret the server accepts: HS256 keys
// should be at least as long as the hash (32 bytes).
const MinJWTSecretBytes = 32

// GenerateSecretHint tells the operator how to make a good secret.
const GenerateSecretHint = "generate one with `openssl rand -base64 48` and set it in the " +
	JWTSecretEnv + " environment variable (or backend.jwt.secret)"

// knownDefaultSecrets are secrets that were shipped in a config file or are
// common placeholders: anyone could forge tokens with them.
var knownDefaultSecrets = []string{
	"artemis-change-me",
	"change-me",
	"changeme",
	"change-this",
	"changethis",
	"secret",
	"jwt-secret",
	"your-secret",
	"your-secret-key",
	"test-secret",
	"integration-test-secret",
	"password",
}

// The Google sign-in settings from the environment (see GoogleIE).
const (
	GoogleClientIDEnv     = "ARTEMIS_GOOGLE_CLIENT_ID"
	GoogleClientSecretEnv = "ARTEMIS_GOOGLE_CLIENT_SECRET"
	GoogleRedirectURLEnv  = "ARTEMIS_GOOGLE_REDIRECT_URL"
)

// ApplyEnv applies the environment overrides: a non-empty
// ARTEMIS_JWT_SECRET wins over backend.jwt.secret, and the non-empty
// ARTEMIS_GOOGLE_* variables over backend.google. It reports whether the
// JWT secret came from the environment.
func (c *Config) ApplyEnv() bool {
	for env, field := range map[string]*string{
		GoogleClientIDEnv:     &c.Backend.Google.ClientID,
		GoogleClientSecretEnv: &c.Backend.Google.ClientSecret,
		GoogleRedirectURLEnv:  &c.Backend.Google.RedirectURL,
	} {
		if v := os.Getenv(env); strings.TrimSpace(v) != "" {
			*field = strings.TrimSpace(v)
		}
	}
	if v := os.Getenv(JWTSecretEnv); strings.TrimSpace(v) != "" {
		c.Backend.JWT.Secret = v
		return true
	}
	return false
}

// ValidateJWTSecret refuses an empty secret, a known default or placeholder
// (in any case, with or without surrounding spaces, or containing
// "change-me"), and anything shorter than MinJWTSecretBytes.
func ValidateJWTSecret(secret string) error {
	trimmed := strings.TrimSpace(secret)
	if trimmed == "" {
		return fmt.Errorf("the JWT secret is empty: %s", GenerateSecretHint)
	}
	lower := strings.ToLower(trimmed)
	for _, known := range knownDefaultSecrets {
		if lower == known {
			return fmt.Errorf("the JWT secret is a known default (%q), anyone could forge sign-in tokens with it: %s", known, GenerateSecretHint)
		}
	}
	if strings.Contains(lower, "change-me") || strings.Contains(lower, "changeme") {
		return fmt.Errorf("the JWT secret is a placeholder (contains \"change-me\"): %s", GenerateSecretHint)
	}
	if len(trimmed) < MinJWTSecretBytes {
		return fmt.Errorf("the JWT secret is %d bytes, at least %d are required: %s", len(trimmed), MinJWTSecretBytes, GenerateSecretHint)
	}
	return nil
}
