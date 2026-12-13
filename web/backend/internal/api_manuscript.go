package internal

import (
	"backend/internal/context"
	"backend/internal/processor"
	"backend/model"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// largest accepted cover request body: the image limit plus room for the
// multipart framing; anything larger answers 413 COVER_TOO_LARGE
const maxCoverUploadBytes = processor.MaxCoverBytes + 64<<10

// routes under /api/me/novels/:novelId for the cover and the manuscript
// (volumes and chapters), for authors only (requireAuthor). A novel that is
// not the caller's answers 404 NOVEL_NOT_FOUND, like a missing one.
func (b *backend) getManuscriptRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetCover",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/cover",
			HandlerFunc: withLogging("GetCover", b.NovLog, b.handleGetCover),
		},
		{
			Name:        "PutCover",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/cover",
			HandlerFunc: withLogging("PutCover", b.NovLog, b.handlePutCover),
		},
		{
			Name:        "DeleteCover",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/cover",
			HandlerFunc: withLogging("DeleteCover", b.NovLog, b.handleDeleteCover),
		},
		{
			Name:        "GetManuscript",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/manuscript",
			HandlerFunc: withLogging("GetManuscript", b.NovLog, b.handleGetManuscript),
		},
		{
			Name:        "ReorderManuscript",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/manuscript/order",
			HandlerFunc: withLogging("ReorderManuscript", b.NovLog, b.handleReorderManuscript),
		},
		{
			Name:        "CreateVolume",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/volumes",
			HandlerFunc: withLogging("CreateVolume", b.NovLog, b.handleCreateVolume),
		},
		{
			Name:        "UpdateVolume",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/volumes/:volumeId",
			HandlerFunc: withLogging("UpdateVolume", b.NovLog, b.handleUpdateVolume),
		},
		{
			Name:        "DeleteVolume",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/volumes/:volumeId",
			HandlerFunc: withLogging("DeleteVolume", b.NovLog, b.handleDeleteVolume),
		},
		{
			Name:        "CreateChapter",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/chapters",
			HandlerFunc: withLogging("CreateChapter", b.NovLog, b.handleCreateChapter),
		},
		{
			Name:        "GetChapter",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/chapters/:chapterId",
			HandlerFunc: withLogging("GetChapter", b.NovLog, b.handleGetChapter),
		},
		{
			Name:        "UpdateChapter",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/chapters/:chapterId",
			HandlerFunc: withLogging("UpdateChapter", b.NovLog, b.handleUpdateChapter),
		},
		{
			Name:        "DeleteChapter",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/chapters/:chapterId",
			HandlerFunc: withLogging("DeleteChapter", b.NovLog, b.handleDeleteChapter),
		},
	}
}

// ---- cover ----

func (b *backend) handleGetCover(c *gin.Context) {
	cover, errDetail := b.Processor.GetMyCover(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	serveCover(c, cover)
}

// serveCover answers the cover image with an ETag of its updatedAt, 304 when
// the client has it already.
func serveCover(c *gin.Context, cover *context.CoverRecord) {
	etag := `"` + strconv.FormatInt(cover.UpdatedAt.UnixNano(), 36) + `"`
	c.Header("Cache-Control", "private, max-age=0, must-revalidate")
	c.Header("ETag", etag)
	if match := c.GetHeader("If-None-Match"); match != "" && (match == etag || match == "*") {
		c.Status(http.StatusNotModified)
		return
	}
	c.Data(http.StatusOK, cover.ContentType, cover.Data)
}

func (b *backend) handlePutCover(c *gin.Context) {
	// ownership first, so another author's novel is 404 whatever the body
	if _, errDetail := b.Processor.GetMyNovel(currentUser(c).ID, c.Param("novelId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	tooLarge := processor.ErrCoverTooLarge()
	if c.Request.ContentLength > maxCoverUploadBytes {
		abortWithError(c, tooLarge)
		return
	}
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxCoverUploadBytes)
	fileHeader, err := c.FormFile("file")
	if err != nil {
		var maxErr *http.MaxBytesError
		if errors.As(err, &maxErr) {
			abortWithError(c, tooLarge)
			return
		}
		abortWithError(c, errBadRequest("An image is required in the multipart field \"file\""))
		return
	}
	if form := c.Request.MultipartForm; form != nil {
		defer func() { _ = form.RemoveAll() }()
	}
	if fileHeader.Size > processor.MaxCoverBytes {
		abortWithError(c, tooLarge)
		return
	}
	file, err := fileHeader.Open()
	if err != nil {
		abortWithError(c, errBadRequest("Cannot read the uploaded file"))
		return
	}
	defer func() { _ = file.Close() }()
	data, err := io.ReadAll(io.LimitReader(file, processor.MaxCoverBytes+1))
	if err != nil {
		abortWithError(c, errBadRequest("Cannot read the uploaded file"))
		return
	}
	novel, errDetail := b.Processor.PutMyCover(currentUser(c).ID, c.Param("novelId"), data)
	if errDetail != nil {
		b.NovLog.Warnf("Uploading the cover of novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, novel)
}

func (b *backend) handleDeleteCover(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyCover(currentUser(c).ID, c.Param("novelId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- manuscript ----

func (b *backend) handleGetManuscript(c *gin.Context) {
	m, errDetail := b.Processor.GetMyManuscript(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, m)
}

func (b *backend) handleReorderManuscript(c *gin.Context) {
	var req model.ManuscriptOrder
	if !b.bindJSON(c, &req) {
		return
	}
	m, errDetail := b.Processor.ReorderMyManuscript(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Reordering the manuscript of novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, m)
}

// ---- volumes ----

func (b *backend) handleCreateVolume(c *gin.Context) {
	var req model.RequestVolume
	if !b.bindJSON(c, &req) {
		return
	}
	v, errDetail := b.Processor.CreateMyVolume(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Creating a volume in novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, v)
}

func (b *backend) handleUpdateVolume(c *gin.Context) {
	var req model.RequestVolume
	if !b.bindJSON(c, &req) {
		return
	}
	v, errDetail := b.Processor.UpdateMyVolume(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("volumeId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving volume %s failed: %s", c.Param("volumeId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, v)
}

func (b *backend) handleDeleteVolume(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyVolume(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("volumeId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

// ---- chapters ----

func (b *backend) handleCreateChapter(c *gin.Context) {
	var req model.RequestCreateChapter
	if !b.bindJSON(c, &req) {
		return
	}
	ch, errDetail := b.Processor.CreateMyChapter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Creating a chapter in novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, ch)
}

func (b *backend) handleGetChapter(c *gin.Context) {
	ch, errDetail := b.Processor.GetMyChapter(currentUser(c).ID, c.Param("novelId"), c.Param("chapterId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, ch)
}

func (b *backend) handleUpdateChapter(c *gin.Context) {
	var req model.RequestChapter
	if !b.bindJSON(c, &req) {
		return
	}
	ch, errDetail := b.Processor.UpdateMyChapter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("chapterId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving chapter %s failed: %s", c.Param("chapterId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, ch)
}

func (b *backend) handleDeleteChapter(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyChapter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("chapterId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}
