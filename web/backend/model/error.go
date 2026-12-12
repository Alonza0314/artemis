package model

// ErrorCode is the stable, machine-readable error code the frontend translates.
// Keep in sync with ErrorCode in web/openapi.yaml.
type ErrorCode string

const (
	ErrCodeInvalidRequest        ErrorCode = "INVALID_REQUEST"
	ErrCodeInvalidCredentials    ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeAccountDisabled       ErrorCode = "ACCOUNT_DISABLED"
	ErrCodeUsernameTaken         ErrorCode = "USERNAME_TAKEN"
	ErrCodeWrongPassword         ErrorCode = "WRONG_PASSWORD"
	ErrCodeUnauthorized          ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden             ErrorCode = "FORBIDDEN"
	ErrCodeUserNotFound          ErrorCode = "USER_NOT_FOUND"
	ErrCodeCannotModifySelf      ErrorCode = "CANNOT_MODIFY_SELF"
	ErrCodeLastManager           ErrorCode = "LAST_MANAGER"
	ErrCodeInvalidBackup         ErrorCode = "INVALID_BACKUP"
	ErrCodeBackupTooLarge        ErrorCode = "BACKUP_TOO_LARGE"
	ErrCodeNotAuthor             ErrorCode = "NOT_AUTHOR"
	ErrCodeAuthorProfileNotFound ErrorCode = "AUTHOR_PROFILE_NOT_FOUND"
	ErrCodeAuthorNotFound        ErrorCode = "AUTHOR_NOT_FOUND"
	ErrCodeInvalidAuthorProfile  ErrorCode = "INVALID_AUTHOR_PROFILE"
	ErrCodePenNameTaken          ErrorCode = "PEN_NAME_TAKEN"
	ErrCodeNovelNotFound         ErrorCode = "NOVEL_NOT_FOUND"
	ErrCodeInvalidNovel          ErrorCode = "INVALID_NOVEL"
	ErrCodeCharacterNotFound     ErrorCode = "CHARACTER_NOT_FOUND"
	ErrCodeInvalidCharacter      ErrorCode = "INVALID_CHARACTER"
	ErrCodeInvalidOutline        ErrorCode = "INVALID_OUTLINE"
	ErrCodeOutlineConflict       ErrorCode = "OUTLINE_CONFLICT"
	ErrCodeNoteNotFound          ErrorCode = "NOTE_NOT_FOUND"
	ErrCodeInvalidNote           ErrorCode = "INVALID_NOTE"
	ErrCodeNoteConflict          ErrorCode = "NOTE_CONFLICT"
	ErrCodeAiTokenNotFound       ErrorCode = "AI_TOKEN_NOT_FOUND"
	ErrCodeInvalidAiToken        ErrorCode = "INVALID_AI_TOKEN"
	ErrCodeAiTokenLimit          ErrorCode = "AI_TOKEN_LIMIT"
	ErrCodeRevisionNotFound      ErrorCode = "REVISION_NOT_FOUND"
	ErrCodeRevisionNotRestorable ErrorCode = "REVISION_NOT_RESTORABLE"
	ErrCodeInternal              ErrorCode = "INTERNAL"
)

// ErrorDetail is what the processor returns on failure.
type ErrorDetail struct {
	HttpStatus int
	Code       ErrorCode
	Detail     string
	// Field names the first invalid field (INVALID_AUTHOR_PROFILE,
	// INVALID_NOVEL, INVALID_CHARACTER, INVALID_NOTE, INVALID_AI_TOKEN) or, for INVALID_OUTLINE, "nodes",
	// "edges" or the offending node / edge id
	Field string
}

// Response turns the detail into the JSON error body.
func (e *ErrorDetail) Response() ErrorResponse {
	return ErrorResponse{Code: e.Code, Message: e.Detail, Field: e.Field}
}

// ErrorResponse is the JSON body of every error: {"code": ..., "message": ...},
// plus "field" for INVALID_AUTHOR_PROFILE, INVALID_NOVEL, INVALID_CHARACTER,
// INVALID_NOTE, INVALID_AI_TOKEN and INVALID_OUTLINE.
type ErrorResponse struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Field   string    `json:"field,omitempty"`
}
