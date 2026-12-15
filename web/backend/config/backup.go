package config

import (
	"fmt"
	"strconv"
	"strings"
)

// BackupIE configures backups and restores. A zero (or missing) field takes
// its default (see WithDefaults).
type BackupIE struct {
	// MaxUploadSize is the largest restore upload POST
	// /api/admin/backup/restore accepts (413 BACKUP_TOO_LARGE above it).
	// The command line restore (`artemis restore`) has no upload limit.
	MaxUploadSize ByteSize `yaml:"maxUploadSize"`
	// MaxUncompressedSize caps what a restore reads from the zip once
	// uncompressed, all entries together (zip-bomb protection, for the HTTP
	// and the command line restore alike). It is never lower than
	// MaxUploadSize: covers are stored uncompressed, so a valid backup is at
	// least as large uncompressed as its zip.
	MaxUncompressedSize ByteSize `yaml:"maxUncompressedSize"`
}

// DefaultBackup is used for every field left at zero.
var DefaultBackup = BackupIE{
	MaxUploadSize:       4 << 30,
	MaxUncompressedSize: 16 << 30,
}

// WithDefaults returns b with every zero or negative field replaced by its
// DefaultBackup value, and MaxUncompressedSize raised to MaxUploadSize.
func (b BackupIE) WithDefaults() BackupIE {
	if b.MaxUploadSize <= 0 {
		b.MaxUploadSize = DefaultBackup.MaxUploadSize
	}
	if b.MaxUncompressedSize <= 0 {
		b.MaxUncompressedSize = DefaultBackup.MaxUncompressedSize
	}
	b.MaxUncompressedSize = max(b.MaxUncompressedSize, b.MaxUploadSize)
	return b
}

// ByteSize is a size in bytes. In YAML it is a plain number of bytes or a
// number with a binary unit: B, KiB, MiB, GiB or TiB (e.g. 4GiB, 512MiB).
type ByteSize int64

var byteUnits = []struct {
	suffix string
	shift  uint
}{
	{"TiB", 40}, {"GiB", 30}, {"MiB", 20}, {"KiB", 10}, {"B", 0},
}

// ParseByteSize parses "4GiB", "512 MiB", "1024" or "1024B".
func ParseByteSize(s string) (ByteSize, error) {
	t := strings.TrimSpace(s)
	shift := uint(0)
	for _, u := range byteUnits {
		if rest, ok := strings.CutSuffix(t, u.suffix); ok {
			t, shift = strings.TrimSpace(rest), u.shift
			break
		}
	}
	n, err := strconv.ParseInt(t, 10, 64)
	if err != nil || n < 0 {
		return 0, fmt.Errorf("invalid size %q (a number of bytes, or with B, KiB, MiB, GiB or TiB)", s)
	}
	if shift > 0 && n > (1<<62)>>shift {
		return 0, fmt.Errorf("size %q is too large", s)
	}
	return ByteSize(n << shift), nil
}

// UnmarshalYAML reads a number of bytes or a string with a unit.
func (b *ByteSize) UnmarshalYAML(unmarshal func(any) error) error {
	var n int64
	if err := unmarshal(&n); err == nil {
		if n < 0 {
			return fmt.Errorf("invalid size %d", n)
		}
		*b = ByteSize(n)
		return nil
	}
	var s string
	if err := unmarshal(&s); err != nil {
		return err
	}
	v, err := ParseByteSize(s)
	if err != nil {
		return err
	}
	*b = v
	return nil
}

// String formats b with the largest unit that divides it.
func (b ByteSize) String() string {
	for _, u := range byteUnits {
		if u.shift > 0 && b != 0 && int64(b)%(1<<u.shift) == 0 {
			return fmt.Sprintf("%d%s", int64(b)>>u.shift, u.suffix)
		}
	}
	return fmt.Sprintf("%dB", int64(b))
}
