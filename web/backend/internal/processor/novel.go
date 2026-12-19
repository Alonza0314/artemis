package processor

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"math"
	"net/http"
	"strings"
	"time"
	"unicode/utf8"
)

// Novel, character and outline limits. Lengths count runes, not bytes.
const (
	maxNovelTitleLen    = 100
	maxNovelSynopsisLen = 2000
	maxNovelGenres      = 5
	maxNovelTags        = 10
	maxNovelTagLen      = 20

	maxCharacterNameLen   = 50
	maxCharacterAliases   = 10
	maxCharacterGenderLen = 20
	maxCharacterAgeLen    = 20
	maxCharacterTextLen   = 2000

	maxOutlineNodes        = 500
	maxOutlineEdges        = 2000
	maxOutlineIDLen        = 64
	maxOutlineTitleLen     = 100
	maxOutlineSummaryLen   = 2000
	maxOutlineTimeLabelLen = 50
	maxOutlineLabelLen     = 50
)

func runeLen(s string) int { return utf8.RuneCountInString(s) }

// ---- validation, shared by the API and the backup restore ----

// normalizeNovelTitle trims title and checks it is 1-100 runes.
func normalizeNovelTitle(title string) (string, *authorProfileFieldError) {
	t := strings.TrimSpace(title)
	if n := runeLen(t); n == 0 || n > maxNovelTitleLen {
		return "", fieldError("title", "title must be 1-%d characters", maxNovelTitleLen)
	}
	return t, nil
}

// normalizeNovel validates in and returns it with every value trimmed and
// Genres / Tags never nil. Fields are checked in the order title, synopsis,
// genres, tags, status; the error names the first invalid one.
func normalizeNovel(in *model.RequestNovel) (*model.RequestNovel, *authorProfileFieldError) {
	title, fieldErr := normalizeNovelTitle(in.Title)
	if fieldErr != nil {
		return nil, fieldErr
	}
	out := &model.RequestNovel{
		Title:    title,
		Synopsis: strings.TrimSpace(in.Synopsis),
		Genres:   []string{},
		Tags:     []string{},
		Status:   in.Status,
	}
	if runeLen(out.Synopsis) > maxNovelSynopsisLen {
		return nil, fieldError("synopsis", "synopsis must be at most %d characters", maxNovelSynopsisLen)
	}

	if len(in.Genres) > maxNovelGenres {
		return nil, fieldError("genres", "at most %d genres", maxNovelGenres)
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

	if len(in.Tags) > maxNovelTags {
		return nil, fieldError("tags", "at most %d tags", maxNovelTags)
	}
	seenTags := make(map[string]struct{}, len(in.Tags))
	for i, tag := range in.Tags {
		t := strings.TrimSpace(tag)
		if n := runeLen(t); n == 0 || n > maxNovelTagLen {
			return nil, fieldError("tags", "tag %d must be 1-%d characters", i, maxNovelTagLen)
		}
		key := strings.ToLower(t)
		if _, dup := seenTags[key]; dup {
			return nil, fieldError("tags", "duplicate tag %q (tags are case-insensitive)", t)
		}
		seenTags[key] = struct{}{}
		out.Tags = append(out.Tags, t)
	}

	if !out.Status.Valid() {
		return nil, fieldError("status", "unknown status %q", in.Status)
	}
	return out, nil
}

// normalizeCharacter validates in and returns it with every value trimmed and
// Aliases never nil. Fields are checked in the order name, aliases, role,
// gender, age, appearance, personality, background, notes, color.
func normalizeCharacter(in *model.RequestCharacter) (*model.RequestCharacter, *authorProfileFieldError) {
	out := &model.RequestCharacter{
		Name:        strings.TrimSpace(in.Name),
		Aliases:     []string{},
		Role:        in.Role,
		Gender:      strings.TrimSpace(in.Gender),
		Age:         strings.TrimSpace(in.Age),
		Appearance:  strings.TrimSpace(in.Appearance),
		Personality: strings.TrimSpace(in.Personality),
		Background:  strings.TrimSpace(in.Background),
		Notes:       strings.TrimSpace(in.Notes),
		Color:       in.Color,
	}
	if n := runeLen(out.Name); n == 0 || n > maxCharacterNameLen {
		return nil, fieldError("name", "name must be 1-%d characters", maxCharacterNameLen)
	}

	if len(in.Aliases) > maxCharacterAliases {
		return nil, fieldError("aliases", "at most %d aliases", maxCharacterAliases)
	}
	seen := make(map[string]struct{}, len(in.Aliases))
	for i, alias := range in.Aliases {
		a := strings.TrimSpace(alias)
		if n := runeLen(a); n == 0 || n > maxCharacterNameLen {
			return nil, fieldError("aliases", "alias %d must be 1-%d characters", i, maxCharacterNameLen)
		}
		if _, dup := seen[a]; dup {
			return nil, fieldError("aliases", "duplicate alias %q", a)
		}
		seen[a] = struct{}{}
		out.Aliases = append(out.Aliases, a)
	}

	if !out.Role.Valid() {
		return nil, fieldError("role", "unknown role %q", in.Role)
	}
	if runeLen(out.Gender) > maxCharacterGenderLen {
		return nil, fieldError("gender", "gender must be at most %d characters", maxCharacterGenderLen)
	}
	if runeLen(out.Age) > maxCharacterAgeLen {
		return nil, fieldError("age", "age must be at most %d characters", maxCharacterAgeLen)
	}
	for _, f := range []struct{ name, value string }{
		{"appearance", out.Appearance},
		{"personality", out.Personality},
		{"background", out.Background},
		{"notes", out.Notes},
	} {
		if runeLen(f.value) > maxCharacterTextLen {
			return nil, fieldError(f.name, "%s must be at most %d characters", f.name, maxCharacterTextLen)
		}
	}
	if !out.Color.Valid() {
		return nil, fieldError("color", "unknown color %q", in.Color)
	}
	return out, nil
}

// validOutlineID reports whether id is a usable node / edge id.
func validOutlineID(id string) bool {
	n := runeLen(id)
	return n > 0 && n <= maxOutlineIDLen
}

func finite(f float64) bool { return !math.IsNaN(f) && !math.IsInf(f, 0) }

// normalizeOutline validates an outline graph and returns it with text values
// trimmed, event nodes' CharacterIDs never nil and the other kinds' nil.
// characters is the set of character ids of the novel. The error's field is
// "nodes" / "edges" for list-level problems (too many, an empty or too long
// id) and otherwise the id of the first offending node (nodes are checked
// first, in order) or edge.
func normalizeOutline(nodes []model.OutlineNode, edges []model.OutlineEdge, characters map[string]struct{}) ([]model.OutlineNode, []model.OutlineEdge, *authorProfileFieldError) {
	if len(nodes) > maxOutlineNodes {
		return nil, nil, fieldError("nodes", "at most %d nodes", maxOutlineNodes)
	}
	if len(edges) > maxOutlineEdges {
		return nil, nil, fieldError("edges", "at most %d edges", maxOutlineEdges)
	}
	isCharacter := func(id string) bool {
		_, ok := characters[id]
		return ok
	}

	outNodes := make([]model.OutlineNode, 0, len(nodes))
	nodeIDs := make(map[string]struct{}, len(nodes))
	for i, in := range nodes {
		if !validOutlineID(in.ID) {
			return nil, nil, fieldError("nodes", "node %d: id must be 1-%d characters", i, maxOutlineIDLen)
		}
		id := in.ID
		if _, dup := nodeIDs[id]; dup {
			return nil, nil, fieldError(id, "duplicate node id")
		}
		nodeIDs[id] = struct{}{}

		n := model.OutlineNode{
			ID:          id,
			Kind:        in.Kind,
			X:           in.X,
			Y:           in.Y,
			Title:       strings.TrimSpace(in.Title),
			Summary:     strings.TrimSpace(in.Summary),
			TimeLabel:   strings.TrimSpace(in.TimeLabel),
			Category:    in.Category,
			CharacterID: in.CharacterID,
		}
		switch {
		case !n.Kind.Valid():
			return nil, nil, fieldError(id, "unknown node kind %q", in.Kind)
		case !finite(n.X) || !finite(n.Y):
			return nil, nil, fieldError(id, "x and y must be finite numbers")
		case runeLen(n.Title) > maxOutlineTitleLen:
			return nil, nil, fieldError(id, "title must be at most %d characters", maxOutlineTitleLen)
		case runeLen(n.Summary) > maxOutlineSummaryLen:
			return nil, nil, fieldError(id, "summary must be at most %d characters", maxOutlineSummaryLen)
		case runeLen(n.TimeLabel) > maxOutlineTimeLabelLen:
			return nil, nil, fieldError(id, "timeLabel must be at most %d characters", maxOutlineTimeLabelLen)
		case n.Kind != model.OutlineNodeEvent && n.TimeLabel != "":
			return nil, nil, fieldError(id, "only event nodes have a timeLabel")
		case n.Kind == model.OutlineNodeWorld && !n.Category.Valid():
			return nil, nil, fieldError(id, "world nodes need a category, got %q", in.Category)
		case n.Kind != model.OutlineNodeWorld && n.Category != "":
			return nil, nil, fieldError(id, "only world nodes have a category")
		case n.Kind == model.OutlineNodeCharacter && !isCharacter(n.CharacterID):
			return nil, nil, fieldError(id, "character nodes need a character of this novel, got %q", in.CharacterID)
		case n.Kind != model.OutlineNodeCharacter && n.CharacterID != "":
			return nil, nil, fieldError(id, "only character nodes have a characterId")
		case n.Kind != model.OutlineNodeEvent && len(in.CharacterIDs) > 0:
			return nil, nil, fieldError(id, "only event nodes have characterIds")
		}
		if n.Kind == model.OutlineNodeEvent {
			n.CharacterIDs = make([]string, 0, len(in.CharacterIDs))
			seen := make(map[string]struct{}, len(in.CharacterIDs))
			for _, c := range in.CharacterIDs {
				if !isCharacter(c) {
					return nil, nil, fieldError(id, "characterIds: %q is not a character of this novel", c)
				}
				if _, dup := seen[c]; dup {
					return nil, nil, fieldError(id, "characterIds: duplicate %q", c)
				}
				seen[c] = struct{}{}
				n.CharacterIDs = append(n.CharacterIDs, c)
			}
		}
		outNodes = append(outNodes, n)
	}

	outEdges := make([]model.OutlineEdge, 0, len(edges))
	edgeIDs := make(map[string]struct{}, len(edges))
	for i, in := range edges {
		if !validOutlineID(in.ID) {
			return nil, nil, fieldError("edges", "edge %d: id must be 1-%d characters", i, maxOutlineIDLen)
		}
		id := in.ID
		if _, dup := edgeIDs[id]; dup {
			return nil, nil, fieldError(id, "duplicate edge id")
		}
		edgeIDs[id] = struct{}{}

		e := model.OutlineEdge{
			ID:          id,
			Source:      in.Source,
			Target:      in.Target,
			Kind:        in.Kind,
			Label:       strings.TrimSpace(in.Label),
			CharacterID: in.CharacterID,
		}
		_, srcOK := nodeIDs[e.Source]
		_, dstOK := nodeIDs[e.Target]
		switch {
		case !srcOK || !dstOK:
			return nil, nil, fieldError(id, "source and target must be nodes of this outline")
		case e.Source == e.Target:
			return nil, nil, fieldError(id, "source and target must differ")
		case !e.Kind.Valid():
			return nil, nil, fieldError(id, "unknown edge kind %q", in.Kind)
		case runeLen(e.Label) > maxOutlineLabelLen:
			return nil, nil, fieldError(id, "label must be at most %d characters", maxOutlineLabelLen)
		case e.Kind == model.OutlineEdgeCharacter && !isCharacter(e.CharacterID):
			return nil, nil, fieldError(id, "character edges need a character of this novel, got %q", in.CharacterID)
		case e.Kind != model.OutlineEdgeCharacter && e.CharacterID != "":
			return nil, nil, fieldError(id, "only character edges have a characterId")
		}
		outEdges = append(outEdges, e)
	}
	return outNodes, outEdges, nil
}

// ---- errors ----

func errNovelNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeNovelNotFound, "Novel not found")
}

func errCharacterNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeCharacterNotFound, "Character not found")
}

func errOutlineConflict() *model.ErrorDetail {
	return newError(http.StatusConflict, model.ErrCodeOutlineConflict, "The outline was changed elsewhere; reload it")
}

func invalidField(code model.ErrorCode, what string, fieldErr *authorProfileFieldError) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, code, "Invalid "+what+": "+fieldErr.reason)
	e.Field = fieldErr.field
	return e
}

// ---- novels ----

// ownedNovel returns novelID if userID owns it; 404 NOVEL_NOT_FOUND when it
// does not exist or belongs to someone else (never revealing which).
func (p *Processor) ownedNovel(userID, novelID string) (*context.NovelRecord, *model.ErrorDetail) {
	n, err := p.GetNovel(novelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to load novel %s: %v", novelID, err)
		return nil, errInternal("Failed to load novel")
	}
	if n.AuthorID != userID {
		return nil, errNovelNotFound()
	}
	return n, nil
}

// ListMyNovels returns userID's novels, most recently updated first.
func (p *Processor) ListMyNovels(userID string) ([]model.Novel, *model.ErrorDetail) {
	recs, err := p.ListNovelsByAuthor(userID)
	if err != nil {
		p.ProcLog.Errorf("Failed to list novels of %s: %v", userID, err)
		return nil, errInternal("Failed to load novels")
	}
	novels := make([]model.Novel, 0, len(recs))
	for _, r := range recs {
		novels = append(novels, p.novelModel(r))
	}
	return novels, nil
}

// CreateMyNovel creates a draft novel of actor.UserID with just a title.
func (p *Processor) CreateMyNovel(actor Actor, req *model.RequestCreateNovel) (*model.Novel, *model.ErrorDetail) {
	title, fieldErr := normalizeNovelTitle(req.Title)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidNovel, "novel", fieldErr)
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate novel id: %v", err)
		return nil, errInternal("Failed to create novel")
	}
	now := time.Now().UTC()
	rec := &context.NovelRecord{
		ID:        id,
		AuthorID:  actor.UserID,
		Title:     title,
		Synopsis:  "",
		Genres:    []string{},
		Tags:      []string{},
		Status:    model.NovelStatusDraft,
		CreatedAt: now,
		UpdatedAt: now,
	}
	if err := p.CreateNovel(rec); err != nil {
		if errors.Is(err, context.ErrUserNotFound) {
			return nil, errUserNotFound()
		}
		p.ProcLog.Errorf("Failed to store novel of %s: %v", actor.UserID, err)
		return nil, errInternal("Failed to create novel")
	}
	p.analyticsNovelCreated(actor.UserID)
	after := novelSnapshot(rec)
	_, _ = p.recordRevision(actor, id, model.RevisionTargetNovel, id, model.RevisionActionCreate, rec.Title, nil, toJSON(&after))
	p.markByActor(actor, id, context.AIPendingNovel, id)
	novel := p.novelModel(rec)
	return &novel, nil
}

// GetMyNovel returns novelID if userID owns it.
func (p *Processor) GetMyNovel(userID, novelID string) (*model.Novel, *model.ErrorDetail) {
	rec, errDetail := p.ownedNovel(userID, novelID)
	if errDetail != nil {
		return nil, errDetail
	}
	novel := p.novelModel(rec)
	return &novel, nil
}

// updateNovelInfo replaces the info of novelID (owned by userID) with the
// validated in and returns the novel before and after.
func (p *Processor) updateNovelInfo(userID, novelID string, in *model.RequestNovel) (*context.NovelRecord, *context.NovelRecord, *model.ErrorDetail) {
	now := time.Now().UTC()
	var before context.NovelRecord
	rec, err := p.UpdateNovel(novelID, func(n *context.NovelRecord) error {
		if n.AuthorID != userID {
			return context.ErrNovelNotFound
		}
		before = *n
		n.Title, n.Synopsis, n.Genres, n.Tags, n.Status = in.Title, in.Synopsis, in.Genres, in.Tags, in.Status
		n.UpdatedAt = now
		return nil
	})
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to update novel %s: %v", novelID, err)
		return nil, nil, errInternal("Failed to save novel")
	}
	return &before, rec, nil
}

// UpdateMyNovel validates req and replaces the info of novelID (owned by
// actor.UserID).
func (p *Processor) UpdateMyNovel(actor Actor, novelID string, req *model.RequestNovel) (*model.Novel, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	in, fieldErr := normalizeNovel(req)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidNovel, "novel", fieldErr)
	}
	before, rec, errDetail := p.updateNovelInfo(actor.UserID, novelID, in)
	if errDetail != nil {
		return nil, errDetail
	}
	b, a := novelSnapshot(before), novelSnapshot(rec)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetNovel, novelID, model.RevisionActionUpdate, rec.Title, toJSON(&b), toJSON(&a))
	p.markByActor(actor, novelID, context.AIPendingNovel, novelID)
	novel := p.novelModel(rec)
	return &novel, nil
}

// DeleteMyNovel deletes novelID (owned by userID) with its characters,
// outline, notes, revisions and AI marks. Only the author can do this and it
// is not recorded.
func (p *Processor) DeleteMyNovel(userID, novelID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return errDetail
	}
	if err := p.DeleteNovel(novelID); err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to delete novel %s: %v", novelID, err)
		return errInternal("Failed to delete novel")
	}
	return nil
}

// ---- characters ----

// characterStoreError maps a storage error of a character operation.
func (p *Processor) characterStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrCharacterNotFound):
		return errCharacterNotFound()
	case errors.Is(err, context.ErrTooManyCharacters):
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidCharacter,
			fmt.Sprintf("Invalid character: a novel can have at most %d characters", context.MaxCharactersPerNovel))
		e.Field = "novel"
		return e
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// ListMyCharacters returns the characters of novelID (owned by userID) in
// creation order.
func (p *Processor) ListMyCharacters(userID, novelID string) ([]model.Character, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	recs, err := p.ListCharacters(novelID)
	if err != nil {
		return nil, p.characterStoreError(err, "load characters")
	}
	marks := p.aiMarks(novelID)
	characters := make([]model.Character, 0, len(recs))
	for _, r := range recs {
		c := r.ToModel()
		c.AiPending = hasMark(marks, context.AIPendingCharacter, r.ID)
		characters = append(characters, c)
	}
	return characters, nil
}

// CreateMyCharacter validates req and adds a character to novelID (owned by
// actor.UserID).
func (p *Processor) CreateMyCharacter(actor Actor, novelID string, req *model.RequestCharacter) (*model.Character, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	in, fieldErr := normalizeCharacter(req)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidCharacter, "character", fieldErr)
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate character id: %v", err)
		return nil, errInternal("Failed to create character")
	}
	now := time.Now().UTC()
	rec := &context.CharacterRecord{ID: id, NovelID: novelID, CreatedAt: now}
	applyCharacter(rec, in, now)
	if err := p.CreateCharacter(rec); err != nil {
		return nil, p.characterStoreError(err, "create character")
	}
	character := rec.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetCharacter, id, model.RevisionActionCreate, rec.Name, nil, toJSON(&character))
	character.AiPending = p.markByActor(actor, novelID, context.AIPendingCharacter, id)
	return &character, nil
}

func applyCharacter(c *context.CharacterRecord, in *model.RequestCharacter, now time.Time) {
	c.Name, c.Aliases, c.Role = in.Name, in.Aliases, in.Role
	c.Gender, c.Age = in.Gender, in.Age
	c.Appearance, c.Personality, c.Background, c.Notes = in.Appearance, in.Personality, in.Background, in.Notes
	c.Color = in.Color
	c.UpdatedAt = now
}

// UpdateMyCharacter validates req and replaces characterID of novelID (owned
// by actor.UserID).
func (p *Processor) UpdateMyCharacter(actor Actor, novelID, characterID string, req *model.RequestCharacter) (*model.Character, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	in, fieldErr := normalizeCharacter(req)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidCharacter, "character", fieldErr)
	}
	now := time.Now().UTC()
	var before model.Character
	rec, err := p.UpdateCharacter(novelID, characterID, func(c *context.CharacterRecord) error {
		before = c.ToModel()
		applyCharacter(c, in, now)
		return nil
	})
	if err != nil {
		return nil, p.characterStoreError(err, "save character")
	}
	character := rec.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetCharacter, characterID, model.RevisionActionUpdate, rec.Name, toJSON(&before), toJSON(&character))
	character.AiPending = p.markByActor(actor, novelID, context.AIPendingCharacter, characterID)
	return &character, nil
}

// DeleteMyCharacter deletes characterID of novelID (owned by actor.UserID)
// and removes it from the outline.
func (p *Processor) DeleteMyCharacter(actor Actor, novelID, characterID string) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return errDetail
	}
	cur, errDetail := p.findCharacter(novelID, characterID)
	if errDetail != nil {
		return errDetail
	}
	if cur == nil {
		return errCharacterNotFound()
	}
	if errDetail := p.deleteCharacter(actor, novelID, characterID); errDetail != nil {
		return errDetail
	}
	before := cur.ToModel()
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetCharacter, characterID, model.RevisionActionDelete, cur.Name, toJSON(&before), nil)
	return nil
}

// deleteCharacter deletes the character (the DB removes it from the outline
// and drops its AI marks) and, when that changed the outline, records an
// outline revision by actor.
func (p *Processor) deleteCharacter(actor Actor, novelID, characterID string) *model.ErrorDetail {
	outlineBefore, err := p.GetOutline(novelID)
	if err != nil {
		return p.characterStoreError(err, "delete character")
	}
	if err := p.DeleteCharacter(novelID, characterID, time.Now().UTC()); err != nil {
		return p.characterStoreError(err, "delete character")
	}
	outlineAfter, err := p.GetOutline(novelID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load outline %s after deleting a character: %v", novelID, err)
		return nil
	}
	if outlineAfter.Version != outlineBefore.Version {
		b, a := outlineSnapshot(outlineBefore), outlineSnapshot(outlineAfter)
		_, _ = p.recordRevision(actor, novelID, model.RevisionTargetOutline, novelID, model.RevisionActionUpdate, "", toJSON(&b), toJSON(&a))
	}
	return nil
}

// ---- outline ----

// GetMyOutline returns the outline of novelID (owned by userID); empty with
// version 0 until the first save.
func (p *Processor) GetMyOutline(userID, novelID string) (*model.Outline, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	rec, err := p.GetOutline(novelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to load outline %s: %v", novelID, err)
		return nil, errInternal("Failed to load outline")
	}
	outline := p.outlineModel(rec)
	return &outline, nil
}

// outlineStoreError maps a storage error of PutOutline.
func (p *Processor) outlineStoreError(novelID string, err error) *model.ErrorDetail {
	var unknown *context.UnknownCharacterError
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrOutlineConflict):
		return errOutlineConflict()
	case errors.As(err, &unknown):
		e := newError(http.StatusBadRequest, model.ErrCodeInvalidOutline,
			"Invalid outline: "+unknown.CharacterID+" is not a character of this novel")
		e.Field = unknown.ElementID
		return e
	}
	p.ProcLog.Errorf("Failed to store outline %s: %v", novelID, err)
	return errInternal("Failed to save outline")
}

// SaveMyOutline validates req and replaces the outline of novelID (owned by
// actor.UserID) if req.Version is the stored version. Nodes the AI creates or
// changes get an AI mark; nodes the author changes lose theirs.
func (p *Processor) SaveMyOutline(actor Actor, novelID string, req *model.RequestOutline) (*model.Outline, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(actor.UserID, novelID); errDetail != nil {
		return nil, errDetail
	}
	// a stale version answers 409 before any validation, so an editor whose
	// outline still references a since-deleted character is told to reload,
	// not that its outline is invalid; PutOutline checks again in its
	// transaction (so current is exactly the outline the save replaces)
	current, err := p.GetOutline(novelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to load outline %s: %v", novelID, err)
		return nil, errInternal("Failed to save outline")
	}
	if current.Version != req.Version {
		return nil, errOutlineConflict()
	}
	// a first check against the current characters gives the precise field;
	// PutOutline checks the references again inside its write transaction
	chars, err := p.ListCharacters(novelID)
	if err != nil {
		return nil, p.characterStoreError(err, "load characters")
	}
	charIDs := make(map[string]struct{}, len(chars))
	for _, c := range chars {
		charIDs[c.ID] = struct{}{}
	}
	nodes, edges, fieldErr := normalizeOutline(req.Nodes, req.Edges, charIDs)
	if fieldErr != nil {
		return nil, invalidField(model.ErrCodeInvalidOutline, "outline", fieldErr)
	}

	rec, err := p.PutOutline(novelID, req.Version, nodes, edges, time.Now().UTC())
	if err != nil {
		return nil, p.outlineStoreError(novelID, err)
	}
	b, a := outlineSnapshot(current), outlineSnapshot(rec)
	// the outline is always updated, also by its first save (before is then
	// the empty outline with version 0)
	_, _ = p.recordRevision(actor, novelID, model.RevisionTargetOutline, novelID, model.RevisionActionUpdate, "", toJSON(&b), toJSON(&a))
	// the DB already dropped the marks of removed nodes
	p.setMarks(novelID, changedOutlineNodes(current.Nodes, rec.Nodes), actor.IsAI())
	outline := p.outlineModel(rec)
	return &outline, nil
}
