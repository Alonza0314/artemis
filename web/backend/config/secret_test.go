package config

import (
	"strings"
	"testing"
)

func TestValidateJWTSecret(t *testing.T) {
	good := "kq2N8vX0c3Yb6Ze1Lr4Tg7Uh9Wj5Mn0Pa2Sd4Fg6Hj8=" // 44 bytes, random
	if err := ValidateJWTSecret(good); err != nil {
		t.Fatalf("good secret refused: %v", err)
	}
	if err := ValidateJWTSecret(strings.Repeat("x", MinJWTSecretBytes)); err != nil {
		t.Fatalf("32-byte secret refused: %v", err)
	}

	for _, bad := range []string{
		"",
		"   ",
		"artemis-change-me",
		" ARTEMIS-CHANGE-ME ",
		"change-me",
		"secret",
		"integration-test-secret",
		"short-but-random-Xy7",
		strings.Repeat("x", MinJWTSecretBytes-1),
		"please-change-me-before-deploying-this-thing", // long, but a placeholder
		"CHANGEME-CHANGEME-CHANGEME-CHANGEME",
	} {
		err := ValidateJWTSecret(bad)
		if err == nil {
			t.Errorf("%q accepted", bad)
			continue
		}
		if !strings.Contains(err.Error(), "openssl rand -base64 48") {
			t.Errorf("%q: error does not say how to generate a secret: %v", bad, err)
		}
	}
}

func TestApplyEnv(t *testing.T) {
	cfg := &Config{Backend: BackendIE{JWT: JWTIE{Secret: "from-file"}}}

	t.Setenv(JWTSecretEnv, "")
	if cfg.ApplyEnv() || cfg.Backend.JWT.Secret != "from-file" {
		t.Fatalf("empty env must keep the file secret, got %q", cfg.Backend.JWT.Secret)
	}
	t.Setenv(JWTSecretEnv, "   ")
	if cfg.ApplyEnv() || cfg.Backend.JWT.Secret != "from-file" {
		t.Fatalf("blank env must keep the file secret, got %q", cfg.Backend.JWT.Secret)
	}
	t.Setenv(JWTSecretEnv, "from-env")
	if !cfg.ApplyEnv() || cfg.Backend.JWT.Secret != "from-env" {
		t.Fatalf("env must win, got %q", cfg.Backend.JWT.Secret)
	}
}
