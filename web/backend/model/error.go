package model

// ErrorCode is the stable, machine-readable error code the frontend translates.
// Keep in sync with ErrorCode in web/openapi.yaml.
type ErrorCode string

const (
	ErrCodeInvalidRequest          ErrorCode = "INVALID_REQUEST"
	ErrCodeInvalidCredentials      ErrorCode = "INVALID_CREDENTIALS"
	ErrCodeAccountDisabled         ErrorCode = "ACCOUNT_DISABLED"
	ErrCodeUsernameTaken           ErrorCode = "USERNAME_TAKEN"
	ErrCodeWrongPassword           ErrorCode = "WRONG_PASSWORD"
	ErrCodeUnauthorized            ErrorCode = "UNAUTHORIZED"
	ErrCodeForbidden               ErrorCode = "FORBIDDEN"
	ErrCodeUserNotFound            ErrorCode = "USER_NOT_FOUND"
	ErrCodeCannotModifySelf        ErrorCode = "CANNOT_MODIFY_SELF"
	ErrCodeLastManager             ErrorCode = "LAST_MANAGER"
	ErrCodeInvalidBackup           ErrorCode = "INVALID_BACKUP"
	ErrCodeBackupTooLarge          ErrorCode = "BACKUP_TOO_LARGE"
	ErrCodeNotAuthor               ErrorCode = "NOT_AUTHOR"
	ErrCodeAuthorProfileNotFound   ErrorCode = "AUTHOR_PROFILE_NOT_FOUND"
	ErrCodeAuthorNotFound          ErrorCode = "AUTHOR_NOT_FOUND"
	ErrCodeInvalidAuthorProfile    ErrorCode = "INVALID_AUTHOR_PROFILE"
	ErrCodePenNameTaken            ErrorCode = "PEN_NAME_TAKEN"
	ErrCodeNovelNotFound           ErrorCode = "NOVEL_NOT_FOUND"
	ErrCodeInvalidNovel            ErrorCode = "INVALID_NOVEL"
	ErrCodeCharacterNotFound       ErrorCode = "CHARACTER_NOT_FOUND"
	ErrCodeInvalidCharacter        ErrorCode = "INVALID_CHARACTER"
	ErrCodeInvalidOutline          ErrorCode = "INVALID_OUTLINE"
	ErrCodeOutlineConflict         ErrorCode = "OUTLINE_CONFLICT"
	ErrCodeNoteNotFound            ErrorCode = "NOTE_NOT_FOUND"
	ErrCodeInvalidNote             ErrorCode = "INVALID_NOTE"
	ErrCodeNoteConflict            ErrorCode = "NOTE_CONFLICT"
	ErrCodeAiTokenNotFound         ErrorCode = "AI_TOKEN_NOT_FOUND"
	ErrCodeInvalidAiToken          ErrorCode = "INVALID_AI_TOKEN"
	ErrCodeAiTokenLimit            ErrorCode = "AI_TOKEN_LIMIT"
	ErrCodeRevisionNotFound        ErrorCode = "REVISION_NOT_FOUND"
	ErrCodeRevisionNotRestorable   ErrorCode = "REVISION_NOT_RESTORABLE"
	ErrCodeInvalidCover            ErrorCode = "INVALID_COVER"
	ErrCodeCoverTooLarge           ErrorCode = "COVER_TOO_LARGE"
	ErrCodeCoverNotFound           ErrorCode = "COVER_NOT_FOUND"
	ErrCodeVolumeNotFound          ErrorCode = "VOLUME_NOT_FOUND"
	ErrCodeInvalidVolume           ErrorCode = "INVALID_VOLUME"
	ErrCodeVolumeNotEmpty          ErrorCode = "VOLUME_NOT_EMPTY"
	ErrCodeChapterNotFound         ErrorCode = "CHAPTER_NOT_FOUND"
	ErrCodeInvalidChapter          ErrorCode = "INVALID_CHAPTER"
	ErrCodeChapterConflict         ErrorCode = "CHAPTER_CONFLICT"
	ErrCodeManuscriptOrderMismatch ErrorCode = "MANUSCRIPT_ORDER_MISMATCH"
	ErrCodeChapterInReview         ErrorCode = "CHAPTER_IN_REVIEW"
	ErrCodeChapterNotSubmittable   ErrorCode = "CHAPTER_NOT_SUBMITTABLE"
	ErrCodeFirstChaptersTogether   ErrorCode = "FIRST_CHAPTERS_TOGETHER"
	ErrCodeInvalidSubmission       ErrorCode = "INVALID_SUBMISSION"
	ErrCodeSubmissionNotFound      ErrorCode = "SUBMISSION_NOT_FOUND"
	ErrCodeSubmissionClosed        ErrorCode = "SUBMISSION_CLOSED"
	ErrCodeChapterNotApproved      ErrorCode = "CHAPTER_NOT_APPROVED"
	ErrCodeInvalidReview           ErrorCode = "INVALID_REVIEW"
	ErrCodeReviewItemDecided       ErrorCode = "REVIEW_ITEM_DECIDED"
	ErrCodeReviewOwnNovel          ErrorCode = "REVIEW_OWN_NOVEL"
	ErrCodeInvalidShelf            ErrorCode = "INVALID_SHELF"
	ErrCodeShelfLimit              ErrorCode = "SHELF_LIMIT"
	ErrCodeShelfEntryNotFound      ErrorCode = "SHELF_ENTRY_NOT_FOUND"
	ErrCodeShelfGroupNotFound      ErrorCode = "SHELF_GROUP_NOT_FOUND"
	ErrCodeShelfGroupExists        ErrorCode = "SHELF_GROUP_EXISTS"
	ErrCodeShelfOrderMismatch      ErrorCode = "SHELF_ORDER_MISMATCH"
	ErrCodeMaintenance             ErrorCode = "MAINTENANCE"
	ErrCodeCsrfFailed              ErrorCode = "CSRF_FAILED"
	ErrCodeInvalidMaintenance      ErrorCode = "INVALID_MAINTENANCE"
	ErrCodeMaintenanceActive       ErrorCode = "MAINTENANCE_ACTIVE"
	ErrCodeTooManyRequests         ErrorCode = "TOO_MANY_REQUESTS"
	ErrCodeWeakPassword            ErrorCode = "WEAK_PASSWORD"
	ErrCodePasswordTooLong         ErrorCode = "PASSWORD_TOO_LONG"
	ErrCodeInternal                ErrorCode = "INTERNAL"
	// Google sign-in
	ErrCodeGoogleDisabled        ErrorCode = "GOOGLE_SIGN_IN_DISABLED"
	ErrCodeGoogleFailed          ErrorCode = "GOOGLE_SIGN_IN_FAILED"
	ErrCodeGoogleCancelled       ErrorCode = "GOOGLE_SIGN_IN_CANCELLED"
	ErrCodeGoogleExpired         ErrorCode = "GOOGLE_SIGN_IN_EXPIRED"
	ErrCodeGoogleLinkedElsewhere ErrorCode = "GOOGLE_LINKED_ELSEWHERE"
	ErrCodeGoogleAlreadyLinked   ErrorCode = "GOOGLE_ALREADY_LINKED"
	ErrCodeGoogleNotLinked       ErrorCode = "GOOGLE_NOT_LINKED"
	ErrCodeLastSignInMethod      ErrorCode = "LAST_SIGN_IN_METHOD"
)

// ErrorDetail is what the processor returns on failure.
type ErrorDetail struct {
	HttpStatus int
	Code       ErrorCode
	Detail     string
	// Field names the first invalid field (INVALID_AUTHOR_PROFILE,
	// INVALID_NOVEL, INVALID_CHARACTER, INVALID_NOTE, INVALID_AI_TOKEN,
	// INVALID_VOLUME, INVALID_CHAPTER, INVALID_REVIEW, INVALID_SHELF,
	// INVALID_MAINTENANCE, WEAK_PASSWORD, PASSWORD_TOO_LONG) or, for
	// INVALID_OUTLINE, "nodes", "edges" or the offending node / edge id; for
	// CHAPTER_NOT_SUBMITTABLE and CHAPTER_NOT_APPROVED the chapter id
	Field string
}

// Response turns the detail into the JSON error body.
func (e *ErrorDetail) Response() ErrorResponse {
	return ErrorResponse{Code: e.Code, Message: e.Detail, Field: e.Field}
}

// ErrorResponse is the JSON body of every error: {"code": ..., "message": ...},
// plus "field" for INVALID_AUTHOR_PROFILE, INVALID_NOVEL, INVALID_CHARACTER,
// INVALID_NOTE, INVALID_AI_TOKEN, INVALID_VOLUME, INVALID_CHAPTER,
// INVALID_SHELF and INVALID_OUTLINE.
type ErrorResponse struct {
	Code    ErrorCode `json:"code"`
	Message string    `json:"message"`
	Field   string    `json:"field,omitempty"`
}
