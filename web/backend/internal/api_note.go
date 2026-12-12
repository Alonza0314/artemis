package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/novels/:novelId/notes, for authors only
// (requireAuthor). A novel that is not the caller's answers 404
// NOVEL_NOT_FOUND, like a missing one.
func (b *backend) getNoteRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListNotes",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/notes",
			HandlerFunc: withLogging("ListNotes", b.NovLog, b.handleListNotes),
		},
		{
			Name:        "CreateNote",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/notes",
			HandlerFunc: withLogging("CreateNote", b.NovLog, b.handleCreateNote),
		},
		{
			Name:        "GetNote",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/notes/:noteId",
			HandlerFunc: withLogging("GetNote", b.NovLog, b.handleGetNote),
		},
		{
			Name:        "UpdateNote",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/notes/:noteId",
			HandlerFunc: withLogging("UpdateNote", b.NovLog, b.handleUpdateNote),
		},
		{
			Name:        "DeleteNote",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/notes/:noteId",
			HandlerFunc: withLogging("DeleteNote", b.NovLog, b.handleDeleteNote),
		},
	}
}

func (b *backend) handleListNotes(c *gin.Context) {
	notes, errDetail := b.Processor.ListMyNotes(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, notes)
}

func (b *backend) handleCreateNote(c *gin.Context) {
	var req model.RequestCreateNote
	if !b.bindJSON(c, &req) {
		return
	}
	note, errDetail := b.Processor.CreateMyNote(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Creating a note in novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, note)
}

func (b *backend) handleGetNote(c *gin.Context) {
	note, errDetail := b.Processor.GetMyNote(currentUser(c).ID, c.Param("novelId"), c.Param("noteId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, note)
}

func (b *backend) handleUpdateNote(c *gin.Context) {
	var req model.RequestNote
	if !b.bindJSON(c, &req) {
		return
	}
	note, errDetail := b.Processor.UpdateMyNote(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("noteId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving note %s failed: %s", c.Param("noteId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, note)
}

func (b *backend) handleDeleteNote(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyNote(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("noteId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}
