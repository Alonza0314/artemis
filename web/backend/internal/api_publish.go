package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"
	"strconv"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes under /api/me/novels/:novelId for review submissions and
// publishing, for authors only (requireAuthor). The AI has no way to these
// (no MCP tools).
func (b *backend) getPublishRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListSubmissions",
			Method:      http.MethodGet,
			Pattern:     "/:novelId/submissions",
			HandlerFunc: withLogging("ListSubmissions", b.NovLog, b.handleListSubmissions),
		},
		{
			Name:        "CreateSubmission",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/submissions",
			HandlerFunc: withLogging("CreateSubmission", b.NovLog, b.handleCreateSubmission),
		},
		{
			Name:        "WithdrawSubmission",
			Method:      http.MethodDelete,
			Pattern:     "/:novelId/submissions/:submissionId",
			HandlerFunc: withLogging("WithdrawSubmission", b.NovLog, b.handleWithdrawSubmission),
		},
		{
			Name:        "PublishChapters",
			Method:      http.MethodPost,
			Pattern:     "/:novelId/chapters/publish",
			HandlerFunc: withLogging("PublishChapters", b.NovLog, b.handlePublishChapters),
		},
	}
}

// public routes for any signed-in member (authGroup): explore and reading
func (b *backend) getExploreRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListPublicNovels",
			Method:      http.MethodGet,
			Pattern:     "/novels",
			HandlerFunc: withLogging("ListPublicNovels", b.NovLog, b.handleListPublicNovels),
		},
		{
			Name:        "GetPublicNovel",
			Method:      http.MethodGet,
			Pattern:     "/novels/:novelId",
			HandlerFunc: withLogging("GetPublicNovel", b.NovLog, b.handleGetPublicNovel),
		},
		{
			Name:        "GetPublicCover",
			Method:      http.MethodGet,
			Pattern:     "/novels/:novelId/cover",
			HandlerFunc: withLogging("GetPublicCover", b.NovLog, b.handleGetPublicCover),
		},
		{
			Name:        "GetPublicChapter",
			Method:      http.MethodGet,
			Pattern:     "/novels/:novelId/chapters/:chapterId",
			HandlerFunc: withLogging("GetPublicChapter", b.NovLog, b.handleGetPublicChapter),
		},
	}
}

// ---- author ----

func (b *backend) handleListSubmissions(c *gin.Context) {
	subs, errDetail := b.Processor.ListMySubmissions(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, subs)
}

func (b *backend) handleCreateSubmission(c *gin.Context) {
	var req model.RequestSubmission
	if !b.bindJSON(c, &req) {
		return
	}
	s, errDetail := b.Processor.SubmitMyChapters(currentUser(c).ID, c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Submitting chapters of novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	b.NovLog.Infof("Novel %s submitted %d chapters for review (submission %s)", s.NovelID, len(s.Items), s.ID)
	c.JSON(http.StatusCreated, s)
}

func (b *backend) handleWithdrawSubmission(c *gin.Context) {
	s, errDetail := b.Processor.WithdrawMySubmission(currentUser(c).ID, c.Param("novelId"), c.Param("submissionId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, s)
}

func (b *backend) handlePublishChapters(c *gin.Context) {
	var req model.RequestPublishChapters
	if !b.bindJSON(c, &req) {
		return
	}
	m, errDetail := b.Processor.PublishMyChapters(currentUser(c).ID, c.Param("novelId"), &req)
	if errDetail != nil {
		b.NovLog.Warnf("Publishing chapters of novel %s failed: %s", c.Param("novelId"), errDetail.Detail)
		abortWithError(c, errDetail)
		return
	}
	b.NovLog.Infof("Novel %s published %d chapters", c.Param("novelId"), len(req.ChapterIDs))
	c.JSON(http.StatusOK, m)
}

// ---- explore and reading ----

// queryInt reads the integer query parameter name (0 when absent); ok is
// false (and the request answered 400) when it is present but not a
// positive integer.
func queryInt(c *gin.Context, name string) (int, bool) {
	raw, present := c.GetQuery(name)
	if !present {
		return 0, true
	}
	v, err := strconv.Atoi(raw)
	if err != nil || v < 1 {
		abortWithError(c, errBadRequest(name+" must be a positive integer"))
		return 0, false
	}
	return v, true
}

func (b *backend) handleListPublicNovels(c *gin.Context) {
	page, ok := queryInt(c, "page")
	if !ok {
		return
	}
	pageSize, ok := queryInt(c, "pageSize")
	if !ok {
		return
	}
	q := processor.PublicNovelQuery{Page: page, PageSize: pageSize, Genre: c.Query("genre"), Q: c.Query("q"), AuthorID: c.Query("authorId")}
	if errDetail := processor.NormalizePublicNovelQuery(&q); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	res, errDetail := b.Processor.ListPublicNovels(q)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, res)
}

func (b *backend) handleGetPublicNovel(c *gin.Context) {
	n, errDetail := b.Processor.GetPublicNovel(currentUser(c).ID, c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, n)
}

func (b *backend) handleGetPublicCover(c *gin.Context) {
	cover, errDetail := b.Processor.GetPublicCover(c.Param("novelId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	serveCover(c, cover)
}

func (b *backend) handleGetPublicChapter(c *gin.Context) {
	ch, errDetail := b.Processor.GetPublicChapter(c.Param("novelId"), c.Param("chapterId"))
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, ch)
}
