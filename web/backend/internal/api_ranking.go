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
			Name:        "GetNovelRanking",
			Method:      http.MethodGet,
			Pattern:     "/rankings/novels",
			HandlerFunc: withLogging("GetNovelRanking", b.AccLog, b.handleGetNovelRanking),
		},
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

// rankingQuery reads and checks page and pageSize; false when it has
// answered 400.
func rankingQuery(c *gin.Context) (processor.RankingQuery, bool) {
	page, ok := queryInt(c, "page")
	if !ok {
		return processor.RankingQuery{}, false
	}
	pageSize, ok := queryInt(c, "pageSize")
	if !ok {
		return processor.RankingQuery{}, false
	}
	q := processor.RankingQuery{Page: page, PageSize: pageSize}
	if errDetail := processor.NormalizeRankingQuery(&q); errDetail != nil {
		abortWithError(c, errDetail)
		return q, false
	}
	return q, true
}

// 書月榜: GET /api/rankings/novels?board=readers
func (b *backend) handleGetNovelRanking(c *gin.Context) {
	board, errDetail := processor.ParseNovelRankingBoard(c.Query("board"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	q, ok := rankingQuery(c)
	if !ok {
		return
	}
	res, errDetail := b.Processor.GetNovelRanking(board, q)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (b *backend) handleGetRanking(track model.LevelTrack) gin.HandlerFunc {
	return func(c *gin.Context) {
		q, ok := rankingQuery(c)
		if !ok {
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
