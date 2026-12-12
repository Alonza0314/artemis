package mcp

import (
	"backend/model"
	"math"
	"sort"
)

// Automatic layout of outline nodes. Cards are about 220x110 on the canvas.
const (
	layoutColStep  = 280.0 // between events along the timeline
	layoutRowStep  = 180.0 // between rows (branches, world row, note row)
	layoutCharStep = 140.0 // between character cards in their column
	// two card origins closer than this in both directions overlap
	layoutMinDX = 230.0
	layoutMinDY = 120.0
	// how far (in grid steps) to look around the ideal spot for a free one
	layoutSearchRadius = 12
)

// layout places nodes on the canvas: the ones not placed yet, or every node
// when relayout. Placed nodes keep their position (unless relayout) and are
// obstacles. The result is deterministic.
//
//   - events follow the timeline left to right (timeline lines), events
//     reached through a branch line go in rows below their source;
//   - world nodes go in a row above the events, next to an event they are
//     connected to when there is one;
//   - character nodes go in a column left of the events;
//   - note nodes go in a row below everything.
//
// No card is put on top of another: when the ideal spot is taken, the
// nearest free spot (in the kind's direction) is used.
type layout struct {
	nodes []model.OutlineNode
	done  []bool
	index map[string]int
	// event graph: timeline / branch successors and predecessors (event to
	// event lines only)
	tlOut, tlIn, brOut, brIn [][]int
	// every line, both directions
	adjacent [][]int
	// search offsets per kind, computed when first needed
	offs map[model.OutlineNodeKind][]searchOffset
}

// autoLayout runs the layout on nodes in place; placed[i] tells whether
// nodes[i] already has a position.
func autoLayout(nodes []model.OutlineNode, edges []model.OutlineEdge, placed []bool, relayout bool) {
	l := &layout{
		nodes:    nodes,
		done:     make([]bool, len(nodes)),
		index:    make(map[string]int, len(nodes)),
		tlOut:    make([][]int, len(nodes)),
		tlIn:     make([][]int, len(nodes)),
		brOut:    make([][]int, len(nodes)),
		brIn:     make([][]int, len(nodes)),
		adjacent: make([][]int, len(nodes)),
		offs:     map[model.OutlineNodeKind][]searchOffset{},
	}
	pending := false
	for i, n := range nodes {
		l.index[n.ID] = i
		l.done[i] = placed[i] && !relayout
		if !l.done[i] {
			pending = true
		}
	}
	if !pending {
		return
	}
	for _, e := range edges {
		s, okS := l.index[e.Source]
		t, okT := l.index[e.Target]
		if !okS || !okT || s == t {
			continue
		}
		l.adjacent[s] = append(l.adjacent[s], t)
		l.adjacent[t] = append(l.adjacent[t], s)
		if nodes[s].Kind != model.OutlineNodeEvent || nodes[t].Kind != model.OutlineNodeEvent {
			continue
		}
		switch e.Kind {
		case model.OutlineEdgeTimeline:
			l.tlOut[s] = append(l.tlOut[s], t)
			l.tlIn[t] = append(l.tlIn[t], s)
		case model.OutlineEdgeBranch:
			l.brOut[s] = append(l.brOut[s], t)
			l.brIn[t] = append(l.brIn[t], s)
		}
	}

	for _, i := range l.eventOrder() {
		if !l.done[i] {
			x, y := l.idealEvent(i)
			l.place(i, x, y)
		}
	}
	for _, kind := range []model.OutlineNodeKind{model.OutlineNodeWorld, model.OutlineNodeCharacter, model.OutlineNodeNote} {
		for i := range nodes {
			if l.done[i] || nodes[i].Kind != kind {
				continue
			}
			var x, y float64
			switch kind {
			case model.OutlineNodeWorld:
				x, y = l.idealWorld(i)
			case model.OutlineNodeCharacter:
				x, y = l.idealCharacter()
			default:
				x, y = l.idealNote()
			}
			l.place(i, x, y)
		}
	}
	// nodes of an unknown kind (the processor refuses them anyway)
	for i := range nodes {
		if !l.done[i] {
			l.place(i, 0, 0)
		}
	}
}

// eventOrder is the order events are placed in: a depth-first walk from the
// events no timeline or branch line leads to (in node order), timeline
// successors before branches, so a timeline is laid out before its side
// plots. Events only reachable through a cycle come last.
func (l *layout) eventOrder() []int {
	visited := make([]bool, len(l.nodes))
	var order []int
	walk := func(start int) {
		stack := []int{start}
		for len(stack) > 0 {
			i := stack[len(stack)-1]
			stack = stack[:len(stack)-1]
			if visited[i] {
				continue
			}
			visited[i] = true
			order = append(order, i)
			// pushed in reverse so the first timeline successor is next
			next := append(append([]int{}, l.tlOut[i]...), l.brOut[i]...)
			for k := len(next) - 1; k >= 0; k-- {
				if !visited[next[k]] {
					stack = append(stack, next[k])
				}
			}
		}
	}
	for i, n := range l.nodes {
		if n.Kind == model.OutlineNodeEvent && len(l.tlIn[i]) == 0 && len(l.brIn[i]) == 0 {
			walk(i)
		}
	}
	for i, n := range l.nodes {
		if n.Kind == model.OutlineNodeEvent && !visited[i] {
			walk(i)
		}
	}
	return order
}

// idealEvent is where event i belongs: after its timeline predecessor, below
// and after its branch source, before its timeline successor, or else at the
// right end of the events.
func (l *layout) idealEvent(i int) (float64, float64) {
	if p, ok := l.rightmostDone(l.tlIn[i]); ok {
		return l.nodes[p].X + layoutColStep, l.nodes[p].Y
	}
	if p, ok := l.rightmostDone(l.brIn[i]); ok {
		return l.nodes[p].X + layoutColStep, l.nodes[p].Y + layoutRowStep
	}
	for _, s := range l.tlOut[i] {
		if l.done[s] {
			return l.nodes[s].X - layoutColStep, l.nodes[s].Y
		}
	}
	if _, maxX, top, _, ok := l.bounds(model.OutlineNodeEvent); ok {
		return maxX + layoutColStep, top
	}
	if minX, _, top, _, ok := l.bounds(""); ok {
		return minX, top
	}
	return 0, 0
}

// idealWorld is a spot in the row above the events: above an event the node
// is connected to, else right of the other world nodes of that row.
func (l *layout) idealWorld(i int) (float64, float64) {
	y := -layoutRowStep
	minX := 0.0
	if eMinX, _, top, _, ok := l.bounds(model.OutlineNodeEvent); ok {
		y, minX = top-layoutRowStep, eMinX
	}
	for _, j := range l.adjacent[i] {
		if l.done[j] && l.nodes[j].Kind == model.OutlineNodeEvent {
			return l.nodes[j].X, y
		}
	}
	if x, ok := l.rowEnd(model.OutlineNodeWorld, y); ok {
		return x + layoutColStep, y
	}
	return minX, y
}

// idealCharacter is the next spot of the column left of everything else.
func (l *layout) idealCharacter() (float64, float64) {
	x, y := -layoutColStep, 0.0
	if minX, _, top, _, ok := l.boundsExcept(model.OutlineNodeCharacter); ok {
		x, y = minX-layoutColStep, top
	}
	if eMinX, _, top, _, ok := l.bounds(model.OutlineNodeEvent); ok {
		y = top
		if eMinX-layoutColStep < x {
			x = eMinX - layoutColStep
		}
	}
	lowest, found := 0.0, false
	for j, n := range l.nodes {
		if l.done[j] && n.Kind == model.OutlineNodeCharacter && math.Abs(n.X-x) < layoutMinDX && (!found || n.Y > lowest) {
			lowest, found = n.Y, true
		}
	}
	if found {
		return x, lowest + layoutCharStep
	}
	return x, y
}

// idealNote is the next spot of the row below everything else.
func (l *layout) idealNote() (float64, float64) {
	x, y := 0.0, 0.0
	if minX, _, _, bottom, ok := l.boundsExcept(model.OutlineNodeNote); ok {
		x, y = minX, bottom+layoutRowStep
	}
	if end, ok := l.rowEnd(model.OutlineNodeNote, y); ok {
		return end + layoutColStep, y
	}
	return x, y
}

// rightmostDone returns the placed node of candidates with the largest x.
func (l *layout) rightmostDone(candidates []int) (int, bool) {
	best, found := -1, false
	for _, c := range candidates {
		if l.done[c] && (!found || l.nodes[c].X > l.nodes[best].X) {
			best, found = c, true
		}
	}
	return best, found
}

// rowEnd returns the largest x of the placed nodes of kind in the row at y.
func (l *layout) rowEnd(kind model.OutlineNodeKind, y float64) (float64, bool) {
	end, found := 0.0, false
	for j, n := range l.nodes {
		if l.done[j] && n.Kind == kind && math.Abs(n.Y-y) < layoutMinDY && (!found || n.X > end) {
			end, found = n.X, true
		}
	}
	return end, found
}

// bounds returns the extent of the placed nodes of kind (every kind for "").
func (l *layout) bounds(kind model.OutlineNodeKind) (minX, maxX, minY, maxY float64, ok bool) {
	return l.extent(func(k model.OutlineNodeKind) bool { return kind == "" || k == kind })
}

// boundsExcept returns the extent of the placed nodes of every other kind.
func (l *layout) boundsExcept(kind model.OutlineNodeKind) (minX, maxX, minY, maxY float64, ok bool) {
	return l.extent(func(k model.OutlineNodeKind) bool { return k != kind })
}

func (l *layout) extent(match func(model.OutlineNodeKind) bool) (minX, maxX, minY, maxY float64, ok bool) {
	for j, n := range l.nodes {
		if !l.done[j] || !match(n.Kind) {
			continue
		}
		if !ok {
			minX, maxX, minY, maxY, ok = n.X, n.X, n.Y, n.Y, true
			continue
		}
		minX, maxX = math.Min(minX, n.X), math.Max(maxX, n.X)
		minY, maxY = math.Min(minY, n.Y), math.Max(maxY, n.Y)
	}
	return
}

// free reports whether a card at (x, y) overlaps no placed card.
func (l *layout) free(x, y float64) bool {
	for j, n := range l.nodes {
		if l.done[j] && math.Abs(n.X-x) < layoutMinDX && math.Abs(n.Y-y) < layoutMinDY {
			return false
		}
	}
	return true
}

// searchOffset is a candidate step away from the ideal spot.
type searchOffset struct{ dx, dy int }

// offsets returns the candidate steps sorted by distance (in pixels for the
// given step sizes), restricted to the directions allowed for kind: events
// and notes do not move up (into the world row or above the events), world
// nodes do not move down, character nodes do not move right.
func offsets(kind model.OutlineNodeKind, stepX, stepY float64) []searchOffset {
	var out []searchOffset
	for dy := -layoutSearchRadius; dy <= layoutSearchRadius; dy++ {
		for dx := -layoutSearchRadius; dx <= layoutSearchRadius; dx++ {
			if dx == 0 && dy == 0 {
				continue
			}
			switch kind {
			case model.OutlineNodeEvent, model.OutlineNodeNote:
				if dy < 0 {
					continue
				}
			case model.OutlineNodeWorld:
				if dy > 0 {
					continue
				}
			case model.OutlineNodeCharacter:
				if dx > 0 {
					continue
				}
			}
			out = append(out, searchOffset{dx, dy})
		}
	}
	dist := func(o searchOffset) float64 {
		x, y := float64(o.dx)*stepX, float64(o.dy)*stepY
		return x*x + y*y
	}
	sort.SliceStable(out, func(a, b int) bool {
		da, db := dist(out[a]), dist(out[b])
		if da != db {
			return da < db
		}
		// equal distance: rather down / right than up / left
		if out[a].dy != out[b].dy {
			return out[a].dy > out[b].dy
		}
		return out[a].dx > out[b].dx
	})
	return out
}

// place puts node i at the free spot nearest to (x, y).
func (l *layout) place(i int, x, y float64) {
	kind := l.nodes[i].Kind
	stepX, stepY := layoutColStep, layoutRowStep
	if kind == model.OutlineNodeCharacter {
		stepY = layoutCharStep
	}
	px, py := x, y
	if !l.free(x, y) {
		found := false
		offs, ok := l.offs[kind]
		if !ok {
			offs = offsets(kind, stepX, stepY)
			l.offs[kind] = offs
		}
		for _, o := range offs {
			cx, cy := x+float64(o.dx)*stepX, y+float64(o.dy)*stepY
			if l.free(cx, cy) {
				px, py, found = cx, cy, true
				break
			}
		}
		if !found {
			// below everything is always free
			_, _, _, bottom, _ := l.bounds("")
			px, py = x, bottom+layoutRowStep
		}
	}
	l.nodes[i].X, l.nodes[i].Y = px, py
	l.done[i] = true
}
