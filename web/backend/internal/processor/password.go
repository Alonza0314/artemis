package processor

import (
	"backend/model"
	"fmt"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	// MinPasswordRunes is the shortest password a user may set (characters,
	// so a Chinese password counts per character, not per byte).
	MinPasswordRunes = 8
	// MaxPasswordBytes is bcrypt's input limit: it ignores everything after
	// the first 72 bytes, so a longer password is refused rather than
	// silently truncated.
	MaxPasswordBytes = 72
)

// validateNewPassword checks a password the user is about to set (register,
// change password): 400 WEAK_PASSWORD when shorter than MinPasswordRunes
// characters (empty or only spaces included), 400 PASSWORD_TOO_LONG when over
// MaxPasswordBytes bytes in UTF-8. field names the request field. Signing in
// never checks this, so older, shorter passwords keep working.
func validateNewPassword(password, field string) *model.ErrorDetail {
	if utf8.RuneCountInString(password) < MinPasswordRunes || strings.TrimSpace(password) == "" {
		e := newError(http.StatusBadRequest, model.ErrCodeWeakPassword,
			fmt.Sprintf("Password must be at least %d characters (and at most %d bytes)", MinPasswordRunes, MaxPasswordBytes))
		e.Field = field
		return e
	}
	if len(password) > MaxPasswordBytes {
		e := newError(http.StatusBadRequest, model.ErrCodePasswordTooLong,
			fmt.Sprintf("Password must be at most %d bytes in UTF-8 (and at least %d characters)", MaxPasswordBytes, MinPasswordRunes))
		e.Field = field
		return e
	}
	return nil
}
