package internal

import (
	"backend/config"
	sysctx "backend/internal/context"
	"backend/logger"
	"backend/model"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// cliBackend is a test backend whose config the test keeps, so it can stop
// it and run the command line functions on the same database.
func cliBackend(t *testing.T) (*backend, *config.Config) {
	t.Helper()
	var cfg *config.Config
	b := newTestBackendWith(t, func(c *config.Config) { cfg = c })
	return b, cfg
}

// reopen starts a backend again on cfg's database.
func reopen(t *testing.T, cfg *config.Config) *backend {
	t.Helper()
	b := NewBackend(cfg, logger.NewBackendLogger("error", "", true))
	if b == nil {
		t.Fatal("NewBackend returned nil")
	}
	t.Cleanup(b.Processor.Release)
	return b
}

// sameBackup compares two backups entry by entry; manifest.json may differ
// only in createdAt.
func sameBackup(t *testing.T, a, b []byte) {
	t.Helper()
	fa, fb := unzipAll(t, a), unzipAll(t, b)
	if len(fa) != len(fb) {
		t.Fatalf("%d entries vs %d", len(fa), len(fb))
	}
	for name, data := range fa {
		other, ok := fb[name]
		if !ok {
			t.Fatalf("%s missing", name)
		}
		if name == "manifest.json" {
			var ma, mb map[string]any
			_ = json.Unmarshal(data, &ma)
			_ = json.Unmarshal(other, &mb)
			delete(ma, "createdAt")
			delete(mb, "createdAt")
			data, _ = json.Marshal(ma)
			other, _ = json.Marshal(mb)
		}
		if !bytes.Equal(data, other) {
			t.Fatalf("%s differs:\n%s\n%s", name, data, other)
		}
	}
}

func TestCLIBackupAndRestore(t *testing.T) {
	lg := logger.NewBackendLogger("error", "", true)
	b, cfg := cliBackend(t)
	admin := login(t, b, "admin", "0000")
	alice := newAuthorUser(t, b, "alice")
	var novels []model.Novel
	for i := range 3 {
		n := createNovel(t, b, alice.Token, fmt.Sprintf("n%d", i))
		expectStatus(t, uploadCover(t, b, alice.Token, n.ID, "file", pngBytes(t, i+1, 3)), http.StatusOK, "")
		novels = append(novels, n)
	}
	downloaded := downloadBackup(t, b, admin.Token)
	dir := t.TempDir()

	// refused while the server holds the database
	if _, _, err := BackupToFile(cfg, lg, dir); err == nil || !strings.Contains(err.Error(), "stop the server first") {
		t.Fatalf("backup while running: %v", err)
	}
	if _, err := RestoreFromFile(cfg, lg, filepath.Join(dir, "x.zip")); err == nil {
		t.Fatal("restore of a missing file accepted")
	}
	b.Processor.Release()

	// into a directory: the download's file name, mode 0600, the same
	// content as the download
	path, counts, err := BackupToFile(cfg, lg, dir)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(filepath.Base(path), "artemis-backup-") || filepath.Dir(path) != dir || counts.Covers != 3 || counts.Users != 2 {
		t.Fatalf("backup %s %+v", path, counts)
	}
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0600 {
		t.Fatalf("backup file: %v %v", info, err)
	}
	cliBackup, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	sameBackup(t, downloaded, cliBackup)
	// to a file name; nothing but the two backups in the directory
	named := filepath.Join(dir, "named.zip")
	if got, _, err := BackupToFile(cfg, lg, named); err != nil || got != named {
		t.Fatalf("named backup: %s %v", got, err)
	}
	if entries, _ := os.ReadDir(dir); len(entries) != 2 {
		t.Fatalf("directory holds %d files", len(entries))
	}

	// changes after the backup
	b = reopen(t, cfg)
	admin = login(t, b, "admin", "0000")
	register(t, b, "late", "password")
	alice = login(t, b, "alice", "password")
	expectStatus(t, doRequest(t, b, http.MethodDelete, coverPath(novels[0].ID), alice.Token, nil), http.StatusNoContent, "")

	if _, err := RestoreFromFile(cfg, lg, path); err == nil || !strings.Contains(err.Error(), "stop the server first") {
		t.Fatalf("restore while running: %v", err)
	}
	b.Processor.Release()

	// an invalid backup changes nothing
	bad := filepath.Join(dir, "bad.zip")
	if err := os.WriteFile(bad, []byte("not a zip"), 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := RestoreFromFile(cfg, lg, bad); err == nil || !strings.Contains(err.Error(), string(model.ErrCodeInvalidBackup)) {
		t.Fatalf("invalid backup: %v", err)
	}

	resp, err := RestoreFromFile(cfg, lg, path)
	if err != nil {
		t.Fatal(err)
	}
	if resp.Counts != *counts || resp.CreatedAt.IsZero() {
		t.Fatalf("restore %+v, want %+v", resp, counts)
	}
	b = reopen(t, cfg)
	admin = login(t, b, "admin", "0000")
	if strings.Contains(listUsersBody(t, b, admin.Token), `"late"`) {
		t.Fatal("a user created after the backup survived the restore")
	}
	alice = login(t, b, "alice", "password")
	for i, n := range novels {
		w := getCover(b, alice.Token, n.ID, "")
		expectStatus(t, w, http.StatusOK, "")
		if !bytes.Equal(w.Body.Bytes(), pngBytes(t, i+1, 3)) {
			t.Fatalf("cover of %s differs after the restore", n.ID)
		}
	}
	b.Processor.Release()

	// into a fresh database: the server starts on it with the same data
	fresh := *cfg
	fresh.Backend.Db.Path = filepath.Join(t.TempDir(), "fresh.db")
	if _, err := RestoreFromFile(&fresh, lg, named); err != nil {
		t.Fatal(err)
	}
	fb := reopen(t, &fresh)
	freshAdmin := login(t, fb, "admin", "0000")
	ob, token := reopenAndList(t, cfg)
	if got, want := listUsersBody(t, fb, freshAdmin.Token), listUsersBody(t, ob, token); got != want {
		t.Fatalf("users differ:\n%s\n%s", got, want)
	}
}

// reopenAndList opens cfg's database again and returns the backend and a
// manager token for listUsersBody.
func reopenAndList(t *testing.T, cfg *config.Config) (*backend, string) {
	t.Helper()
	b := reopen(t, cfg)
	return b, login(t, b, "admin", "0000").Token
}

func TestCLIOpenOfflineInUse(t *testing.T) {
	_, cfg := cliBackend(t)
	_, err := openOffline(cfg, logger.NewBackendLogger("error", "", true))
	if err == nil || !strings.Contains(err.Error(), "the database is in use: stop the server first") {
		t.Fatalf("open while running: %v", err)
	}
	// the error of the database layer underneath
	_, err = sysctx.OpenSystemContext(&sysctx.SystemContextIE{DbType: cfg.Backend.Db.Type, DbPath: cfg.Backend.Db.Path, BackendLogger: logger.NewBackendLogger("error", "", true)})
	if !errors.Is(err, sysctx.ErrDbInUse) {
		t.Fatalf("OpenSystemContext: %v", err)
	}
}
