package internal

import (
	"backend/internal/processor"
	"backend/model"
	"net/http"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// routes for any signed-in member (authGroup): the comments (評論) of listed
// novels and their published chapters, see docs/comments.md
func (b *backend) getCommentRoutes() util.Routes {
	return util.Routes{
		{
			Name:        "ListNovelComments",
			Method:      http.MethodGet,
			Pattern:     "/novels/:novelId/comments",
			HandlerFunc: withLogging("ListNovelComments", b.AccLog, b.handleListComments(false)),
		},
		{
			Name:        "CreateNovelComment",
			Method:      http.MethodPost,
			Pattern:     "/novels/:novelId/comments",
			HandlerFunc: withLogging("CreateNovelComment", b.AccLog, b.handleCreateComment(false)),
		},
		{
			Name:        "ListChapterComments",
			Method:      http.MethodGet,
			Pattern:     "/novels/:novelId/chapters/:chapterId/comments",
			HandlerFunc: withLogging("ListChapterComments", b.AccLog, b.handleListComments(true)),
		},
		{
			Name:        "CreateChapterComment",
			Method:      http.MethodPost,
			Pattern:     "/novels/:novelId/chapters/:chapterId/comments",
			HandlerFunc: withLogging("CreateChapterComment", b.AccLog, b.handleCreateComment(true)),
		},
		{
			Name:        "UpdateComment",
			Method:      http.MethodPatch,
			Pattern:     "/comments/:commentId",
			HandlerFunc: withLogging("UpdateComment", b.AccLog, b.handleUpdateComment),
		},
		{
			Name:        "DeleteComment",
			Method:      http.MethodDelete,
			Pattern:     "/comments/:commentId",
			HandlerFunc: withLogging("DeleteComment", b.AccLog, b.handleDeleteComment),
		},
	}
}

// commentChapter is the chapter of the thread: "" for the novel's own.
func commentChapter(c *gin.Context, chapter bool) string {
	if !chapter {
		return ""
	}
	return c.Param("chapterId")
}

func (b *backend) handleListComments(chapter bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		page, ok := queryInt(c, "page")
		if !ok {
			return
		}
		pageSize, ok := queryInt(c, "pageSize")
		if !ok {
			return
		}
		q := processor.CommentQuery{Page: page, PageSize: pageSize}
		if errDetail := processor.NormalizeCommentQuery(&q); errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		res, errDetail := b.Processor.ListThreadComments(currentUser(c), c.Param("novelId"), commentChapter(c, chapter), q)
		if errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		c.JSON(http.StatusOK, res)
	}
}

func (b *backend) handleCreateComment(chapter bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		var req model.RequestComment
		if !b.bindJSON(c, &req) {
			return
		}
		user := currentUser(c)
		if ok, wait := b.limits.commentUser.allow(user.ID); !ok {
			abortTooManyRequests(c, wait)
			return
		}
		comment, errDetail := b.Processor.PostComment(user, c.Param("novelId"), commentChapter(c, chapter), &req)
		if errDetail != nil {
			// a refused comment does not count against the limit
			b.limits.commentUser.undo(user.ID)
			abortWithError(c, errDetail)
			return
		}
		c.JSON(http.StatusCreated, comment)
	}
}

func (b *backend) handleUpdateComment(c *gin.Context) {
	var req model.RequestUpdateComment
	if !b.bindJSON(c, &req) {
		return
	}
	comment, errDetail := b.Processor.EditComment(currentUser(c), c.Param("commentId"), &req)
	if errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.JSON(http.StatusOK, comment)
}

func (b *backend) handleDeleteComment(c *gin.Context) {
	if errDetail := b.Processor.RemoveComment(currentUser(c), c.Param("commentId")); errDetail != nil {
		abortWithError(c, errDetail)
		return
	}
	c.Status(http.StatusNoContent)
}
