package internal

import (
	"archive/zip"
	"backend/config"
	"backend/internal/processor"
	"backend/model"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"regexp"
	"strings"
	"testing"
)

func downloadBackup(t *testing.T, b *backend, token string) []byte {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/admin/backup", token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return w.Body.Bytes()
}

// unzipAll returns every entry of a zip by name.
func unzipAll(t *testing.T, data []byte) map[string][]byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("not a zip: %v", err)
	}
	files := map[string][]byte{}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			t.Fatal(err)
		}
		content, err := io.ReadAll(rc)
		_ = rc.Close()
		if err != nil {
			t.Fatal(err)
		}
		files[f.Name] = content
	}
	return withoutAnalytics(t, files)
}

// withoutAnalytics drops the platform analytics from an unzipped backup,
// as a backup made before they existed: every member who registers is
// counted in them, so the tests here, which rebuild backups from a few of
// the files, would otherwise have to carry them along. Their round trip is
// tested in the processor (TestAnalyticsInBackups).
func withoutAnalytics(t *testing.T, files map[string][]byte) map[string][]byte {
	t.Helper()
	delete(files, "data/analytics_days.json")
	delete(files, "data/analytics_members.json")
	var m map[string]any
	if err := json.Unmarshal(files["manifest.json"], &m); err != nil {
		return files
	}
	if counts, ok := m["counts"].(map[string]any); ok {
		delete(counts, "analyticsDays")
		delete(counts, "analyticsMemberDays")
	}
	data, err := json.Marshal(m)
	if err != nil {
		t.Fatal(err)
	}
	files["manifest.json"] = data
	return files
}

type zipEntry struct {
	name string
	data []byte
}

func makeZip(t *testing.T, entries ...zipEntry) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, e := range entries {
		w, err := zw.Create(e.name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write(e.data); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func doUpload(t *testing.T, b *backend, token, field string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	var body bytes.Buffer
	mw := multipart.NewWriter(&body)
	fw, err := mw.CreateFormFile(field, "backup.zip")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := fw.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := mw.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/admin/backup/restore", &body)
	req.Header.Set("Content-Type", mw.FormDataContentType())
	setAuth(req, token)
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	return w
}

func restoreBackup(t *testing.T, b *backend, token string, content []byte) *httptest.ResponseRecorder {
	t.Helper()
	return doUpload(t, b, token, "file", content)
}

func listUsersBody(t *testing.T, b *backend, token string) string {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, "/api/admin/users", token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return w.Body.String()
}

func TestBackupDownload(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	reader := register(t, b, "reader", "password")

	req := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	setAuth(req, admin.Token)
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	expectStatus(t, w, http.StatusOK, "")
	if ct := w.Header().Get("Content-Type"); ct != "application/zip" {
		t.Fatalf("content type %q", ct)
	}
	cd := w.Header().Get("Content-Disposition")
	if !regexp.MustCompile(`^attachment; filename="artemis-backup-\d{8}-\d{6}\.zip"$`).MatchString(cd) {
		t.Fatalf("content disposition %q", cd)
	}

	files := unzipAll(t, w.Body.Bytes())
	var manifest struct {
		Format    string `json:"format"`
		Version   int    `json:"version"`
		CreatedAt string `json:"createdAt"`
		Counts    struct {
			Users          int  `json:"users"`
			AuthorProfiles *int `json:"authorProfiles"`
			Novels         *int `json:"novels"`
			Characters     *int `json:"characters"`
			Outlines       *int `json:"outlines"`
			Notes          *int `json:"notes"`
			AiTokens       *int `json:"aiTokens"`
			Revisions      *int `json:"revisions"`
			AiPending      *int `json:"aiPending"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil {
		t.Fatalf("manifest: %v (%s)", err, files["manifest.json"])
	}
	isZero := func(p *int) bool { return p != nil && *p == 0 }
	if manifest.Format != "artemis-backup" || manifest.Version != 1 || manifest.CreatedAt == "" || manifest.Counts.Users != 2 ||
		!isZero(manifest.Counts.AuthorProfiles) || !isZero(manifest.Counts.Novels) || !isZero(manifest.Counts.Characters) ||
		!isZero(manifest.Counts.Outlines) || !isZero(manifest.Counts.Notes) || !isZero(manifest.Counts.AiTokens) ||
		!isZero(manifest.Counts.Revisions) || !isZero(manifest.Counts.AiPending) {
		t.Fatalf("unexpected manifest: %s", files["manifest.json"])
	}
	var users []map[string]any
	if err := json.Unmarshal(files["data/users.json"], &users); err != nil {
		t.Fatalf("users: %v", err)
	}
	if len(users) != 2 || users[0]["username"] != "admin" || users[1]["username"] != "reader" {
		t.Fatalf("unexpected users: %s", files["data/users.json"])
	}
	if hash, _ := users[0]["passwordHash"].(string); hash == "" {
		t.Fatal("password hash missing from the backup")
	}
	for _, name := range []string{"data/author_profiles.json", "data/novels.json", "data/characters.json", "data/outlines.json", "data/notes.json",
		"data/ai_tokens.json", "data/revisions.json", "data/ai_pending.json"} {
		if got := string(bytes.TrimSpace(files[name])); got != "[]" {
			t.Fatalf("expected an empty array in %s, got %q", name, got)
		}
	}

	// members and reviewers may not download or restore
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/backup", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+reader.User.ID+"/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleReviewer}), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/admin/backup", reader.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, restoreBackup(t, b, reader.Token, w.Body.Bytes()), http.StatusForbidden, model.ErrCodeForbidden)
}

func TestBackupRestoreRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := register(t, b, "Alice", "alice-pw")
	backup := downloadBackup(t, b, admin.Token)

	register(t, b, "bob", "bob-password")
	expectStatus(t, doRequest(t, b, http.MethodPatch, "/api/me", alice.Token, map[string]string{"displayName": "changed"}), http.StatusOK, "")

	w := restoreBackup(t, b, admin.Token, backup)
	expectStatus(t, w, http.StatusOK, "")
	var resp model.RestoreResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatal(err)
	}
	if resp.Counts.Users != 2 || resp.Counts.AuthorProfiles != 0 || resp.CreatedAt.IsZero() || resp.Message == "" {
		t.Fatalf("unexpected response: %s", w.Body.String())
	}

	// bob is gone, alice and admin are back with their old passwords
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/login", "", model.RequestLogin{Username: "bob", Password: "bob-password"}), http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	if got := login(t, b, "alice", "alice-pw"); got.User.ID != alice.User.ID || got.User.DisplayName != "Alice" {
		t.Fatalf("alice not restored: %+v", got.User)
	}
	login(t, b, "admin", "0000")
	var users []model.User
	_ = json.Unmarshal([]byte(listUsersBody(t, b, admin.Token)), &users)
	if len(users) != 2 {
		t.Fatalf("expected 2 users after restore, got %+v", users)
	}
	// bob's username is free again
	register(t, b, "bob", "bob-password")
}

// The token version travels with the backup; a backup from before it
// existed restores every account at version 0.
func TestBackupTokenVersion(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := register(t, b, "alice", "alice-password")
	w := doRequest(t, b, http.MethodPost, "/api/me/logout-all", alice.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	fresh := authResponse(t, w)

	files := unzipAll(t, downloadBackup(t, b, admin.Token))
	var users []map[string]any
	if err := json.Unmarshal(files["data/users.json"], &users); err != nil {
		t.Fatal(err)
	}
	for _, u := range users {
		want := float64(0)
		if u["id"] == alice.User.ID {
			want = 1
		}
		if u["tokenVersion"] != want {
			t.Fatalf("user %v: tokenVersion %v, want %v", u["username"], u["tokenVersion"], want)
		}
	}

	restore := func(users []map[string]any) {
		t.Helper()
		data, _ := json.Marshal(users)
		zip := makeZip(t, zipEntry{"manifest.json", files["manifest.json"]}, zipEntry{"data/users.json", data})
		expectStatus(t, restoreBackup(t, b, admin.Token, zip), http.StatusOK, "")
	}
	restore(users)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", fresh.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", alice.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// an old backup: no tokenVersion at all
	for _, u := range users {
		delete(u, "tokenVersion")
	}
	restore(users)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", alice.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", fresh.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
}

func TestBackupRestoreInvalid(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	register(t, b, "reader", "password")
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	register(t, b, "later", "password")
	before := listUsersBody(t, b, admin.Token)

	manifest := func(edit func(m map[string]any)) []byte {
		var m map[string]any
		if err := json.Unmarshal(valid["manifest.json"], &m); err != nil {
			t.Fatal(err)
		}
		edit(m)
		data, _ := json.Marshal(m)
		return data
	}
	users := func(edit func(u []map[string]any) []map[string]any) []byte {
		var u []map[string]any
		if err := json.Unmarshal(valid["data/users.json"], &u); err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(edit(u))
		return data
	}
	backup := func(manifestData, usersData []byte, extra ...zipEntry) []byte {
		entries := []zipEntry{{"manifest.json", manifestData}, {"data/users.json", usersData}}
		return makeZip(t, append(entries, extra...)...)
	}
	validUsers := valid["data/users.json"]
	validManifest := valid["manifest.json"]

	oldEntries := processor.MaxBackupEntries
	processor.MaxBackupEntries = 100
	t.Cleanup(func() { processor.MaxBackupEntries = oldEntries })
	manyEntries := []zipEntry{{"manifest.json", validManifest}, {"data/users.json", validUsers}}
	for i := range processor.MaxBackupEntries {
		manyEntries = append(manyEntries, zipEntry{fmt.Sprintf("extra/%d.txt", i), nil})
	}

	cases := []struct {
		name string
		zip  []byte
	}{
		{"not a zip", []byte("definitely not a zip file")},
		{"missing manifest", makeZip(t, zipEntry{"data/users.json", validUsers})},
		{"invalid manifest json", backup([]byte("{"), validUsers)},
		{"missing users", makeZip(t, zipEntry{"manifest.json", validManifest})},
		{"invalid users json", backup(validManifest, []byte(`{"id":"x"}`))},
		{"wrong format", backup(manifest(func(m map[string]any) { m["format"] = "something-else" }), validUsers)},
		{"wrong version", backup(manifest(func(m map[string]any) { m["version"] = 2 }), validUsers)},
		{"count mismatch", backup(manifest(func(m map[string]any) { m["counts"] = map[string]any{"users": 5} }), validUsers)},
		{"duplicate username differing in case", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[1]["username"] = "ADMIN"
			return u
		}))},
		{"duplicate id", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[1]["id"] = u[0]["id"]
			return u
		}))},
		{"invalid role", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[1]["adminRole"] = "god"
			return u
		}))},
		{"missing password hash", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[1]["passwordHash"] = ""
			return u
		}))},
		{"negative token version", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[1]["tokenVersion"] = -1
			return u
		}))},
		{"no enabled manager", backup(validManifest, users(func(u []map[string]any) []map[string]any {
			u[0]["disabled"] = true
			return u
		}))},
		{"path traversal entry", backup(validManifest, validUsers, zipEntry{"../evil.txt", []byte("x")})},
		{"absolute path entry", backup(validManifest, validUsers, zipEntry{"/etc/evil", []byte("x")})},
		{"too many entries", makeZip(t, manyEntries...)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectStatus(t, restoreBackup(t, b, admin.Token, tc.zip), http.StatusBadRequest, model.ErrCodeInvalidBackup)
			if after := listUsersBody(t, b, admin.Token); after != before {
				t.Fatalf("data changed:\nbefore %s\n after %s", before, after)
			}
		})
	}

	// sanity: the untouched files restore fine
	expectStatus(t, restoreBackup(t, b, admin.Token, backup(validManifest, validUsers)), http.StatusOK, "")
}

func TestBackupRestoreBadRequests(t *testing.T) {
	b := newTestBackendWith(t, func(cfg *config.Config) { cfg.Backend.Backup.MaxUploadSize = 4 << 10 })
	admin := login(t, b, "admin", "0000")
	before := listUsersBody(t, b, admin.Token)

	// no "file" field
	expectStatus(t, doUpload(t, b, admin.Token, "other", []byte("x")), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	// not multipart at all
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/admin/backup/restore", admin.Token, map[string]string{}), http.StatusBadRequest, model.ErrCodeInvalidRequest)

	// over the body limit (backend.backup.maxUploadSize)
	big := bytes.Repeat([]byte{'z'}, 16<<10)
	w := restoreBackup(t, b, admin.Token, big)
	expectStatus(t, w, http.StatusRequestEntityTooLarge, model.ErrCodeBackupTooLarge)
	if !strings.Contains(w.Body.String(), "4KiB") {
		t.Fatalf("limit not in the message: %s", w.Body.String())
	}
	// a backup under the limit is accepted
	small := newTestBackendWith(t, func(cfg *config.Config) { cfg.Backend.Backup.MaxUploadSize = 1 << 20 })
	smallAdmin := login(t, small, "admin", "0000")
	expectStatus(t, restoreBackup(t, small, smallAdmin.Token, downloadBackup(t, small, smallAdmin.Token)), http.StatusOK, "")

	if after := listUsersBody(t, b, admin.Token); after != before {
		t.Fatalf("data changed:\nbefore %s\n after %s", before, after)
	}
}

func TestBackupRestoreWithoutCallerLogsCallerOut(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	backup := downloadBackup(t, b, admin.Token)

	// a manager who is not in the backup restores it
	carol := register(t, b, "carol", "password")
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+carol.User.ID+"/role", admin.Token, model.RequestSetRole{AdminRole: model.AdminRoleManager}), http.StatusOK, "")
	expectStatus(t, restoreBackup(t, b, carol.Token, backup), http.StatusOK, "")

	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", carol.Token, nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/me", admin.Token, nil), http.StatusOK, "")
}

func TestBackupAuthorProfileRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := newAuthorUser(t, b, "alice")
	bob := newAuthorUser(t, b, "bob")
	body := withField("penName", "月下獨酌")
	body["genres"] = []string{"wuxia", "history"}
	body["links"] = []map[string]string{{"label": "Blog", "url": "https://example.com"}}
	body["contactEmail"] = "alice@example.com"
	w := putProfile(t, b, alice.Token, body)
	expectStatus(t, w, http.StatusOK, "")
	savedAlice := w.Body.String()
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "Bob Pen")), http.StatusOK, "")

	backup := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, backup)
	var manifest struct {
		Counts struct {
			AuthorProfiles int `json:"authorProfiles"`
		} `json:"counts"`
	}
	_ = json.Unmarshal(files["manifest.json"], &manifest)
	var profiles []map[string]any
	_ = json.Unmarshal(files["data/author_profiles.json"], &profiles)
	if manifest.Counts.AuthorProfiles != 2 || len(profiles) != 2 {
		t.Fatalf("unexpected backup: %s / %s", files["manifest.json"], files["data/author_profiles.json"])
	}

	// after the backup: alice renames, bob's profile is replaced, carol takes alice's name
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Renamed")), http.StatusOK, "")
	carol := newAuthorUser(t, b, "carol")
	expectStatus(t, putProfile(t, b, carol.Token, withField("penName", "月下獨酌")), http.StatusOK, "")

	w = restoreBackup(t, b, admin.Token, backup)
	expectStatus(t, w, http.StatusOK, "")
	var resp model.RestoreResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Counts.Users != 3 || resp.Counts.AuthorProfiles != 2 {
		t.Fatalf("unexpected counts: %s", w.Body.String())
	}

	w = doRequest(t, b, http.MethodGet, authorProfilePath, alice.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if w.Body.String() != savedAlice {
		t.Fatalf("profile not restored:\n got %s\nwant %s", w.Body.String(), savedAlice)
	}
	// "Renamed" is free again, the restored names are taken
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "renamed")), http.StatusOK, "")
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "月下獨酌")), http.StatusConflict, model.ErrCodePenNameTaken)
}

func TestBackupWithoutAuthorProfilesRestores(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "writer")
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	expectStatus(t, putProfile(t, b, author.Token, withField("penName", "Gone")), http.StatusOK, "")

	// a version 1 backup made before author profiles existed: no file, no count
	var m map[string]any
	_ = json.Unmarshal(valid["manifest.json"], &m)
	m["counts"] = map[string]any{"users": 2}
	oldManifest, _ := json.Marshal(m)
	old := makeZip(t, zipEntry{"manifest.json", oldManifest}, zipEntry{"data/users.json", valid["data/users.json"]})

	w := restoreBackup(t, b, admin.Token, old)
	expectStatus(t, w, http.StatusOK, "")
	var resp model.RestoreResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Counts.Users != 2 || resp.Counts.AuthorProfiles != 0 {
		t.Fatalf("unexpected counts: %s", w.Body.String())
	}
	if !strings.Contains(w.Body.String(), `"authorProfiles":0`) {
		t.Fatalf("authorProfiles missing from the response: %s", w.Body.String())
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, author.Token, nil), http.StatusNotFound, model.ErrCodeAuthorProfileNotFound)
}

func TestBackupRestoreInvalidAuthorProfiles(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := newAuthorUser(t, b, "alice")
	bob := newAuthorUser(t, b, "bob")
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Alice Pen")), http.StatusOK, "")
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "Bob Pen")), http.StatusOK, "")
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Changed")), http.StatusOK, "")
	profileBefore := doRequest(t, b, http.MethodGet, authorProfilePath, alice.Token, nil).Body.String()

	manifest := func(edit func(c map[string]any)) []byte {
		var m map[string]any
		_ = json.Unmarshal(valid["manifest.json"], &m)
		edit(m["counts"].(map[string]any))
		data, _ := json.Marshal(m)
		return data
	}
	profiles := func(edit func(p []map[string]any) []map[string]any) []byte {
		var p []map[string]any
		if err := json.Unmarshal(valid["data/author_profiles.json"], &p); err != nil {
			t.Fatal(err)
		}
		data, _ := json.Marshal(edit(p))
		return data
	}
	backup := func(manifestData, profilesData []byte) []byte {
		entries := []zipEntry{{"manifest.json", manifestData}, {"data/users.json", valid["data/users.json"]}}
		if profilesData != nil {
			entries = append(entries, zipEntry{"data/author_profiles.json", profilesData})
		}
		return makeZip(t, entries...)
	}
	validManifest := valid["manifest.json"]
	validProfiles := valid["data/author_profiles.json"]
	setField := func(key string, value any) []byte {
		return profiles(func(p []map[string]any) []map[string]any {
			p[1][key] = value
			return p
		})
	}

	cases := []struct {
		name string
		zip  []byte
	}{
		{"orphan profile", backup(validManifest, setField("userId", "ghost"))},
		{"duplicate pen name differing in case", backup(validManifest, profiles(func(p []map[string]any) []map[string]any {
			p[1]["penName"] = strings.ToUpper(p[0]["penName"].(string))
			return p
		}))},
		{"duplicate user", backup(validManifest, profiles(func(p []map[string]any) []map[string]any {
			p[1]["userId"] = p[0]["userId"]
			return p
		}))},
		{"empty pen name", backup(validManifest, setField("penName", " "))},
		{"pen name too long", backup(validManifest, setField("penName", strings.Repeat("書", 31)))},
		{"bio too long", backup(validManifest, setField("bio", strings.Repeat("x", 1001)))},
		{"unknown genre", backup(validManifest, setField("genres", []string{"poetry"}))},
		{"invalid email", backup(validManifest, setField("contactEmail", "nope"))},
		{"invalid link", backup(validManifest, setField("links", []map[string]string{{"label": "x", "url": "ftp://x"}}))},
		{"missing createdAt", backup(validManifest, profiles(func(p []map[string]any) []map[string]any {
			delete(p[1], "createdAt")
			return p
		}))},
		{"null profile", backup(validManifest, profiles(func(p []map[string]any) []map[string]any {
			return append(p[:1], nil)
		}))},
		{"not an array", backup(validManifest, []byte(`{"userId":"x"}`))},
		{"null instead of array", backup(validManifest, []byte(`null`))},
		{"count mismatch", backup(manifest(func(c map[string]any) { c["authorProfiles"] = 3 }), validProfiles)},
		{"file without count", backup(manifest(func(c map[string]any) { delete(c, "authorProfiles") }), validProfiles)},
		{"count without file", backup(validManifest, nil)},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectStatus(t, restoreBackup(t, b, admin.Token, tc.zip), http.StatusBadRequest, model.ErrCodeInvalidBackup)
			if after := doRequest(t, b, http.MethodGet, authorProfilePath, alice.Token, nil).Body.String(); after != profileBefore {
				t.Fatalf("data changed:\nbefore %s\n after %s", profileBefore, after)
			}
		})
	}

	// sanity: the untouched files restore fine
	expectStatus(t, restoreBackup(t, b, admin.Token, backup(validManifest, validProfiles)), http.StatusOK, "")
}

// novelState is everything an author sees of their novels, for comparing
// before and after a restore.
func novelState(t *testing.T, b *backend, token string) string {
	t.Helper()
	var sb strings.Builder
	w := doRequest(t, b, http.MethodGet, novelsPath, token, nil)
	expectStatus(t, w, http.StatusOK, "")
	sb.WriteString(w.Body.String())
	var novels []model.Novel
	_ = json.Unmarshal(w.Body.Bytes(), &novels)
	for _, n := range novels {
		for _, path := range []string{charactersPath(n.ID), outlinePath(n.ID), notesPath(n.ID)} {
			w := doRequest(t, b, http.MethodGet, path, token, nil)
			expectStatus(t, w, http.StatusOK, "")
			sb.WriteString(w.Body.String())
		}
		for _, s := range decode[[]model.NoteSummary](t, doRequest(t, b, http.MethodGet, notesPath(n.ID), token, nil)) {
			w := doRequest(t, b, http.MethodGet, notePath(n.ID, s.ID), token, nil)
			expectStatus(t, w, http.StatusOK, "")
			sb.WriteString(w.Body.String())
		}
	}
	return sb.String()
}

// setupNovelData gives alice two novels with characters, an outline and two
// notes (one pinned, edited to version 2).
func setupNovelData(t *testing.T, b *backend) (alice model.AuthResponse, novel model.Novel, hero model.Character) {
	t.Helper()
	alice = newAuthorUser(t, b, "alice")
	novel = createNovel(t, b, alice.Token, "月下")
	expectStatus(t, doRequest(t, b, http.MethodPut, novelPath(novel.ID), alice.Token, map[string]any{
		"title": "月下", "synopsis": "s", "genres": []string{"wuxia"}, "tags": []string{"江湖"}, "status": "serializing",
	}), http.StatusOK, "")
	hero = createCharacter(t, b, alice.Token, novel.ID, "Hero")
	villain := createCharacter(t, b, alice.Token, novel.ID, "Villain")
	expectStatus(t, putOutline(t, b, alice.Token, novel.ID, 0, []map[string]any{
		node("e1", "event", map[string]any{"x": 1.5, "y": 2.5, "timeLabel": "春", "characterIds": []string{hero.ID, villain.ID}}),
		node("e2", "event", nil),
		node("w", "world", map[string]any{"category": "item"}),
		node("c", "character", map[string]any{"characterId": hero.ID}),
		node("n", "note", map[string]any{"summary": "todo"}),
	}, []map[string]any{
		link("t", "e1", "e2", "timeline", nil),
		link("b", "e1", "w", "branch", nil),
		link("l", "c", "e2", "character", map[string]any{"characterId": hero.ID}),
		link("r", "c", "n", "relation", map[string]any{"label": "see"}),
	}), http.StatusOK, "")
	createNote(t, b, alice.Token, novel.ID, "靈感", "\n  # 月下\n\n- 獨酌  \n")
	pinned := createNote(t, b, alice.Token, novel.ID, "", "plain")
	expectStatus(t, putNote(t, b, alice.Token, novel.ID, pinned.ID, 1, "置頂", "plain\n", true), http.StatusOK, "")
	createNovel(t, b, alice.Token, "Empty")
	return alice, novel, hero
}

func TestBackupNovelRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, hero := setupNovelData(t, b)
	before := novelState(t, b, alice.Token)

	backup := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, backup)
	var manifest struct {
		Counts model.BackupCounts `json:"counts"`
	}
	_ = json.Unmarshal(files["manifest.json"], &manifest)
	if manifest.Counts.Novels != 2 || manifest.Counts.Characters != 2 || manifest.Counts.Outlines != 1 || manifest.Counts.Notes != 2 {
		t.Fatalf("manifest: %s", files["manifest.json"])
	}
	if strings.Contains(string(files["data/novels.json"]), "characterCount") {
		t.Fatalf("derived characterCount stored in the backup: %s", files["data/novels.json"])
	}

	// after the backup: a character is deleted (cleaning the outline), a novel added, another deleted
	expectStatus(t, doRequest(t, b, http.MethodDelete, characterPath(novel.ID, hero.ID), alice.Token, nil), http.StatusNoContent, "")
	createNovel(t, b, alice.Token, "Later")
	bob := newAuthorUser(t, b, "bob")
	createNovel(t, b, bob.Token, "Bob's")

	w := restoreBackup(t, b, admin.Token, backup)
	expectStatus(t, w, http.StatusOK, "")
	var resp model.RestoreResponse
	_ = json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Counts.Novels != 2 || resp.Counts.Characters != 2 || resp.Counts.Outlines != 1 || resp.Counts.Notes != 2 {
		t.Fatalf("restore counts: %s", w.Body.String())
	}
	if after := novelState(t, b, alice.Token); after != before {
		t.Fatalf("novel data not restored:\n got %s\nwant %s", after, before)
	}
	// the restored outline keeps its version, so editing continues from it
	expectStatus(t, putOutline(t, b, alice.Token, novel.ID, 1, nil, nil), http.StatusOK, "")
}

func TestBackupWithoutNovelsRestores(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, _, _ := setupNovelData(t, b)
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))

	// a version 1 backup made before novels existed: no files, no counts
	var m map[string]any
	_ = json.Unmarshal(valid["manifest.json"], &m)
	counts := m["counts"].(map[string]any)
	delete(counts, "novels")
	delete(counts, "characters")
	delete(counts, "outlines")
	delete(counts, "notes")
	delete(counts, "aiTokens")
	delete(counts, "revisions")
	delete(counts, "aiPending")
	oldManifest, _ := json.Marshal(m)
	old := makeZip(t,
		zipEntry{"manifest.json", oldManifest},
		zipEntry{"data/users.json", valid["data/users.json"]},
		zipEntry{"data/author_profiles.json", valid["data/author_profiles.json"]})

	w := restoreBackup(t, b, admin.Token, old)
	expectStatus(t, w, http.StatusOK, "")
	for _, want := range []string{`"novels":0`, `"characters":0`, `"outlines":0`, `"notes":0`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in %s", want, w.Body.String())
		}
	}
	if got := novelState(t, b, alice.Token); got != "[]" {
		t.Fatalf("novels left after restoring an old backup: %s", got)
	}
}

func TestBackupRestoreInvalidNovels(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, _, _ := setupNovelData(t, b)
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	createNovel(t, b, alice.Token, "After the backup")
	before := novelState(t, b, alice.Token)

	type records = []map[string]any
	load := func(name string) records {
		var r records
		if err := json.Unmarshal(valid[name], &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	enc := func(v any) []byte {
		data, _ := json.Marshal(v)
		return data
	}
	// backup builds a zip from the valid files with overrides; a nil value
	// leaves the file out
	backup := func(overrides map[string][]byte) []byte {
		var entries []zipEntry
		for _, name := range []string{"manifest.json", "data/users.json", "data/author_profiles.json", "data/novels.json", "data/characters.json", "data/outlines.json", "data/notes.json",
			"data/ai_tokens.json", "data/revisions.json", "data/ai_pending.json"} {
			data, ok := overrides[name]
			if !ok {
				data = valid[name]
			}
			if data != nil {
				entries = append(entries, zipEntry{name, data})
			}
		}
		return makeZip(t, entries...)
	}
	manifest := func(edit func(c map[string]any)) []byte {
		var m map[string]any
		_ = json.Unmarshal(valid["manifest.json"], &m)
		edit(m["counts"].(map[string]any))
		return enc(m)
	}
	novels := load("data/novels.json")
	outlines := load("data/outlines.json")
	characters := load("data/characters.json")
	withNovel := func(edit func(n map[string]any)) []byte {
		r := load("data/novels.json")
		edit(r[0])
		return enc(r)
	}
	withCharacter := func(edit func(c map[string]any)) []byte {
		r := load("data/characters.json")
		edit(r[0])
		return enc(r)
	}
	withOutline := func(edit func(o map[string]any)) []byte {
		r := load("data/outlines.json")
		edit(r[0])
		return enc(r)
	}
	nodeOf := func(o map[string]any, id string) map[string]any {
		for _, n := range o["nodes"].([]any) {
			if n.(map[string]any)["id"] == id {
				return n.(map[string]any)
			}
		}
		t.Fatalf("no node %s", id)
		return nil
	}
	tooMany := make(records, 0, 501)
	for i := range 501 {
		c := map[string]any{}
		for k, v := range characters[0] {
			c[k] = v
		}
		c["id"] = fmt.Sprintf("many-%03d", i)
		tooMany = append(tooMany, c)
	}

	cases := []struct {
		name  string
		files map[string][]byte
	}{
		{"novel of a missing user", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["authorId"] = "ghost" })}},
		{"duplicate novel id", map[string][]byte{
			"data/novels.json": enc(append(load("data/novels.json"), novels[0])),
			"manifest.json":    manifest(func(c map[string]any) { c["novels"] = 3 }),
		}},
		{"novel without id", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["id"] = "" })}},
		{"empty title", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["title"] = " " })}},
		{"unknown status", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["status"] = "gone" })}},
		{"unknown genre", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["genres"] = []string{"poetry"} })}},
		{"duplicate tag", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { n["tags"] = []string{"a", "A"} })}},
		{"novel without createdAt", map[string][]byte{"data/novels.json": withNovel(func(n map[string]any) { delete(n, "createdAt") })}},
		{"null novel", map[string][]byte{"data/novels.json": enc(records{novels[0], nil})}},
		{"character of a missing novel", map[string][]byte{"data/characters.json": withCharacter(func(c map[string]any) { c["novelId"] = "ghost" })}},
		{"duplicate character id", map[string][]byte{
			"data/characters.json": enc(append(load("data/characters.json"), characters[0])),
			"manifest.json":        manifest(func(c map[string]any) { c["characters"] = 3 }),
		}},
		{"invalid character role", map[string][]byte{"data/characters.json": withCharacter(func(c map[string]any) { c["role"] = "hero" })}},
		{"invalid character color", map[string][]byte{"data/characters.json": withCharacter(func(c map[string]any) { c["color"] = "red" })}},
		{"empty character name", map[string][]byte{"data/characters.json": withCharacter(func(c map[string]any) { c["name"] = "" })}},
		{"character without updatedAt", map[string][]byte{"data/characters.json": withCharacter(func(c map[string]any) { delete(c, "updatedAt") })}},
		{"too many characters", map[string][]byte{
			"data/characters.json": enc(tooMany),
			"data/outlines.json":   []byte("[]"),
			"manifest.json":        manifest(func(c map[string]any) { c["characters"] = 501; c["outlines"] = 0 }),
		}},
		{"outline of a missing novel", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { o["novelId"] = "ghost" })}},
		{"two outlines for one novel", map[string][]byte{
			"data/outlines.json": enc(records{outlines[0], outlines[0]}),
			"manifest.json":      manifest(func(c map[string]any) { c["outlines"] = 2 }),
		}},
		{"outline version 0", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { o["version"] = 0 })}},
		{"outline without updatedAt", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { delete(o, "updatedAt") })}},
		{"dangling character node", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { nodeOf(o, "c")["characterId"] = "ghost" })}},
		{"dangling event character", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { nodeOf(o, "e1")["characterIds"] = []string{"ghost"} })}},
		{"dangling edge character", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) {
			o["edges"].([]any)[2].(map[string]any)["characterId"] = "ghost"
		})}},
		{"edge to a missing node", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) {
			o["edges"].([]any)[0].(map[string]any)["target"] = "ghost"
		})}},
		{"invalid node", map[string][]byte{"data/outlines.json": withOutline(func(o map[string]any) { nodeOf(o, "w")["category"] = "city" })}},
		{"novels not an array", map[string][]byte{"data/novels.json": []byte(`{"id":"x"}`)}},
		{"null instead of array", map[string][]byte{"data/characters.json": []byte(`null`)}},
		{"count mismatch", map[string][]byte{"manifest.json": manifest(func(c map[string]any) { c["characters"] = 5 })}},
		{"file without count", map[string][]byte{"manifest.json": manifest(func(c map[string]any) { delete(c, "outlines") })}},
		{"count without file", map[string][]byte{"data/novels.json": nil}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectStatus(t, restoreBackup(t, b, admin.Token, backup(tc.files)), http.StatusBadRequest, model.ErrCodeInvalidBackup)
			if after := novelState(t, b, alice.Token); after != before {
				t.Fatalf("data changed:\nbefore %s\n after %s", before, after)
			}
		})
	}

	// sanity: the untouched files restore fine
	expectStatus(t, restoreBackup(t, b, admin.Token, backup(nil)), http.StatusOK, "")
}

func TestBackupNoteRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, _ := setupNovelData(t, b)
	notesBefore := listNotes(t, b, alice.Token, novel.ID)
	if len(notesBefore) != 2 || !notesBefore[0].Pinned || notesBefore[0].Version != 2 {
		t.Fatalf("setup: %+v", notesBefore)
	}
	pinned, plain := notesBefore[0], notesBefore[1]
	fullBefore := getNote(t, b, alice.Token, novel.ID, plain.ID)
	before := novelState(t, b, alice.Token)

	backup := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, backup)
	var stored []map[string]any
	if err := json.Unmarshal(files["data/notes.json"], &stored); err != nil || len(stored) != 2 {
		t.Fatalf("notes.json: %v %s", err, files["data/notes.json"])
	}
	for _, key := range []string{"id", "novelId", "title", "content", "pinned", "version", "createdAt", "updatedAt"} {
		if _, ok := stored[0][key]; !ok {
			t.Fatalf("notes.json lacks %s: %s", key, files["data/notes.json"])
		}
	}

	// after the backup: a note edited, one deleted, one added
	expectStatus(t, putNote(t, b, alice.Token, novel.ID, pinned.ID, 2, "changed", "changed", false), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodDelete, notePath(novel.ID, plain.ID), alice.Token, nil), http.StatusNoContent, "")
	later := createNote(t, b, alice.Token, novel.ID, "later", "")

	w := restoreBackup(t, b, admin.Token, backup)
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"notes":2`) {
		t.Fatalf("restore counts: %s", w.Body.String())
	}
	if after := novelState(t, b, alice.Token); after != before {
		t.Fatalf("notes not restored:\n got %s\nwant %s", after, before)
	}
	if got := getNote(t, b, alice.Token, novel.ID, plain.ID); got != fullBefore || got.Content != "\n  # 月下\n\n- 獨酌  \n" {
		t.Fatalf("content not kept as is: %+v", got)
	}
	expectStatus(t, doRequest(t, b, http.MethodGet, notePath(novel.ID, later.ID), alice.Token, nil), http.StatusNotFound, model.ErrCodeNoteNotFound)
	// the restored version continues
	expectStatus(t, putNote(t, b, alice.Token, novel.ID, pinned.ID, 1, "stale", "", false), http.StatusConflict, model.ErrCodeNoteConflict)
	expectStatus(t, putNote(t, b, alice.Token, novel.ID, pinned.ID, 2, "next", "", true), http.StatusOK, "")
}

func TestBackupWithoutNotesRestores(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, _ := setupNovelData(t, b)
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))

	// a version 1 backup made before notes existed: novels, but no notes.json
	// and no counts.notes
	var m map[string]any
	_ = json.Unmarshal(valid["manifest.json"], &m)
	delete(m["counts"].(map[string]any), "notes")
	oldManifest, _ := json.Marshal(m)
	var entries []zipEntry
	for name, data := range valid {
		switch name {
		case "data/notes.json":
		case "manifest.json":
			entries = append(entries, zipEntry{name, oldManifest})
		default:
			entries = append(entries, zipEntry{name, data})
		}
	}

	w := restoreBackup(t, b, admin.Token, makeZip(t, entries...))
	expectStatus(t, w, http.StatusOK, "")
	for _, want := range []string{`"novels":2`, `"notes":0`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in %s", want, w.Body.String())
		}
	}
	if list := listNotes(t, b, alice.Token, novel.ID); len(list) != 0 {
		t.Fatalf("notes left after restoring an old backup: %+v", list)
	}
	if got := getNovel(t, b, alice.Token, novel.ID); got.CharacterCount != 2 {
		t.Fatalf("novel not restored: %+v", got)
	}
}

func TestBackupRestoreInvalidNotes(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice, novel, _ := setupNovelData(t, b)
	valid := unzipAll(t, downloadBackup(t, b, admin.Token))
	createNote(t, b, alice.Token, novel.ID, "after the backup", "")
	before := novelState(t, b, alice.Token)

	type records = []map[string]any
	load := func() records {
		var r records
		if err := json.Unmarshal(valid["data/notes.json"], &r); err != nil {
			t.Fatal(err)
		}
		return r
	}
	enc := func(v any) []byte {
		data, _ := json.Marshal(v)
		return data
	}
	backup := func(overrides map[string][]byte) []byte {
		var entries []zipEntry
		for name, data := range valid {
			if o, ok := overrides[name]; ok {
				data = o
			}
			if data != nil {
				entries = append(entries, zipEntry{name, data})
			}
		}
		return makeZip(t, entries...)
	}
	manifest := func(edit func(c map[string]any)) []byte {
		var m map[string]any
		_ = json.Unmarshal(valid["manifest.json"], &m)
		edit(m["counts"].(map[string]any))
		return enc(m)
	}
	withNote := func(edit func(n map[string]any)) []byte {
		r := load()
		edit(r[0])
		return enc(r)
	}
	notes := load()
	tooMany := make(records, 0, 1001)
	for i := range 1001 {
		n := map[string]any{}
		for k, v := range notes[0] {
			n[k] = v
		}
		n["id"] = fmt.Sprintf("many-%04d", i)
		tooMany = append(tooMany, n)
	}

	cases := []struct {
		name  string
		files map[string][]byte
	}{
		{"note of a missing novel", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { n["novelId"] = "ghost" })}},
		{"duplicate note id", map[string][]byte{
			"data/notes.json": enc(append(load(), notes[0])),
			"manifest.json":   manifest(func(c map[string]any) { c["notes"] = 3 }),
		}},
		{"note without id", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { n["id"] = " " })}},
		{"title too long", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { n["title"] = strings.Repeat("題", 101) })}},
		{"content too long", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { n["content"] = strings.Repeat("文", 50001) })}},
		{"version 0", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { n["version"] = 0 })}},
		{"no version", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { delete(n, "version") })}},
		{"no createdAt", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { delete(n, "createdAt") })}},
		{"no updatedAt", map[string][]byte{"data/notes.json": withNote(func(n map[string]any) { delete(n, "updatedAt") })}},
		{"null note", map[string][]byte{"data/notes.json": enc(records{notes[0], nil})}},
		{"too many notes", map[string][]byte{
			"data/notes.json": enc(tooMany),
			"manifest.json":   manifest(func(c map[string]any) { c["notes"] = 1001 }),
		}},
		{"notes not an array", map[string][]byte{"data/notes.json": []byte(`{"id":"x"}`)}},
		{"null instead of array", map[string][]byte{"data/notes.json": []byte(`null`)}},
		{"count mismatch", map[string][]byte{"manifest.json": manifest(func(c map[string]any) { c["notes"] = 5 })}},
		{"file without count", map[string][]byte{"manifest.json": manifest(func(c map[string]any) { delete(c, "notes") })}},
		{"count without file", map[string][]byte{"data/notes.json": nil}},
		{"notes of a novel left out", map[string][]byte{
			"data/novels.json": []byte("[]"), "data/characters.json": []byte("[]"), "data/outlines.json": []byte("[]"),
			"manifest.json": manifest(func(c map[string]any) { c["novels"], c["characters"], c["outlines"] = 0, 0, 0 }),
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			expectStatus(t, restoreBackup(t, b, admin.Token, backup(tc.files)), http.StatusBadRequest, model.ErrCodeInvalidBackup)
			if after := novelState(t, b, alice.Token); after != before {
				t.Fatalf("data changed:\nbefore %s\n after %s", before, after)
			}
		})
	}

	// sanity: the untouched files restore fine, and an empty title, empty
	// content and untrimmed title are accepted (the title is stored trimmed)
	expectStatus(t, restoreBackup(t, b, admin.Token, backup(map[string][]byte{
		"data/notes.json": withNote(func(n map[string]any) { n["title"] = "  spaced  "; n["content"] = "" }),
	})), http.StatusOK, "")
	titles := map[string]bool{}
	for _, n := range listNotes(t, b, alice.Token, novel.ID) {
		titles[n.Title] = true
	}
	if !titles["spaced"] || len(titles) != 2 {
		t.Fatalf("restored titles: %v", titles)
	}
}

// The download is built in a temporary file (removed afterwards) and sent
// with its length; covers round-trip through a restore.
func TestBackupDownloadFromTemporaryFile(t *testing.T) {
	tmp := t.TempDir()
	t.Setenv("TMPDIR", tmp)
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := newAuthorUser(t, b, "alice")
	var novels []model.Novel
	for i := range 3 {
		n := createNovel(t, b, alice.Token, fmt.Sprintf("n%d", i))
		expectStatus(t, uploadCover(t, b, alice.Token, n.ID, "file", pngBytes(t, i+1, 2)), http.StatusOK, "")
		novels = append(novels, n)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/admin/backup", nil)
	setAuth(req, admin.Token)
	w := httptest.NewRecorder()
	b.router.ServeHTTP(w, req)
	expectStatus(t, w, http.StatusOK, "")
	if cl := w.Header().Get("Content-Length"); cl != fmt.Sprint(w.Body.Len()) {
		t.Fatalf("Content-Length %q, body %d bytes", cl, w.Body.Len())
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("temporary files left: %v", left)
	}
	backup := w.Body.Bytes()
	files := unzipAll(t, backup)
	for i, n := range novels {
		if !bytes.Equal(files["covers/"+n.ID], pngBytes(t, i+1, 2)) {
			t.Fatalf("cover of %s missing or wrong", n.ID)
		}
	}

	// covers changed after the backup come back as they were
	expectStatus(t, doRequest(t, b, http.MethodDelete, coverPath(novels[0].ID), alice.Token, nil), http.StatusNoContent, "")
	expectStatus(t, uploadCover(t, b, alice.Token, novels[1].ID, "file", jpegBytes(t)), http.StatusOK, "")
	expectStatus(t, restoreBackup(t, b, admin.Token, backup), http.StatusOK, "")
	for i, n := range novels {
		got := getCover(b, alice.Token, n.ID, "")
		expectStatus(t, got, http.StatusOK, "")
		if !bytes.Equal(got.Body.Bytes(), pngBytes(t, i+1, 2)) {
			t.Fatalf("restored cover of %s differs", n.ID)
		}
	}
	if left, _ := os.ReadDir(tmp); len(left) != 0 {
		t.Fatalf("temporary files left after the restore: %v", left)
	}
}
