package internal

import (
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): the member's own bookshelf
func (b *backend) getShelfRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetMyShelf",
			Method:      http.MethodGet,
			Pattern:     "/me/shelf",
			HandlerFunc: withLogging("GetMyShelf", b.AccLog, b.handleGetMyShelf),
		},
		{
			Name:        "PutShelfNovel",
			Method:      http.MethodPut,
			Pattern:     "/me/shelf/novels/:novelId",
			HandlerFunc: withLogging("PutShelfNovel", b.AccLog, b.handlePutShelfNovel),
		},
		{
			Name:        "RemoveShelfNovel",
			Method:      http.MethodDelete,
			Pattern:     "/me/shelf/novels/:novelId",
			HandlerFunc: withLogging("RemoveShelfNovel", b.AccLog, b.handleRemoveShelfNovel),
		},
		{
			Name:        "CreateShelfGroup",
			Method:      http.MethodPost,
			Pattern:     "/me/shelf/groups",
			HandlerFunc: withLogging("CreateShelfGroup", b.AccLog, b.handleCreateShelfGroup),
		},
		{
			// a static segment wins over :groupId in gin's router
			Name:        "ReorderShelfGroups",
			Method:      http.MethodPut,
			Pattern:     "/me/shelf/groups/order",
			HandlerFunc: withLogging("ReorderShelfGroups", b.AccLog, b.handleReorderShelfGroups),
		},
		{
			Name:        "RenameShelfGroup",
			Method:      http.MethodPut,
			Pattern:     "/me/shelf/groups/:groupId",
			HandlerFunc: withLogging("RenameShelfGroup", b.AccLog, b.handleRenameShelfGroup),
		},
		{
			Name:        "DeleteShelfGroup",
			Method:      http.MethodDelete,
			Pattern:     "/me/shelf/groups/:groupId",
			HandlerFunc: withLogging("DeleteShelfGroup", b.AccLog, b.handleDeleteShelfGroup),
		},
	}
}

func (b *backend) handleGetMyShelf(c *gin.Context) {
	shelf, errDetail := b.Processor.GetMyShelf(currentUser(c).ID)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, shelf)
}

func (b *backend) handlePutShelfNovel(c *gin.Context) {
	// the body is optional: none means ungrouped
	var req model.RequestShelfEntry
	if c.Request.ContentLength != 0 && !b.bindJSON(c, &req) {
		return
	}
	item, added, errDetail := b.Processor.PutMyShelfNovel(currentUser(c).ID, c.Param("novelId"), &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	if added {
		c.JSON(http.StatusCreated, item)
		return
	}
	c.JSON(http.StatusOK, item)
}

func (b *backend) handleRemoveShelfNovel(c *gin.Context) {
	if errDetail := b.Processor.RemoveMyShelfNovel(currentUser(c).ID, c.Param("novelId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleCreateShelfGroup(c *gin.Context) {
	var req model.RequestShelfGroup
	if !b.bindJSON(c, &req) {
		return
	}
	g, errDetail := b.Processor.CreateMyShelfGroup(currentUser(c).ID, &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusCreated, g)
}

func (b *backend) handleRenameShelfGroup(c *gin.Context) {
	var req model.RequestShelfGroup
	if !b.bindJSON(c, &req) {
		return
	}
	g, errDetail := b.Processor.RenameMyShelfGroup(currentUser(c).ID, c.Param("groupId"), &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, g)
}

func (b *backend) handleDeleteShelfGroup(c *gin.Context) {
	if errDetail := b.Processor.DeleteMyShelfGroup(currentUser(c).ID, c.Param("groupId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleReorderShelfGroups(c *gin.Context) {
	var req model.RequestShelfGroupOrder
	if !b.bindJSON(c, &req) {
		return
	}
	groups, errDetail := b.Processor.ReorderMyShelfGroups(currentUser(c).ID, &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, groups)
}
