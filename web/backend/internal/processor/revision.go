package processor

import (
	"backend/internal/context"
	"backend/model"
	"encoding/json"
	"errors"
	"net/http"
	"slices"
	"sort"
	"strings"
	"time"
)

const (
	// consecutive author saves of one item within this window are merged
	// into one revision
	authorRevisionMergeWindow = 10 * time.Minute
	// AI revisions through one token less than this apart share a session
	aiSessionGap = 30 * time.Minute

	defaultRevisionPageSize = 50
	maxRevisionPageSize     = 100
	maxRevisionSummaryLen   = 50
)

func errRevisionNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeRevisionNotFound, "Revision not found")
}

// toJSON returns v as JSON, or nil for a nil v.
func toJSON[T any](v *T) json.RawMessage {
	if v == nil {
		return nil
	}
	data, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	return data
}

// shortSummary trims s to its first maxRevisionSummaryLen runes.
func shortSummary(s string) string {
	s = strings.TrimSpace(s)
	if runeLen(s) <= maxRevisionSummaryLen {
		return s
	}
	return strings.TrimSpace(string([]rune(s)[:maxRevisionSummaryLen]))
}

// noteRevisionSummary is a note's title, or its first non-blank content line.
func noteRevisionSummary(title, content string) string {
	if t := strings.TrimSpace(title); t != "" {
		return shortSummary(t)
	}
	for line := range strings.SplitSeq(content, "\n") {
		if l := strings.TrimSpace(line); l != "" {
			return shortSummary(l)
		}
	}
	return ""
}

// ---- recording ----

// aiSessionID returns the session of the novel's latest AI revision when it
// is through the same token and less than aiSessionGap old, else a new id.
func (p *Processor) aiSessionID(novelID, tokenID string, now time.Time) string {
	latest, _, _, err := p.ListRevisions(novelID, context.RevisionQuery{Limit: 1, ActorKind: ActorAI})
	if err == nil && len(latest) == 1 && latest[0].TokenID == tokenID &&
		latest[0].SessionID != "" && now.Sub(latest[0].UpdatedAt) < aiSessionGap {
		return latest[0].SessionID
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate session id: %v", err)
	}
	return id
}

// recordRevision stores a revision of a successful change. Author updates
// may merge into the latest revision; AI revisions never merge and get a
// session. The error is returned for callers that need the revision; the
// others ignore it (it is logged here).
func (p *Processor) recordRevision(actor Actor, novelID string, target model.RevisionTarget, targetID string,
	action model.RevisionAction, summary string, before, after json.RawMessage) (*context.RevisionRecord, error) {
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate revision id: %v", err)
		return nil, err
	}
	now := time.Now().UTC()
	r := &context.RevisionRecord{
		ID:        id,
		NovelID:   novelID,
		Target:    target,
		TargetID:  targetID,
		Action:    action,
		ActorKind: actor.Kind,
		Summary:   summary,
		Before:    before,
		After:     after,
		CreatedAt: now,
		UpdatedAt: now,
	}
	var mergeSince time.Time
	if actor.IsAI() {
		r.TokenID, r.TokenName = actor.TokenID, actor.TokenName
		r.SessionID = p.aiSessionID(novelID, actor.TokenID, now)
	} else if action == model.RevisionActionUpdate {
		mergeSince = now.Add(-authorRevisionMergeWindow)
	}
	stored, err := p.AddRevision(r, mergeSince)
	if err != nil {
		p.ProcLog.Errorf("Failed to record a revision of %s %s in novel %s: %v", target, targetID, novelID, err)
		return nil, err
	}
	return stored, nil
}

// ---- AI marks ----

// setMarks adds or removes AI marks; a failure is only logged (the marks are
// advisory and the change itself succeeded).
func (p *Processor) setMarks(novelID string, items []context.AIPendingItem, pending bool) {
	if len(items) == 0 {
		return
	}
	if err := p.SetAIPending(novelID, items, pending); err != nil {
		p.ProcLog.Errorf("Failed to update AI marks of novel %s: %v", novelID, err)
	}
}

// markByActor marks the item when the actor is the AI and clears its mark
// when it is the author. It returns the item's new aiPending.
func (p *Processor) markByActor(actor Actor, novelID string, target context.AIPendingTarget, id string) bool {
	p.setMarks(novelID, []context.AIPendingItem{{Target: target, TargetID: id}}, actor.IsAI())
	return actor.IsAI()
}

// aiMarks returns the AI marks of novelID as a set; a failure is logged and
// reads as no marks.
func (p *Processor) aiMarks(novelID string) map[context.AIPendingItem]struct{} {
	items, err := p.ListAIPending(novelID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load AI marks of novel %s: %v", novelID, err)
		return map[context.AIPendingItem]struct{}{}
	}
	set := make(map[context.AIPendingItem]struct{}, len(items))
	for _, it := range items {
		set[it] = struct{}{}
	}
	return set
}

func hasMark(marks map[context.AIPendingItem]struct{}, target context.AIPendingTarget, id string) bool {
	_, ok := marks[context.AIPendingItem{Target: target, TargetID: id}]
	return ok
}

// novelModel returns the author's view of n with its AI marks.
func (p *Processor) novelModel(n *context.NovelRecord) model.Novel {
	novel := n.ToModel()
	marks := p.aiMarks(n.ID)
	novel.AiPending = hasMark(marks, context.AIPendingNovel, n.ID)
	novel.AiPendingCount = len(marks)
	return novel
}

// outlineModel returns the outline with the ids of its marked nodes (only
// nodes that exist, in node order; never nil).
func (p *Processor) outlineModel(o *context.OutlineRecord) model.Outline {
	outline := o.ToModel()
	marks := p.aiMarks(o.NovelID)
	outline.AiPendingNodeIDs = []string{}
	for _, n := range o.Nodes {
		if hasMark(marks, context.AIPendingOutlineNode, n.ID) {
			outline.AiPendingNodeIDs = append(outline.AiPendingNodeIDs, n.ID)
		}
	}
	return outline
}

func outlineNodeEqual(a, b model.OutlineNode) bool {
	return a.ID == b.ID && a.Kind == b.Kind && a.X == b.X && a.Y == b.Y &&
		a.Title == b.Title && a.Summary == b.Summary && a.TimeLabel == b.TimeLabel &&
		a.Category == b.Category && a.CharacterID == b.CharacterID &&
		slices.Equal(a.CharacterIDs, b.CharacterIDs)
}

// changedOutlineNodes returns the ids of the nodes of newNodes that are not
// in oldNodes or differ from it in any way (position included).
func changedOutlineNodes(oldNodes, newNodes []model.OutlineNode) []context.AIPendingItem {
	old := make(map[string]model.OutlineNode, len(oldNodes))
	for _, n := range oldNodes {
		old[n.ID] = n
	}
	var changed []context.AIPendingItem
	for _, n := range newNodes {
		if o, ok := old[n.ID]; !ok || !outlineNodeEqual(o, n) {
			changed = append(changed, context.AIPendingItem{Target: context.AIPendingOutlineNode, TargetID: n.ID})
		}
	}
	return changed
}

// clearOutlineMarks removes every outline node mark of novelID.
func (p *Processor) clearOutlineMarks(novelID string) {
	var nodes []context.AIPendingItem
	for it := range p.aiMarks(novelID) {
		if it.Target == context.AIPendingOutlineNode {
			nodes = append(nodes, it)
		}
	}
	p.setMarks(novelID, nodes, false)
}

// ReviewMyAiChanges marks AI changes in novelID (owned by userID) as seen: no
// target clears every mark of the novel; note / character / outline need a
// targetId (for the outline a node id); novel clears the novel info mark.
func (p *Processor) ReviewMyAiChanges(userID, novelID string, req *model.RequestAiReview) *model.ErrorDetail {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return errDetail
	}
	var item context.AIPendingItem
	switch req.Target {
	case "":
		if err := p.ClearAIPending(novelID); err != nil {
			if errors.Is(err, context.ErrNovelNotFound) {
				return errNovelNotFound()
			}
			p.ProcLog.Errorf("Failed to clear AI marks of novel %s: %v", novelID, err)
			return errInternal("Failed to clear AI marks")
		}
		return nil
	case model.RevisionTargetNovel:
		item = context.AIPendingItem{Target: context.AIPendingNovel, TargetID: novelID}
	case model.RevisionTargetNote, model.RevisionTargetCharacter, model.RevisionTargetOutline:
		if req.TargetID == "" {
			return errInvalidRequest("targetId is required for target " + string(req.Target))
		}
		target := map[model.RevisionTarget]context.AIPendingTarget{
			model.RevisionTargetNote:      context.AIPendingNote,
			model.RevisionTargetCharacter: context.AIPendingCharacter,
			model.RevisionTargetOutline:   context.AIPendingOutlineNode,
		}[req.Target]
		item = context.AIPendingItem{Target: target, TargetID: req.TargetID}
	default:
		return errInvalidRequest("Unknown target " + string(req.Target))
	}
	if err := p.SetAIPending(novelID, []context.AIPendingItem{item}, false); err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to clear an AI mark of novel %s: %v", novelID, err)
		return errInternal("Failed to clear AI marks")
	}
	return nil
}

// ---- history ----

// ListMyRevisions returns the change history of novelID (owned by userID),
// newest first. q.Limit 0 means the default (50); otherwise 1-100. AfterSeq
// / BeforeSeq must not be negative; ActorKind is "" (any), author or ai.
func (p *Processor) ListMyRevisions(userID, novelID string, q context.RevisionQuery) (*model.RevisionPage, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	if q.Limit == 0 {
		q.Limit = defaultRevisionPageSize
	}
	switch {
	case q.Limit < 1 || q.Limit > maxRevisionPageSize:
		return nil, errInvalidRequest("limit must be 1-100")
	case q.AfterSeq < 0 || q.BeforeSeq < 0:
		return nil, errInvalidRequest("after and before must not be negative")
	case q.ActorKind != "" && !q.ActorKind.Valid():
		return nil, errInvalidRequest("actor must be author or ai")
	}
	recs, latest, hasMore, err := p.ListRevisions(novelID, q)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to list revisions of novel %s: %v", novelID, err)
		return nil, errInternal("Failed to load revisions")
	}
	page := &model.RevisionPage{Items: make([]model.RevisionSummary, 0, len(recs)), LatestSeq: latest, HasMore: hasMore}
	for _, r := range recs {
		page.Items = append(page.Items, r.ToSummary())
	}
	return page, nil
}

func (p *Processor) loadRevision(novelID, revisionID string) (*context.RevisionRecord, *model.ErrorDetail) {
	rec, err := p.GetRevision(novelID, revisionID)
	if err != nil {
		switch {
		case errors.Is(err, context.ErrNovelNotFound):
			return nil, errNovelNotFound()
		case errors.Is(err, context.ErrRevisionNotFound):
			return nil, errRevisionNotFound()
		}
		p.ProcLog.Errorf("Failed to load revision %s: %v", revisionID, err)
		return nil, errInternal("Failed to load revision")
	}
	return rec, nil
}

// GetMyRevision returns revisionID of novelID (owned by userID) with the item
// before and after it.
func (p *Processor) GetMyRevision(userID, novelID, revisionID string) (*model.Revision, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	rec, errDetail := p.loadRevision(novelID, revisionID)
	if errDetail != nil {
		return nil, errDetail
	}
	r := rec.ToModel()
	return &r, nil
}

// RestoreMyRevision puts the item of revisionID (in novelID, owned by userID)
// back to its state before that revision, records the restore as a new
// revision by the author and clears the item's AI marks.
func (p *Processor) RestoreMyRevision(userID, novelID, revisionID string) (*model.RevisionSummary, *model.ErrorDetail) {
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	rev, errDetail := p.loadRevision(novelID, revisionID)
	if errDetail != nil {
		return nil, errDetail
	}
	restored, errDetail := p.restoreItem(userID, novelID, rev.Target, rev.TargetID, rev.Before)
	if errDetail != nil {
		return nil, errDetail
	}
	summary := restored.ToSummary()
	return &summary, nil
}

// undoOrder is the order undo-session restores items in: characters first (so
// the outline can reference recreated ones), the outline last.
var undoOrder = map[model.RevisionTarget]int{
	model.RevisionTargetCharacter: 0,
	model.RevisionTargetNovel:     1,
	model.RevisionTargetNote:      2,
	model.RevisionTargetOutline:   3,
}

// UndoMyAiSession puts every item the AI session sessionID touched in novelID
// (owned by userID) back to its state before the session. Items that cannot
// be restored are skipped and counted. 404 REVISION_NOT_FOUND when the novel
// has no AI revision of that session.
func (p *Processor) UndoMyAiSession(userID, novelID, sessionID string) (*model.UndoSessionResponse, *model.ErrorDetail) {
	if strings.TrimSpace(sessionID) == "" {
		return nil, errInvalidRequest("sessionId is required")
	}
	if _, errDetail := p.ownedNovel(userID, novelID); errDetail != nil {
		return nil, errDetail
	}
	recs, _, _, err := p.ListRevisions(novelID, context.RevisionQuery{ActorKind: ActorAI, SessionID: sessionID})
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to list revisions of novel %s: %v", novelID, err)
		return nil, errInternal("Failed to load revisions")
	}
	if len(recs) == 0 {
		return nil, errRevisionNotFound()
	}
	// recs are newest first: the last one seen per item is its earliest
	type itemKey struct {
		target model.RevisionTarget
		id     string
	}
	earliest := map[itemKey]*context.RevisionRecord{}
	for _, r := range recs {
		earliest[itemKey{r.Target, r.TargetID}] = r
	}
	items := make([]*context.RevisionRecord, 0, len(earliest))
	for _, r := range earliest {
		items = append(items, r)
	}
	sort.Slice(items, func(i, j int) bool {
		if undoOrder[items[i].Target] != undoOrder[items[j].Target] {
			return undoOrder[items[i].Target] < undoOrder[items[j].Target]
		}
		return items[i].Seq < items[j].Seq
	})

	resp := &model.UndoSessionResponse{}
	for _, r := range items {
		if _, errDetail := p.restoreItem(userID, novelID, r.Target, r.TargetID, r.Before); errDetail != nil {
			p.ProcLog.Warnf("Undo of AI session %s: skipped %s %s: %s", sessionID, r.Target, r.TargetID, errDetail.Detail)
			resp.Skipped++
			continue
		}
		resp.Restored++
	}
	return resp, nil
}

// restoreItem puts one item back to state (an API model as JSON; nil = the
// item did not exist), records the restore and clears the item's AI marks.
func (p *Processor) restoreItem(userID, novelID string, target model.RevisionTarget, targetID string, state json.RawMessage) (*context.RevisionRecord, *model.ErrorDetail) {
	var (
		before, after json.RawMessage
		summary       string
		errDetail     *model.ErrorDetail
	)
	switch target {
	case model.RevisionTargetNote:
		before, after, summary, errDetail = p.restoreNote(novelID, targetID, state)
	case model.RevisionTargetCharacter:
		before, after, summary, errDetail = p.restoreCharacter(userID, novelID, targetID, state)
	case model.RevisionTargetOutline:
		before, after, errDetail = p.restoreOutline(novelID, state)
	case model.RevisionTargetNovel:
		before, after, summary, errDetail = p.restoreNovel(userID, novelID, state)
	default:
		errDetail = newError(http.StatusBadRequest, model.ErrCodeRevisionNotRestorable, "Unknown revision target")
	}
	if errDetail != nil {
		return nil, errDetail
	}
	rec, err := p.recordRevision(AuthorActor(userID), novelID, target, targetID, model.RevisionActionRestore, summary, before, after)
	if err != nil {
		return nil, errInternal("Restored, but failed to record the restore")
	}
	return rec, nil
}

func decodeState[T any](state json.RawMessage) (*T, *model.ErrorDetail) {
	if len(state) == 0 || string(state) == "null" {
		return nil, nil
	}
	var v T
	if err := json.Unmarshal(state, &v); err != nil {
		return nil, newError(http.StatusBadRequest, model.ErrCodeRevisionNotRestorable, "The revision's snapshot is unreadable")
	}
	return &v, nil
}

func (p *Processor) restoreNote(novelID, noteID string, state json.RawMessage) (json.RawMessage, json.RawMessage, string, *model.ErrorDetail) {
	want, errDetail := decodeState[model.Note](state)
	if errDetail != nil {
		return nil, nil, "", errDetail
	}
	cur, err := p.GetNote(novelID, noteID)
	if err != nil && !errors.Is(err, context.ErrNoteNotFound) {
		return nil, nil, "", p.noteStoreError(err, "restore note")
	}
	var before json.RawMessage
	if cur != nil {
		m := cur.ToModel()
		before = toJSON(&m)
	}
	now := time.Now().UTC()
	switch {
	case want == nil && cur == nil:
		return before, nil, "", nil
	case want == nil:
		if err := p.DeleteNote(novelID, noteID, now); err != nil {
			return nil, nil, "", p.noteStoreError(err, "restore note")
		}
		return before, nil, noteRevisionSummary(cur.Title, cur.Content), nil
	}
	title, fieldErr := normalizeNote(want.Title, want.Content)
	if fieldErr != nil {
		return nil, nil, "", invalidField(model.ErrCodeInvalidNote, "note", fieldErr)
	}
	var rec *context.NoteRecord
	if cur != nil {
		rec, err = p.UpdateNote(novelID, noteID, cur.Version, func(n *context.NoteRecord) error {
			n.Title, n.Content, n.Pinned, n.UpdatedAt = title, want.Content, want.Pinned, now
			return nil
		})
	} else {
		createdAt := want.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		}
		rec = &context.NoteRecord{ID: noteID, NovelID: novelID, Title: title, Content: want.Content,
			Pinned: want.Pinned, Version: 1, CreatedAt: createdAt, UpdatedAt: now}
		err = p.CreateNote(rec)
	}
	if err != nil {
		return nil, nil, "", p.noteStoreError(err, "restore note")
	}
	p.setMarks(novelID, []context.AIPendingItem{{Target: context.AIPendingNote, TargetID: noteID}}, false)
	m := rec.ToModel()
	return before, toJSON(&m), noteRevisionSummary(rec.Title, rec.Content), nil
}

func (p *Processor) restoreCharacter(userID, novelID, characterID string, state json.RawMessage) (json.RawMessage, json.RawMessage, string, *model.ErrorDetail) {
	want, errDetail := decodeState[model.Character](state)
	if errDetail != nil {
		return nil, nil, "", errDetail
	}
	cur, errDetail := p.findCharacter(novelID, characterID)
	if errDetail != nil {
		return nil, nil, "", errDetail
	}
	var before json.RawMessage
	if cur != nil {
		m := cur.ToModel()
		before = toJSON(&m)
	}
	switch {
	case want == nil && cur == nil:
		return before, nil, "", nil
	case want == nil:
		if errDetail := p.deleteCharacter(AuthorActor(userID), novelID, characterID); errDetail != nil {
			return nil, nil, "", errDetail
		}
		return before, nil, cur.Name, nil
	}
	in, fieldErr := normalizeCharacter(&model.RequestCharacter{
		Name: want.Name, Aliases: want.Aliases, Role: want.Role, Gender: want.Gender, Age: want.Age,
		Appearance: want.Appearance, Personality: want.Personality, Background: want.Background,
		Notes: want.Notes, Color: want.Color,
	})
	if fieldErr != nil {
		return nil, nil, "", invalidField(model.ErrCodeInvalidCharacter, "character", fieldErr)
	}
	now := time.Now().UTC()
	var rec *context.CharacterRecord
	var err error
	if cur != nil {
		rec, err = p.UpdateCharacter(novelID, characterID, func(c *context.CharacterRecord) error {
			applyCharacter(c, in, now)
			return nil
		})
	} else {
		createdAt := want.CreatedAt
		if createdAt.IsZero() {
			createdAt = now
		}
		rec = &context.CharacterRecord{ID: characterID, NovelID: novelID, CreatedAt: createdAt}
		applyCharacter(rec, in, now)
		err = p.CreateCharacter(rec)
	}
	if err != nil {
		return nil, nil, "", p.characterStoreError(err, "restore character")
	}
	p.setMarks(novelID, []context.AIPendingItem{{Target: context.AIPendingCharacter, TargetID: characterID}}, false)
	m := rec.ToModel()
	return before, toJSON(&m), rec.Name, nil
}

// findCharacter returns the character, or nil when the novel has none with
// that id.
func (p *Processor) findCharacter(novelID, characterID string) (*context.CharacterRecord, *model.ErrorDetail) {
	chars, err := p.ListCharacters(novelID)
	if err != nil {
		return nil, p.characterStoreError(err, "load characters")
	}
	for _, c := range chars {
		if c.ID == characterID {
			return c, nil
		}
	}
	return nil, nil
}

// sanitizeOutline drops every reference to a character not in chars: its
// character nodes and every edge touching them, its character edges and its
// id in event nodes' characterIds.
func sanitizeOutline(nodes []model.OutlineNode, edges []model.OutlineEdge, chars map[string]struct{}) ([]model.OutlineNode, []model.OutlineEdge) {
	known := func(id string) bool {
		_, ok := chars[id]
		return ok
	}
	removed := map[string]struct{}{}
	outNodes := make([]model.OutlineNode, 0, len(nodes))
	for _, n := range nodes {
		if n.Kind == model.OutlineNodeCharacter && !known(n.CharacterID) {
			removed[n.ID] = struct{}{}
			continue
		}
		if len(n.CharacterIDs) > 0 {
			n.CharacterIDs = slices.DeleteFunc(slices.Clone(n.CharacterIDs), func(c string) bool { return !known(c) })
		}
		outNodes = append(outNodes, n)
	}
	outEdges := make([]model.OutlineEdge, 0, len(edges))
	for _, e := range edges {
		_, src := removed[e.Source]
		_, dst := removed[e.Target]
		if src || dst || (e.Kind == model.OutlineEdgeCharacter && !known(e.CharacterID)) {
			continue
		}
		outEdges = append(outEdges, e)
	}
	return outNodes, outEdges
}

func (p *Processor) restoreOutline(novelID string, state json.RawMessage) (json.RawMessage, json.RawMessage, *model.ErrorDetail) {
	want, errDetail := decodeState[model.Outline](state)
	if errDetail != nil {
		return nil, nil, errDetail
	}
	if want == nil {
		want = &model.Outline{}
	}
	cur, err := p.GetOutline(novelID)
	if err != nil {
		if errors.Is(err, context.ErrNovelNotFound) {
			return nil, nil, errNovelNotFound()
		}
		p.ProcLog.Errorf("Failed to load outline %s: %v", novelID, err)
		return nil, nil, errInternal("Failed to restore outline")
	}
	chars, err := p.ListCharacters(novelID)
	if err != nil {
		return nil, nil, p.characterStoreError(err, "load characters")
	}
	charIDs := make(map[string]struct{}, len(chars))
	for _, c := range chars {
		charIDs[c.ID] = struct{}{}
	}
	nodes, edges := sanitizeOutline(want.Nodes, want.Edges, charIDs)
	nodes, edges, fieldErr := normalizeOutline(nodes, edges, charIDs)
	if fieldErr != nil {
		return nil, nil, invalidField(model.ErrCodeInvalidOutline, "outline", fieldErr)
	}
	rec, err := p.PutOutline(novelID, cur.Version, nodes, edges, time.Now().UTC())
	if err != nil {
		return nil, nil, p.outlineStoreError(novelID, err)
	}
	p.clearOutlineMarks(novelID)
	beforeModel, afterModel := outlineSnapshot(cur), outlineSnapshot(rec)
	return toJSON(&beforeModel), toJSON(&afterModel), nil
}

// outlineSnapshot is the outline as stored in a revision (no AI marks).
func outlineSnapshot(o *context.OutlineRecord) model.Outline {
	m := o.ToModel()
	m.AiPendingNodeIDs = []string{}
	return m
}

func (p *Processor) restoreNovel(userID, novelID string, state json.RawMessage) (json.RawMessage, json.RawMessage, string, *model.ErrorDetail) {
	want, errDetail := decodeState[model.Novel](state)
	if errDetail != nil {
		return nil, nil, "", errDetail
	}
	if want == nil {
		return nil, nil, "", newError(http.StatusBadRequest, model.ErrCodeRevisionNotRestorable, "The creation of a novel cannot be undone")
	}
	in, fieldErr := normalizeNovel(&model.RequestNovel{
		Title: want.Title, Synopsis: want.Synopsis, Genres: want.Genres, Tags: want.Tags, Status: want.Status,
	})
	if fieldErr != nil {
		return nil, nil, "", invalidField(model.ErrCodeInvalidNovel, "novel", fieldErr)
	}
	before, rec, errDetail := p.updateNovelInfo(userID, novelID, in)
	if errDetail != nil {
		return nil, nil, "", errDetail
	}
	p.setMarks(novelID, []context.AIPendingItem{{Target: context.AIPendingNovel, TargetID: novelID}}, false)
	b, a := novelSnapshot(before), novelSnapshot(rec)
	return toJSON(&b), toJSON(&a), rec.Title, nil
}

// novelSnapshot is the novel as stored in a revision (no AI marks).
func novelSnapshot(n *context.NovelRecord) model.Novel {
	return n.ToModel()
}
