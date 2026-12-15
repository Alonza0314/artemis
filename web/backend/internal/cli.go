package internal

// Backups and restores from the command line (`artemis backup` / `artemis
// restore`), for operators: they open the database directly, without the
// HTTP server, so a backup of any size can be restored (no upload limit) and
// backups can be scripted. The server must be stopped: bbolt allows one
// process at a time.

import (
	"backend/config"
	sysctx "backend/internal/context"
	"backend/internal/processor"
	"backend/logger"
	"backend/model"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// openOffline opens the database of cfg and a processor on it, for the
// command line. The caller releases it.
func openOffline(cfg *config.Config, lg *logger.BackendLogger) (*processor.Processor, error) {
	sysCtx, err := sysctx.OpenSystemContext(&sysctx.SystemContextIE{
		DbType: cfg.Backend.Db.Type,
		DbPath: cfg.Backend.Db.Path,

		BackendLogger: lg,
	})
	if err != nil {
		if errors.Is(err, sysctx.ErrDbInUse) {
			return nil, fmt.Errorf("the database is in use: stop the server first (%v)", err)
		}
		return nil, fmt.Errorf("cannot open the database: %v", err)
	}
	return processor.NewProcessor(&processor.ProcessorIE{
		Username: cfg.Backend.Username,
		Password: cfg.Backend.Password,

		BackupMaxUncompressed: int64(cfg.Backend.Backup.WithDefaults().MaxUncompressedSize),

		SystemContext: sysCtx,

		BackendLogger: lg,
	}), nil
}

// BackupToFile writes the same backup zip as GET /api/admin/backup to out
// (mode 0600: it holds every password hash). When out is an existing
// directory the file goes into it with the download's file name. The file
// appears only once it is complete (written next to it, then renamed). It
// returns the path written and the counts.
func BackupToFile(cfg *config.Config, lg *logger.BackendLogger, out string) (string, *model.BackupCounts, error) {
	dir, target := filepath.Dir(out), out
	if info, err := os.Stat(out); err == nil && info.IsDir() {
		dir, target = out, ""
	}

	p, err := openOffline(cfg, lg)
	if err != nil {
		return "", nil, err
	}
	defer p.Release()

	tmp, err := os.CreateTemp(dir, ".artemis-backup-*.zip.tmp")
	if err != nil {
		return "", nil, fmt.Errorf("cannot create the backup file: %v", err)
	}
	done := false
	defer func() {
		if !done {
			_ = tmp.Close()
			_ = os.Remove(tmp.Name())
		}
	}()

	filename, counts, errDetail := p.ExportBackup(tmp)
	if errDetail != nil {
		return "", nil, fmt.Errorf("backup failed: %s", errDetail.Detail)
	}
	if err := tmp.Sync(); err != nil {
		return "", nil, fmt.Errorf("cannot write the backup file: %v", err)
	}
	if err := tmp.Close(); err != nil {
		return "", nil, fmt.Errorf("cannot write the backup file: %v", err)
	}
	if target == "" {
		target = filepath.Join(dir, filename)
	}
	if err := os.Rename(tmp.Name(), target); err != nil {
		return "", nil, fmt.Errorf("cannot write the backup file: %v", err)
	}
	done = true
	return target, counts, nil
}

// RestoreFromFile restores the backup zip at path exactly like POST
// /api/admin/backup/restore (same validation, one transaction, level
// backfill), without its upload limit. On any error nothing changes.
func RestoreFromFile(cfg *config.Config, lg *logger.BackendLogger, path string) (*model.RestoreResponse, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, fmt.Errorf("cannot open the backup: %v", err)
	}
	defer func() { _ = f.Close() }()
	info, err := f.Stat()
	if err != nil {
		return nil, fmt.Errorf("cannot read the backup: %v", err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("%s is a directory, not a backup zip", path)
	}

	p, err := openOffline(cfg, lg)
	if err != nil {
		return nil, err
	}
	defer p.Release()

	resp, errDetail := p.RestoreBackup(f, info.Size())
	if errDetail != nil {
		return nil, fmt.Errorf("restore failed (%s): %s", errDetail.Code, errDetail.Detail)
	}
	return resp, nil
}

// FormatBackupCounts lists the counts for the command line output.
func FormatBackupCounts(c *model.BackupCounts) string {
	return fmt.Sprintf("%d users, %d author profiles, %d novels, %d characters, %d outlines, %d notes, "+
		"%d AI tokens, %d revisions, %d AI marks, %d covers, %d volumes, %d chapters, %d submissions, "+
		"%d reading progress, %d activity days, %d level credits, %d shelf groups, %d shelf entries",
		c.Users, c.AuthorProfiles, c.Novels, c.Characters, c.Outlines, c.Notes,
		c.AiTokens, c.Revisions, c.AiPending, c.Covers, c.Volumes, c.Chapters, c.Submissions,
		c.ReadingProgress, c.Activity, c.LevelCredits, c.ShelfGroups, c.ShelfEntries)
}
