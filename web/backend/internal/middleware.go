package internal

import (
	"backend/internal/processor"
	"backend/model"
	"math"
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

// userFromRequest validates the JWT in the session cookie, then loads its
// user from the DB, so a deleted or disabled account (401) and role changes
// take effect immediately. Roles are never read from the token.
func (b *backend) userFromRequest(c *gin.Context) (*model.User, *model.ErrorDetail) {
	token, err := c.Cookie(sessionCookie)
	if err != nil || strings.TrimSpace(token) == "" {
		return nil, errUnauthorized("Not signed in (no session cookie)")
	}

	claims, err := util.ValidateJWT(token, b.jwt.secret)
	if err != nil {
		return nil, errUnauthorized("Invalid token: " + err.Error())
	}
	userID, _ := claims["sub"].(string)
	if userID == "" {
		return nil, errUnauthorized("Invalid token: missing subject")
	}
	tokenVersion, ok := tokenVersionOf(claims)
	if !ok {
		return nil, errUnauthorized("Invalid token: malformed token version")
	}

	return b.Processor.AuthenticateUser(userID, tokenVersion)
}

// tokenVersionOf reads the token version claim: absent (a token issued
// before the claim existed) is version 0, so sessions survive the upgrade;
// anything but a non-negative whole number is malformed.
func tokenVersionOf(claims map[string]any) (int64, bool) {
	raw, exists := claims[processor.TokenVersionClaim]
	if !exists {
		return 0, true
	}
	v, ok := raw.(float64)
	if !ok || v < 0 || v != math.Trunc(v) || v > math.MaxInt64/2 {
		return 0, false
	}
	return int64(v), true
}

// addAuthMiddleware lets only requests with a valid session of an existing,
// enabled user through (401 otherwise), checks the CSRF token of a
// state-changing request (403 CSRF_FAILED) and puts that user, loaded from
// the DB on every request, in the context.
func addAuthMiddleware(b *backend) gin.HandlerFunc {
	return func(c *gin.Context) {
		user, errDetail := b.userFromRequest(c)
		if errDetail != nil {
			abortWithError(c, errDetail)
			return
		}
		if errDetail := b.checkCsrf(c, user.ID); errDetail != nil {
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
