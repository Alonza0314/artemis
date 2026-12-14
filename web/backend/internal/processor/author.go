package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"net/mail"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"
)

// Author profile limits. Lengths count runes, not bytes.
const (
	maxPenNameLen      = 30
	maxBioLen          = 1000
	maxAnnouncementLen = 200
	maxGenres          = 5
	maxLinks           = 5
	maxLinkLabelLen    = 30
	maxLinkURLLen      = 300
)

// authorProfileFieldError names the first invalid field of an author profile.
type authorProfileFieldError struct {
	field  string
	reason string
}

func (e *authorProfileFieldError) Error() string {
	return e.field + ": " + e.reason
}

func fieldError(field, format string, args ...any) *authorProfileFieldError {
	return &authorProfileFieldError{field: field, reason: fmt.Sprintf(format, args...)}
}

// normalizeAuthorProfile validates in and returns it with every value
// trimmed and Genres / Links never nil. The fields are checked in the order
// penName, bio, announcement, genres, contactEmail, links; the error names the
// first invalid one. The PUT and the backup restore share these rules.
func normalizeAuthorProfile(in *model.RequestAuthorProfile) (*model.RequestAuthorProfile, *authorProfileFieldError) {
	out := &model.RequestAuthorProfile{
		PenName:      strings.TrimSpace(in.PenName),
		Bio:          strings.TrimSpace(in.Bio),
		Announcement: strings.TrimSpace(in.Announcement),
		ContactEmail: strings.TrimSpace(in.ContactEmail),
		Genres:       []string{},
		Links:        []model.AuthorLink{},
	}

	if n := utf8.RuneCountInString(out.PenName); n == 0 || n > maxPenNameLen {
		return nil, fieldError("penName", "pen name must be 1-%d characters", maxPenNameLen)
	}
	if utf8.RuneCountInString(out.Bio) > maxBioLen {
		return nil, fieldError("bio", "bio must be at most %d characters", maxBioLen)
	}
	if utf8.RuneCountInString(out.Announcement) > maxAnnouncementLen {
		return nil, fieldError("announcement", "announcement must be at most %d characters", maxAnnouncementLen)
	}

	if len(in.Genres) > maxGenres {
		return nil, fieldError("genres", "at most %d genres", maxGenres)
	}
	seen := make(map[string]struct{}, len(in.Genres))
	for _, g := range in.Genres {
		if !model.Genre(g).Valid() {
			return nil, fieldError("genres", "unknown genre %q", g)
		}
		if _, dup := seen[g]; dup {
			return nil, fieldError("genres", "duplicate genre %q", g)
		}
		seen[g] = struct{}{}
		out.Genres = append(out.Genres, g)
	}

	if out.ContactEmail != "" && !validEmail(out.ContactEmail) {
		return nil, fieldError("contactEmail", "contact email is not a valid address")
	}

	if len(in.Links) > maxLinks {
		return nil, fieldError("links", "at most %d links", maxLinks)
	}
	for i, l := range in.Links {
		label := strings.TrimSpace(l.Label)
		if n := utf8.RuneCountInString(label); n == 0 || n > maxLinkLabelLen {
			return nil, fieldError("links", "link %d: label must be 1-%d characters", i, maxLinkLabelLen)
		}
		u := strings.TrimSpace(l.URL)
		if utf8.RuneCountInString(u) > maxLinkURLLen {
			return nil, fieldError("links", "link %d: url must be at most %d characters", i, maxLinkURLLen)
		}
		if !validLinkURL(u) {
			return nil, fieldError("links", "link %d: url must be an absolute http or https URL", i)
		}
		out.Links = append(out.Links, model.AuthorLink{Label: label, URL: u})
	}

	return out, nil
}

// validEmail accepts a bare address only: no display name, no angle brackets.
func validEmail(s string) bool {
	addr, err := mail.ParseAddress(s)
	return err == nil && addr.Name == "" && addr.Address == s
}

// validLinkURL accepts absolute http / https URLs with a host.
func validLinkURL(s string) bool {
	u, err := url.Parse(s)
	if err != nil || !u.IsAbs() {
		return false
	}
	// url.Parse lowercases the scheme
	return (u.Scheme == "http" || u.Scheme == "https") && u.Hostname() != ""
}

// GetMyAuthorProfile returns the profile of userID (an author), or 404
// AUTHOR_PROFILE_NOT_FOUND until the first save.
func (p *Processor) GetMyAuthorProfile(userID string) (*model.AuthorProfile, *model.ErrorDetail) {
	rec, err := p.GetAuthorProfile(userID)
	if err != nil {
		if errors.Is(err, context.ErrAuthorProfileNotFound) {
			return nil, newError(http.StatusNotFound, model.ErrCodeAuthorProfileNotFound, "Author profile is not set up yet")
		}
		p.ProcLog.Errorf("Failed to load author profile %s: %v", userID, err)
		return nil, errInternal("Failed to load author profile")
	}
	profile := rec.ToModel()
	return &profile, nil
}

// SaveMyAuthorProfile validates req and creates or replaces the profile of
// userID (an author).
func (p *Processor) SaveMyAuthorProfile(userID string, req *model.RequestAuthorProfile) (*model.AuthorProfile, *model.ErrorDetail) {
	in, fieldErr := normalizeAuthorProfile(req)
	if fieldErr != nil {
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidAuthorProfile, "Invalid author profile: "+fieldErr.reason)
		e.Field = fieldErr.field
		return nil, e
	}

	rec, err := p.PutAuthorProfile(&context.AuthorProfileRecord{
		UserID:       userID,
		PenName:      in.PenName,
		Bio:          in.Bio,
		Genres:       in.Genres,
		Announcement: in.Announcement,
		ContactEmail: in.ContactEmail,
		Links:        in.Links,
		UpdatedAt:    time.Now().UTC(),
	})
	if err != nil {
		switch {
		case errors.Is(err, context.ErrPenNameTaken):
			return nil, newError(http.StatusConflict, model.ErrCodePenNameTaken, "Pen name is already taken")
		case errors.Is(err, context.ErrUserNotFound):
			return nil, errUserNotFound()
		}
		p.ProcLog.Errorf("Failed to store author profile %s: %v", userID, err)
		return nil, errInternal("Failed to save author profile")
	}
	profile := rec.ToModel()
	return &profile, nil
}

// GetPublicAuthorProfile returns what readers see of the author userID: 404
// AUTHOR_NOT_FOUND unless the user exists, is enabled, has the author area on
// and has set up a profile.
func (p *Processor) GetPublicAuthorProfile(userID string) (*model.PublicAuthorProfile, *model.ErrorDetail) {
	notFound := newError(http.StatusNotFound, model.ErrCodeAuthorNotFound, "Author not found")

	u, err := p.GetUserByID(userID)
	if err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, notFound
		}
		p.ProcLog.Errorf("Failed to load user %s: %v", userID, err)
		return nil, errInternal("Failed to load author")
	}
	if u.Disabled || !u.IsAuthor {
		return nil, notFound
	}

	rec, err := p.GetAuthorProfile(userID)
	if err != nil {
		if errors.Is(err, context.ErrAuthorProfileNotFound) {
			return nil, notFound
		}
		p.ProcLog.Errorf("Failed to load author profile %s: %v", userID, err)
		return nil, errInternal("Failed to load author")
	}
	profile := rec.ToPublicModel(u.CreatedAt)
	profile.AuthorLevel = p.authorLevelOf(userID)
	return &profile, nil
}
