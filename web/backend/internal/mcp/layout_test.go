package mcp

import (
	"backend/model"
	"fmt"
	"math"
	"reflect"
	"slices"
	"testing"
)

func ev(id string) model.OutlineNode { return model.OutlineNode{ID: id, Kind: model.OutlineNodeEvent} }

func nodeOfKind(id string, kind model.OutlineNodeKind) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: kind}
}

func line(src, dst string, kind model.OutlineEdgeKind) model.OutlineEdge {
	return model.OutlineEdge{ID: src + "-" + dst, Source: src, Target: dst, Kind: kind}
}

func byID(nodes []model.OutlineNode) map[string]model.OutlineNode {
	m := make(map[string]model.OutlineNode, len(nodes))
	for _, n := range nodes {
		m[n.ID] = n
	}
	return m
}

func assertNoOverlap(t *testing.T, nodes []model.OutlineNode) {
	t.Helper()
	for i, a := range nodes {
		for _, b := range nodes[i+1:] {
			if math.Abs(a.X-b.X) < layoutMinDX && math.Abs(a.Y-b.Y) < layoutMinDY {
				t.Fatalf("cards overlap: %s (%v,%v) and %s (%v,%v)", a.ID, a.X, a.Y, b.ID, b.X, b.Y)
			}
		}
	}
}

func unplaced(n int) []bool { return make([]bool, n) }

func TestLayoutTimelineBranchesWorldCharactersNotes(t *testing.T) {
	nodes := []model.OutlineNode{
		ev("e3"), ev("e1"), ev("e2"), ev("side1"), ev("side2"),
		nodeOfKind("w1", model.OutlineNodeWorld), nodeOfKind("w2", model.OutlineNodeWorld),
		nodeOfKind("c1", model.OutlineNodeCharacter), nodeOfKind("c2", model.OutlineNodeCharacter),
		nodeOfKind("n1", model.OutlineNodeNote),
	}
	edges := []model.OutlineEdge{
		line("e1", "e2", model.OutlineEdgeTimeline),
		line("e2", "e3", model.OutlineEdgeTimeline),
		line("e2", "side1", model.OutlineEdgeBranch),
		line("side1", "side2", model.OutlineEdgeTimeline),
		line("w2", "e3", model.OutlineEdgeRelation),
	}
	autoLayout(nodes, edges, unplaced(len(nodes)), false)
	assertNoOverlap(t, nodes)
	p := byID(nodes)

	// the timeline left to right on one row, spaced by at least a column
	if !(p["e1"].X < p["e2"].X && p["e2"].X < p["e3"].X) || p["e1"].Y != p["e2"].Y || p["e2"].Y != p["e3"].Y {
		t.Fatalf("timeline %v %v %v", p["e1"], p["e2"], p["e3"])
	}
	if p["e2"].X-p["e1"].X < layoutColStep {
		t.Fatalf("timeline spacing %v", p["e2"].X-p["e1"].X)
	}
	// the branch below and right of its source, continuing to the right
	if p["side1"].Y < p["e2"].Y+layoutRowStep || p["side1"].X <= p["e2"].X || p["side2"].X <= p["side1"].X || p["side2"].Y != p["side1"].Y {
		t.Fatalf("branch %v %v (source %v)", p["side1"], p["side2"], p["e2"])
	}
	// world nodes above the events, w2 above the event it is linked to
	for _, w := range []string{"w1", "w2"} {
		if p[w].Y > p["e1"].Y-layoutRowStep {
			t.Fatalf("world node %v not above the events", p[w])
		}
	}
	if p["w2"].X != p["e3"].X {
		t.Fatalf("w2 %v should be above e3 %v", p["w2"], p["e3"])
	}
	// characters in a column left of everything
	if p["c1"].X != p["c2"].X || p["c1"].X >= p["e1"].X || p["c1"].X >= p["w1"].X || p["c2"].Y <= p["c1"].Y {
		t.Fatalf("characters %v %v", p["c1"], p["c2"])
	}
	// notes below everything
	for _, n := range nodes {
		if n.ID != "n1" && p["n1"].Y <= n.Y {
			t.Fatalf("note %v not below %v", p["n1"], n)
		}
	}
}

func TestLayoutKeepsPlacedNodesAndAvoidsThem(t *testing.T) {
	nodes := []model.OutlineNode{
		{ID: "a", Kind: model.OutlineNodeEvent, X: 100, Y: 50},
		{ID: "b", Kind: model.OutlineNodeEvent, X: 380, Y: 50},
		// the author's note sits right where a new event after b would go
		{ID: "mine", Kind: model.OutlineNodeNote, X: 660, Y: 60},
		ev("new1"), ev("new2"), ev("loose"),
		nodeOfKind("w", model.OutlineNodeWorld),
	}
	placed := []bool{true, true, true, false, false, false, false}
	edges := []model.OutlineEdge{
		line("a", "b", model.OutlineEdgeTimeline),
		line("b", "new1", model.OutlineEdgeTimeline),
		line("new1", "new2", model.OutlineEdgeTimeline),
	}
	autoLayout(nodes, edges, placed, false)
	assertNoOverlap(t, nodes)
	p := byID(nodes)
	if p["a"].X != 100 || p["a"].Y != 50 || p["b"].X != 380 || p["mine"].X != 660 || p["mine"].Y != 60 {
		t.Fatalf("placed nodes moved: %v", nodes)
	}
	if p["new1"].X < p["b"].X || p["new2"].X <= p["new1"].X {
		t.Fatalf("new events not after b: %v %v", p["new1"], p["new2"])
	}
	if p["loose"].X <= p["b"].X {
		t.Fatalf("an unconnected event goes right of the others: %v", p["loose"])
	}
	if p["w"].Y >= 50 {
		t.Fatalf("world node %v not above the events", p["w"])
	}
}

func TestLayoutRelayoutMovesEverything(t *testing.T) {
	nodes := []model.OutlineNode{
		{ID: "e2", Kind: model.OutlineNodeEvent, X: 0, Y: 0},
		{ID: "e1", Kind: model.OutlineNodeEvent, X: 0, Y: 0},
		{ID: "e3", Kind: model.OutlineNodeEvent, X: 0, Y: 0},
	}
	edges := []model.OutlineEdge{line("e1", "e2", model.OutlineEdgeTimeline), line("e2", "e3", model.OutlineEdgeTimeline)}
	autoLayout(nodes, edges, []bool{true, true, true}, true)
	assertNoOverlap(t, nodes)
	p := byID(nodes)
	if !(p["e1"].X < p["e2"].X && p["e2"].X < p["e3"].X) {
		t.Fatalf("relayout %v", nodes)
	}
	// without relayout nothing moves
	before := slices.Clone(nodes)
	autoLayout(nodes, edges, []bool{true, true, true}, false)
	if !reflect.DeepEqual(before, nodes) {
		t.Fatal("placed nodes moved without relayout")
	}
}

func TestLayoutIsDeterministicAndScales(t *testing.T) {
	build := func() ([]model.OutlineNode, []model.OutlineEdge) {
		var nodes []model.OutlineNode
		var edges []model.OutlineEdge
		kinds := []model.OutlineNodeKind{model.OutlineNodeEvent, model.OutlineNodeEvent, model.OutlineNodeWorld, model.OutlineNodeCharacter, model.OutlineNodeNote}
		for i := range 300 {
			nodes = append(nodes, nodeOfKind(fmt.Sprintf("n%d", i), kinds[i%len(kinds)]))
		}
		for i := 0; i+5 < 300; i += 5 {
			edges = append(edges, line(fmt.Sprintf("n%d", i), fmt.Sprintf("n%d", i+5), model.OutlineEdgeTimeline))
			edges = append(edges, line(fmt.Sprintf("n%d", i), fmt.Sprintf("n%d", i+1), model.OutlineEdgeBranch))
		}
		// a cycle must not hang the layout
		edges = append(edges, line("n295", "n0", model.OutlineEdgeTimeline))
		return nodes, edges
	}
	a, edges := build()
	autoLayout(a, edges, unplaced(len(a)), false)
	assertNoOverlap(t, a)
	b, _ := build()
	autoLayout(b, edges, unplaced(len(b)), false)
	if !reflect.DeepEqual(a, b) {
		t.Fatal("the layout is not deterministic")
	}
}

func TestApplyOperationsResolvesRefs(t *testing.T) {
	n := 0
	ids := func() string { n++; return fmt.Sprintf("id%d", n) }
	cur := &model.Outline{Nodes: []model.OutlineNode{{ID: "old", Kind: model.OutlineNodeCharacter, CharacterID: "c1"}}, Edges: []model.OutlineEdge{}}
	b, err := applyOperations(cur, []outlineOp{
		{Op: opAddNode, Ref: "e", Kind: "event"},
		{Op: opAddEdge, Ref: "l", Source: "old", Target: "e", EdgeKind: "character"},
		{Op: opUpdateNode, ID: "e", Title: ptr("renamed")},
	}, ids)
	if err != nil {
		t.Fatal(err.Text())
	}
	if b.refs["e"] != "id1" || b.refs["l"] != "id2" || b.nodes[1].Title != "renamed" {
		t.Fatalf("batch %+v", b)
	}
	if b.edges[0].CharacterID != "c1" || b.edges[0].Source != "old" || b.edges[0].Target != "id1" {
		t.Fatalf("edge %+v", b.edges[0])
	}
	if !b.placed[0] || b.placed[1] {
		t.Fatalf("placed %v", b.placed)
	}
	// the current outline is not touched
	if len(cur.Nodes) != 1 || len(cur.Edges) != 0 {
		t.Fatalf("cur changed: %+v", cur)
	}
}

func ptr[T any](v T) *T { return &v }
