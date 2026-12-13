package mcp

import (
	"backend/model"
	gocontext "context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"slices"
)

// outline operations of apply_outline_changes
const (
	opAddNode    = "add_node"
	opUpdateNode = "update_node"
	opRemoveNode = "remove_node"
	opAddEdge    = "add_edge"
	opUpdateEdge = "update_edge"
	opRemoveEdge = "remove_edge"
)

type outlineOut struct {
	Outline        model.Outline     `json:"outline"`
	CharacterNames map[string]string `json:"characterNames"`
}

type appliedOut struct {
	Outline model.Outline     `json:"outline"`
	Refs    map[string]string `json:"refs"`
}

// outlineOp is one operation of apply_outline_changes: a flat object
// discriminated by op.
type outlineOp struct {
	Op           string   `json:"op" jsonschema:"add_node, update_node, remove_node, add_edge, update_edge or remove_edge"`
	Ref          string   `json:"ref,omitempty" jsonschema:"add_node / add_edge: a label of your choice (such as e1) that later operations of this batch can use in place of the new id; refs answers the real ids"`
	ID           string   `json:"id,omitempty" jsonschema:"update_node / remove_node / update_edge / remove_edge: the id of the node or line (or a ref from this batch)"`
	Kind         string   `json:"kind,omitempty" jsonschema:"add_node: event (a plot event on the timeline), world (a place, faction, item or rule), character (a character of the database on the canvas) or note (a free note card). Cannot be changed later"`
	Title        *string  `json:"title,omitempty" jsonschema:"node title, at most 100 characters"`
	Summary      *string  `json:"summary,omitempty" jsonschema:"node text, at most 2000 characters"`
	TimeLabel    *string  `json:"timeLabel,omitempty" jsonschema:"event nodes only: when it happens in the story (such as Day 1 or 第三夜), at most 50 characters"`
	Category     *string  `json:"category,omitempty" jsonschema:"world nodes only: location, faction, item, rule or other (the default)"`
	CharacterID  *string  `json:"characterId,omitempty" jsonschema:"character nodes (required): the character id from the database; character lines: the character the line follows (inferred when exactly one end is a character node)"`
	CharacterIDs []string `json:"characterIds,omitempty" jsonschema:"event nodes only: ids of the characters taking part (replaces the list on update_node)"`
	X            *float64 `json:"x,omitempty" jsonschema:"node position on the canvas; omit to place the node automatically"`
	Y            *float64 `json:"y,omitempty" jsonschema:"node position on the canvas; omit to place the node automatically"`
	Source       string   `json:"source,omitempty" jsonschema:"add_edge: the node the line starts at (id or ref)"`
	Target       string   `json:"target,omitempty" jsonschema:"add_edge: the node the line ends at (id or ref)"`
	EdgeKind     string   `json:"edgeKind,omitempty" jsonschema:"add_edge / update_edge: timeline (the main story order, event to the next event), branch (a side plot leaving an event), character (a character's path through events) or relation (any other connection)"`
	Label        *string  `json:"label,omitempty" jsonschema:"line label, at most 50 characters"`
}

type applyOutlineIn struct {
	NovelRef
	Version    int         `json:"version" jsonschema:"the outline version your operations are based on (from get_outline or get_novel_overview; 0 for a never-saved outline). A stale version is refused with OUTLINE_CONFLICT"`
	Operations []outlineOp `json:"operations" jsonschema:"the operations, applied in order as one all-or-nothing batch"`
	Relayout   bool        `json:"relayout,omitempty" jsonschema:"lay out every node again automatically (moves the author's cards too - only when asked or the canvas is a mess); by default only nodes added without x/y are placed"`
}

func (s *Server) addOutlineTools() {
	addTool(s, toolSpec{
		name:     "get_outline",
		title:    "Read the outline",
		readOnly: true,
		description: "Read the novel's outline graph: its version, the nodes (id, kind, x, y, title, summary, timeLabel for events, category for world nodes, " +
			"characterId for character nodes, characterIds for events) and the lines (id, source, target, kind, label, characterId for character lines), " +
			"plus characterNames mapping character ids to names.",
	}, func(_ gocontext.Context, c *caller, in novelIn) (*outlineOut, *toolError) {
		outline, errDetail := s.proc.GetMyOutline(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		chars, errDetail := s.proc.ListMyCharacters(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		names := make(map[string]string, len(chars))
		for _, ch := range chars {
			names[ch.ID] = ch.Name
		}
		return &outlineOut{Outline: *outline, CharacterNames: names}, nil
	})

	addTool(s, toolSpec{
		name:    "apply_outline_changes",
		title:   "Change the outline",
		argCode: model.ErrCodeInvalidOutline,
		enums: map[string][]string{
			"operations.op":       {opAddNode, opUpdateNode, opRemoveNode, opAddEdge, opUpdateEdge, opRemoveEdge},
			"operations.kind":     enumOf(model.OutlineNodeEvent, model.OutlineNodeWorld, model.OutlineNodeCharacter, model.OutlineNodeNote),
			"operations.category": enumOf(model.WorldCategoryLocation, model.WorldCategoryFaction, model.WorldCategoryItem, model.WorldCategoryRule, model.WorldCategoryOther),
			"operations.edgeKind": enumOf(model.OutlineEdgeTimeline, model.OutlineEdgeBranch, model.OutlineEdgeCharacter, model.OutlineEdgeRelation),
		},
		description: "Edit the outline in one all-or-nothing batch: add, update and remove nodes and lines, then save once. Operations:\n" +
			"- add_node {kind, ref?, title?, summary?, timeLabel? (event), category? (world), characterId (character, required), characterIds? (event), x?, y?}\n" +
			"- update_node {id, fields to change} (partial; kind cannot change)\n" +
			"- remove_node {id} (also removes its lines)\n" +
			"- add_edge {source, target, edgeKind, ref?, label?, characterId? (character lines)}\n" +
			"- update_edge {id, label?, edgeKind?}\n" +
			"- remove_edge {id}\n" +
			"Give new nodes a ref (e1, e2, ...) and use the refs as source/target/id in later operations of the same batch; the result maps every ref to its real id. " +
			"Conventions: the main plot is a chain of event nodes joined by timeline lines; side plots leave an event through a branch line; " +
			"places, factions, items and rules are world nodes linked with relation lines; character nodes show a character of the database on the canvas. " +
			"Nodes without x/y are laid out automatically (timeline left to right, branches below, world nodes above, characters in a column on the left, " +
			"notes at the bottom) without moving the author's cards. Limits: 500 nodes, 2000 lines, titles 100 characters, summaries 2000. " +
			"version must be the version you read; if the author changed the outline since, nothing is saved (OUTLINE_CONFLICT): read it again and rebuild the batch. " +
			"Keep what the author placed: add and refine rather than remove, and put proposals you are unsure about into note nodes.",
	}, func(_ gocontext.Context, c *caller, in applyOutlineIn) (*appliedOut, *toolError) {
		cur, errDetail := s.proc.GetMyOutline(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		// refuse a stale batch before checking it, so the AI is told to
		// reload rather than about ids that may have changed
		if cur.Version != in.Version {
			return nil, newToolError(model.ErrCodeOutlineConflict, "The outline is at version %d, not %d", cur.Version, in.Version)
		}
		chars, errDetail := s.proc.ListMyCharacters(c.user.ID, in.NovelID)
		if errDetail != nil {
			return nil, fromDetail(errDetail)
		}
		charIDs := make(map[string]struct{}, len(chars))
		for _, ch := range chars {
			charIDs[ch.ID] = struct{}{}
		}
		b, toolErr := applyOperations(cur, in.Operations, newOutlineID)
		if toolErr != nil {
			return nil, toolErr
		}
		autoLayout(b.nodes, b.edges, b.placed, in.Relayout)
		saved, errDetail := s.proc.SaveMyOutline(c.actor(), in.NovelID, &model.RequestOutline{Version: in.Version, Nodes: b.nodes, Edges: b.edges})
		if errDetail != nil {
			e := fromDetail(errDetail)
			if ref := b.refOf(e.Field); ref != "" {
				e.Field += " (ref " + ref + ")"
			}
			return nil, e
		}
		return &appliedOut{Outline: *saved, Refs: b.refs}, nil
	})
}

// newOutlineID returns a random id for a new node or line (32 hex digits).
func newOutlineID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}

// outlineBatch is an outline being changed by a batch of operations.
type outlineBatch struct {
	nodes []model.OutlineNode
	edges []model.OutlineEdge
	// placed[i]: nodes[i] has a position (kept by the layout unless relayout)
	placed []bool
	refs   map[string]string
	newID  func() string
}

func (b *outlineBatch) nodeIndex(id string) int {
	return slices.IndexFunc(b.nodes, func(n model.OutlineNode) bool { return n.ID == id })
}

func (b *outlineBatch) edgeIndex(id string) int {
	return slices.IndexFunc(b.edges, func(e model.OutlineEdge) bool { return e.ID == id })
}

// resolve maps a ref of this batch to its id; anything else is taken as an id.
func (b *outlineBatch) resolve(idOrRef string) string {
	if id, ok := b.refs[idOrRef]; ok {
		return id
	}
	return idOrRef
}

// refOf returns the ref that maps to id, if any.
func (b *outlineBatch) refOf(id string) string {
	for ref, v := range b.refs {
		if v == id {
			return ref
		}
	}
	return ""
}

// applyOperations applies ops to a copy of cur. It checks the batch itself
// (operations, ids, refs, required fields); the processor validates the
// result (limits, lengths, characters) when it is saved.
func applyOperations(cur *model.Outline, ops []outlineOp, newID func() string) (*outlineBatch, *toolError) {
	b := &outlineBatch{
		nodes:  make([]model.OutlineNode, 0, len(cur.Nodes)+len(ops)),
		edges:  make([]model.OutlineEdge, 0, len(cur.Edges)+len(ops)),
		placed: make([]bool, 0, len(cur.Nodes)+len(ops)),
		refs:   map[string]string{},
		newID:  newID,
	}
	for _, n := range cur.Nodes {
		n.CharacterIDs = slices.Clone(n.CharacterIDs)
		b.nodes = append(b.nodes, n)
		b.placed = append(b.placed, true)
	}
	b.edges = append(b.edges, cur.Edges...)
	if len(ops) == 0 {
		return nil, &toolError{Code: model.ErrCodeInvalidOutline, Detail: "operations must not be empty", Field: "operations"}
	}
	for i, op := range ops {
		if err := b.apply(op); err != "" {
			return nil, &toolError{Code: model.ErrCodeInvalidOutline,
				Detail: fmt.Sprintf("operation %d (%s): %s", i+1, op.Op, err),
				Hint:   "Nothing was saved; fix this operation and send the whole batch again."}
		}
	}
	return b, nil
}

// apply applies one operation; it returns what is wrong with it, or "".
func (b *outlineBatch) apply(op outlineOp) string {
	switch op.Op {
	case opAddNode:
		return b.addNode(op)
	case opUpdateNode:
		return b.updateNode(op)
	case opRemoveNode:
		if op.ID == "" {
			return "id is required"
		}
		id := b.resolve(op.ID)
		i := b.nodeIndex(id)
		if i < 0 {
			return fmt.Sprintf("unknown node %q", op.ID)
		}
		b.nodes = slices.Delete(b.nodes, i, i+1)
		b.placed = slices.Delete(b.placed, i, i+1)
		b.edges = slices.DeleteFunc(b.edges, func(e model.OutlineEdge) bool { return e.Source == id || e.Target == id })
		return ""
	case opAddEdge:
		return b.addEdge(op)
	case opUpdateEdge:
		return b.updateEdge(op)
	case opRemoveEdge:
		if op.ID == "" {
			return "id is required"
		}
		i := b.edgeIndex(b.resolve(op.ID))
		if i < 0 {
			return fmt.Sprintf("unknown line %q", op.ID)
		}
		b.edges = slices.Delete(b.edges, i, i+1)
		return ""
	case "":
		return "op is required"
	}
	return fmt.Sprintf("unknown op %q (use add_node, update_node, remove_node, add_edge, update_edge or remove_edge)", op.Op)
}

// newRef records ref for a new id; it returns what is wrong, or "".
func (b *outlineBatch) newRef(ref, id string) string {
	if ref == "" {
		return ""
	}
	if _, dup := b.refs[ref]; dup {
		return fmt.Sprintf("ref %q is used twice in this batch", ref)
	}
	b.refs[ref] = id
	return ""
}

func (b *outlineBatch) addNode(op outlineOp) string {
	kind := model.OutlineNodeKind(op.Kind)
	if op.Kind == "" {
		return "kind is required (event, world, character or note)"
	}
	if !kind.Valid() {
		return fmt.Sprintf("unknown kind %q (use event, world, character or note)", op.Kind)
	}
	if op.ID != "" {
		return "add_node takes no id (use ref to name the new node)"
	}
	n := model.OutlineNode{ID: b.newID(), Kind: kind}
	if kind == model.OutlineNodeWorld {
		n.Category = model.WorldCategoryOther
	}
	if kind == model.OutlineNodeCharacter && (op.CharacterID == nil || *op.CharacterID == "") {
		return "characterId is required for a character node"
	}
	if msg := setNodeFields(&n, op); msg != "" {
		return msg
	}
	if (op.X == nil) != (op.Y == nil) {
		return "give both x and y, or neither"
	}
	placed := op.X != nil
	if placed {
		n.X, n.Y = *op.X, *op.Y
	}
	if msg := b.newRef(op.Ref, n.ID); msg != "" {
		return msg
	}
	b.nodes = append(b.nodes, n)
	b.placed = append(b.placed, placed)
	return ""
}

func (b *outlineBatch) updateNode(op outlineOp) string {
	if op.ID == "" {
		return "id is required"
	}
	i := b.nodeIndex(b.resolve(op.ID))
	if i < 0 {
		return fmt.Sprintf("unknown node %q", op.ID)
	}
	n := &b.nodes[i]
	if op.Kind != "" && model.OutlineNodeKind(op.Kind) != n.Kind {
		return fmt.Sprintf("the kind of a node cannot change (it is %s); remove it and add a new one", n.Kind)
	}
	if op.Ref != "" || op.Source != "" || op.Target != "" || op.EdgeKind != "" {
		return "update_node takes id and node fields only"
	}
	if msg := setNodeFields(n, op); msg != "" {
		return msg
	}
	if op.X != nil {
		n.X = *op.X
		b.placed[i] = true
	}
	if op.Y != nil {
		n.Y = *op.Y
		b.placed[i] = true
	}
	return ""
}

// setNodeFields copies the node fields given in op to n, checking that they
// fit its kind.
func setNodeFields(n *model.OutlineNode, op outlineOp) string {
	if op.Title != nil {
		n.Title = *op.Title
	}
	if op.Summary != nil {
		n.Summary = *op.Summary
	}
	if op.TimeLabel != nil {
		if n.Kind != model.OutlineNodeEvent && *op.TimeLabel != "" {
			return "only event nodes have a timeLabel"
		}
		n.TimeLabel = *op.TimeLabel
	}
	if op.Category != nil {
		if n.Kind != model.OutlineNodeWorld {
			return "only world nodes have a category"
		}
		n.Category = model.WorldCategory(*op.Category)
	}
	if op.CharacterID != nil {
		if n.Kind != model.OutlineNodeCharacter {
			return "only character nodes have a characterId (use characterIds for the characters of an event)"
		}
		n.CharacterID = *op.CharacterID
	}
	if op.CharacterIDs != nil {
		if n.Kind != model.OutlineNodeEvent {
			return "only event nodes have characterIds"
		}
		n.CharacterIDs = slices.Clone(op.CharacterIDs)
	}
	return ""
}

func (b *outlineBatch) addEdge(op outlineOp) string {
	if op.ID != "" {
		return "add_edge takes no id (use ref to name the new line)"
	}
	if op.Source == "" {
		return "source is required"
	}
	if op.Target == "" {
		return "target is required"
	}
	src, dst := b.nodeIndex(b.resolve(op.Source)), b.nodeIndex(b.resolve(op.Target))
	if src < 0 {
		return fmt.Sprintf("unknown source %q", op.Source)
	}
	if dst < 0 {
		return fmt.Sprintf("unknown target %q", op.Target)
	}
	kind := model.OutlineEdgeKind(op.EdgeKind)
	if op.EdgeKind == "" {
		return "edgeKind is required (timeline, branch, character or relation)"
	}
	if !kind.Valid() {
		return fmt.Sprintf("unknown edgeKind %q (use timeline, branch, character or relation)", op.EdgeKind)
	}
	e := model.OutlineEdge{ID: b.newID(), Source: b.nodes[src].ID, Target: b.nodes[dst].ID, Kind: kind}
	if op.Label != nil {
		e.Label = *op.Label
	}
	if msg := b.setEdgeCharacter(&e, op.CharacterID); msg != "" {
		return msg
	}
	if msg := b.newRef(op.Ref, e.ID); msg != "" {
		return msg
	}
	b.edges = append(b.edges, e)
	return ""
}

// setEdgeCharacter sets the character of a character line: the one given,
// or the character of its only character-node end. Other lines have none.
func (b *outlineBatch) setEdgeCharacter(e *model.OutlineEdge, given *string) string {
	if e.Kind != model.OutlineEdgeCharacter {
		if given != nil && *given != "" {
			return "only character lines have a characterId"
		}
		e.CharacterID = ""
		return ""
	}
	if given != nil && *given != "" {
		e.CharacterID = *given
		return ""
	}
	if e.CharacterID != "" {
		return ""
	}
	var found []string
	for _, id := range []string{e.Source, e.Target} {
		if i := b.nodeIndex(id); i >= 0 && b.nodes[i].Kind == model.OutlineNodeCharacter {
			found = append(found, b.nodes[i].CharacterID)
		}
	}
	if len(found) != 1 {
		return "characterId is required for a character line (the character whose path it shows)"
	}
	e.CharacterID = found[0]
	return ""
}

func (b *outlineBatch) updateEdge(op outlineOp) string {
	if op.ID == "" {
		return "id is required"
	}
	i := b.edgeIndex(b.resolve(op.ID))
	if i < 0 {
		return fmt.Sprintf("unknown line %q", op.ID)
	}
	if op.Source != "" || op.Target != "" {
		return "the ends of a line cannot change; remove it and add a new one"
	}
	e := &b.edges[i]
	if op.Label != nil {
		e.Label = *op.Label
	}
	if op.EdgeKind != "" {
		kind := model.OutlineEdgeKind(op.EdgeKind)
		if !kind.Valid() {
			return fmt.Sprintf("unknown edgeKind %q (use timeline, branch, character or relation)", op.EdgeKind)
		}
		if kind != e.Kind {
			e.CharacterID = ""
		}
		e.Kind = kind
	}
	return b.setEdgeCharacter(e, op.CharacterID)
}
