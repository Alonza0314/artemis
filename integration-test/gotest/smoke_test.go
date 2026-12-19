// Smoke tests: the image serves the frontend and the API.
package integrationtest

import (
	"encoding/json"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"testing"
)

func TestSmokeFrontendIsServed(t *testing.T) {
	r := Do(t, http.MethodGet, "/", "", nil)
	Expect(t, r, http.StatusOK, "")
	if !strings.Contains(string(r.Body), `<div id="root">`) {
		t.Fatalf("index.html not served: %.200s", r.Body)
	}
}

func TestSmokeStaticAssetIsServed(t *testing.T) {
	r := Do(t, http.MethodGet, "/favicon-32.png", "", nil)
	Expect(t, r, http.StatusOK, "")
	if ct := r.Header.Get("Content-Type"); ct != "image/png" {
		t.Fatalf("Content-Type %q, want image/png", ct)
	}
}

func TestSmokeClientRoutesFallBackToIndex(t *testing.T) {
	// react-router pages are served by index.html on a hard reload
	for _, path := range []string{"/settings", "/admin/users", "/does/not/exist"} {
		r := Do(t, http.MethodGet, path, "", nil)
		Expect(t, r, http.StatusOK, "")
		if !strings.Contains(string(r.Body), `<div id="root">`) {
			t.Fatalf("%s: index.html not served", path)
		}
	}
}

func TestSmokeAPIRequiresAToken(t *testing.T) {
	r := Do(t, http.MethodGet, "/api/me", "", nil)
	Expect(t, r, http.StatusUnauthorized, "UNAUTHORIZED")
}

func TestSmokeBootstrapManagerCanSignIn(t *testing.T) {
	auth := Login(t, AdminUsername, AdminPassword)
	if auth.Token == "" || auth.User.AdminRole != "manager" {
		t.Fatalf("unexpected session: %+v", auth)
	}
}

// The containers run with capped logs, as docker/docker-compose.yaml sets
// them (mirrored here): json-file, 5 files of 10 MB.
func TestSmokeLogRotation(t *testing.T) {
	file := os.Getenv("ARTEMIS_IT_COMPOSE_FILE")
	if file == "" {
		t.Skip("ARTEMIS_IT_COMPOSE_FILE not set: run through scripts/smoke.sh")
	}
	for _, service := range []string{"artemis", "caddy"} {
		id, err := exec.Command("docker", "compose", "-f", file, "ps", "-q", service).Output()
		if err != nil || strings.TrimSpace(string(id)) == "" {
			t.Fatalf("container of %s: %v %q", service, err, id)
		}
		out, err := exec.Command("docker", "inspect", "-f", "{{json .HostConfig.LogConfig}}", strings.TrimSpace(string(id))).Output()
		if err != nil {
			t.Fatalf("docker inspect %s: %v", service, err)
		}
		var cfg struct {
			Type   string            `json:"Type"`
			Config map[string]string `json:"Config"`
		}
		if err := json.Unmarshal(out, &cfg); err != nil {
			t.Fatalf("log config of %s %q: %v", service, out, err)
		}
		if cfg.Type != "json-file" || cfg.Config["max-size"] != "10m" || cfg.Config["max-file"] != "5" {
			t.Fatalf("log config of %s = %+v, want json-file, max-size 10m, max-file 5", service, cfg)
		}
	}
}
