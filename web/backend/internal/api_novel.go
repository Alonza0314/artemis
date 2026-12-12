package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/novels, for authors only (requireAuthor). A novel
// that is not the caller's answers 404 NOVEL_NOT_FOUND, like a missing one.
func (b *backend) getNovelRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListMyNovels",
			Method:      http.MethodGet,
			Pattern:     "",
			HandlerFunc: withLogging("ListMyNovels", b.NovLog, b.handleListMyNovels),
		},
		{
			Name:        "CreateNovel",
			Method:      http.MethodPost,
			Pattern:     "",
			HandlerFunc: withLogging("CreateNovel", b.NovLog, b.handleCreateNovel),
		},
		{
			Name:        "GetMyNovel",
			Method:      http.MethodGet,
			Pattern:     "/:novelId",
			HandlerFunc: withLogging("GetMyNovel", b.NovLog, b.handleGetMyNovel),
		},
		{
			Name:        "UpdateMyNovel",
			Method:      http.MethodPut,
			Pattern:     "/:novelId",
			HandlerFunc: withLogging("UpdateMyNovel", b.NovLog, b.handleUpdateMyNovel),
		},
		{
			Name:        "DeleteMyNovel",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId",
			HandlerFunc: withLogging("DeleteMyNovel", b.NovLog, b.handleDeleteMyNovel),
		},
		{
			Name:        "ListCharacters",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/characters",
			HandlerFunc: withLogging("ListCharacters", b.NovLog, b.handleListCharacters),
		},
		{
			Name:        "CreateCharacter",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/characters",
			HandlerFunc: withLogging("CreateCharacter", b.NovLog, b.handleCreateCharacter),
		},
		{
			Name:        "UpdateCharacter",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/characters/:characterId",
			HandlerFunc: withLogging("UpdateCharacter", b.NovLog, b.handleUpdateCharacter),
		},
		{
			Name:        "DeleteCharacter",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/characters/:characterId",
			HandlerFunc: withLogging("DeleteCharacter", b.NovLog, b.handleDeleteCharacter),
		},
		{
			Name:        "GetOutline",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/outline",
			HandlerFunc: withLogging("GetOutline", b.NovLog, b.handleGetOutline),
		},
		{
			Name:        "UpdateOutline",
			Method:      http.MethodPut,
			Pattern:     "/:novelId/outline",
			HandlerFunc: withLogging("UpdateOutline", b.NovLog, b.handleUpdateOutline),
		},
	}
}

// bindJSON decodes the body into v, answering 400 INVALID_REQUEST on failure.
func (b *backend) bindJSON(c *gin.Context, v any) bool {
	if err := c.ShouldBindJSON(v); err != nil {
		b.NovLog.Warnf("Invalid request body from %s: %v", c.ClientIP(), err)
		abortWithError(c, errBadRequest("Invalid request"))
		return false
	}
	return true
}

func (b *backend) handleListMyNovels(c *gin.Context) {
	novels, errDetail := b.Processor.ListMyNovels(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, novels)
}

func (b *backend) handleCreateNovel(c *gin.Context) {
	var req model.RequestCreateNovel
	if !b.bindJSON(c, &req) {
		return
	}
	novel, errDetail := b.Processor.CreateMyNovel(processor.AuthorActor(currentUser(c).ID), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Creating a novel failed: %s", errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, novel)
}

func (b *backend) handleGetMyNovel(c *gin.Context) {
	novel, errDetail := b.Processor.GetMyNovel(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, novel)
}

func (b *backend) handleUpdateMyNovel(c *gin.Context) {
	var req model.RequestNovel
	if !b.bindJSON(c, &req) {
		return
	}
	novel, errDetail := b.Processor.UpdateMyNovel(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, novel)
}

func (b *backend) handleDeleteMyNovel(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyNovel(currentUser(c).ID, c.Param("novelId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleListCharacters(c *gin.Context) {
	characters, errDetail := b.Processor.ListMyCharacters(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, characters)
}

func (b *backend) handleCreateCharacter(c *gin.Context) {
	var req model.RequestCharacter
	if !b.bindJSON(c, &req) {
		return
	}
	character, errDetail := b.Processor.CreateMyCharacter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Creating a character in novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, character)
}

func (b *backend) handleUpdateCharacter(c *gin.Context) {
	var req model.RequestCharacter
	if !b.bindJSON(c, &req) {
		return
	}
	character, errDetail := b.Processor.UpdateMyCharacter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("characterId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving character %s failed: %s", c.Param("characterId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, character)
}

func (b *backend) handleDeleteCharacter(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyCharacter(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), c.Param("characterId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetOutline(c *gin.Context) {
	outline, errDetail := b.Processor.GetMyOutline(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, outline)
}

func (b *backend) handleUpdateOutline(c *gin.Context) {
	var req model.RequestOutline
	if !b.bindJSON(c, &req) {
		return
	}
	outline, errDetail := b.Processor.SaveMyOutline(processor.AuthorActor(currentUser(c).ID), c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Saving the outline of novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, outline)
}
