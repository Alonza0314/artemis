package processor

// Backups are a logical, database-independent export of all data (see
// context.Snapshot), so a backup taken from one database can be restored into
// another. The format is a zip:
//
//	manifest.json              {"format":"artemis-backup","version":1,"createdAt":"<RFC3339>",
//	                            "counts":{"users":N,"authorProfiles":M,"novels":A,"characters":B,"outlines":C,"notes":D,
//	                                      "aiTokens":E,"revisions":F,"aiPending":G,
//	                                      "covers":H,"volumes":I,"chapters":J,"submissions":K,
//	                                      "readingProgress":L,"activity":M,"levelCredits":O,
//	                                      "shelfGroups":P,"shelfEntries":Q,"comments":T,"ratings":U,
//	                                      "analyticsDays":R,"analyticsMemberDays":S}}
//	data/users.json            JSON array of context.UserRecord as stored (password hashes and tokenVersion included; a missing tokenVersion reads as 0)
//	data/author_profiles.json  JSON array of context.AuthorProfileRecord as stored
//	data/novels.json           JSON array of context.NovelRecord as stored
//	data/characters.json       JSON array of context.CharacterRecord as stored
//	data/outlines.json         JSON array of context.OutlineRecord as stored
//	data/notes.json            JSON array of context.NoteRecord as stored
//	data/ai_tokens.json        JSON array of context.ApiTokenRecord as stored (secret hashes included)
//	data/revisions.json        JSON array of context.RevisionRecord as stored
//	data/ai_pending.json       JSON array of context.AIPendingRecord (AI marks)
//	data/covers.json           JSON array of cover metadata {"novelId","contentType","updatedAt"}
//	covers/<novelId>           the cover image of that novel, raw bytes as uploaded
//	data/volumes.json          JSON array of context.VolumeRecord as stored
//	data/chapters.json         JSON array of context.ChapterRecord as stored (content, review and published copy included)
//	data/submissions.json      JSON array of context.SubmissionRecord as stored (review submissions)
//	data/reading.json          JSON array of context.ReadingProgressRecord (one per member and novel)
//	data/activity.json         JSON array of context.DailyActivityRecord (one per member and day)
//	data/levels.json           JSON array of context.LevelCreditRecord (one per member, track and source; totals are recomputed)
//	data/shelf.json            {"groups":[context.ShelfGroupRecord...],"entries":[context.ShelfEntryRecord...]} (bookshelves)
//	data/comments.json         JSON array of context.CommentRecord (comments on novels and chapters, replies included)
//	data/ratings.json          JSON array of context.RatingRecord (star ratings, one per member and novel)
//	data/analytics_days.json   JSON array of context.AnalyticsDayRecord (platform analytics, one per day)
//	data/analytics_members.json JSON array of context.AnalyticsMemberDayRecord (one per day and active member)
//
// A new data type adds a file under data/ and a field to counts; bump
// backupVersion only for changes an older backend could not read.
//
// The optional files (author profiles, novels, characters, outlines, notes, AI
// tokens, revisions, AI marks, covers, volumes, chapters, submissions, reading
// progress, daily activity, level credits, bookshelves, comments, ratings, platform analytics) were
// added within version 1, each with its count: a backup without both the file
// and the count restores with zero records of that type. When the file is
// present its count is required and must match; a count without the file
// must be 0 (data/shelf.json has two counts, shelfGroups and shelfEntries,
// which follow this rule together). Every cover listed in data/covers.json needs its covers/<novelId>
// entry; an image entry without metadata is ignored.

import (
	"archive/zip"
	"backend/internal/context"
	"backend/model"
	"bytes"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"reflect"
	"strings"
	"time"
)

const (
	backupFormat  = "artemis-backup"
	backupVersion = 1

	backupManifestFile = "manifest.json"
	backupUsersFile    = "data/users.json"

	backupAuthorProfilesFile   = "data/author_profiles.json"
	backupNovelsFile           = "data/novels.json"
	backupCharactersFile       = "data/characters.json"
	backupOutlinesFile         = "data/outlines.json"
	backupNotesFile            = "data/notes.json"
	backupAiTokensFile         = "data/ai_tokens.json"
	backupRevisionsFile        = "data/revisions.json"
	backupAiPendingFile        = "data/ai_pending.json"
	backupCoversFile           = "data/covers.json"
	backupVolumesFile          = "data/volumes.json"
	backupChaptersFile         = "data/chapters.json"
	backupSubmissionsFile      = "data/submissions.json"
	backupReadingFile          = "data/reading.json"
	backupActivityFile         = "data/activity.json"
	backupLevelsFile           = "data/levels.json"
	backupShelfFile            = "data/shelf.json"
	backupCommentsFile         = "data/comments.json"
	backupRatingsFile          = "data/ratings.json"
	backupAnalyticsDaysFile    = "data/analytics_days.json"
	backupAnalyticsMembersFile = "data/analytics_members.json"
	backupCoverEntryPrefix     = "covers/"
)

// MaxBackupEntries is the most zip entries a restore accepts: the data files
// plus one cover per novel. A variable so tests can lower it. The
// uncompressed budget comes from config (backend.backup.maxUncompressedSize,
// see Processor.backupMaxUncompressed); one entry may use all of it, except a
// cover image, which is at most MaxCoverBytes.
var MaxBackupEntries = 200000

type backupManifest struct {
	Format    string        `json:"format"`
	Version   int           `json:"version"`
	CreatedAt time.Time     `json:"createdAt"`
	Counts    *backupCounts `json:"counts"`
}

type backupCounts struct {
	Users *int `json:"users"`
	// each nil in backups made before that data type existed
	AuthorProfiles *int `json:"authorProfiles,omitempty"`
	Novels         *int `json:"novels,omitempty"`
	Characters     *int `json:"characters,omitempty"`
	Outlines       *int `json:"outlines,omitempty"`
	Notes          *int `json:"notes,omitempty"`
	AiTokens       *int `json:"aiTokens,omitempty"`
	Revisions      *int `json:"revisions,omitempty"`
	AiPending      *int `json:"aiPending,omitempty"`
	Covers         *int `json:"covers,omitempty"`
	Volumes        *int `json:"volumes,omitempty"`
	Chapters       *int `json:"chapters,omitempty"`
	Submissions    *int `json:"submissions,omitempty"`

	ReadingProgress *int `json:"readingProgress,omitempty"`
	Activity        *int `json:"activity,omitempty"`
	LevelCredits    *int `json:"levelCredits,omitempty"`
	ShelfGroups     *int `json:"shelfGroups,omitempty"`
	ShelfEntries    *int `json:"shelfEntries,omitempty"`
	Comments        *int `json:"comments,omitempty"`
	Ratings         *int `json:"ratings,omitempty"`

	AnalyticsDays       *int `json:"analyticsDays,omitempty"`
	AnalyticsMemberDays *int `json:"analyticsMemberDays,omitempty"`
}

// backupShelf is data/shelf.json.
type backupShelf struct {
	Groups  []*context.ShelfGroupRecord `json:"groups"`
	Entries []*context.ShelfEntryRecord `json:"entries"`
}

func snapshotCounts(snap *context.Snapshot) model.BackupCounts {
	return model.BackupCounts{
		Users:          len(snap.Users),
		AuthorProfiles: len(snap.AuthorProfiles),
		Novels:         len(snap.Novels),
		Characters:     len(snap.Characters),
		Outlines:       len(snap.Outlines),
		Notes:          len(snap.Notes),
		AiTokens:       len(snap.ApiTokens),
		Revisions:      len(snap.Revisions),
		AiPending:      len(snap.AIPending),
		Covers:         len(snap.Covers),
		Volumes:        len(snap.Volumes),
		Chapters:       len(snap.Chapters),
		Submissions:    len(snap.Submissions),

		ReadingProgress: len(snap.ReadingProgress),
		Activity:        len(snap.Activity),
		LevelCredits:    len(snap.LevelCredits),
		ShelfGroups:     len(snap.ShelfGroups),
		ShelfEntries:    len(snap.ShelfEntries),
		Comments:        len(snap.Comments),
		Ratings:         len(snap.Ratings),

		AnalyticsDays:       len(snap.AnalyticsDays),
		AnalyticsMemberDays: len(snap.AnalyticsMemberDays),
	}
}

func errInvalidBackup(format string, args ...any) *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeInvalidBackup, fmt.Sprintf(format, args...))
}

// ExportBackup writes the backup zip of all data to w and returns its
// suggested filename and the record counts. Everything comes from one read
// transaction (ViewSnapshot), so the backup is consistent, and the cover
// images are copied one at a time, never all in memory. On error w holds a
// partial zip: write to a temporary file, not straight to a client.
func (p *Processor) ExportBackup(w io.Writer) (string, *model.BackupCounts, *model.ErrorDetail) {
	// today's analytics counted so far go into the backup too
	p.flushAnalytics(time.Now())
	now := time.Now().UTC()
	var counts model.BackupCounts
	var writeErr error
	err := p.ViewSnapshot(func(snap *context.Snapshot) error {
		counts = snapshotCounts(snap)
		manifest := backupManifest{
			Format:    backupFormat,
			Version:   backupVersion,
			CreatedAt: now.Truncate(time.Second),
			Counts: &backupCounts{
				Users:          &counts.Users,
				AuthorProfiles: &counts.AuthorProfiles,
				Novels:         &counts.Novels,
				Characters:     &counts.Characters,
				Outlines:       &counts.Outlines,
				Notes:          &counts.Notes,
				AiTokens:       &counts.AiTokens,
				Revisions:      &counts.Revisions,
				AiPending:      &counts.AiPending,
				Covers:         &counts.Covers,
				Volumes:        &counts.Volumes,
				Chapters:       &counts.Chapters,
				Submissions:    &counts.Submissions,

				ReadingProgress: &counts.ReadingProgress,
				Activity:        &counts.Activity,
				LevelCredits:    &counts.LevelCredits,
				ShelfGroups:     &counts.ShelfGroups,
				ShelfEntries:    &counts.ShelfEntries,
				Comments:        &counts.Comments,
				Ratings:         &counts.Ratings,

				AnalyticsDays:       &counts.AnalyticsDays,
				AnalyticsMemberDays: &counts.AnalyticsMemberDays,
			},
		}
		writeErr = writeBackupZip(w, &manifest, snap)
		return writeErr
	})
	if writeErr != nil {
		p.ProcLog.Errorf("Failed to build backup: %v", writeErr)
		return "", nil, errInternal("Failed to build backup")
	}
	if err != nil {
		p.ProcLog.Errorf("Failed to read snapshot: %v", err)
		return "", nil, errInternal("Failed to read data")
	}

	filename := fmt.Sprintf("artemis-backup-%s.zip", now.Format("20060102-150405"))
	return filename, &counts, nil
}

// writeBackupZip writes the backup of snap to w. The JSON arrays are encoded
// one record at a time (the same bytes as json.MarshalIndent of the whole
// array) and the cover images come from snap.CoverData when set (else from
// each CoverRecord.Data), one at a time.
func writeBackupZip(w io.Writer, manifest *backupManifest, snap *context.Snapshot) error {
	zw := zip.NewWriter(w)
	files := []struct {
		name string
		v    any
	}{
		{backupManifestFile, manifest},
		{backupUsersFile, snap.Users},
		{backupAuthorProfilesFile, nonNilSlice(snap.AuthorProfiles)},
		{backupNovelsFile, nonNilSlice(snap.Novels)},
		{backupCharactersFile, nonNilSlice(snap.Characters)},
		{backupOutlinesFile, nonNilSlice(snap.Outlines)},
		{backupNotesFile, nonNilSlice(snap.Notes)},
		{backupAiTokensFile, nonNilSlice(snap.ApiTokens)},
		{backupRevisionsFile, nonNilSlice(snap.Revisions)},
		{backupAiPendingFile, nonNilSlice(snap.AIPending)},
		{backupCoversFile, nonNilSlice(snap.Covers)},
		{backupVolumesFile, nonNilSlice(snap.Volumes)},
		{backupChaptersFile, nonNilSlice(snap.Chapters)},
		{backupSubmissionsFile, nonNilSlice(snap.Submissions)},
		{backupReadingFile, nonNilSlice(snap.ReadingProgress)},
		{backupActivityFile, nonNilSlice(snap.Activity)},
		{backupLevelsFile, nonNilSlice(snap.LevelCredits)},
		{backupShelfFile, backupShelf{Groups: nonNilSlice(snap.ShelfGroups), Entries: nonNilSlice(snap.ShelfEntries)}},
		{backupCommentsFile, nonNilSlice(snap.Comments)},
		{backupRatingsFile, nonNilSlice(snap.Ratings)},
		{backupAnalyticsDaysFile, nonNilSlice(snap.AnalyticsDays)},
		{backupAnalyticsMembersFile, nonNilSlice(snap.AnalyticsMemberDays)},
	}
	for _, f := range files {
		fw, err := zw.CreateHeader(&zip.FileHeader{
			Name:     f.name,
			Method:   zip.Deflate,
			Modified: manifest.CreatedAt,
		})
		if err != nil {
			return fmt.Errorf("add %s: %v", f.name, err)
		}
		if err := writeIndentedJSON(fw, f.v); err != nil {
			return fmt.Errorf("write %s: %v", f.name, err)
		}
	}
	for _, c := range snap.Covers {
		data := c.Data
		if snap.CoverData != nil {
			var err error
			if data, err = snap.CoverData(c.NovelID); err != nil {
				return fmt.Errorf("read cover %s: %v", c.NovelID, err)
			}
		}
		// images are compressed already
		fw, err := zw.CreateHeader(&zip.FileHeader{
			Name:     backupCoverEntryPrefix + c.NovelID,
			Method:   zip.Store,
			Modified: manifest.CreatedAt,
		})
		if err != nil {
			return fmt.Errorf("add cover %s: %v", c.NovelID, err)
		}
		if _, err := fw.Write(data); err != nil {
			return fmt.Errorf("write cover %s: %v", c.NovelID, err)
		}
	}
	return zw.Close()
}

// writeIndentedJSON writes json.MarshalIndent(v, "", "  ") to w, but a
// slice, and the arrays of a backupShelf, one element at a time, so a large
// file (revisions, chapters) is never encoded in memory as a whole.
func writeIndentedJSON(w io.Writer, v any) error {
	switch t := v.(type) {
	case backupShelf:
		if _, err := io.WriteString(w, "{\n  \"groups\": "); err != nil {
			return err
		}
		if err := writeIndentedArray(w, reflect.ValueOf(t.Groups), "  "); err != nil {
			return err
		}
		if _, err := io.WriteString(w, ",\n  \"entries\": "); err != nil {
			return err
		}
		if err := writeIndentedArray(w, reflect.ValueOf(t.Entries), "  "); err != nil {
			return err
		}
		_, err := io.WriteString(w, "\n}")
		return err
	}
	if rv := reflect.ValueOf(v); rv.Kind() == reflect.Slice {
		return writeIndentedArray(w, rv, "")
	}
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return err
	}
	_, err = w.Write(data)
	return err
}

// writeIndentedArray writes the slice rv like json.MarshalIndent(rv, prefix,
// "  ") would (minus the prefix of the first line).
func writeIndentedArray(w io.Writer, rv reflect.Value, prefix string) error {
	if rv.IsNil() {
		_, err := io.WriteString(w, "null")
		return err
	}
	if rv.Len() == 0 {
		_, err := io.WriteString(w, "[]")
		return err
	}
	inner := prefix + "  "
	for i := range rv.Len() {
		sep := ",\n" + inner
		if i == 0 {
			sep = "[\n" + inner
		}
		if _, err := io.WriteString(w, sep); err != nil {
			return err
		}
		data, err := json.MarshalIndent(rv.Index(i).Interface(), inner, "  ")
		if err != nil {
			return err
		}
		if _, err := w.Write(data); err != nil {
			return err
		}
	}
	_, err := io.WriteString(w, "\n"+prefix+"]")
	return err
}

// RestoreBackup validates the backup zip in r (size bytes) completely and only
// then replaces all data with it, in one transaction. On any error nothing
// changes.
//
// The caller's own account may not be in the backup. It is gone afterwards and
// the caller's token answers 401 on the next request; that is by design (the
// account really does not exist any more).
//
// The cover images are checked one at a time and read from r again while
// they are written, so they are never all in memory.
func (p *Processor) RestoreBackup(r io.ReaderAt, size int64) (*model.RestoreResponse, *model.ErrorDetail) {
	manifest, snap, errDetail := readBackup(r, size, p.backupMaxUncompressed)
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
		case errors.Is(err, context.ErrDuplicateNovel), errors.Is(err, context.ErrDuplicateCharacter),
			errors.Is(err, context.ErrDuplicateOutline), errors.Is(err, context.ErrOrphanNovel),
			errors.Is(err, context.ErrOrphanCharacter), errors.Is(err, context.ErrOrphanOutline),
			errors.Is(err, context.ErrInvalidOutlineRef), errors.Is(err, context.ErrOrphanNote),
			errors.Is(err, context.ErrDuplicateNote), errors.Is(err, context.ErrOrphanSubmission),
			errors.Is(err, context.ErrDuplicateSubmission):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid novel data: %v", err)
		case errors.Is(err, context.ErrOrphanApiToken), errors.Is(err, context.ErrDuplicateApiToken),
			errors.Is(err, context.ErrApiTokenHashTaken), errors.Is(err, context.ErrOrphanRevision),
			errors.Is(err, context.ErrDuplicateRevision), errors.Is(err, context.ErrOrphanAIPending),
			errors.Is(err, context.ErrDuplicateAIPending):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid AI data: %v", err)
		case errors.Is(err, context.ErrOrphanReadingProgress), errors.Is(err, context.ErrDuplicateReadingProgress),
			errors.Is(err, context.ErrOrphanActivity), errors.Is(err, context.ErrDuplicateActivity):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid reading statistics: %v", err)
		case errors.Is(err, context.ErrOrphanLevelCredit), errors.Is(err, context.ErrDuplicateLevelCredit),
			errors.Is(err, context.ErrInvalidLevelTrack):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid level credits: %v", err)
		case errors.Is(err, context.ErrOrphanShelfGroup), errors.Is(err, context.ErrDuplicateShelfGroup),
			errors.Is(err, context.ErrOrphanShelfEntry), errors.Is(err, context.ErrDuplicateShelfEntry):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid bookshelves: %v", err)
		case errors.Is(err, context.ErrOrphanComment), errors.Is(err, context.ErrDuplicateComment),
			errors.Is(err, context.ErrInvalidCommentReply):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid comments: %v", err)
		case errors.Is(err, context.ErrOrphanRating), errors.Is(err, context.ErrDuplicateRating),
			errors.Is(err, context.ErrInvalidRating):
			// readBackup checks these already; kept as a safety net
			return nil, errInvalidBackup("Backup contains invalid ratings: %v", err)
		case errors.Is(err, context.ErrInvalidAnalyticsDay), errors.Is(err, context.ErrDuplicateAnalyticsDay),
			errors.Is(err, context.ErrOrphanAnalyticsMemberDay), errors.Is(err, context.ErrDuplicateAnalyticsMemberDay):
			return nil, errInvalidBackup("Backup contains invalid platform analytics: %v", err)
		}
		p.ProcLog.Errorf("Failed to restore backup: %v", err)
		return nil, errInternal("Failed to restore backup")
	}

	// a backup made before levels existed has no credits: build them from
	// the restored data (raising keeps the maximum, so restored credits stay)
	if n, err := p.BackfillLevels(); err != nil {
		p.ProcLog.Warnf("Failed to backfill level credits after the restore: %v", err)
	} else if n > 0 {
		p.ProcLog.Infof("Backfilled %d level credits after the restore", n)
	}
	// the day in progress is read again from the restored data
	p.reloadAnalytics()

	return &model.RestoreResponse{
		Message:   "Backup restored",
		CreatedAt: manifest.CreatedAt,
		Counts:    snapshotCounts(snap),
	}, nil
}

// readBackup parses and validates a backup zip without touching any data,
// reading at most maxUncompressed bytes from it once uncompressed. The
// returned snapshot's covers come without Data: its CoverData reads each
// image from the zip again (and checks it again).
func readBackup(r io.ReaderAt, size int64, maxUncompressed int64) (*backupManifest, *context.Snapshot, *model.ErrorDetail) {
	zr, err := zip.NewReader(r, size)
	if err != nil {
		return nil, nil, errInvalidBackup("Not a valid zip file")
	}
	if len(zr.File) > MaxBackupEntries {
		return nil, nil, errInvalidBackup("Backup has too many entries (%d, at most %d)", len(zr.File), MaxBackupEntries)
	}

	known := map[string]*zip.File{}
	coverEntries := map[string]*zip.File{}
	for _, f := range zr.File {
		if !safeEntryName(f.Name) {
			return nil, nil, errInvalidBackup("Backup contains an unsafe path: %q", f.Name)
		}
		// the zip reader fails when an entry is longer than its header says
		if f.UncompressedSize64 > uint64(maxUncompressed) {
			return nil, nil, errInvalidBackup("Backup entry %q is too large", f.Name)
		}
		switch f.Name {
		case backupManifestFile, backupUsersFile, backupAuthorProfilesFile,
			backupNovelsFile, backupCharactersFile, backupOutlinesFile, backupNotesFile,
			backupAiTokensFile, backupRevisionsFile, backupAiPendingFile,
			backupCoversFile, backupVolumesFile, backupChaptersFile, backupSubmissionsFile,
			backupReadingFile, backupActivityFile, backupLevelsFile, backupShelfFile, backupCommentsFile, backupRatingsFile,
			backupAnalyticsDaysFile, backupAnalyticsMembersFile:
			if known[f.Name] != nil {
				return nil, nil, errInvalidBackup("Backup contains %s more than once", f.Name)
			}
			known[f.Name] = f
		default:
			if id, ok := strings.CutPrefix(f.Name, backupCoverEntryPrefix); ok && id != "" {
				if coverEntries[id] != nil {
					return nil, nil, errInvalidBackup("Backup contains %s more than once", f.Name)
				}
				coverEntries[id] = f
			}
		}
		// other files are ignored
	}

	budget := maxUncompressed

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
	if errDetail := readOptionalBackupFile(known, backupAuthorProfilesFile, "authorProfiles", manifest.Counts.AuthorProfiles, &budget, &profiles); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupAuthorProfiles(profiles, users); errDetail != nil {
		return nil, nil, errDetail
	}

	novels := []*context.NovelRecord{}
	if errDetail := readOptionalBackupFile(known, backupNovelsFile, "novels", manifest.Counts.Novels, &budget, &novels); errDetail != nil {
		return nil, nil, errDetail
	}
	characters := []*context.CharacterRecord{}
	if errDetail := readOptionalBackupFile(known, backupCharactersFile, "characters", manifest.Counts.Characters, &budget, &characters); errDetail != nil {
		return nil, nil, errDetail
	}
	outlines := []*context.OutlineRecord{}
	if errDetail := readOptionalBackupFile(known, backupOutlinesFile, "outlines", manifest.Counts.Outlines, &budget, &outlines); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupNovels(novels, characters, outlines, users); errDetail != nil {
		return nil, nil, errDetail
	}
	notes := []*context.NoteRecord{}
	if errDetail := readOptionalBackupFile(known, backupNotesFile, "notes", manifest.Counts.Notes, &budget, &notes); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupNotes(notes, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	tokens := []*context.ApiTokenRecord{}
	if errDetail := readOptionalBackupFile(known, backupAiTokensFile, "aiTokens", manifest.Counts.AiTokens, &budget, &tokens); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupAiTokens(tokens, users); errDetail != nil {
		return nil, nil, errDetail
	}
	revisions := []*context.RevisionRecord{}
	if errDetail := readOptionalBackupFile(known, backupRevisionsFile, "revisions", manifest.Counts.Revisions, &budget, &revisions); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupRevisions(revisions, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	marks := []*context.AIPendingRecord{}
	if errDetail := readOptionalBackupFile(known, backupAiPendingFile, "aiPending", manifest.Counts.AiPending, &budget, &marks); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupAiPending(marks, novels); errDetail != nil {
		return nil, nil, errDetail
	}

	covers := []*context.CoverRecord{}
	if errDetail := readOptionalBackupFile(known, backupCoversFile, "covers", manifest.Counts.Covers, &budget, &covers); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := readBackupCovers(covers, coverEntries, novels, &budget); errDetail != nil {
		return nil, nil, errDetail
	}
	volumes := []*context.VolumeRecord{}
	if errDetail := readOptionalBackupFile(known, backupVolumesFile, "volumes", manifest.Counts.Volumes, &budget, &volumes); errDetail != nil {
		return nil, nil, errDetail
	}
	chapters := []*context.ChapterRecord{}
	if errDetail := readOptionalBackupFile(known, backupChaptersFile, "chapters", manifest.Counts.Chapters, &budget, &chapters); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupManuscript(volumes, chapters, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	submissions := []*context.SubmissionRecord{}
	if errDetail := readOptionalBackupFile(known, backupSubmissionsFile, "submissions", manifest.Counts.Submissions, &budget, &submissions); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupSubmissions(submissions, chapters, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	reading := []*context.ReadingProgressRecord{}
	if errDetail := readOptionalBackupFile(known, backupReadingFile, "readingProgress", manifest.Counts.ReadingProgress, &budget, &reading); errDetail != nil {
		return nil, nil, errDetail
	}
	activity := []*context.DailyActivityRecord{}
	if errDetail := readOptionalBackupFile(known, backupActivityFile, "activity", manifest.Counts.Activity, &budget, &activity); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupReading(reading, activity, users, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	credits := []*context.LevelCreditRecord{}
	if errDetail := readOptionalBackupFile(known, backupLevelsFile, "levelCredits", manifest.Counts.LevelCredits, &budget, &credits); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupLevels(credits, users); errDetail != nil {
		return nil, nil, errDetail
	}
	shelf, errDetail := readBackupShelf(known, manifest.Counts, &budget)
	if errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupShelf(shelf, users, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	comments := []*context.CommentRecord{}
	if errDetail := readOptionalBackupFile(known, backupCommentsFile, "comments", manifest.Counts.Comments, &budget, &comments); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupComments(comments, users, novels, chapters); errDetail != nil {
		return nil, nil, errDetail
	}
	ratings := []*context.RatingRecord{}
	if errDetail := readOptionalBackupFile(known, backupRatingsFile, "ratings", manifest.Counts.Ratings, &budget, &ratings); errDetail != nil {
		return nil, nil, errDetail
	}
	if errDetail := validateBackupRatings(ratings, users, novels); errDetail != nil {
		return nil, nil, errDetail
	}
	// the platform analytics are checked by Restore
	analyticsDays := []*context.AnalyticsDayRecord{}
	if errDetail := readOptionalBackupFile(known, backupAnalyticsDaysFile, "analyticsDays", manifest.Counts.AnalyticsDays, &budget, &analyticsDays); errDetail != nil {
		return nil, nil, errDetail
	}
	analyticsMembers := []*context.AnalyticsMemberDayRecord{}
	if errDetail := readOptionalBackupFile(known, backupAnalyticsMembersFile, "analyticsMemberDays", manifest.Counts.AnalyticsMemberDays, &budget, &analyticsMembers); errDetail != nil {
		return nil, nil, errDetail
	}

	return &manifest, &context.Snapshot{
		Users:          users,
		AuthorProfiles: profiles,
		Novels:         novels,
		Characters:     characters,
		Outlines:       outlines,
		Notes:          notes,
		ApiTokens:      tokens,
		Revisions:      revisions,
		AIPending:      marks,
		Covers:         covers,
		Volumes:        volumes,
		Chapters:       chapters,
		Submissions:    submissions,

		ReadingProgress: reading,
		Activity:        activity,
		LevelCredits:    credits,
		ShelfGroups:     shelf.Groups,
		ShelfEntries:    shelf.Entries,
		Comments:        comments,
		Ratings:         ratings,

		AnalyticsDays:       analyticsDays,
		AnalyticsMemberDays: analyticsMembers,

		CoverData: backupCoverData(covers, coverEntries),
	}, nil
}

// backupCoverData reads the image of a cover of covers (checked by
// readBackupCovers) from its zip entry again, and checks it again: the same
// size limit and the same detected content type.
func backupCoverData(covers []*context.CoverRecord, entries map[string]*zip.File) func(string) ([]byte, error) {
	types := make(map[string]string, len(covers))
	for _, c := range covers {
		types[c.NovelID] = c.ContentType
	}
	return func(novelID string) ([]byte, error) {
		f, want := entries[novelID], types[novelID]
		if f == nil || want == "" {
			return nil, fmt.Errorf("no cover of novel %s in the backup", novelID)
		}
		budget := int64(MaxCoverBytes)
		data, errDetail := readBackupEntry(f, &budget, MaxCoverBytes)
		if errDetail != nil {
			return nil, errors.New(errDetail.Detail)
		}
		if contentType, reason, _ := detectCover(data); reason != "" || contentType != want {
			return nil, fmt.Errorf("the cover of novel %s changed since it was checked", novelID)
		}
		return data, nil
	}
}

// readBackupShelf reads data/shelf.json when present: an object with the
// arrays groups and entries, whose lengths must match counts.shelfGroups and
// counts.shelfEntries (both required with the file). Without the file both
// counts must be missing or 0, and the shelves are empty.
func readBackupShelf(known map[string]*zip.File, counts *backupCounts, budget *int64) (*backupShelf, *model.ErrorDetail) {
	shelf := &backupShelf{Groups: []*context.ShelfGroupRecord{}, Entries: []*context.ShelfEntryRecord{}}
	if f := known[backupShelfFile]; f != nil {
		var raw backupShelf
		if errDetail := readBackupJSON(f, backupShelfFile, budget, &raw); errDetail != nil {
			return nil, errDetail
		}
		if raw.Groups == nil || raw.Entries == nil {
			return nil, errInvalidBackup("%s must be an object with the arrays groups and entries", backupShelfFile)
		}
		if counts.ShelfGroups == nil || counts.ShelfEntries == nil {
			return nil, errInvalidBackup("manifest.json has no counts.shelfGroups or counts.shelfEntries but the backup has %s", backupShelfFile)
		}
		shelf = &raw
	}
	if counts.ShelfGroups != nil && *counts.ShelfGroups != len(shelf.Groups) {
		return nil, errInvalidBackup("manifest.json counts %d shelfGroups but the backup has %d", *counts.ShelfGroups, len(shelf.Groups))
	}
	if counts.ShelfEntries != nil && *counts.ShelfEntries != len(shelf.Entries) {
		return nil, errInvalidBackup("manifest.json counts %d shelfEntries but the backup has %d", *counts.ShelfEntries, len(shelf.Entries))
	}
	return shelf, nil
}

// validateBackupShelf checks the bookshelves with the rules of the API:
// group ids set and unique, every group of a user in the backup, names
// valid (normalizeShelfGroupName, stored back trimmed) and unique per user
// case-insensitively, positions >= 0, timestamps set; every entry of a user
// and a novel in the backup, its group (when set) a group of the same user,
// at most one per (user, novel), timestamps set. The per-user limits apply
// too.
func validateBackupShelf(shelf *backupShelf, users []*context.UserRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type key struct{ a, b string }
	groupOwner := make(map[string]string, len(shelf.Groups))
	names := make(map[key]struct{}, len(shelf.Groups))
	perUser := map[string]int{}
	for i, g := range shelf.Groups {
		if g == nil {
			return errInvalidBackup("Shelf group %d is null", i)
		}
		if strings.TrimSpace(g.ID) == "" {
			return errInvalidBackup("Shelf group %d has no id", i)
		}
		if _, dup := groupOwner[g.ID]; dup {
			return errInvalidBackup("Duplicate shelf group id %s", g.ID)
		}
		if _, ok := userIDs[g.UserID]; !ok {
			return errInvalidBackup("Shelf group %s belongs to user %q, who is not in the backup", g.ID, g.UserID)
		}
		groupOwner[g.ID] = g.UserID
		name, errDetail := normalizeShelfGroupName(g.Name)
		if errDetail != nil {
			return errInvalidBackup("Shelf group %s has an invalid name", g.ID)
		}
		g.Name = name
		k := key{g.UserID, strings.ToLower(name)}
		if _, dup := names[k]; dup {
			return errInvalidBackup("Duplicate shelf group name %q of user %s", name, g.UserID)
		}
		names[k] = struct{}{}
		if perUser[g.UserID]++; perUser[g.UserID] > context.MaxShelfGroupsPerUser {
			return errInvalidBackup("User %s has more than %d shelf groups", g.UserID, context.MaxShelfGroupsPerUser)
		}
		if g.Position < 0 {
			return errInvalidBackup("Shelf group %s has a negative position", g.ID)
		}
		if g.CreatedAt.IsZero() || g.UpdatedAt.IsZero() {
			return errInvalidBackup("Shelf group %s has no createdAt or updatedAt", g.ID)
		}
	}
	seen := make(map[key]struct{}, len(shelf.Entries))
	perUser = map[string]int{}
	for i, e := range shelf.Entries {
		if e == nil {
			return errInvalidBackup("Shelf entry %d is null", i)
		}
		if _, ok := userIDs[e.UserID]; !ok {
			return errInvalidBackup("Shelf entry %d belongs to user %q, who is not in the backup", i, e.UserID)
		}
		if _, ok := novelIDs[e.NovelID]; !ok {
			return errInvalidBackup("Shelf entry %d is of novel %q, which is not in the backup", i, e.NovelID)
		}
		if e.GroupID != "" && groupOwner[e.GroupID] != e.UserID {
			return errInvalidBackup("Shelf entry %d is in group %q, which is not a group of its user", i, e.GroupID)
		}
		k := key{e.UserID, e.NovelID}
		if _, dup := seen[k]; dup {
			return errInvalidBackup("Duplicate shelf entry of user %s and novel %s", e.UserID, e.NovelID)
		}
		seen[k] = struct{}{}
		if perUser[e.UserID]++; perUser[e.UserID] > context.MaxShelfEntriesPerUser {
			return errInvalidBackup("User %s has more than %d novels on the shelf", e.UserID, context.MaxShelfEntriesPerUser)
		}
		if e.AddedAt.IsZero() || e.UpdatedAt.IsZero() {
			return errInvalidBackup("Shelf entry %d has no addedAt or updatedAt", i)
		}
	}
	return nil
}

// validateBackupReading checks the reading statistics: every progress
// belongs to a user and a novel in the backup, at most one per (user,
// novel), with timestamps set and no negative word counts (a nil chapters
// map becomes empty); every activity day belongs to a user in the backup, a
// valid YYYY-MM-DD date, at most one per (user, date), no negative counts.
func validateBackupReading(reading []*context.ReadingProgressRecord, activity []*context.DailyActivityRecord, users []*context.UserRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type key struct{ a, b string }
	seen := make(map[key]struct{}, len(reading))
	for i, r := range reading {
		if r == nil {
			return errInvalidBackup("Reading progress %d is null", i)
		}
		if _, ok := userIDs[r.UserID]; !ok {
			return errInvalidBackup("Reading progress %d belongs to user %q, who is not in the backup", i, r.UserID)
		}
		if _, ok := novelIDs[r.NovelID]; !ok {
			return errInvalidBackup("Reading progress %d belongs to novel %q, which is not in the backup", i, r.NovelID)
		}
		k := key{r.UserID, r.NovelID}
		if _, dup := seen[k]; dup {
			return errInvalidBackup("Duplicate reading progress of user %s in novel %s", r.UserID, r.NovelID)
		}
		seen[k] = struct{}{}
		if r.Chapters == nil {
			r.Chapters = map[string]context.ReadingChapterRecord{}
		}
		if r.HasReads() && (r.FirstReadAt.IsZero() || r.LastReadAt.IsZero()) {
			return errInvalidBackup("Reading progress of user %s in novel %s has no firstReadAt or lastReadAt", r.UserID, r.NovelID)
		}
		for id, c := range r.Chapters {
			if id == "" || c.Words < 0 || c.ReadAt.IsZero() {
				return errInvalidBackup("Reading progress of user %s in novel %s has an invalid chapter %q", r.UserID, r.NovelID, id)
			}
		}
		if r.HasPosition() && (math.IsNaN(r.PositionProgress) || r.PositionProgress < 0 || r.PositionProgress > 1 || r.PositionAt.IsZero()) {
			return errInvalidBackup("Reading progress of user %s in novel %s has an invalid position", r.UserID, r.NovelID)
		}
	}
	days := make(map[key]struct{}, len(activity))
	for i, a := range activity {
		if a == nil {
			return errInvalidBackup("Activity %d is null", i)
		}
		if _, ok := userIDs[a.UserID]; !ok {
			return errInvalidBackup("Activity %d belongs to user %q, who is not in the backup", i, a.UserID)
		}
		if t, err := time.Parse(dateLayout, a.Date); err != nil || t.Format(dateLayout) != a.Date {
			return errInvalidBackup("Activity %d has an invalid date %q (YYYY-MM-DD)", i, a.Date)
		}
		k := key{a.UserID, a.Date}
		if _, dup := days[k]; dup {
			return errInvalidBackup("Duplicate activity of user %s on %s", a.UserID, a.Date)
		}
		days[k] = struct{}{}
		if a.WordsWritten < 0 || a.WordsRead < 0 || a.ChaptersRead < 0 {
			return errInvalidBackup("Activity of user %s on %s has a negative count", a.UserID, a.Date)
		}
	}
	return nil
}

// validateBackupLevels checks the level credits: every credit belongs to a
// user in the backup, a known track, a key of a known kind with something
// after the colon, at most one per (user, track, key), points >= 0 and
// timestamps set.
func validateBackupLevels(credits []*context.LevelCreditRecord, users []*context.UserRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	type key struct {
		user  string
		track model.LevelTrack
		key   string
	}
	seen := make(map[key]struct{}, len(credits))
	for i, c := range credits {
		if c == nil {
			return errInvalidBackup("Level credit %d is null", i)
		}
		if _, ok := userIDs[c.UserID]; !ok {
			return errInvalidBackup("Level credit %d belongs to user %q, who is not in the backup", i, c.UserID)
		}
		if !c.Track.Valid() {
			return errInvalidBackup("Level credit %d has an unknown track %q", i, c.Track)
		}
		if kind, rest, ok := strings.Cut(c.Key, ":"); !ok || rest == "" || !model.LevelGainKind(kind).Valid() {
			return errInvalidBackup("Level credit %d has an invalid key %q", i, c.Key)
		}
		k := key{c.UserID, c.Track, c.Key}
		if _, dup := seen[k]; dup {
			return errInvalidBackup("Duplicate level credit %s of user %s on the %s track", c.Key, c.UserID, c.Track)
		}
		seen[k] = struct{}{}
		if c.Points < 0 {
			return errInvalidBackup("Level credit %s of user %s has negative points", c.Key, c.UserID)
		}
		if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
			return errInvalidBackup("Level credit %s of user %s has no createdAt or updatedAt", c.Key, c.UserID)
		}
	}
	return nil
}

// readBackupCovers checks the cover metadata (its novel is in the backup, at
// most one per novel, updatedAt set), reads every cover's image entry
// (charged to *budget) and checks it like an upload (detectCover); the
// detected content type is stored. The images are read one at a time and not
// kept (Data stays nil; see backupCoverData).
func readBackupCovers(covers []*context.CoverRecord, entries map[string]*zip.File, novels []*context.NovelRecord, budget *int64) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	seen := make(map[string]struct{}, len(covers))
	for i, c := range covers {
		if c == nil {
			return errInvalidBackup("Cover %d is null", i)
		}
		if _, ok := novelIDs[c.NovelID]; !ok {
			return errInvalidBackup("Cover %d belongs to novel %q, which is not in the backup", i, c.NovelID)
		}
		if _, dup := seen[c.NovelID]; dup {
			return errInvalidBackup("Novel %s has more than one cover", c.NovelID)
		}
		seen[c.NovelID] = struct{}{}
		if c.UpdatedAt.IsZero() {
			return errInvalidBackup("Cover of novel %s has no updatedAt", c.NovelID)
		}
		f := entries[c.NovelID]
		if f == nil {
			return errInvalidBackup("Backup has no %s%s", backupCoverEntryPrefix, c.NovelID)
		}
		data, errDetail := readBackupEntry(f, budget, MaxCoverBytes)
		if errDetail != nil {
			return errDetail
		}
		contentType, reason, _ := detectCover(data)
		if reason != "" {
			return errInvalidBackup("Cover of novel %s is invalid: %s", c.NovelID, reason)
		}
		c.ContentType, c.Data = contentType, nil
	}
	return nil
}

// readBackupEntry reads a raw zip entry, at most limit+1 bytes and at most
// *budget bytes (charged to it).
func readBackupEntry(f *zip.File, budget *int64, limit int64) ([]byte, *model.ErrorDetail) {
	rc, err := f.Open()
	if err != nil {
		return nil, errInvalidBackup("Cannot open %s in the backup", f.Name)
	}
	defer func() { _ = rc.Close() }()
	capped := min(limit+1, *budget+1)
	// sized from the header (checked against the content by the zip
	// reader), so a large entry is read without growing the buffer
	buf := bytes.NewBuffer(make([]byte, 0, min(f.UncompressedSize64, uint64(capped))+bytes.MinRead))
	_, err = buf.ReadFrom(io.LimitReader(rc, capped))
	data := buf.Bytes()
	if err != nil {
		return nil, errInvalidBackup("Cannot read %s in the backup", f.Name)
	}
	if int64(len(data)) > *budget {
		return nil, errInvalidBackup("Backup is too large when uncompressed")
	}
	*budget -= int64(len(data))
	return data, nil
}

// validateBackupManuscript checks volumes and chapters with the rules of the
// API (normalizeVolumeTitle, normalizeChapter) and stores the trimmed titles
// back (content stays as is), plus: the novel is in the backup, ids are
// unique, a chapter's volume is a volume of the same novel, positions are
// not negative and unique among a novel's volumes / a volume's chapters, at
// most context.MaxVolumesPerNovel volumes and context.MaxChaptersPerNovel
// chapters per novel, version >= 1 and timestamps set. novels must have
// been validated already.
func validateBackupManuscript(volumes []*context.VolumeRecord, chapters []*context.ChapterRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type posKey struct {
		parent string
		pos    int
	}
	volNovel := make(map[string]string, len(volumes))
	volPositions := map[posKey]struct{}{}
	volsPerNovel := map[string]int{}
	for i, v := range volumes {
		if v == nil {
			return errInvalidBackup("Volume %d is null", i)
		}
		if strings.TrimSpace(v.ID) == "" {
			return errInvalidBackup("Volume %d has no id", i)
		}
		if _, dup := volNovel[v.ID]; dup {
			return errInvalidBackup("Duplicate volume id %s", v.ID)
		}
		if _, ok := novelIDs[v.NovelID]; !ok {
			return errInvalidBackup("Volume %s belongs to novel %q, which is not in the backup", v.ID, v.NovelID)
		}
		volNovel[v.ID] = v.NovelID
		if v.CreatedAt.IsZero() || v.UpdatedAt.IsZero() {
			return errInvalidBackup("Volume %s has no createdAt or updatedAt", v.ID)
		}
		if v.Position < 0 {
			return errInvalidBackup("Volume %s has a negative position", v.ID)
		}
		if _, dup := volPositions[posKey{v.NovelID, v.Position}]; dup {
			return errInvalidBackup("Novel %s has two volumes at position %d", v.NovelID, v.Position)
		}
		volPositions[posKey{v.NovelID, v.Position}] = struct{}{}
		title, fieldErr := normalizeVolumeTitle(v.Title)
		if fieldErr != nil {
			return errInvalidBackup("Volume %s is invalid: %s", v.ID, fieldErr)
		}
		v.Title = title
		volsPerNovel[v.NovelID]++
		if volsPerNovel[v.NovelID] > context.MaxVolumesPerNovel {
			return errInvalidBackup("Novel %s has more than %d volumes", v.NovelID, context.MaxVolumesPerNovel)
		}
	}
	ids := make(map[string]struct{}, len(chapters))
	chapterPositions := map[posKey]struct{}{}
	chaptersPerNovel := map[string]int{}
	for i, c := range chapters {
		if c == nil {
			return errInvalidBackup("Chapter %d is null", i)
		}
		if strings.TrimSpace(c.ID) == "" {
			return errInvalidBackup("Chapter %d has no id", i)
		}
		if _, dup := ids[c.ID]; dup {
			return errInvalidBackup("Duplicate chapter id %s", c.ID)
		}
		ids[c.ID] = struct{}{}
		if _, ok := novelIDs[c.NovelID]; !ok {
			return errInvalidBackup("Chapter %s belongs to novel %q, which is not in the backup", c.ID, c.NovelID)
		}
		if novel, ok := volNovel[c.VolumeID]; !ok || novel != c.NovelID {
			return errInvalidBackup("Chapter %s belongs to volume %q, which is not a volume of its novel in the backup", c.ID, c.VolumeID)
		}
		if c.Version < 1 {
			return errInvalidBackup("Chapter %s has version %d (at least 1)", c.ID, c.Version)
		}
		if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
			return errInvalidBackup("Chapter %s has no createdAt or updatedAt", c.ID)
		}
		if c.Position < 0 {
			return errInvalidBackup("Chapter %s has a negative position", c.ID)
		}
		if _, dup := chapterPositions[posKey{c.VolumeID, c.Position}]; dup {
			return errInvalidBackup("Volume %s has two chapters at position %d", c.VolumeID, c.Position)
		}
		chapterPositions[posKey{c.VolumeID, c.Position}] = struct{}{}
		title, fieldErr := normalizeChapter(c.Title, c.Content)
		if fieldErr != nil {
			return errInvalidBackup("Chapter %s is invalid: %s", c.ID, fieldErr)
		}
		c.Title, c.WordCount = title, 0
		if errDetail := validateBackupChapterWorkflow(c); errDetail != nil {
			return errDetail
		}
		chaptersPerNovel[c.NovelID]++
		if chaptersPerNovel[c.NovelID] > context.MaxChaptersPerNovel {
			return errInvalidBackup("Novel %s has more than %d chapters", c.NovelID, context.MaxChaptersPerNovel)
		}
	}
	return nil
}

// validateBackupChapterWorkflow checks the review and publishing state of c
// and normalizes it: a legacy "done" status becomes draft; a published
// chapter has a published copy that passes the chapter rules; a review has
// a decision and feedback of at most 2000 characters.
func validateBackupChapterWorkflow(c *context.ChapterRecord) *model.ErrorDetail {
	c.Status = c.Status.Normalize()
	if !c.Status.Valid() {
		return errInvalidBackup("Chapter %s has an unknown status %q", c.ID, c.Status)
	}
	c.PublishedWordCount, c.HasUnpublishedChanges = 0, false
	if c.IsPublished() {
		title, fieldErr := normalizeChapter(c.PublishedTitle, c.PublishedContent)
		if fieldErr != nil {
			return errInvalidBackup("Chapter %s has an invalid published copy: %s", c.ID, fieldErr)
		}
		c.PublishedTitle = title
	} else {
		if c.Status == model.ChapterStatusPublished {
			return errInvalidBackup("Chapter %s is published but has no publishedAt", c.ID)
		}
		c.PublishedTitle, c.PublishedContent = "", ""
	}
	if r := c.Review; r != nil {
		if r.Decision != model.ReviewDecisionApproved && r.Decision != model.ReviewDecisionRejected {
			return errInvalidBackup("Chapter %s has a review with an unknown decision %q", c.ID, r.Decision)
		}
		if runeLen(r.Feedback) > maxReviewFeedbackLen || r.DecidedAt.IsZero() {
			return errInvalidBackup("Chapter %s has an invalid review", c.ID)
		}
	}
	return nil
}

// validateBackupSubmissions checks the review submissions: unique ids, the
// novel is in the backup, a known status with the timestamps it needs, at
// least one item, items with unique chapter ids, known decisions and
// feedback of at most 2000 characters, a submission is pending exactly when
// an item is pending, and the chapter of a pending item is a pending chapter
// of the same novel. Every pending chapter must be in exactly one pending
// item, so no chapter stays locked. chapters must have been validated
// already.
func validateBackupSubmissions(subs []*context.SubmissionRecord, chapters []*context.ChapterRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type chapterKey struct{ novel, id string }
	chapterStatus := make(map[chapterKey]model.ChapterStatus, len(chapters))
	for _, c := range chapters {
		chapterStatus[chapterKey{c.NovelID, c.ID}] = c.Status
	}
	ids := make(map[string]struct{}, len(subs))
	inReview := map[chapterKey]struct{}{}
	for i, s := range subs {
		if s == nil {
			return errInvalidBackup("Submission %d is null", i)
		}
		if strings.TrimSpace(s.ID) == "" {
			return errInvalidBackup("Submission %d has no id", i)
		}
		if _, dup := ids[s.ID]; dup {
			return errInvalidBackup("Duplicate submission id %s", s.ID)
		}
		ids[s.ID] = struct{}{}
		if _, ok := novelIDs[s.NovelID]; !ok {
			return errInvalidBackup("Submission %s belongs to novel %q, which is not in the backup", s.ID, s.NovelID)
		}
		if s.CreatedAt.IsZero() {
			return errInvalidBackup("Submission %s has no createdAt", s.ID)
		}
		if len(s.Items) == 0 {
			return errInvalidBackup("Submission %s has no items", s.ID)
		}
		switch s.Status {
		case model.SubmissionStatusPending:
			if !s.HasPending() {
				return errInvalidBackup("Submission %s is pending without a pending item", s.ID)
			}
		case model.SubmissionStatusClosed:
			if s.HasPending() || s.ClosedAt.IsZero() {
				return errInvalidBackup("Submission %s is closed but has a pending item or no closedAt", s.ID)
			}
		default:
			return errInvalidBackup("Submission %s has an unknown status %q", s.ID, s.Status)
		}
		seen := make(map[string]struct{}, len(s.Items))
		for j := range s.Items {
			it := &s.Items[j]
			if strings.TrimSpace(it.ChapterID) == "" {
				return errInvalidBackup("Submission %s has an item without a chapterId", s.ID)
			}
			if _, dup := seen[it.ChapterID]; dup {
				return errInvalidBackup("Submission %s lists chapter %s twice", s.ID, it.ChapterID)
			}
			seen[it.ChapterID] = struct{}{}
			it.PrevStatus = it.PrevStatus.Normalize()
			if it.PrevStatus != model.ChapterStatusDraft && it.PrevStatus != model.ChapterStatusRejected {
				return errInvalidBackup("Submission %s item %s has an invalid prevStatus %q", s.ID, it.ChapterID, it.PrevStatus)
			}
			if runeLen(it.Feedback) > maxReviewFeedbackLen || runeLen(it.ChapterTitle) > maxChapterTitleLen || it.WordCount < 0 {
				return errInvalidBackup("Submission %s item %s is invalid", s.ID, it.ChapterID)
			}
			switch it.Decision {
			case model.ReviewDecisionPending:
				key := chapterKey{s.NovelID, it.ChapterID}
				if chapterStatus[key] != model.ChapterStatusPending {
					return errInvalidBackup("Submission %s waits for chapter %s, which is not a pending chapter of its novel", s.ID, it.ChapterID)
				}
				if _, dup := inReview[key]; dup {
					return errInvalidBackup("Chapter %s is pending in two submissions", it.ChapterID)
				}
				inReview[key] = struct{}{}
			case model.ReviewDecisionApproved, model.ReviewDecisionRejected, model.ReviewDecisionWithdrawn:
				if it.DecidedAt.IsZero() {
					return errInvalidBackup("Submission %s item %s has no decidedAt", s.ID, it.ChapterID)
				}
			default:
				return errInvalidBackup("Submission %s item %s has an unknown decision %q", s.ID, it.ChapterID, it.Decision)
			}
		}
	}
	for key, st := range chapterStatus {
		if _, ok := inReview[key]; st == model.ChapterStatusPending && !ok {
			return errInvalidBackup("Chapter %s is pending but in no pending submission", key.id)
		}
	}
	return nil
}

// readOptionalBackupFile reads a data file added within version 1 into *v (a
// pointer to a non-nil empty slice). A backup made before the type existed has
// neither the file nor the count: *v stays empty. When the file is present
// the count is required and must match; a count without the file must be 0.
func readOptionalBackupFile[T any](known map[string]*zip.File, name, countName string, count *int, budget *int64, v *[]T) *model.ErrorDetail {
	if f := known[name]; f != nil {
		if errDetail := readBackupJSON(f, name, budget, v); errDetail != nil {
			return errDetail
		}
		if *v == nil {
			return errInvalidBackup("%s must be a JSON array", name)
		}
		if count == nil {
			return errInvalidBackup("manifest.json has no counts.%s but the backup has %s", countName, name)
		}
	}
	if count != nil && *count != len(*v) {
		return errInvalidBackup("manifest.json counts %d %s but the backup has %d", *count, countName, len(*v))
	}
	return nil
}

// nonNilSlice returns s, or an empty slice when s is nil, so it encodes as [].
func nonNilSlice[T any](s []T) []T {
	if s == nil {
		return []T{}
	}
	return s
}

// validateBackupNovels checks the novel data with the rules of the API
// (normalizeNovel, normalizeCharacter, normalizeOutline) and stores the
// normalized values back, plus referential integrity: every novel's author is
// a user in the backup, every character's and outline's novel is a novel in
// the backup, ids are unique, at most one outline per novel, at most
// context.MaxCharactersPerNovel characters per novel, outline references
// valid within the outline and to characters of the same novel, versions >= 1
// and timestamps set.
func validateBackupNovels(novels []*context.NovelRecord, characters []*context.CharacterRecord, outlines []*context.OutlineRecord, users []*context.UserRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}

	novelIDs := make(map[string]struct{}, len(novels))
	for i, n := range novels {
		if n == nil {
			return errInvalidBackup("Novel %d is null", i)
		}
		if strings.TrimSpace(n.ID) == "" {
			return errInvalidBackup("Novel %d has no id", i)
		}
		if _, dup := novelIDs[n.ID]; dup {
			return errInvalidBackup("Duplicate novel id %s", n.ID)
		}
		novelIDs[n.ID] = struct{}{}
		if _, ok := userIDs[n.AuthorID]; !ok {
			return errInvalidBackup("Novel %s belongs to user %q, who is not in the backup", n.ID, n.AuthorID)
		}
		if n.CreatedAt.IsZero() || n.UpdatedAt.IsZero() {
			return errInvalidBackup("Novel %s has no createdAt or updatedAt", n.ID)
		}
		norm, fieldErr := normalizeNovel(&model.RequestNovel{
			Title: n.Title, Synopsis: n.Synopsis, Genres: n.Genres, Tags: n.Tags, Status: n.Status,
		})
		if fieldErr != nil {
			return errInvalidBackup("Novel %s is invalid: %s", n.ID, fieldErr)
		}
		n.Title, n.Synopsis, n.Genres, n.Tags, n.Status = norm.Title, norm.Synopsis, norm.Genres, norm.Tags, norm.Status
		n.CharacterCount = 0
	}

	charIDs := make(map[string]struct{}, len(characters))
	byNovel := make(map[string]map[string]struct{}, len(novels))
	for i, c := range characters {
		if c == nil {
			return errInvalidBackup("Character %d is null", i)
		}
		if strings.TrimSpace(c.ID) == "" {
			return errInvalidBackup("Character %d has no id", i)
		}
		if _, dup := charIDs[c.ID]; dup {
			return errInvalidBackup("Duplicate character id %s", c.ID)
		}
		charIDs[c.ID] = struct{}{}
		if _, ok := novelIDs[c.NovelID]; !ok {
			return errInvalidBackup("Character %s belongs to novel %q, which is not in the backup", c.ID, c.NovelID)
		}
		if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() {
			return errInvalidBackup("Character %s has no createdAt or updatedAt", c.ID)
		}
		norm, fieldErr := normalizeCharacter(&model.RequestCharacter{
			Name: c.Name, Aliases: c.Aliases, Role: c.Role, Gender: c.Gender, Age: c.Age,
			Appearance: c.Appearance, Personality: c.Personality, Background: c.Background,
			Notes: c.Notes, Color: c.Color,
		})
		if fieldErr != nil {
			return errInvalidBackup("Character %s is invalid: %s", c.ID, fieldErr)
		}
		c.Name, c.Aliases, c.Role, c.Gender, c.Age = norm.Name, norm.Aliases, norm.Role, norm.Gender, norm.Age
		c.Appearance, c.Personality, c.Background, c.Notes, c.Color = norm.Appearance, norm.Personality, norm.Background, norm.Notes, norm.Color

		if byNovel[c.NovelID] == nil {
			byNovel[c.NovelID] = map[string]struct{}{}
		}
		byNovel[c.NovelID][c.ID] = struct{}{}
		if len(byNovel[c.NovelID]) > context.MaxCharactersPerNovel {
			return errInvalidBackup("Novel %s has more than %d characters", c.NovelID, context.MaxCharactersPerNovel)
		}
	}

	outlineNovels := make(map[string]struct{}, len(outlines))
	for i, o := range outlines {
		if o == nil {
			return errInvalidBackup("Outline %d is null", i)
		}
		if _, ok := novelIDs[o.NovelID]; !ok {
			return errInvalidBackup("Outline %d belongs to novel %q, which is not in the backup", i, o.NovelID)
		}
		if _, dup := outlineNovels[o.NovelID]; dup {
			return errInvalidBackup("Novel %s has more than one outline", o.NovelID)
		}
		outlineNovels[o.NovelID] = struct{}{}
		if o.Version < 1 {
			return errInvalidBackup("Outline of novel %s has version %d (a saved outline has at least 1)", o.NovelID, o.Version)
		}
		if o.UpdatedAt.IsZero() {
			return errInvalidBackup("Outline of novel %s has no updatedAt", o.NovelID)
		}
		nodes, edges, fieldErr := normalizeOutline(o.Nodes, o.Edges, byNovel[o.NovelID])
		if fieldErr != nil {
			return errInvalidBackup("Outline of novel %s is invalid: %s", o.NovelID, fieldErr)
		}
		o.Nodes, o.Edges = nodes, edges
	}
	return nil
}

// validateBackupNotes checks every note with the rules of the API
// (normalizeNote) and stores the trimmed title back (content stays as is),
// plus: the novel is in the backup, ids are unique, at most
// context.MaxNotesPerNovel notes per novel, version >= 1 and timestamps set.
// novels must have been validated already.
func validateBackupNotes(notes []*context.NoteRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	ids := make(map[string]struct{}, len(notes))
	perNovel := make(map[string]int, len(novels))
	for i, n := range notes {
		if n == nil {
			return errInvalidBackup("Note %d is null", i)
		}
		if strings.TrimSpace(n.ID) == "" {
			return errInvalidBackup("Note %d has no id", i)
		}
		if _, dup := ids[n.ID]; dup {
			return errInvalidBackup("Duplicate note id %s", n.ID)
		}
		ids[n.ID] = struct{}{}
		if _, ok := novelIDs[n.NovelID]; !ok {
			return errInvalidBackup("Note %s belongs to novel %q, which is not in the backup", n.ID, n.NovelID)
		}
		if n.Version < 1 {
			return errInvalidBackup("Note %s has version %d (at least 1)", n.ID, n.Version)
		}
		if n.CreatedAt.IsZero() || n.UpdatedAt.IsZero() {
			return errInvalidBackup("Note %s has no createdAt or updatedAt", n.ID)
		}
		title, fieldErr := normalizeNote(n.Title, n.Content)
		if fieldErr != nil {
			return errInvalidBackup("Note %s is invalid: %s", n.ID, fieldErr)
		}
		n.Title = title
		perNovel[n.NovelID]++
		if perNovel[n.NovelID] > context.MaxNotesPerNovel {
			return errInvalidBackup("Novel %s has more than %d notes", n.NovelID, context.MaxNotesPerNovel)
		}
	}
	return nil
}

// validateBackupAiTokens checks every AI token: its user is in the backup,
// unique non-empty ids, a SHA-256 hex hash (unique), the name rules of the
// API, at most context.MaxApiTokensPerUser per user, createdAt set.
// NovelIDs may name novels that were deleted since (they grant nothing).
func validateBackupAiTokens(tokens []*context.ApiTokenRecord, users []*context.UserRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	ids := make(map[string]struct{}, len(tokens))
	hashes := make(map[string]struct{}, len(tokens))
	perUser := map[string]int{}
	for i, t := range tokens {
		if t == nil {
			return errInvalidBackup("AI token %d is null", i)
		}
		if strings.TrimSpace(t.ID) == "" {
			return errInvalidBackup("AI token %d has no id", i)
		}
		if _, dup := ids[t.ID]; dup {
			return errInvalidBackup("Duplicate AI token id %s", t.ID)
		}
		ids[t.ID] = struct{}{}
		if _, ok := userIDs[t.UserID]; !ok {
			return errInvalidBackup("AI token %s belongs to user %q, who is not in the backup", t.ID, t.UserID)
		}
		if _, err := hex.DecodeString(t.TokenHash); err != nil || len(t.TokenHash) != 64 {
			return errInvalidBackup("AI token %s has an invalid tokenHash", t.ID)
		}
		if _, dup := hashes[t.TokenHash]; dup {
			return errInvalidBackup("AI tokens share a tokenHash (%s)", t.ID)
		}
		hashes[t.TokenHash] = struct{}{}
		t.Name = strings.TrimSpace(t.Name)
		if n := runeLen(t.Name); n == 0 || n > maxAiTokenNameLen {
			return errInvalidBackup("AI token %s has an invalid name", t.ID)
		}
		if t.CreatedAt.IsZero() {
			return errInvalidBackup("AI token %s has no createdAt", t.ID)
		}
		if t.NovelIDs == nil || t.AllNovels {
			t.NovelIDs = []string{}
		}
		perUser[t.UserID]++
		if perUser[t.UserID] > context.MaxApiTokensPerUser {
			return errInvalidBackup("User %s has more than %d AI tokens", t.UserID, context.MaxApiTokensPerUser)
		}
	}
	return nil
}

// compactSnapshot returns a revision snapshot compacted, nil for none
// (absent or null); it must be a JSON object.
func compactSnapshot(raw json.RawMessage) (json.RawMessage, bool) {
	trimmed := bytes.TrimSpace(raw)
	if len(trimmed) == 0 || string(trimmed) == "null" {
		return nil, true
	}
	if trimmed[0] != '{' {
		return nil, false
	}
	var buf bytes.Buffer
	if err := json.Compact(&buf, trimmed); err != nil {
		return nil, false
	}
	return buf.Bytes(), true
}

// validateBackupRevisions checks every revision: its novel is in the
// backup, unique non-empty ids and seqs >= 1 per novel, known target, action
// and actor, snapshots that are JSON objects (stored compacted), timestamps
// set, at most context.MaxRevisionsPerNovel per novel.
func validateBackupRevisions(revisions []*context.RevisionRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type key struct{ novel, id string }
	type seqKey struct {
		novel string
		seq   int64
	}
	ids := make(map[key]struct{}, len(revisions))
	seqs := make(map[seqKey]struct{}, len(revisions))
	perNovel := map[string]int{}
	for i, r := range revisions {
		if r == nil {
			return errInvalidBackup("Revision %d is null", i)
		}
		if strings.TrimSpace(r.ID) == "" {
			return errInvalidBackup("Revision %d has no id", i)
		}
		if _, ok := novelIDs[r.NovelID]; !ok {
			return errInvalidBackup("Revision %s belongs to novel %q, which is not in the backup", r.ID, r.NovelID)
		}
		if _, dup := ids[key{r.NovelID, r.ID}]; dup {
			return errInvalidBackup("Duplicate revision id %s", r.ID)
		}
		ids[key{r.NovelID, r.ID}] = struct{}{}
		if r.Seq < 1 {
			return errInvalidBackup("Revision %s has seq %d (at least 1)", r.ID, r.Seq)
		}
		if _, dup := seqs[seqKey{r.NovelID, r.Seq}]; dup {
			return errInvalidBackup("Novel %s has seq %d twice", r.NovelID, r.Seq)
		}
		seqs[seqKey{r.NovelID, r.Seq}] = struct{}{}
		switch {
		case !r.Target.Valid():
			return errInvalidBackup("Revision %s has an invalid target %q", r.ID, r.Target)
		case strings.TrimSpace(r.TargetID) == "":
			return errInvalidBackup("Revision %s has no targetId", r.ID)
		case !r.Action.Valid():
			return errInvalidBackup("Revision %s has an invalid action %q", r.ID, r.Action)
		case !r.ActorKind.Valid():
			return errInvalidBackup("Revision %s has an invalid actorKind %q", r.ID, r.ActorKind)
		case r.CreatedAt.IsZero() || r.UpdatedAt.IsZero():
			return errInvalidBackup("Revision %s has no createdAt or updatedAt", r.ID)
		}
		var ok bool
		if r.Before, ok = compactSnapshot(r.Before); !ok {
			return errInvalidBackup("Revision %s has an invalid before", r.ID)
		}
		if r.After, ok = compactSnapshot(r.After); !ok {
			return errInvalidBackup("Revision %s has an invalid after", r.ID)
		}
		perNovel[r.NovelID]++
		if perNovel[r.NovelID] > context.MaxRevisionsPerNovel {
			return errInvalidBackup("Novel %s has more than %d revisions", r.NovelID, context.MaxRevisionsPerNovel)
		}
	}
	return nil
}

// validateBackupAiPending checks every AI mark: its novel is in the backup,
// a known target, a targetId, no duplicates.
func validateBackupAiPending(marks []*context.AIPendingRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	seen := make(map[context.AIPendingRecord]struct{}, len(marks))
	for i, m := range marks {
		switch {
		case m == nil:
			return errInvalidBackup("AI mark %d is null", i)
		case !m.Target.Valid():
			return errInvalidBackup("AI mark %d has an invalid target %q", i, m.Target)
		case strings.TrimSpace(m.TargetID) == "":
			return errInvalidBackup("AI mark %d has no targetId", i)
		}
		if _, ok := novelIDs[m.NovelID]; !ok {
			return errInvalidBackup("AI mark %d belongs to novel %q, which is not in the backup", i, m.NovelID)
		}
		if _, dup := seen[*m]; dup {
			return errInvalidBackup("Duplicate AI mark %s %s in novel %s", m.Target, m.TargetID, m.NovelID)
		}
		seen[*m] = struct{}{}
	}
	return nil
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
		case u.TokenVersion < 0:
			return errInvalidBackup("User %q has a negative tokenVersion", u.Username)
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

// validateBackupComments checks the comments with the rules of the API: ids
// set and unique; every comment of a user and a novel in the backup, its
// chapter (when set) a chapter of that novel; content valid
// (normalizeCommentContent, stored back normalized); timestamps set, not
// edited before written; every reply answering a top-level comment of the
// same thread.
func validateBackupComments(comments []*context.CommentRecord, users []*context.UserRecord, novels []*context.NovelRecord, chapters []*context.ChapterRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type key struct{ novel, chapter string }
	chapterKeys := make(map[key]struct{}, len(chapters))
	for _, c := range chapters {
		chapterKeys[key{c.NovelID, c.ID}] = struct{}{}
	}
	byID := make(map[string]*context.CommentRecord, len(comments))
	for i, c := range comments {
		if c == nil {
			return errInvalidBackup("Comment %d is null", i)
		}
		if strings.TrimSpace(c.ID) == "" {
			return errInvalidBackup("Comment %d has no id", i)
		}
		if _, dup := byID[c.ID]; dup {
			return errInvalidBackup("Duplicate comment id %s", c.ID)
		}
		byID[c.ID] = c
		if _, ok := userIDs[c.UserID]; !ok {
			return errInvalidBackup("Comment %s is by user %q, who is not in the backup", c.ID, c.UserID)
		}
		if _, ok := novelIDs[c.NovelID]; !ok {
			return errInvalidBackup("Comment %s is on novel %q, which is not in the backup", c.ID, c.NovelID)
		}
		if c.ChapterID != "" {
			if _, ok := chapterKeys[key{c.NovelID, c.ChapterID}]; !ok {
				return errInvalidBackup("Comment %s is on chapter %q, which is not a chapter of its novel in the backup", c.ID, c.ChapterID)
			}
		}
		content, errDetail := normalizeCommentContent(c.Content)
		if errDetail != nil {
			return errInvalidBackup("Comment %s has invalid content", c.ID)
		}
		c.Content = content
		if c.CreatedAt.IsZero() || c.UpdatedAt.IsZero() || c.UpdatedAt.Before(c.CreatedAt) {
			return errInvalidBackup("Comment %s has no or inconsistent createdAt / updatedAt", c.ID)
		}
	}
	for _, c := range comments {
		if c.ParentID == "" {
			continue
		}
		parent, ok := byID[c.ParentID]
		if !ok {
			return errInvalidBackup("Comment %s answers comment %q, which is not in the backup", c.ID, c.ParentID)
		}
		if parent.ParentID != "" || parent.NovelID != c.NovelID || parent.ChapterID != c.ChapterID {
			return errInvalidBackup("Comment %s answers a comment of another thread or a reply", c.ID)
		}
	}
	return nil
}

// validateBackupRatings checks the ratings with the rules of the API: every
// rating of a user and a novel in the backup, 1 to 5 stars, timestamps set
// and not updated before created, one per user and novel. (Whether the
// member had read the novel is not checked: reading progress may have been
// reset since.)
func validateBackupRatings(ratings []*context.RatingRecord, users []*context.UserRecord, novels []*context.NovelRecord) *model.ErrorDetail {
	userIDs := make(map[string]struct{}, len(users))
	for _, u := range users {
		userIDs[u.ID] = struct{}{}
	}
	novelIDs := make(map[string]struct{}, len(novels))
	for _, n := range novels {
		novelIDs[n.ID] = struct{}{}
	}
	type key struct{ novel, user string }
	seen := make(map[key]struct{}, len(ratings))
	for i, r := range ratings {
		if r == nil {
			return errInvalidBackup("Rating %d is null", i)
		}
		if _, ok := userIDs[r.UserID]; !ok {
			return errInvalidBackup("Rating %d is by user %q, who is not in the backup", i, r.UserID)
		}
		if _, ok := novelIDs[r.NovelID]; !ok {
			return errInvalidBackup("Rating %d is of novel %q, which is not in the backup", i, r.NovelID)
		}
		if r.Stars < context.MinRatingStars || r.Stars > context.MaxRatingStars {
			return errInvalidBackup("Rating %d has %d stars", i, r.Stars)
		}
		if r.CreatedAt.IsZero() || r.UpdatedAt.Before(r.CreatedAt) {
			return errInvalidBackup("Rating %d has no or inconsistent createdAt / updatedAt", i)
		}
		k := key{r.NovelID, r.UserID}
		if _, dup := seen[k]; dup {
			return errInvalidBackup("Duplicate rating of user %q for novel %q", r.UserID, r.NovelID)
		}
		seen[k] = struct{}{}
	}
	return nil
}
