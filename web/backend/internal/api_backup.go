package internal

import (
	"backend/config"
	"backend/model"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/admin/backup, for managers only
func (b *backend) getBackupRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "DownloadBackup",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("DownloadBackup", b.AdmLog, b.handleDownloadBackup),
		},
		{
			Name:        "RestoreBackup",
			Method:      http.MethodPost,
			Pattern:     "/restore",
			HandlerFunc: withLogging("RestoreBackup", b.AdmLog, b.handleRestoreBackup),
		},
	}
}

// multipartMemoryBytes is how much of a multipart upload is kept in memory;
// the rest goes to temporary files
const multipartMemoryBytes = 8 << 20

func errBackupInternal() *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusInternalServerError, Code: model.ErrCodeInternal, Detail: "Failed to build backup"}
}

func (b *backend) handleDownloadBackup(c *gin.Context) {
	// the zip goes to a temporary file first: memory stays flat however
	// large the backup is, and a failure while building it still answers a
	// clean error instead of a cut-off download
	tmp, err := os.CreateTemp("", "artemis-backup-*.zip")
	if err != nil {
		b.AdmLog.Errorf("Failed to create a temporary file for the backup: %v", err)
		abortWithError(c, errBackupInternal())
		return
	}
	defer func() {
		_ = tmp.Close()
		if err := os.Remove(tmp.Name()); err != nil {
			b.AdmLog.Warnf("Failed to remove the temporary backup %s: %v", tmp.Name(), err)
		}
	}()

	filename, counts, errDetail := b.Processor.ExportBackup(tmp)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	size, err := tmp.Seek(0, io.SeekCurrent)
	if err == nil {
		_, err = tmp.Seek(0, io.SeekStart)
	}
	if err != nil {
		b.AdmLog.Errorf("Failed to read back the temporary backup: %v", err)
		abortWithError(c, errBackupInternal())
		return
	}

	b.AdmLog.Infof("Manager %s downloaded a backup (%d bytes, %d users, %d author profiles, %d covers)", currentUser(c).Username, size, counts.Users, counts.AuthorProfiles, counts.Covers)
	c.DataFromReader(http.StatusOK, size, "application/zip", tmp, map[string]string{
		"Content-Disposition": fmt.Sprintf("attachment; filename=%q", filename),
	})
}

func (b *backend) handleRestoreBackup(c *gin.Context) {
	// the multipart parser spools the file to a temporary file (beyond
	// the router's MaxMultipartMemory), so the upload is not held in memory
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, b.backupMaxUpload)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			abortWithError(c, &model.ErrorDetail{
				HttpStatus: http.StatusRequestEntityTooLarge,
				Code:       model.ErrCodeBackupTooLarge,
				Detail:     fmt.Sprintf("Backup is larger than %s (backend.backup.maxUploadSize)", config.ByteSize(b.backupMaxUpload)),
			})
			return
		}
		abortWithError(c, errBadRequest("A backup zip is required in the multipart field \"file\""))
		return
	}
	if form := c.Request.MultipartForm; form != nil {
		defer func() { _ = form.RemoveAll() }()
	}

	file, err := fileHeader.Open()
	if err != nil {
		abortWithError(c, errBadRequest("Cannot read the uploaded file"))
		return
	}
	defer func() { _ = file.Close() }()

	actor := currentUser(c)
	// the actor may not be in the backup: then their token answers 401 from
	// the next request on (see Processor.RestoreBackup)
	resp, errDetail := b.Processor.RestoreBackup(file, fileHeader.Size)
	if errDetail != nil {
		b.AdmLog.Warnf("Manager %s failed to restore a backup: %s", actor.Username, errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}

	b.AdmLog.Infof("Manager %s restored a backup from %s (%d users, %d author profiles)", actor.Username, resp.CreatedAt.Format(time.RFC3339), resp.Counts.Users, resp.Counts.AuthorProfiles)
	c.JSON(http.StatusOK, resp)
}
