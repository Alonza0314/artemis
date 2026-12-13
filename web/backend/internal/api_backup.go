package internal

import (
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// largest accepted restore request body; a variable so tests can lower it
var maxBackupUploadBytes int64 = 512 << 20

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

func (b *backend) handleDownloadBackup(c *gin.Context) {
	data, filename, counts, errDetail := b.Processor.ExportBackup()
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}

	b.AdmLog.Infof("Manager %s downloaded a backup (%d users, %d author profiles)", currentUser(c).Username, counts.Users, counts.AuthorProfiles)
	// the zip is complete in memory, so nothing can fail after the first byte
	c.Header("Content-Disposition", fmt.Sprintf("attachment; filename=%q", filename))
	c.Data(http.StatusOK, "application/zip", data)
}

func (b *backend) handleRestoreBackup(c *gin.Context) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBackupUploadBytes)

	fileHeader, err := c.FormFile("file")
	if err != nil {
		var tooLarge *http.MaxBytesError
		if errors.As(err, &tooLarge) {
			abortWithError(c, &model.ErrorDetail{
				HttpStatus: http.StatusRequestEntityTooLarge,
				Code:       model.ErrCodeBackupTooLarge,
				Detail:     fmt.Sprintf("Backup is larger than %d bytes", maxBackupUploadBytes),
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
