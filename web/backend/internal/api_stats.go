package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): recording reading and where
// the member left off, the home-page statistics and the member's levels
func (b *backend) getStatsRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "RecordChapterRead",
			Method:      http.MethodPost,
			Pattern:     "/novels/:novelId/chapters/:chapterId/read",
			HandlerFunc: withLogging("RecordChapterRead", b.NovLog, b.handleRecordChapterRead),
		},
		{
			Name:        "SaveReadingPosition",
			Method:      http.MethodPut,
			Pattern:     "/novels/:novelId/position",
			HandlerFunc: withLogging("SaveReadingPosition", b.NovLog, b.handleSaveReadingPosition),
		},
		{
			Name:        "GetMyStats",
			Method:      http.MethodGet,
			Pattern:     "/me/stats",
			HandlerFunc: withLogging("GetMyStats", b.AccLog, b.handleGetMyStats),
		},
		{
			Name:        "GetMyLevels",
			Method:      http.MethodGet,
			Pattern:     "/me/levels",
			HandlerFunc: withLogging("GetMyLevels", b.AccLog, b.handleGetMyLevels),
		},
	}
}

func (b *backend) handleRecordChapterRead(c *gin.Context) {
	if errDetail := b.Processor.ReadChapter(currentUser(c).ID, c.Param("novelId"), c.Param("chapterId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleSaveReadingPosition(c *gin.Context) {
	var req model.SaveReadingPositionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		abortWithError(c, errBadRequest("Invalid request body: chapterId (string) and progress (0..1) are required"))
		return
	}
	if errDetail := b.Processor.SaveMyReadingPosition(currentUser(c).ID, c.Param("novelId"), &req); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}

func (b *backend) handleGetMyStats(c *gin.Context) {
	days, ok := queryInt(c, "days")
	if !ok {
		return
	}
	days, errDetail := processor.NormalizeStatsDays(days)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	stats, errDetail := b.Processor.GetMyStats(currentUser(c), days)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, stats)
}

func (b *backend) handleGetMyLevels(c *gin.Context) {
	levels, errDetail := b.Processor.GetMyLevels(currentUser(c))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, levels)
}
