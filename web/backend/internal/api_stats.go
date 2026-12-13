package internal

import (
	"backend/internal/processor"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): recording reading and the
// home-page statistics
func (b *backend) getStatsRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "RecordChapterRead",
			Method:      http.MethodPost,
			Pattern:     "/novels/:novelId/chapters/:chapterId/read",
			HandlerFunc: withLogging("RecordChapterRead", b.NovLog, b.handleRecordChapterRead),
		},
		{
			Name:        "GetMyStats",
			Method:      http.MethodGet,
			Pattern:     "/me/stats",
			HandlerFunc: withLogging("GetMyStats", b.AccLog, b.handleGetMyStats),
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
