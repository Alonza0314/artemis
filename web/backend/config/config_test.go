package config

import (
	"testing"
	"time"
)

func TestRefreshExpiry(t *testing.T) {
	if got := (JWTIE{}).RefreshExpiry(); got != DefaultRefreshExpiresIn {
		t.Fatalf("default refresh expiry %v, want %v", got, DefaultRefreshExpiresIn)
	}
	if got := (JWTIE{RefreshExpiresIn: time.Hour}).RefreshExpiry(); got != time.Hour {
		t.Fatalf("refresh expiry %v, want 1h", got)
	}
}
