package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"slices"
	"strings"
	"time"
)

// Manuscript limits. Lengths count runes, not bytes.
const (
	maxVolumeTitleLen     = 100
	maxChapterTitleLen    = 100
	maxChapterContentLen  = 100000
	maxManuscriptOrderIDs = context.MaxChaptersPerNovel + context.MaxVolumesPerNovel
)

// ---- validation, shared by the API, the restore and the backup ----

// normalizeVolumeTitle trims title and checks it is at most 100 runes (it may
// be empty).
func normalizeVolumeTitle(title string) (string, *authorProfileFieldError) {
	t := strings.TrimSpace(title)
	if runeLen(t) > maxVolumeTitleLen {
		return "", fieldError("title", "title must be at most %d characters", maxVolumeTitleLen)
	}
	return t, nil
}

// normalizeChapter validates a chapter's title and content and returns the
// title trimmed; the content (plain text) is kept exactly as sent and only
// length-checked. Fields are checked in the order title, content.
func normalizeChapter(title, content string) (string, *authorProfileFieldError) {
	t := strings.TrimSpace(title)
	if runeLen(t) > maxChapterTitleLen {
		return "", fieldError("title", "title must be at most %d characters", maxChapterTitleLen)
	}
	if runeLen(content) > maxChapterContentLen {
		return "", fieldError("content", "content must be at most %d characters", maxChapterContentLen)
	}
	return t, nil
}

// ---- errors ----

func errVolumeNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeVolumeNotFound, "Volume not found")
}

func errChapterNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeChapterNotFound, "Chapter not found")
}

func errChapterConflict() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeChapterConflict, "The chapter was changed elsewhere; reload it")
}

func errVolumeNotEmpty() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeVolumeNotEmpty, "The volume still has chapters; move or delete them first")
}

func errChapterInReview() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeChapterInReview,
		"The chapter is in review and cannot be changed; withdraw the submission to edit it")
}

func errManuscriptOrderMismatch() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeManuscriptOrderMismatch,
		"The order must list every volume and every chapter of the novel exactly once; reload the manuscript and try again")
}

// manuscriptStoreError maps a storage error of a volume, chapter or order
// operation.
func (p *Processor) manuscriptStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrVolumeNotFound):
		return errVolumeNotFound()
	case errors.Is(err, context.ErrChapterNotFound):
		return errChapterNotFound()
	case errors.Is(err, context.ErrChapterConflict):
		return errChapterConflict()
	case errors.Is(err, context.ErrChapterInReview):
		return errChapterInReview()
	case errors.Is(err, context.ErrVolumeNotEmpty):
		return errVolumeNotEmpty()
	case errors.Is(err, context.ErrManuscriptOrderMismatch):
		return errManuscriptOrderMismatch()
	case errors.Is(err, context.ErrTooManyVolumes):
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidVolume,
			fmt.Sprintf("Invalid volume: a novel can have at most %d volumes", context.MaxVolumesPerNovel))
		e.Field = "novel"
		return e
	case errors.Is(err, context.ErrTooManyChapters):
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidChapter,
			fmt.Sprintf("Invalid chapter: a novel can have at most %d chapters", context.MaxChaptersPerNovel))
		e.Field = "novel"
		return e
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// ---- models ----

// volumeSnapshot / chapterSnapshot are the items as stored in a revision (no
// AI marks). A chapter's snapshot leaves out the workflow state (review,
// published copy): only its title and content are ever restored.
func volumeSnapshot(v *context.VolumeRecord) model.Volume { return v.ToModel() }

func chapterSnapshot(c *context.ChapterRecord) model.Chapter {
	m := c.ToModel()
	m.Review, m.PublishedAt, m.HasUnpublishedChanges = nil, nil, false
	return m
}

// chapterRevisionSummary is the chapter's title (possibly empty).
func chapterRevisionSummary(title string) string { return shortSummary(title) }

// manuscriptOrderOf returns the current order of vols and chapters (sorted
// like ListVolumes / ListChapters).
func manuscriptOrderOf(vols []*context.VolumeRecord, chapters []*context.ChapterRecord) model.ManuscriptOrder {
	order := model.ManuscriptOrder{Volumes: make([]model.ManuscriptOrderVolume, 0, len(vols))}
	index := make(map[string]int, len(vols))
	for i, v := range vols {
		index[v.ID] = i
		order.Volumes = append(order.Volumes, model.ManuscriptOrderVolume{ID: v.ID, ChapterIDs: []string{}})
	}
	for _, c := range chapters {
		if i, ok := index[c.VolumeID]; ok {
			order.Volumes[i].ChapterIDs = append(order.Volumes[i].ChapterIDs, c.ID)
		}
	}
	return order
}

func orderEqual(a, b model.ManuscriptOrder) bool {
	return slices.EqualFunc(a.Volumes, b.Volumes, func(x, y model.ManuscriptOrderVolume) bool {
		return x.ID == y.ID && slices.Equal(x.ChapterIDs, y.ChapterIDs)
	})
}

func toVolumeOrder(order model.ManuscriptOrder) []context.VolumeOrder {
	out := make([]context.VolumeOrder, len(order.Volumes))
	for i, v := range order.Volumes {
		out[i] = context.VolumeOrder{VolumeID: v.ID, ChapterIDs: v.ChapterIDs}
	}
	return out
}

// loadManuscript returns the volumes and chapters (without content) of
// novelID.
func (p *Processor) loadManuscript(novelID string) ([]*context.VolumeRecord, []*context.ChapterRecord, *model.ErrorDetail) {
	vols, err := p.ListVolumes(novelID)
	if err != nil {
		return nil, nil, p.manuscriptStoreError(err, "load volumes")
	}
	chapters, err := p.ListChapters(novelID)
	if err != nil {
		return nil, nil, p.manuscriptStoreError(err, "load chapters")
	}
	return vols, chapters, nil
}

// manuscriptModel builds the table of contents with the AI marks.
func (p *Processor) manuscriptModel(novelID string) (*model.Manuscript, *model.ErrorDetail) {
	vols, chapters, errDetail := p.loadManuscript(novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	marks := p.aiMarks(novelID)
	names := p.newNameCache()
	m := &model.Manuscript{NovelID: novelID, Volumes: make([]model.ManuscriptVolume, 0, len(vols))}
	index := make(map[string]int, len(vols))
	for i, v := range vols {
		index[v.ID] = i
		mv := model.ManuscriptVolume{Volume: v.ToModel(), Chapters: []model.ChapterSummary{}}
		mv.AiPending = hasMark(marks, context.AIPendingVolume, v.ID)
		m.Volumes = append(m.Volumes, mv)
	}
	for _, c := range chapters {
		i, ok := index[c.VolumeID]
		if !ok {
			continue
		}
		s := p.chapterSummary(c, names)
		s.AiPending = hasMark(marks, context.AIPendingChapter, c.ID)
		m.Volumes[i].Chapters = append(m.Volumes[i].Chapters, s)
		m.Volumes[i].WordCount += c.WordCount
		m.ChapterCount++
		m.WordCount += c.WordCount
	}
	return m, nil
}

// ---- manuscript ----

// GetMyManuscript returns the table of contents of novelID (owned by userID):
// volumes in order with their chapters in order, without content.
func (p *Processor) GetMyManuscript(userID, novelID string) (*model.Manuscript, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	return p.manuscriptModel(novelID)
}

// ReorderMyManuscript puts the volumes and chapters of novelID (owned by
// actor.UserID) in the order of req (every volume and chapter exactly once,
// 409 MANUSCRIPT_ORDER_MISMATCH otherwise) and records the change as a
// manuscript revision. An unchanged order writes nothing.
func (p *Processor) ReorderMyManuscript(actor Actor, novelID string, req *model.ManuscriptOrder) (*model.Manuscript, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	if req.Volumes == nil {
		return nil, errInvalidRequest("volumes is required")
	}
	ids := 0
	for i := range req.Volumes {
		if req.Volumes[i].ChapterIDs == nil {
			req.Volumes[i].ChapterIDs = []string{}
		}
		ids += 1 + len(req.Volumes[i].ChapterIDs)
	}
	if ids > maxManuscriptOrderIDs {
		return nil, errManuscriptOrderMismatch()
	}
	vols, chapters, errDetail := p.loadManuscript(novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	before := manuscriptOrderOf(vols, chapters)
	if !orderEqual(before, *req) {
		if err := p.ReorderManuscript(novelID, toVolumeOrder(*req), time.Now().UTC()); err != nil {
			return nil, p.manuscriptStoreError(err, "reorder the manuscript")
		}
		after := *req
		_, _ = p.recordRevision(actor, novelID, model.RevisionTargetManuscript, novelID, model.RevisionActionUpdate,
			"", toJSON(&before), toJSON(&after))
	}
	return p.manuscriptModel(novelID)
}

// ---- volumes ----

// CreateMyVolume validates req and adds a volume at the end of novelID (owned
// by actor.UserID).
func (p *Processor) CreateMyVolume(actor Actor, novelID string, req *model.RequestVolume) (*model.Volume, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	title, fieldErr := normalizeVolumeTitle(req.Title)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidVolume, "volume", fieldErr)
	}
	rec, errDetail := p.createVolume(novelID, "", title, time.Time{})
	if errDetail != nil {
		return nil, errDetail
	}
	v := volumeSnapshot(rec)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetVolume, rec.ID, model.RevisionActionCreate,
		shortSummary(rec.Title), nil, toJSON(&v))
	v.AiPending = p.markByActor(actor, novelID, context.AIPendingVolume, rec.ID)
	return &v, nil
}

// createVolume stores a new volume at the end (a new id when id is empty;
// createdAt now when zero).
func (p *Processor) createVolume(novelID, id, title string, createdAt time.Time) (*context.VolumeRecord, *model.ErrorDetail) {
	if id == "" {
		var err error
		if id, err = newID(); err != nil {
			p.ProcLog.Errorf("Failed to generate volume id: %v", err)
			return nil, errInternal("Failed to create volume")
		}
	}
	now := time.Now().UTC()
	if createdAt.IsZero() {
		createdAt = now
	}
	rec := &context.VolumeRecord{ID: id, NovelID: novelID, Title: title, CreatedAt: createdAt, UpdatedAt: now}
	if err := p.CreateVolume(rec); err != nil {
		return nil, p.manuscriptStoreError(err, "create volume")
	}
	return rec, nil
}

// UpdateMyVolume validates req and renames volumeID of novelID (owned by
// actor.UserID).
func (p *Processor) UpdateMyVolume(actor Actor, novelID, volumeID string, req *model.RequestVolume) (*model.Volume, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	if _, err := p.GetVolume(novelID, volumeID); err != nil {
		return nil, p.manuscriptStoreError(err, "save volume")
	}
	title, fieldErr := normalizeVolumeTitle(req.Title)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidVolume, "volume", fieldErr)
	}
	before, rec, errDetail := p.renameVolume(novelID, volumeID, title)
	if errDetail != nil {
		return nil, errDetail
	}
	b, v := volumeSnapshot(before), volumeSnapshot(rec)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetVolume, volumeID, model.RevisionActionUpdate,
		shortSummary(rec.Title), toJSON(&b), toJSON(&v))
	v.AiPending = p.markByActor(actor, novelID, context.AIPendingVolume, volumeID)
	return &v, nil
}

func (p *Processor) renameVolume(novelID, volumeID, title string) (*context.VolumeRecord, *context.VolumeRecord, *model.ErrorDetail) {
	now := time.Now().UTC()
	var before context.VolumeRecord
	rec, err := p.UpdateVolume(novelID, volumeID, func(v *context.VolumeRecord) error {
		before = *v
		v.Title, v.UpdatedAt = title, now
		return nil
	})
	if err != nil {
		return nil, nil, p.manuscriptStoreError(err, "save volume")
	}
	return &before, rec, nil
}

// DeleteMyVolume deletes the empty volumeID of novelID (owned by
// actor.UserID); 409 VOLUME_NOT_EMPTY while it has chapters.
func (p *Processor) DeleteMyVolume(actor Actor, novelID, volumeID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return errDetail
	}
	cur, err := p.GetVolume(novelID, volumeID)
	if err != nil {
		return p.manuscriptStoreError(err, "delete volume")
	}
	if err := p.DeleteVolume(novelID, volumeID, time.Now().UTC()); err != nil {
		return p.manuscriptStoreError(err, "delete volume")
	}
	b := volumeSnapshot(cur)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetVolume, volumeID, model.RevisionActionDelete,
		shortSummary(cur.Title), toJSON(&b), nil)
	return nil
}

// ---- chapters ----

// GetMyChapter returns chapterID of novelID (owned by userID) with its
// content.
func (p *Processor) GetMyChapter(userID, novelID, chapterID string) (*model.Chapter, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	rec, err := p.GetChapter(novelID, chapterID)
	if err != nil {
		return nil, p.manuscriptStoreError(err, "load chapter")
	}
	c := p.chapterModel(rec, nil)
	c.AiPending = hasMark(p.aiMarks(novelID), context.AIPendingChapter, chapterID)
	return &c, nil
}

// CreateMyChapter validates req and adds a draft chapter (version 1) at the
// end of volume req.VolumeID of novelID (owned by actor.UserID).
func (p *Processor) CreateMyChapter(actor Actor, novelID string, req *model.RequestCreateChapter) (*model.Chapter, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	title, fieldErr := normalizeChapter(req.Title, req.Content)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidChapter, "chapter", fieldErr)
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate chapter id: %v", err)
		return nil, errInternal("Failed to create chapter")
	}
	now := time.Now().UTC()
	rec := &context.ChapterRecord{
		ID: id, NovelID: novelID, VolumeID: req.VolumeID, Title: title, Content: req.Content,
		Status: model.ChapterStatusDraft, Version: 1, CreatedAt: now, UpdatedAt: now,
	}
	if errDetail := p.storeNewChapter(rec); errDetail != nil {
		return nil, errDetail
	}
	p.countWordsWritten(actor, rec.WordCount)
	snap := chapterSnapshot(rec)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetChapter, id, model.RevisionActionCreate,
		chapterRevisionSummary(rec.Title), nil, toJSON(&snap))
	c := p.chapterModel(rec, nil)
	c.AiPending = p.markByActor(actor, novelID, context.AIPendingChapter, id)
	return &c, nil
}

// storeNewChapter creates rec; a volume that is not one of the novel's is
// INVALID_CHAPTER on field volumeId.
func (p *Processor) storeNewChapter(rec *context.ChapterRecord) *model.ErrorDetail {
	if strings.TrimSpace(rec.VolumeID) == "" {
		return invalidField(model.ErrCodeInvalidChapter, "chapter", fieldError("volumeId", "volumeId is required"))
	}
	if err := p.CreateChapter(rec); err != nil {
		if errors.Is(err, context.ErrVolumeNotFound) {
			return invalidField(model.ErrCodeInvalidChapter, "chapter", fieldError("volumeId", "%q is not a volume of this novel", rec.VolumeID))
		}
		return p.manuscriptStoreError(err, "create chapter")
	}
	return nil
}

// UpdateMyChapter validates req and replaces the title and content of
// chapterID of novelID (owned by actor.UserID) if req.Version is the stored
// version (409 CHAPTER_CONFLICT otherwise, checked before validation). The
// edit rules of the review workflow apply (see applyChapterEdit): a pending
// chapter is 409 CHAPTER_IN_REVIEW.
func (p *Processor) UpdateMyChapter(actor Actor, novelID, chapterID string, req *model.RequestChapter) (*model.Chapter, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	// a stale version answers 409 before any validation, like notes;
	// UpdateChapter checks it again in its transaction
	current, err := p.GetChapter(novelID, chapterID)
	if err != nil {
		return nil, p.manuscriptStoreError(err, "save chapter")
	}
	if current.Version != req.Version {
		return nil, errChapterConflict()
	}
	if current.Status == model.ChapterStatusPending {
		return nil, errChapterInReview()
	}
	title, fieldErr := normalizeChapter(req.Title, req.Content)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidChapter, "chapter", fieldErr)
	}
	before, rec, errDetail := p.writeChapter(novelID, chapterID, req.Version, title, req.Content)
	if errDetail != nil {
		return nil, errDetail
	}
	p.countWordsWritten(actor, rec.WordCount-before.WordCount)
	b, a := chapterSnapshot(before), chapterSnapshot(rec)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetChapter, chapterID, model.RevisionActionUpdate,
		chapterRevisionSummary(rec.Title), toJSON(&b), toJSON(&a))
	c := p.chapterModel(rec, nil)
	c.AiPending = p.markByActor(actor, novelID, context.AIPendingChapter, chapterID)
	return &c, nil
}

// applyChapterEdit sets the title and content of c and applies the edit
// rules of the review workflow: an approved or published chapter whose title
// or content changes goes back to draft (a published chapter keeps its
// published copy, so readers still see it); draft and rejected chapters keep
// their status; an edit that changes neither keeps the status. Pending
// chapters never get here (the DB refuses them with ErrChapterInReview).
func applyChapterEdit(c *context.ChapterRecord, title, content string, now time.Time) {
	changed := c.Title != title || c.Content != content
	c.Title, c.Content, c.UpdatedAt = title, content, now
	c.Status = c.Status.Normalize()
	if changed && (c.Status == model.ChapterStatusApproved || c.Status == model.ChapterStatusPublished) {
		c.Status = model.ChapterStatusDraft
	}
}

func (p *Processor) writeChapter(novelID, chapterID string, version int, title, content string) (*context.ChapterRecord, *context.ChapterRecord, *model.ErrorDetail) {
	now := time.Now().UTC()
	var before context.ChapterRecord
	rec, err := p.UpdateChapter(novelID, chapterID, version, func(c *context.ChapterRecord) error {
		before = *c
		applyChapterEdit(c, title, content, now)
		return nil
	})
	if err != nil {
		return nil, nil, p.manuscriptStoreError(err, "save chapter")
	}
	return &before, rec, nil
}

// DeleteMyChapter deletes chapterID of novelID (owned by actor.UserID); the
// DB drops its AI mark.
func (p *Processor) DeleteMyChapter(actor Actor, novelID, chapterID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return errDetail
	}
	cur, err := p.GetChapter(novelID, chapterID)
	if err != nil {
		return p.manuscriptStoreError(err, "delete chapter")
	}
	if cur.Status == model.ChapterStatusPending {
		return errChapterInReview()
	}
	if err := p.DeleteChapter(novelID, chapterID, time.Now().UTC()); err != nil {
		return p.manuscriptStoreError(err, "delete chapter")
	}
	b := chapterSnapshot(cur)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetChapter, chapterID, model.RevisionActionDelete,
		chapterRevisionSummary(cur.Title), toJSON(&b), nil)
	return nil
}
