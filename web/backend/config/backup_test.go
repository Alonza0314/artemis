package config

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/free-ran-ue/util"
)

// loadYAML decodes content the way the server reads config.yaml.
func loadYAML(t *testing.T, content string, v any) error {
	t.Helper()
	path := filepath.Join(t.TempDir(), "c.yaml")
	if err := os.WriteFile(path, []byte(content), 0600); err != nil {
		t.Fatal(err)
	}
	return util.LoadFromYaml(path, v)
}

func TestParseByteSize(t *testing.T) {
	for in, want := range map[string]ByteSize{
		"0":       0,
		"1024":    1024,
		"1024B":   1024,
		"4KiB":    4 << 10,
		"512MiB":  512 << 20,
		"512 MiB": 512 << 20,
		" 4GiB ":  4 << 30,
		"2TiB":    2 << 40,
	} {
		got, err := ParseByteSize(in)
		if err != nil || got != want {
			t.Errorf("ParseByteSize(%q) = %d, %v; want %d", in, got, err, want)
		}
	}
	for _, in := range []string{"", "x", "4GB", "-1", "1.5GiB", "99999999999TiB"} {
		if _, err := ParseByteSize(in); err == nil {
			t.Errorf("ParseByteSize(%q) accepted", in)
		}
	}
	if s := ByteSize(4 << 30).String(); s != "4GiB" {
		t.Errorf("String() = %s", s)
	}
	if s := ByteSize(1500).String(); s != "1500B" {
		t.Errorf("String() = %s", s)
	}
}

func TestBackupYAMLAndDefaults(t *testing.T) {
	var c struct {
		Backup BackupIE `yaml:"backup"`
	}
	if err := loadYAML(t, "backup:\n  maxUploadSize: 64MiB\n  maxUncompressedSize: 1048576\n", &c); err != nil {
		t.Fatal(err)
	}
	if c.Backup.MaxUploadSize != 64<<20 || c.Backup.MaxUncompressedSize != 1<<20 {
		t.Fatalf("parsed %+v", c.Backup)
	}
	// the uncompressed budget is raised to the upload limit
	if d := c.Backup.WithDefaults(); d.MaxUploadSize != 64<<20 || d.MaxUncompressedSize != 64<<20 {
		t.Fatalf("defaults %+v", d)
	}
	if d := (BackupIE{}).WithDefaults(); d != DefaultBackup {
		t.Fatalf("empty defaults %+v", d)
	}
	if err := loadYAML(t, "backup:\n  maxUploadSize: lots\n", &c); err == nil {
		t.Fatal("invalid size accepted")
	}
}
