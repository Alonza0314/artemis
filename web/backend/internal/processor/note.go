package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"unicode"
)

// Note limits. Lengths count runes, not bytes.
const (
	maxNoteTitleLen   = 100
	maxNoteContentLen = 50000
	noteExcerptLen    = 160
)

// ---- validation, shared by the API and the backup restore ----

// normalizeNote validates a note's title and content and returns the title
// trimmed. The content is Markdown and is kept exactly as sent (leading
// spaces and blank lines can matter), so it is only length-checked. Fields
// are checked in the order title, content.
func normalizeNote(title, content string) (string, *authorProfileFieldError) {
	t := strings.TrimSpace(title)
	if runeLen(t) > maxNoteTitleLen {
		return "", fieldError("title", "title must be at most %d characters", maxNoteTitleLen)
	}
	if runeLen(content) > maxNoteContentLen {
		return "", fieldError("content", "content must be at most %d characters", maxNoteContentLen)
	}
	return t, nil
}

// noteExcerpt returns the first noteExcerptLen runes of content after every
// run of whitespace (unicode.IsSpace, newlines included) is collapsed to one
// space and the result trimmed; a cut that would end on a space drops it.
// Markdown is not stripped. It stops reading content once the excerpt is full.
func noteExcerpt(content string) string {
	var sb strings.Builder
	n := 0
	pendingSpace := false
	for _, r := range content {
		if unicode.IsSpace(r) {
			pendingSpace = n > 0
			continue
		}
		if pendingSpace {
			if n+1 >= noteExcerptLen {
				break // the space would be the last rune and is trimmed
			}
			sb.WriteByte(' ')
			n++
			pendingSpace = false
		}
		sb.WriteRune(r)
		n++
		if n == noteExcerptLen {
			break
		}
	}
	return sb.String()
}

func noteSummary(n *context.NoteRecord) model.NoteSummary {
	return model.NoteSummary{
		ID:        n.ID,
		NovelID:   n.NovelID,
		Title:     n.Title,
		Excerpt:   noteExcerpt(n.Content),
		Pinned:    n.Pinned,
		Version:   n.Version,
		CreatedAt: n.CreatedAt,
		UpdatedAt: n.UpdatedAt,
	}
}

// ---- errors ----

func errNoteNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeNoteNotFound, "Note not found")
}

func errNoteConflict() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeNoteConflict, "The note was changed elsewhere; reload it")
}

// noteStoreError maps a storage error of a note operation.
func (p *Processor) noteStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrNoteNotFound):
		return errNoteNotFound()
	case errors.Is(err, context.ErrNoteConflict):
		return errNoteConflict()
	case errors.Is(err, context.ErrTooManyNotes):
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidNote,
			fmt.Sprintf("Invalid note: a novel can have at most %d notes", context.MaxNotesPerNovel))
		e.Field = "novel"
		return e
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// ---- notes ----

// ListMyNotes returns the notes of novelID (owned by userID) without their
// content, pinned first, then most recently updated.
func (p *Processor) ListMyNotes(userID, novelID string) ([]model.NoteSummary, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	recs, err := p.ListNotes(novelID)
	if err != nil {
		return nil, p.noteStoreError(err, "load notes")
	}
	marks := p.aiMarks(novelID)
	notes := make([]model.NoteSummary, 0, len(recs))
	for _, r := range recs {
		n := noteSummary(r)
		n.AiPending = hasMark(marks, context.AIPendingNote, r.ID)
		notes = append(notes, n)
	}
	return notes, nil
}

// GetMyNote returns noteID of novelID (owned by userID) with its content.
func (p *Processor) GetMyNote(userID, novelID, noteID string) (*model.Note, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	rec, err := p.GetNote(novelID, noteID)
	if err != nil {
		return nil, p.noteStoreError(err, "load note")
	}
	note := rec.ToModel()
	note.AiPending = hasMark(p.aiMarks(novelID), context.AIPendingNote, noteID)
	return &note, nil
}

// CreateMyNote validates req and adds a note (version 1, not pinned) to
// novelID (owned by actor.UserID).
func (p *Processor) CreateMyNote(actor Actor, novelID string, req *model.RequestCreateNote) (*model.Note, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	title, fieldErr := normalizeNote(req.Title, req.Content)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidNote, "note", fieldErr)
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate note id: %v", err)
		return nil, errInternal("Failed to create note")
	}
	now := time.Now().UTC()
	rec := &context.NoteRecord{
		ID:        id,
		NovelID:   novelID,
		Title:     title,
		Content:   req.Content,
		Pinned:    false,
		Version:   1,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := p.CreateNote(rec); err != nil {
		return nil, p.noteStoreError(err, "create note")
	}
	note := rec.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetNote, id, model.RevisionActionCreate,
		noteRevisionSummary(rec.Title, rec.Content), nil, toJSON(&note))
	note.AiPending = p.markByActor(actor, novelID, context.AIPendingNote, id)
	return &note, nil
}

// UpdateMyNote validates req and replaces the title, content and pin of
// noteID of novelID (owned by actor.UserID) if req.Version is the stored
// version.
func (p *Processor) UpdateMyNote(actor Actor, novelID, noteID string, req *model.RequestNote) (*model.Note, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	// a stale version answers 409 before any validation, like the outline:
	// the edit is based on content that no longer exists, so the author has
	// to reload and redo it anyway, and fixing a field first would only end
	// in the conflict. UpdateNote checks the version again in its transaction.
	current, err := p.GetNote(novelID, noteID)
	if err != nil {
		return nil, p.noteStoreError(err, "save note")
	}
	if current.Version != req.Version {
		return nil, errNoteConflict()
	}
	title, fieldErr := normalizeNote(req.Title, req.Content)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidNote, "note", fieldErr)
	}
	now := time.Now().UTC()
	var before model.Note
	rec, err := p.UpdateNote(novelID, noteID, req.Version, func(n *context.NoteRecord) error {
		before = n.ToModel()
		n.Title, n.Content, n.Pinned, n.UpdatedAt = title, req.Content, req.Pinned, now
		return nil
	})
	if err != nil {
		return nil, p.noteStoreError(err, "save note")
	}
	note := rec.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetNote, noteID, model.RevisionActionUpdate,
		noteRevisionSummary(rec.Title, rec.Content), toJSON(&before), toJSON(&note))
	note.AiPending = p.markByActor(actor, novelID, context.AIPendingNote, noteID)
	return &note, nil
}

// DeleteMyNote deletes noteID of novelID (owned by actor.UserID); the DB drops
// its AI mark.
func (p *Processor) DeleteMyNote(actor Actor, novelID, noteID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return errDetail
	}
	cur, err := p.GetNote(novelID, noteID)
	if err != nil {
		return p.noteStoreError(err, "delete note")
	}
	if err := p.DeleteNote(novelID, noteID, time.Now().UTC()); err != nil {
		return p.noteStoreError(err, "delete note")
	}
	before := cur.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetNote, noteID, model.RevisionActionDelete,
		noteRevisionSummary(cur.Title, cur.Content), toJSON(&before), nil)
	return nil
}
