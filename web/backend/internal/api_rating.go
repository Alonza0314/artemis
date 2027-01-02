package internal

import (
	"backend/model"
	"net/http"
	"time"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): the star ratings of listed
// novels, see docs/ratings.md
func (b *backend) getRatingRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "RateNovel",
			Method:      http.MethodPut,
			Pattern:     "/novels/:novelId/rating",
			HandlerFunc: withLogging("RateNovel", b.AccLog, b.handleRateNovel),
		},
		{
			Name:        "UnrateNovel",
			Method:      http.MethodDelete,
			Pattern:     "/novels/:novelId/rating",
			HandlerFunc: withLogging("UnrateNovel", b.AccLog, b.handleUnrateNovel),
		},
	}
}

func (b *backend) handleRateNovel(c *gin.Context) {
	var req model.RequestRating
	if !b.bindJSON(c, &req) {
		return
	}
	res, errDetail := b.Processor.RateNovel(currentUser(c).ID, c.Param("novelId"), req.Stars, time.Now())
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (b *backend) handleUnrateNovel(c *gin.Context) {
	res, errDetail := b.Processor.UnrateNovel(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, res)
}
