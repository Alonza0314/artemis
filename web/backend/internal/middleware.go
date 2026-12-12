package internal

import (
	"backend/model"
	"net/http"
	"slices"
	"strings"

	"github.com/free-ran-ue/util"
	"github.com/gin-gonic/gin"
)

// gin context key of the signed-in *model.User, set by the auth middleware
const currentUserKey = "currentUser"

func errBadRequest(detail string) *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusBadRequest, Code: model.ErrCodeInvalidRequest, Detail: detail}
}

func errUnauthorized(detail string) *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: http.StatusUnauthorized, Code: model.ErrCodeUnauthorized, Detail: detail}
}

func abortWithError(c *gin.Context, e *model.ErrorDetail) {
	c.AbortWithStatusJSON(e.HttpStatus, e.Response())
}

// currentUser returns the signed-in user. Only call it from handlers behind
// the auth middleware.
func currentUser(c *gin.Context) *model.User {
	user, _ := c.MustGet(currentUserKey).(*model.User)
	return user
}

// addAuthMiddleware validates the JWT, then loads its user from the DB on
// every request, so a deleted or disabled account (401) and role changes take
// effect immediately. Roles are never read from the token.
func addAuthMiddleware(b *backend) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			abortWithError(c, errUnauthorized("Authorization header is required"))
			return
		}
		token, ok := strings.CutPrefix(authHeader, "Bearer ")
		if !ok || token == "" || strings.Contains(token, " ") {
			abortWithError(c, errUnauthorized("Authorization format must be Bearer <token>"))
			return
		}

		claims, err := util.ValidateJWT(token, b.jwt.secret)
		if err != nil {
			abortWithError(c, errUnauthorized("Invalid token: "+err.Error()))
			return
		}
		userID, _ := claims["sub"].(string)
		if userID == "" {
			abortWithError(c, errUnauthorized("Invalid token: missing subject"))
			return
		}

		user, errDetail := b.Processor.AuthenticateUser(userID)
		if errDetail != nil {
			abortWithError(c, errDetail)
			return
		}

		c.Set(currentUserKey, user)
		c.Next()
	}
}

// requireAdminRole lets only users with one of roles through (403 FORBIDDEN
// otherwise). Use it after the auth middleware.
func requireAdminRole(roles ...model.AdminRole) gin.HandlerFunc {
	return func(c *gin.Context) {
		if !slices.Contains(roles, currentUser(c).AdminRole) {
			abortWithError(c, &model.ErrorDetail{
				HttpStatus: http.StatusForbidden,
				Code:       model.ErrCodeForbidden,
				Detail:     "You do not have permission to do this",
			})
			return
		}
		c.Next()
	}
}

// requireAuthor lets only users with the author area turned on through (403
// NOT_AUTHOR otherwise). isAuthor comes from the DB user the auth middleware
// loaded, never from the token. Use it after the auth middleware.
func requireAuthor() gin.HandlerFunc {
	return func(c *gin.Context) {
		if !currentUser(c).IsAuthor {
			abortWithError(c, &model.ErrorDetail{
				HttpStatus: http.StatusForbidden,
				Code:       model.ErrCodeNotAuthor,
				Detail:     "The author area is not turned on",
			})
			return
		}
		c.Next()
	}
}
