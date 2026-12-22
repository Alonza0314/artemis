package config

import (
	"strings"
	"testing"
)

func TestGoogleValidate(t *testing.T) {
	ok := GoogleIE{ClientID: "id", ClientSecret: "secret", RedirectURL: "https://artemis.example.com" + GoogleCallbackPath}
	if !ok.Enabled() || ok.Validate() != nil || ok.IssuerURL() != DefaultGoogleIssuer {
		t.Fatalf("valid config: %v", ok.Validate())
	}
	if (GoogleIE{}).Enabled() || (GoogleIE{}).Validate() != nil {
		t.Fatal("an empty config is off and valid")
	}
	for name, edit := range map[string]func(g *GoogleIE){
		"no secret":         func(g *GoogleIE) { g.ClientSecret = " " },
		"no redirect":       func(g *GoogleIE) { g.RedirectURL = "" },
		"relative redirect": func(g *GoogleIE) { g.RedirectURL = GoogleCallbackPath },
		"other path":        func(g *GoogleIE) { g.RedirectURL = "https://artemis.example.com/callback" },
		"other scheme":      func(g *GoogleIE) { g.RedirectURL = "ftp://artemis.example.com" + GoogleCallbackPath },
		"query":             func(g *GoogleIE) { g.RedirectURL = "https://artemis.example.com" + GoogleCallbackPath + "?x=1" },
	} {
		g := ok
		edit(&g)
		if err := g.Validate(); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
	if (GoogleIE{Issuer: " http://mock:9000 "}).IssuerURL() != "http://mock:9000" {
		t.Fatal("issuer override")
	}
}

func TestApplyEnvGoogle(t *testing.T) {
	cfg := &Config{Backend: BackendIE{Google: GoogleIE{ClientID: "file-id", ClientSecret: "file-secret"}}}
	t.Setenv(JWTSecretEnv, "")
	t.Setenv(GoogleClientIDEnv, "")
	t.Setenv(GoogleClientSecretEnv, " env-secret ")
	t.Setenv(GoogleRedirectURLEnv, "https://x.example"+GoogleCallbackPath)
	cfg.ApplyEnv()
	g := cfg.Backend.Google
	if g.ClientID != "file-id" || g.ClientSecret != "env-secret" || !strings.HasPrefix(g.RedirectURL, "https://x.example") {
		t.Fatalf("env overrides: %+v", g)
	}
}
