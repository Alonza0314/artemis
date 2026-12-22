package processor

import (
	"archive/zip"
	"backend/internal/context"
	"backend/model"
	"bytes"
	"net/http"
	"strings"
	"testing"
	"time"
)

func exportedBackup(t *testing.T, p *Processor) []byte {
	t.Helper()
	var buf bytes.Buffer
	filename, counts, errDetail := p.ExportBackup(&buf)
	if errDetail != nil {
		t.Fatalf("export: %+v", errDetail)
	}
	data := buf.Bytes()
	if !strings.HasPrefix(filename, "artemis-backup-") || counts.Users != 1 || counts.AuthorProfiles != 0 ||
		counts.Novels != 0 || counts.Characters != 0 || counts.Outlines != 0 || counts.Notes != 0 {
		t.Fatalf("unexpected export: %s %+v", filename, counts)
	}
	return data
}

// withPadding re-zips data with an extra entry of n bytes.
func withPadding(t *testing.T, data []byte, n int) []byte {
	t.Helper()
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatal(err)
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, f := range zr.File {
		if err := zw.Copy(f); err != nil {
			t.Fatal(err)
		}
	}
	w, _ := zw.Create("padding.bin")
	_, _ = w.Write(bytes.Repeat([]byte{0}, n))
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

func TestBackupExportRestoreRoundTrip(t *testing.T) {
	p := newTestProcessor(t)
	data := exportedBackup(t, p)
	resp, errDetail := p.RestoreBackup(bytes.NewReader(data), int64(len(data)))
	if errDetail != nil {
		t.Fatalf("restore: %+v", errDetail)
	}
	if resp.Counts.Users != 1 || resp.Counts.AuthorProfiles != 0 || resp.Counts.Novels != 0 ||
		resp.Counts.Characters != 0 || resp.Counts.Outlines != 0 || resp.Counts.Notes != 0 || resp.CreatedAt.IsZero() {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestBackupZipBombLimits(t *testing.T) {
	p := newTestProcessor(t)
	data := exportedBackup(t, p)

	oldTotal := p.backupMaxUncompressed
	t.Cleanup(func() { p.backupMaxUncompressed = oldTotal })

	// an entry (even an unknown one) larger than the whole budget is
	// refused from its header
	p.backupMaxUncompressed = 1 << 10
	padded := withPadding(t, data, 2<<10)
	_, errDetail := p.RestoreBackup(bytes.NewReader(padded), int64(len(padded)))
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidBackup)
	if !strings.Contains(errDetail.Detail, "padding.bin") {
		t.Fatalf("unexpected detail: %s", errDetail.Detail)
	}

	// the known files together exceed the total read budget
	p.backupMaxUncompressed = 64
	_, errDetail = p.RestoreBackup(bytes.NewReader(data), int64(len(data)))
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidBackup)
	if !strings.Contains(errDetail.Detail, "too large") {
		t.Fatalf("unexpected detail: %s", errDetail.Detail)
	}
}

func TestSafeEntryName(t *testing.T) {
	for name, want := range map[string]bool{
		"manifest.json":   true,
		"data/users.json": true,
		"data/a..b.json":  true,
		"":                false,
		"../x":            false,
		"data/../../x":    false,
		`data\..\x`:       false,
		"/etc/passwd":     false,
		`\windows\x`:      false,
		"C:/windows/x":    false,
		"data/..":         false,
	} {
		if got := safeEntryName(name); got != want {
			t.Errorf("safeEntryName(%q) = %t, want %t", name, got, want)
		}
	}
}

func TestValidateBackupReadingPosition(t *testing.T) {
	users := []*context.UserRecord{{ID: "u"}}
	novels := []*context.NovelRecord{{ID: "n"}}
	at := time.Date(2026, 6, 1, 0, 0, 0, 0, time.UTC)
	check := func(r *context.ReadingProgressRecord) *model.ErrorDetail {
		return validateBackupReading([]*context.ReadingProgressRecord{r}, nil, users, novels)
	}
	// position only: no read times needed
	if e := check(&context.ReadingProgressRecord{UserID: "u", NovelID: "n", PositionChapterID: "c", PositionProgress: 0.5, PositionAt: at}); e != nil {
		t.Fatalf("position only refused: %v", e)
	}
	// an older backup: reads, no position
	if e := check(&context.ReadingProgressRecord{UserID: "u", NovelID: "n", FirstReadAt: at, LastReadAt: at, LastChapterID: "c",
		Chapters: map[string]context.ReadingChapterRecord{"c": {ReadAt: at, Words: 3}}}); e != nil {
		t.Fatalf("reads refused: %v", e)
	}
	for name, r := range map[string]*context.ReadingProgressRecord{
		"progress above 1": {UserID: "u", NovelID: "n", PositionChapterID: "c", PositionProgress: 1.5, PositionAt: at},
		"negative":         {UserID: "u", NovelID: "n", PositionChapterID: "c", PositionProgress: -0.1, PositionAt: at},
		"no time":          {UserID: "u", NovelID: "n", PositionChapterID: "c", PositionProgress: 0.1},
		"reads, no times": {UserID: "u", NovelID: "n", LastChapterID: "c",
			Chapters: map[string]context.ReadingChapterRecord{"c": {ReadAt: at}}},
	} {
		if e := check(r); e == nil || e.Code != model.ErrCodeInvalidBackup {
			t.Errorf("%s: %v", name, e)
		}
	}
}

func TestBackupKeepsGoogleSignIns(t *testing.T) {
	p := newTestProcessor(t)
	resp, errDetail := p.GoogleSignup(GoogleIdentity{Subject: "g-1", Email: "gina@example.com"}, &model.RequestGoogleSignup{Username: "gina"})
	if errDetail != nil {
		t.Fatal(errDetail.Detail)
	}
	var buf bytes.Buffer
	if _, _, errDetail := p.ExportBackup(&buf); errDetail != nil {
		t.Fatal(errDetail.Detail)
	}
	if _, errDetail := p.RestoreBackup(bytes.NewReader(buf.Bytes()), int64(buf.Len())); errDetail != nil {
		t.Fatalf("restore: %+v", errDetail)
	}
	// the password-less account and its link survive
	got, found, errDetail := p.GoogleSignIn(GoogleIdentity{Subject: "g-1"})
	if errDetail != nil || !found || got.User.ID != resp.User.ID || got.User.HasPassword {
		t.Fatalf("after restore: %+v %v %+v", got, found, errDetail)
	}
}

func TestValidateBackupUsersSignIns(t *testing.T) {
	linked := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	user := func(name string, ids ...context.IdentityRecord) *context.UserRecord {
		return &context.UserRecord{ID: "id-" + name, Username: name, AdminRole: model.AdminRoleManager, CreatedAt: linked, Identities: ids}
	}
	google := func(sub string) context.IdentityRecord {
		return context.IdentityRecord{Provider: context.IdentityProviderGoogle, Subject: sub, LinkedAt: linked}
	}
	if errDetail := validateBackupUsers([]*context.UserRecord{user("a", google("g-1"))}); errDetail != nil {
		t.Fatalf("a Google-only manager: %s", errDetail.Detail)
	}
	for name, users := range map[string][]*context.UserRecord{
		"no way to sign in":   {user("a")},
		"unknown provider":    {user("a", context.IdentityRecord{Provider: "other", Subject: "x", LinkedAt: linked})},
		"no subject":          {user("a", google(" "))},
		"no linkedAt":         {user("a", context.IdentityRecord{Provider: context.IdentityProviderGoogle, Subject: "x"})},
		"two Google":          {user("a", google("g-1"), google("g-2"))},
		"shared across users": {user("a", google("g-1")), user("b", google("g-1"))},
	} {
		if errDetail := validateBackupUsers(users); errDetail == nil || errDetail.Code != model.ErrCodeInvalidBackup {
			t.Errorf("%s: %+v", name, errDetail)
		}
	}
}
