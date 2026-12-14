// Backup tests: downloading a backup and restoring it.
package integrationtest

import (
	"archive/zip"
	"bytes"
	"encoding/json"
	"net/http"
	"regexp"
	"testing"
	"time"
)

var filenamePattern = regexp.MustCompile(`attachment; filename="artemis-backup-\d{8}-\d{6}\.zip"`)

type manifest struct {
	Format    string    `json:"format"`
	Version   int       `json:"version"`
	CreatedAt time.Time `json:"createdAt"`
	Counts    struct {
		Users int `json:"users"`
	} `json:"counts"`
}

func download(t *testing.T, token string) []byte {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/admin/backup", token, nil)
	Expect(t, r, http.StatusOK, "")
	if ct := r.Header.Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("Content-Type %q", ct)
	}
	if cd := r.Header.Get("Content-Disposition"); !filenamePattern.MatchString(cd) {
		t.Fatalf("Content-Disposition %q", cd)
	}
	return r.Body
}

func readZip(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatalf("open %s: %v", f.Name, err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			t.Fatalf("read %s: %v", f.Name, err)
		}
		_ = rc.Close()
		files[f.Name] = buf.Bytes()
	}
	return files
}

func buildZip(t *testing.T, files map[string]string) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range files {
		w, err := zw.Create(name)
		if err != nil {
			t.Fatalf("zip: %v", err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatalf("zip: %v", err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatalf("zip: %v", err)
	}
	return buf.Bytes()
}

func usernames(t *testing.T, token string) map[string]bool {
	t.Helper()
	names := map[string]bool{}
	for _, u := range ListUsers(t, token) {
		names[u.Username] = true
	}
	return names
}

func TestBackupContents(t *testing.T) {
	admin := AdminToken(t)
	Register(t, UniqueName("inbackup"), "password")

	files := readZip(t, download(t, admin))

	var m manifest
	if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
		t.Fatalf("manifest.json: %v (%s)", err, files["manifest.json"])
	}
	if m.Format != "artemis-backup" || m.Version != 1 || m.CreatedAt.IsZero() {
		t.Fatalf("manifest %+v", m)
	}

	var users []map[string]any
	if err := json.Unmarshal(files["data/users.json"], &users); err != nil {
		t.Fatalf("data/users.json: %v", err)
	}
	if m.Counts.Users != len(users) || len(users) != len(ListUsers(t, admin)) {
		t.Fatalf("counts %d, users.json %d", m.Counts.Users, len(users))
	}
	// restore needs the hashes, so they are in the backup (and only there)
	for _, u := range users {
		if hash, _ := u["passwordHash"].(string); hash == "" {
			t.Fatalf("user without passwordHash: %v", u)
		}
	}
}

func TestBackupOnlyManagersCanBackUpAndRestore(t *testing.T) {
	admin := AdminToken(t)
	reviewer := Register(t, UniqueName("rev"), "password")
	Expect(t, SetRole(t, admin, reviewer.User.ID, "reviewer"), http.StatusOK, "")

	Expect(t, Do(t, http.MethodGet, "/api/admin/backup", reviewer.Token, nil), http.StatusForbidden, "FORBIDDEN")
	r := Upload(t, "/api/admin/backup/restore", reviewer.Token, "file", "b.zip", download(t, admin))
	Expect(t, r, http.StatusForbidden, "FORBIDDEN")
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	keeper := UniqueName("keeper")
	Register(t, keeper, "keeper-pw")

	backup := download(t, admin)

	// changes after the backup
	late := UniqueName("late")
	Register(t, late, "password")
	Expect(t, Do(t, http.MethodPut, "/api/me/password", Login(t, keeper, "keeper-pw").Token,
		map[string]string{"currentPassword": "keeper-pw", "newPassword": "changed-password"}), http.StatusOK, "")

	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Message   string    `json:"message"`
		CreatedAt time.Time `json:"createdAt"`
		Counts    struct {
			Users int `json:"users"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)

	names := usernames(t, admin)
	if names[late] || !names[keeper] {
		t.Fatalf("after restore: late=%v keeper=%v", names[late], names[keeper])
	}
	if resp.Counts.Users != len(names) || resp.CreatedAt.IsZero() {
		t.Fatalf("response %+v, users now %d", resp, len(names))
	}
	// passwords are back to what they were at backup time
	Login(t, keeper, "keeper-pw")
	r = Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": late, "password": "password"})
	Expect(t, r, http.StatusUnauthorized, "INVALID_CREDENTIALS")
}

func TestBackupInvalidBackupsChangeNothing(t *testing.T) {
	admin := AdminToken(t)
	before := usernames(t, admin)

	goodManifest := `{"format":"artemis-backup","version":1,"createdAt":"2026-01-01T00:00:00Z","counts":{"users":1}}`
	manager := `[{"id":"m1","username":"boss","displayName":"boss","passwordHash":"$2a$10$abcdefghijklmnopqrstuuJzQ6r1v5o0b4yq1Jd2Jm9Dk1b8zYc2e","isAuthor":false,"adminRole":"manager","disabled":false,"createdAt":"2026-01-01T00:00:00Z"}]`
	reader := `[{"id":"r1","username":"reader","displayName":"reader","passwordHash":"x","isAuthor":false,"adminRole":"none","disabled":false,"createdAt":"2026-01-01T00:00:00Z"}]`

	cases := map[string][]byte{
		"not a zip":      []byte("hello"),
		"no manifest":    buildZip(t, map[string]string{"data/users.json": manager}),
		"wrong format":   buildZip(t, map[string]string{"manifest.json": `{"format":"other","version":1,"createdAt":"2026-01-01T00:00:00Z","counts":{"users":1}}`, "data/users.json": manager}),
		"future version": buildZip(t, map[string]string{"manifest.json": `{"format":"artemis-backup","version":99,"createdAt":"2026-01-01T00:00:00Z","counts":{"users":1}}`, "data/users.json": manager}),
		"count mismatch": buildZip(t, map[string]string{"manifest.json": `{"format":"artemis-backup","version":1,"createdAt":"2026-01-01T00:00:00Z","counts":{"users":5}}`, "data/users.json": manager}),
		"no users file":  buildZip(t, map[string]string{"manifest.json": goodManifest}),
		"no manager":     buildZip(t, map[string]string{"manifest.json": goodManifest, "data/users.json": reader}),
		"path traversal": buildZip(t, map[string]string{"manifest.json": goodManifest, "data/users.json": manager, "../evil.txt": "x"}),
	}
	for name, file := range cases {
		t.Run(name, func(t *testing.T) {
			r := Upload(t, "/api/admin/backup/restore", admin, "file", "bad.zip", file)
			Expect(t, r, http.StatusBadRequest, "INVALID_BACKUP")
		})
	}

	// no file at all
	r := Do(t, http.MethodPost, "/api/admin/backup/restore", admin, nil)
	Expect(t, r, http.StatusBadRequest, "INVALID_REQUEST")

	after := usernames(t, admin)
	if len(after) != len(before) {
		t.Fatalf("users changed: %d before, %d after", len(before), len(after))
	}
	for name := range before {
		if !after[name] {
			t.Fatalf("%s disappeared", name)
		}
	}
}

// Runs last among the backup tests (go test runs them in source order): the
// restore removes the caller's own account.
func TestBackupRestoreWithoutTheCallerEndsTheirSession(t *testing.T) {
	admin := AdminToken(t)
	backup := download(t, admin) // does not contain the manager below

	m := Register(t, UniqueName("temp-manager"), "password")
	Expect(t, SetRole(t, admin, m.User.ID, "manager"), http.StatusOK, "")

	r := Upload(t, "/api/admin/backup/restore", m.Token, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")

	Expect(t, Do(t, http.MethodGet, "/api/me", m.Token, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	AdminToken(t) // the bootstrap admin is still there
}
