package cmd

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// writeConfig writes a config whose database is in dir.
func writeConfig(t *testing.T, dir string) string {
	t.Helper()
	path := filepath.Join(dir, "config.yaml")
	content := "backend:\n  username: admin\n  password: \"0000\"\n  port: 0\n  jwt:\n    expiresIn: 1h\n" +
		"  db:\n    type: bbolt\n    path: " + filepath.Join(dir, "artemis.db") + "\n  frontendFilePath: " + dir + "\n" +
		"  backup:\n    maxUploadSize: 1MiB\n" +
		"logger:\n  level: error\n"
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return path
}

// execute runs the artemis command line with args, in-process.
func execute(t *testing.T, args ...string) (string, error) {
	t.Helper()
	var out bytes.Buffer
	artemisCmd.SetOut(&out)
	artemisCmd.SetErr(&out)
	artemisCmd.SetArgs(args)
	t.Cleanup(func() { artemisCmd.SetArgs(nil); artemisCmd.SetOut(nil); artemisCmd.SetErr(nil) })
	err := artemisCmd.Execute()
	return out.String(), err
}

func TestBackupAndRestoreCommands(t *testing.T) {
	dir := t.TempDir()
	cfg := writeConfig(t, dir)
	zip := filepath.Join(dir, "b.zip")

	// a fresh database: an empty platform
	out, err := execute(t, "-c", cfg, "backup", zip)
	if err != nil || !strings.Contains(out, "Backup written to "+zip) || !strings.Contains(out, "0 users") {
		t.Fatalf("backup: %v\n%s", err, out)
	}
	// a backup without a manager is refused, like over HTTP
	if out, err := execute(t, "-c", cfg, "restore", zip); err == nil || !strings.Contains(err.Error(), "INVALID_BACKUP") {
		t.Fatalf("restore of an empty platform: %v\n%s", err, out)
	}

	// a backup from a platform with a manager restores into another one
	other := t.TempDir()
	otherCfg := writeConfig(t, other)
	seed := filepath.Join(other, "seed.zip")
	if err := os.WriteFile(seed, seedBackup(t), 0600); err != nil {
		t.Fatal(err)
	}
	out, err = execute(t, "-c", otherCfg, "restore", seed)
	if err != nil || !strings.Contains(out, "Backup restored (taken 2026-01-01T00:00:00Z)") || !strings.Contains(out, "1 users") {
		t.Fatalf("restore: %v\n%s", err, out)
	}
	// and comes back out the same; the backup can be bigger than the upload
	// limit (1MiB here), which only applies to HTTP
	out, err = execute(t, "-c", otherCfg, "backup", other)
	if err != nil || !strings.Contains(out, "1 users") {
		t.Fatalf("backup into a directory: %v\n%s", err, out)
	}

	// usage errors
	if _, err := execute(t, "-c", cfg, "restore"); err == nil {
		t.Fatal("restore without a file accepted")
	}
	if _, err := execute(t, "-c", cfg, "restore", filepath.Join(dir, "missing.zip")); err == nil || !strings.Contains(err.Error(), "cannot open the backup") {
		t.Fatalf("missing file: %v", err)
	}
	if _, err := execute(t, "-c", filepath.Join(dir, "nope.yaml"), "backup", zip); err == nil || !strings.Contains(err.Error(), "cannot read") {
		t.Fatalf("missing config: %v", err)
	}
}

// seedBackup is a minimal valid backup: one manager, padded past 1 MiB with
// an ignored entry.
func seedBackup(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for name, content := range map[string]string{
		"manifest.json":   `{"format":"artemis-backup","version":1,"createdAt":"2026-01-01T00:00:00Z","counts":{"users":1}}`,
		"data/users.json": `[{"id":"m1","username":"boss","displayName":"boss","passwordHash":"$2a$10$abcdefghijklmnopqrstuuJzQ6r1v5o0b4yq1Jd2Jm9Dk1b8zYc2e","isAuthor":false,"adminRole":"manager","disabled":false,"createdAt":"2026-01-01T00:00:00Z"}]`,
	} {
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: zip.Store})
		if err != nil {
			t.Fatal(err)
		}
		_, _ = w.Write([]byte(content))
	}
	w, _ := zw.CreateHeader(&zip.FileHeader{Name: "extra/big", Method: zip.Store})
	_, _ = w.Write(make([]byte, 2<<20))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}
