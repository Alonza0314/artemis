package processor

import (
	"backend/internal/context"
	"backend/model"
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"time"

	"golang.org/x/image/webp"
)

// Cover limits.
const (
	// MaxCoverBytes is the largest accepted cover image
	MaxCoverBytes = 2 << 20
	// maxCoverSide is the most pixels a cover may have on each side
	maxCoverSide = 5000
)

// coverDecoders reads the dimensions of each accepted image type.
var coverDecoders = map[string]func(r *bytes.Reader) (image.Config, error){
	"image/jpeg": func(r *bytes.Reader) (image.Config, error) { return jpeg.DecodeConfig(r) },
	"image/png":  func(r *bytes.Reader) (image.Config, error) { return png.DecodeConfig(r) },
	"image/webp": func(r *bytes.Reader) (image.Config, error) { return webp.DecodeConfig(r) },
}

// detectCover checks a cover image the same way for uploads and backups: at
// most MaxCoverBytes, a JPEG, PNG or WebP by its content (not its name) whose
// header decodes, at most 5000 pixels on each side. It returns the content
// type, or a reason it is refused (tooLarge for the size).
func detectCover(data []byte) (contentType string, reason string, tooLarge bool) {
	if len(data) > MaxCoverBytes {
		return "", fmt.Sprintf("the image is larger than %d bytes", MaxCoverBytes), true
	}
	if len(data) == 0 {
		return "", "the file is empty", false
	}
	contentType = http.DetectContentType(data)
	decode, ok := coverDecoders[contentType]
	if !ok {
		return "", fmt.Sprintf("only JPEG, PNG and WebP images are accepted (got %s)", contentType), false
	}
	cfg, err := decode(bytes.NewReader(data))
	if err != nil {
		return "", "the image cannot be read: " + err.Error(), false
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > maxCoverSide || cfg.Height > maxCoverSide {
		return "", fmt.Sprintf("the image is %dx%d pixels; at most %d on each side", cfg.Width, cfg.Height, maxCoverSide), false
	}
	return contentType, "", false
}

func errCoverNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeCoverNotFound, "The novel has no cover")
}

// ErrCoverTooLarge is the 413 of a cover upload over MaxCoverBytes.
func ErrCoverTooLarge() *model.ErrorDetail {
	return newError(http.StatusRequestEntityTooLarge, model.ErrCodeCoverTooLarge,
		fmt.Sprintf("The cover is larger than %d bytes", MaxCoverBytes))
}

func (p *Processor) coverStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrCoverNotFound):
		return errCoverNotFound()
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// GetMyCover returns the cover of novelID (owned by userID).
func (p *Processor) GetMyCover(userID, novelID string) (*context.CoverRecord, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	c, err := p.GetCover(novelID)
	if err != nil {
		return nil, p.coverStoreError(err, "load cover")
	}
	return c, nil
}

// PutMyCover validates data and stores it as the cover of novelID (owned by
// userID), bumping the novel's updatedAt. Covers are not recorded in the
// change history.
func (p *Processor) PutMyCover(userID, novelID string, data []byte) (*model.Novel, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	contentType, reason, tooLarge := detectCover(data)
	if tooLarge {
		return nil, ErrCoverTooLarge()
	}
	if reason != "" {
		return nil, newError(http.StatusBadRequest, model.ErrCodeInvalidCover, "Invalid cover: "+reason)
	}
	if err := p.PutCover(&context.CoverRecord{NovelID: novelID, ContentType: contentType, Data: data, UpdatedAt: time.Now().UTC()}); err != nil {
		return nil, p.coverStoreError(err, "store cover")
	}
	return p.GetMyNovel(userID, novelID)
}

// DeleteMyCover removes the cover of novelID (owned by userID), bumping the
// novel's updatedAt.
func (p *Processor) DeleteMyCover(userID, novelID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return errDetail
	}
	if err := p.DeleteCover(novelID, time.Now().UTC()); err != nil {
		return p.coverStoreError(err, "delete cover")
	}
	return nil
}
