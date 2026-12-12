package processor

import (
	"backend/model"
	"net/http"
)

func newError(status int, code model.ErrorCode, detail string) *model.ErrorDetail {
	return &model.ErrorDetail{HttpStatus: status, Code: code, Detail: detail}
}

func errInvalidRequest(detail string) *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeInvalidRequest, detail)
}

func errInternal(detail string) *model.ErrorDetail {
	return newError(http.StatusInternalServerError, model.ErrCodeInternal, detail)
}

func errUserNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeUserNotFound, "User not found")
}
