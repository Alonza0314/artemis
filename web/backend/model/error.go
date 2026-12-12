package model

// ErrorCode is the stable, machine-readable error code the frontend translates.
// Keep in sync with ErrorCode in web/openapi.yaml.
type ErrorCode string

const (
	ErrCodeInvalidRequest     ErrorCode = "INVALID_REQUEST"
	ErrCodeInvalidCredentials ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeAccountDisabled    ErrorCode = "ACCOUNT_DISABLED"
	ErrCodeUsernameTaken      ErrorCode = "USERNAME_TAKEN"
	ErrCodeWrongPassword      ErrorCode = "WRONG_PASSWORD"
	ErrCodeUnauthorized       ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden          ErrorCode = "FORBIDDEN"
	ErrCodeUserNotFound       ErrorCode = "USER_NOT_FOUND"
	ErrCodeCannotModifySelf   ErrorCode = "CANNOT_MODIFY_SELF"
	ErrCodeLastManager        ErrorCode = "LAST_MANAGER"
	ErrCodeInvalidBackup      ErrorCode = "INVALID_BACKUP"
	ErrCodeBackupTooLarge     ErrorCode = "BACKUP_TOO_LARGE"
	ErrCodeInternal           ErrorCode = "INTERNAL"
)

// ErrorDetail is what the processor returns on failure.
type ErrorDetail struct {
	HttpStatus int
	Code       ErrorCode
	Detail     string
}

// Response turns the detail into the JSON error body.
func (e *ErrorDetail) Response() ErrorResponse {
	return ErrorResponse{Code: e.Code, Message: e.Detail}
}

// ErrorResponse is the JSON body of every error: {"code": ..., "message": ...}.
type ErrorResponse struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
}
