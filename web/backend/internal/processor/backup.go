package processor

// Backups are a logical, database-independent export of all data (see
// context.Snapshot), so a backup taken from one database can be restored into
// another. The format is a zip:
//
//	manifest.json              {"format":"artemis-backup","version":1,"createdAt":"<RFC3339>","counts":{"users":N,"authorProfiles":M}}
//	data/users.json            JSON array of context.UserRecord as stored (password hashes included)
//	data/author_profiles.json  JSON array of context.AuthorProfileRecord as stored
//
// A new data type adds a file under data/ and a field to counts; bump
// backupVersion only for changes an older backend could not read.
//
// data/author_profiles.json and counts.authorProfiles were added within
// version 1: a backup without both restores with zero author profiles. When
// the file is present, counts.authorProfiles is required and must match.

import (
	"archive/zip"
	"backend/internal/context"
	"backend/model"
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const (
	backupFormat  = "artemis-backup"
	backupVersion = 1

	backupManifestFile = "manifest.json"
	backupUsersFile    = "data/users.json"

	backupAuthorProfilesFile = "data/author_profiles.json"
)

// zip-bomb limits for restores; variables so tests can lower them
var (
	maxBackupEntries          = 100
	maxBackupEntrySize uint64 = 200 << 20 // uncompressed, per entry
	maxBackupTotalSize int64  = 200 << 20 // uncompressed, everything read
)

type backupManifest struct {
	Format    string        `json:"format"`
	Version   int           `json:"version"`
	CreatedAt time.Time     `json:"createdAt"`
	Counts    *backupCounts `json:"counts"`
}

type backupCounts struct {
	Users *int `json:"users"`
	// nil in backups made before author profiles existed
	AuthorProfiles *int `json:"authorProfiles,omitempty"`
}

func errInvalidBackup(format string, args ...any) *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeInvalidBackup, fmt.Sprintf(format, args...))
}

// ExportBackup builds the backup zip of all data in memory. It returns the zip,
// its suggested filename and the record counts.
func (p *Processor) ExportBackup() ([]byte, string, *model.BackupCounts, *model.ErrorDetail) {
	snap, err := p.Snapshot()
	if err != nil {
		p.ProcLog.Errorf("Failed to read snapshot: %v", err)
		return nil, "", nil, errInternal("Failed to read data")
	}

	now := time.Now().UTC()
	users, profiles := len(snap.Users), len(snap.AuthorProfiles)
	manifest := backupManifest{
		Format:    backupFormat,
		Version:   backupVersion,
		CreatedAt: now.Truncate(time.Second),
		Counts:    &backupCounts{Users: &users, AuthorProfiles: &profiles},
	}

	data, err := buildBackupZip(&manifest, snap)
	if err != nil {
		p.ProcLog.Errorf("Failed to build backup: %v", err)
		return nil, "", nil, errInternal("Failed to build backup")
	}

	filename := fmt.Sprintf("artemis-backup-%s.zip", now.Format("20060102-150405"))
	return data, filename, &model.BackupCounts{Users: users, AuthorProfiles: profiles}, nil
}

func buildBackupZip(manifest *backupManifest, snap *context.Snapshot) ([]byte, error) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	files := []struct {
		name string
		v    any
	}{
		{backupManifestFile, manifest},
		{backupUsersFile, snap.Users},
		{backupAuthorProfilesFile, nonNilProfiles(snap.AuthorProfiles)},
	}
	for _, f := range files {
		data, err := json.MarshalIndent(f.v, "", "  ")
		if err != nil {
			return nil, fmt.Errorf("encode %s: %v", f.name, err)
		}
		w, err := zw.CreateHeader(&zip.FileHeader{
			Name:     f.name,
			Method:   zip.Deflate,
			Modified: manifest.CreatedAt,
		})
		if err != nil {
			return nil, fmt.Errorf("add %s: %v", f.name, err)
		}
		if _, err := w.Write(data); err != nil {
			return nil, fmt.Errorf("write %s: %v", f.name, err)
		}
	}
	if err := zw.Close(); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// RestoreBackup validates the backup zip in r (size bytes) completely and only
// then replaces all data with it, in one transaction. On any error nothing
// changes.
//
// The caller's own account may not be in the backup. It is gone afterwards and
// the caller's token answers 401 on the next request; that is by design (the
// account really does not exist any more).
func (p *Processor) RestoreBackup(r io.ReaderAt, size int64) (*model.RestoreResponse, *model.ErrorDetail) {
	manifest, snap, errDetail := readBackup(r, size)
	if errDetail != nil {
		return nil, errDetail
	}

	if err := p.Restore(snap); err != nil {
		switch {
		case errors.Is(err, context.ErrUsernameTaken), errors.Is(err, context.ErrDuplicateUserID):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains duplicate users: %v", err)
		case errors.Is(err, context.ErrPenNameTaken), errors.Is(err, context.ErrDuplicateAuthorProfile),
			errors.Is(err, context.ErrOrphanAuthorProfile):
			return nil, errInvalidBackup("Backup contains invalid author profiles: %v", err)
		}
		p.ProcLog.Errorf("Failed to restore backup: %v", err)
		return nil, errInternal("Failed to restore backup")
	}

	return &model.RestoreResponse{
		Message:   "Backup restored",
		CreatedAt: manifest.CreatedAt,
		Counts:    model.BackupCounts{Users: len(snap.Users), AuthorProfiles: len(snap.AuthorProfiles)},
	}, nil
}

// readBackup parses and validates a backup zip without touching any data.
func readBackup(r io.ReaderAt, size int64) (*backupManifest, *context.Snapshot, *model.ErrorDetail) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, nil, errInvalidBackup("Not a valid zip file")
	}
	if len(zr.File) > maxBackupEntries {
		return nil, nil, errInvalidBackup("Backup has too many entries (%d, at most %d)", len(zr.File), maxBackupEntries)
	}

	known := map[string]*zip.File{}
	for _, f := range zr.File {
		if !safeEntryName(f.Name) {
			return nil, nil, errInvalidBackup("Backup contains an unsafe path: %q", f.Name)
		}
		if f.UncompressedSize64 > maxBackupEntrySize {
			return nil, nil, errInvalidBackup("Backup entry %q is too large", f.Name)
		}
		switch f.Name {
		case backupManifestFile, backupUsersFile, backupAuthorProfilesFile:
			if known[f.Name] != nil {
				return nil, nil, errInvalidBackup("Backup contains %s more than once", f.Name)
			}
			known[f.Name] = f
		}
		// other files are ignored
	}

	budget := maxBackupTotalSize

	var manifest backupManifest
	if errDetail := readBackupJSON(known[backupManifestFile], backupManifestFile, &budget, &manifest); errDetail != nil {
		return nil, nil, errDetail
	}
	if manifest.Format != backupFormat {
		return nil, nil, errInvalidBackup("Not an Artemis backup (format %q)", manifest.Format)
	}
	if manifest.Version != backupVersion {
		return nil, nil, errInvalidBackup("Unsupported backup version %d (supported: %d)", manifest.Version, backupVersion)
	}
	if manifest.CreatedAt.IsZero() {
		return nil, nil, errInvalidBackup("manifest.json has no createdAt")
	}
	if manifest.Counts == nil || manifest.Counts.Users == nil {
		return nil, nil, errInvalidBackup("manifest.json has no counts.users")
	}

	var users []*context.UserRecord
	if errDetail := readBackupJSON(known[backupUsersFile], backupUsersFile, &budget, &users); errDetail != nil {
		return nil, nil, errDetail
	}
	if users == nil {
		return nil, nil, errInvalidBackup("%s must be a JSON array", backupUsersFile)
	}
	if *manifest.Counts.Users != len(users) {
		return nil, nil, errInvalidBackup("manifest.json counts %d users but %s has %d", *manifest.Counts.Users, backupUsersFile, len(users))
	}
	if errDetail := validateBackupUsers(users); errDetail != nil {
		return nil, nil, errDetail
	}

	profiles := []*context.AuthorProfileRecord{}
	if f := known[backupAuthorProfilesFile]; f != nil {
		if errDetail := readBackupJSON(f, backupAuthorProfilesFile, &budget, &profiles); errDetail != nil {
			return nil, nil, errDetail
		}
		if profiles == nil {
			return nil, nil, errInvalidBackup("%s must be a JSON array", backupAuthorProfilesFile)
		}
		if manifest.Counts.AuthorProfiles == nil {
			return nil, nil, errInvalidBackup("manifest.json has no counts.authorProfiles but the backup has %s", backupAuthorProfilesFile)
		}
	}
	// an older backup has neither the file nor the count: zero profiles
	if c := manifest.Counts.AuthorProfiles; c != nil && *c != len(profiles) {
		return nil, nil, errInvalidBackup("manifest.json counts %d author profiles but the backup has %d", *c, len(profiles))
	}
	if errDetail := validateBackupAuthorProfiles(profiles, users); errDetail != nil {
		return nil, nil, errDetail
	}

	return &manifest, &context.Snapshot{Users: users, AuthorProfiles: profiles}, nil
}

func nonNilProfiles(p []*context.AuthorProfileRecord) []*context.AuthorProfileRecord {
	if p == nil {
		return []*context.AuthorProfileRecord{}
	}
	return p
}

// validateBackupAuthorProfiles checks every profile with the rules of the PUT
// (normalizeAuthorProfile) and stores the normalized values back, plus: the
// user exists in the backup, one profile per user, pen names unique
// case-insensitively, timestamps set.
func validateBackupAuthorProfiles(profiles []*context.AuthorProfileRecord, users []*context.UserRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	seen := make(map[string]struct{}, len(profiles))
	penNames := make(map[string]string, len(profiles))
	for i, p := range profiles {
		if p == nil {
			return errInvalidBackup("Author profile %d is null", i)
		}
		if _, ok := userIDs[p.UserID]; !ok {
			return errInvalidBackup("Author profile %d belongs to user %q, who is not in the backup", i, p.UserID)
		}
		if _, dup := seen[p.UserID]; dup {
			return errInvalidBackup("User %s has more than one author profile", p.UserID)
		}
		seen[p.UserID] = struct{}{}
		if p.CreatedAt.IsZero() || p.UpdatedAt.IsZero() {
			return errInvalidBackup("Author profile of user %s has no createdAt or updatedAt", p.UserID)
		}

		norm, fieldErr := normalizeAuthorProfile(&model.RequestAuthorProfile{
			PenName:      p.PenName,
			Bio:          p.Bio,
			Genres:       p.Genres,
			Announcement: p.Announcement,
			ContactEmail: p.ContactEmail,
			Links:        p.Links,
		})
		if fieldErr != nil {
			return errInvalidBackup("Author profile of user %s is invalid: %s", p.UserID, fieldErr)
		}
		p.PenName, p.Bio, p.Genres = norm.PenName, norm.Bio, norm.Genres
		p.Announcement, p.ContactEmail, p.Links = norm.Announcement, norm.ContactEmail, norm.Links

		key := strings.ToLower(p.PenName)
		if other, dup := penNames[key]; dup {
			return errInvalidBackup("Duplicate pen name %q and %q (pen names are case-insensitive)", other, p.PenName)
		}
		penNames[key] = p.PenName
	}
	return nil
}

// safeEntryName rejects absolute paths and paths with a ".." segment.
func safeEntryName(name string) bool {
	n := strings.ReplaceAll(name, `\`, "/")
	if n == "" || strings.HasPrefix(n, "/") || (len(n) >= 2 && n[1] == ':') {
		return false
	}
	for seg := range strings.SplitSeq(n, "/") {
		if seg == ".." {
			return false
		}
	}
	return true
}

// readBackupJSON decodes one zip entry, reading at most *budget bytes (the
// header sizes are not trusted) and charging what it read to *budget.
func readBackupJSON(f *zip.File, name string, budget *int64, v any) *model.ErrorDetail {
	if f == nil {
		return errInvalidBackup("Backup has no %s", name)
	}
	rc, err := f.Open()
	if err != nil {
		return errInvalidBackup("Cannot open %s in the backup", name)
	}
	defer func() { _ = rc.Close() }()

	data, err := io.ReadAll(io.LimitReader(rc, *budget+1))
	if err != nil {
		return errInvalidBackup("Cannot read %s in the backup", name)
	}
	if int64(len(data)) > *budget {
		return errInvalidBackup("Backup is too large when uncompressed")
	}
	*budget -= int64(len(data))

	if err := json.Unmarshal(data, v); err != nil {
		return errInvalidBackup("%s is not valid JSON: %v", name, err)
	}
	return nil
}

func validateBackupUsers(users []*context.UserRecord) *model.ErrorDetail {
	ids := make(map[string]struct{}, len(users))
	names := make(map[string]string, len(users))
	enabledManager := false
	for i, u := range users {
		if u == nil {
			return errInvalidBackup("User %d is null", i)
		}
		switch {
		case strings.TrimSpace(u.ID) == "":
			return errInvalidBackup("User %d has no id", i)
		case strings.TrimSpace(u.Username) == "":
			return errInvalidBackup("User %s has no username", u.ID)
		case u.PasswordHash == "":
			return errInvalidBackup("User %q has no passwordHash", u.Username)
		case !u.AdminRole.Valid():
			return errInvalidBackup("User %q has an invalid adminRole %q", u.Username, u.AdminRole)
		case u.CreatedAt.IsZero():
			return errInvalidBackup("User %q has no createdAt", u.Username)
		}
		if _, dup := ids[u.ID]; dup {
			return errInvalidBackup("Duplicate user id %s", u.ID)
		}
		ids[u.ID] = struct{}{}
		key := strings.ToLower(u.Username)
		if other, dup := names[key]; dup {
			return errInvalidBackup("Duplicate username %q and %q (usernames are case-insensitive)", other, u.Username)
		}
		names[key] = u.Username
		if u.IsEnabledManager() {
			enabledManager = true
		}
	}
	if !enabledManager {
		return errInvalidBackup("Backup has no enabled manager; restoring it would lock everyone out")
	}
	return nil
}
