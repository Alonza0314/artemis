package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): the rankings (排行區)
func (b *backend) getRankingRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "GetAuthorRanking",
			Method:      http.MethodGet,
			Pattern:     "/rankings/authors",
			HandlerFunc: withLogging("GetAuthorRanking", b.AccLog, b.handleGetRanking(model.LevelTrackAuthor)),
		},
		{
			Name:        "GetReaderRanking",
			Method:      http.MethodGet,
			Pattern:     "/rankings/readers",
			HandlerFunc: withLogging("GetReaderRanking", b.AccLog, b.handleGetRanking(model.LevelTrackReader)),
		},
	}
}

func (b *backend) handleGetRanking(track model.LevelTrack) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, ok := queryInt(c, "page")
		if !ok {
			return
		}
		pageSize, ok := queryInt(c, "pageSize")
		if !ok {
			return
		}
		q := processor.RankingQuery{Page: page, PageSize: pageSize}
		if errDetail := processor.NormalizeRankingQuery(&q); errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		res, errDetail := b.Processor.GetRanking(currentUser(c).ID, track, q)
		if errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		c.JSON(http.StatusOK, res)
	}
}
