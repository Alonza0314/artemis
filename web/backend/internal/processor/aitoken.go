package processor

import (
	"backend/internal/context"
	"backend/model"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// AI access token rules. Lengths count runes.
const (
	aiTokenSecretPrefix  = "artm_"
	aiTokenPrefixLen     = 9 // "artm_" + 4 characters of the random part
	maxAiTokenNameLen    = 50
	maxAiTokenExpiryDays = 365
	maxAiTokenNovels     = 50
	// LastUsedAt is written at most this often per token
	aiTokenTouchInterval = time.Minute
)

// hashAiTokenSecret returns the SHA-256 hex of secret, as stored.
func hashAiTokenSecret(secret string) string {
	sum := sha256.Sum256([]byte(secret))
	return hex.EncodeToString(sum[:])
}

// newAiTokenSecret returns "artm_" + 32 random bytes base64url (no padding).
func newAiTokenSecret() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return aiTokenSecretPrefix + base64.RawURLEncoding.EncodeToString(b), nil
}

func errAiTokenNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeAiTokenNotFound, "AI token not found")
}

func errInvalidAiToken(field, format string, args ...any) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidAiToken, "Invalid AI token: "+fmt.Sprintf(format, args...))
	e.Field = field
	return e
}

// ListMyAiTokens returns userID's AI access tokens, oldest first.
func (p *Processor) ListMyAiTokens(userID string) ([]model.AiToken, *model.ErrorDetail) {
	recs, err := p.ListApiTokens(userID)
	if err != nil {
		p.ProcLog.Errorf("Failed to list AI tokens of %s: %v", userID, err)
		return nil, errInternal("Failed to load AI tokens")
	}
	tokens := make([]model.AiToken, 0, len(recs))
	for _, r := range recs {
		tokens = append(tokens, r.ToModel())
	}
	return tokens, nil
}

// CreateMyAiToken validates req and creates an AI access token of userID.
// The secret is only in the answer; only its hash is stored.
func (p *Processor) CreateMyAiToken(userID string, req *model.RequestCreateAiToken) (*model.CreatedAiToken, *model.ErrorDetail) {
	name := strings.TrimSpace(req.Name)
	if n := runeLen(name); n == 0 || n > maxAiTokenNameLen {
		return nil, errInvalidAiToken("name", "name must be 1-%d characters", maxAiTokenNameLen)
	}
	if req.ExpiresInDays < 0 || req.ExpiresInDays > maxAiTokenExpiryDays {
		return nil, errInvalidAiToken("expiresInDays", "expiresInDays must be 0-%d", maxAiTokenExpiryDays)
	}
	novelIDs := []string{}
	if !req.AllNovels {
		seen := make(map[string]struct{}, len(req.NovelIDs))
		for _, id := range req.NovelIDs {
			if _, dup := seen[id]; dup {
				continue
			}
			seen[id] = struct{}{}
			novelIDs = append(novelIDs, id)
		}
		if n := len(novelIDs); n == 0 || n > maxAiTokenNovels {
			return nil, errInvalidAiToken("novelIds", "a token for some novels needs 1-%d novels", maxAiTokenNovels)
		}
		for _, id := range novelIDs {
			if _, errDetail := p.ownedNovel(userID, id); errDetail != nil {
				if errDetail.Code == model.ErrCodeNovelNotFound {
					return nil, errInvalidAiToken("novelIds", "%q is not one of your novels", id)
				}
				return nil, errDetail
			}
		}
	}

	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate AI token id: %v", err)
		return nil, errInternal("Failed to create AI token")
	}
	secret, err := newAiTokenSecret()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate AI token secret: %v", err)
		return nil, errInternal("Failed to create AI token")
	}
	now := time.Now().UTC()
	rec := &context.ApiTokenRecord{
		ID:        id,
		UserID:    userID,
		Name:      name,
		Prefix:    secret[:aiTokenPrefixLen],
		TokenHash: hashAiTokenSecret(secret),
		AllNovels: req.AllNovels,
		NovelIDs:  novelIDs,
		CreatedAt: now,
	}
	if req.ExpiresInDays > 0 {
		expires := now.Add(time.Duration(req.ExpiresInDays) * 24 * time.Hour)
		rec.ExpiresAt = &expires
	}
	if err := p.CreateApiToken(rec); err != nil {
		switch {
		case errors.Is(err, context.ErrUserNotFound):
			return nil, errUserNotFound()
		case errors.Is(err, context.ErrTooManyApiTokens):
			return nil, newError(http.StatusBadRequest, model.ErrCodeAiTokenLimit,
				fmt.Sprintf("You can have at most %d AI tokens", context.MaxApiTokensPerUser))
		}
		p.ProcLog.Errorf("Failed to store AI token of %s: %v", userID, err)
		return nil, errInternal("Failed to create AI token")
	}
	return &model.CreatedAiToken{Token: rec.ToModel(), Secret: secret}, nil
}

// DeleteMyAiToken revokes tokenID of userID; it stops working at once.
func (p *Processor) DeleteMyAiToken(userID, tokenID string) *model.ErrorDetail {
	if err := p.DeleteApiToken(userID, tokenID); err != nil {
		if errors.Is(err, context.ErrApiTokenNotFound) {
			return errAiTokenNotFound()
		}
		p.ProcLog.Errorf("Failed to delete AI token %s: %v", tokenID, err)
		return errInternal("Failed to delete AI token")
	}
	return nil
}

// AuthenticateAiToken checks an AI access token secret (the bearer token of
// the MCP endpoint) and returns its owner and the token. 401 UNAUTHORIZED
// when the secret is unknown, the token expired or the owner is gone or
// disabled; 403 NOT_AUTHOR when the owner turned the author area off. It
// updates the token's LastUsedAt at most once a minute (a failure there is
// only logged).
func (p *Processor) AuthenticateAiToken(secret string) (*model.User, *context.ApiTokenRecord, *model.ErrorDetail) {
	if !strings.HasPrefix(secret, aiTokenSecretPrefix) {
		return nil, nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Invalid AI token")
	}
	token, err := p.GetApiTokenByHash(hashAiTokenSecret(secret))
	if err != nil {
		if errors.Is(err, context.ErrApiTokenNotFound) {
			return nil, nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "Invalid AI token")
		}
		p.ProcLog.Errorf("Failed to look up an AI token: %v", err)
		return nil, nil, errInternal("Failed to check AI token")
	}
	now := time.Now().UTC()
	if token.ExpiresAt != nil && !now.Before(*token.ExpiresAt) {
		return nil, nil, newError(http.StatusUnauthorized, model.ErrCodeUnauthorized, "AI token expired")
	}
	// AI tokens are revoked one by one (or by expiry), not by the sign-in
	// token version: changing the password keeps the agents connected
	record, errDetail := p.activeUser(token.UserID)
	if errDetail != nil {
		return nil, nil, errDetail
	}
	view := record.ToModel()
	user := &view
	if !user.IsAuthor {
		return nil, nil, newError(http.StatusForbidden, model.ErrCodeNotAuthor, "The author area is not turned on")
	}
	if token.LastUsedAt == nil || now.Sub(*token.LastUsedAt) >= aiTokenTouchInterval {
		if err := p.TouchApiToken(token.UserID, token.ID, now); err != nil {
			p.ProcLog.Warnf("Failed to update last use of AI token %s: %v", token.ID, err)
		} else {
			token.LastUsedAt = &now
		}
	}
	return user, token, nil
}

// TokenAllowsNovel reports whether token may access novelID: a token for all
// novels allows every novel of its owner (ownership is still checked by the
// processor methods), otherwise only its listed novels. A token whose listed
// novels were all deleted allows nothing.
func TokenAllowsNovel(token *context.ApiTokenRecord, novelID string) bool {
	return token != nil && token.AllowsNovel(novelID)
}
