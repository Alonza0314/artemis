package processor

import (
	"backend/model"
	"encoding/json"
	"math"
	"testing"
)

// JSON cannot carry NaN or Inf, but the outline rules must reject them
// anyway (e.g. for a future non-JSON caller).
func TestNormalizeOutlineRejectsNonFiniteCoordinates(t *testing.T) {
	for _, v := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		for _, n := range []model.OutlineNode{
			{ID: "a", Kind: model.OutlineNodeNote, X: v},
			{ID: "a", Kind: model.OutlineNodeNote, Y: v},
		} {
			if _, _, fieldErr := normalizeOutline([]model.OutlineNode{n}, nil, nil); fieldErr == nil || fieldErr.field != "a" {
				t.Fatalf("x=%v y=%v: got %v", n.X, n.Y, fieldErr)
			}
		}
	}
}

func TestNormalizeOutlineCanonicalForm(t *testing.T) {
	chars := map[string]struct{}{"c": {}}
	nodes, edges, fieldErr := normalizeOutline([]model.OutlineNode{
		{ID: "e", Kind: model.OutlineNodeEvent, Title: " t ", TimeLabel: " now "},
		{ID: "n", Kind: model.OutlineNodeNote, CharacterIDs: []string{}},
		{ID: "c", Kind: model.OutlineNodeCharacter, CharacterID: "c"},
	}, []model.OutlineEdge{{ID: "l", Source: "e", Target: "c", Kind: model.OutlineEdgeCharacter, CharacterID: "c", Label: " x "}}, chars)
	if fieldErr != nil {
		t.Fatal(fieldErr)
	}
	if nodes[0].CharacterIDs == nil || nodes[0].Title != "t" || nodes[0].TimeLabel != "now" || nodes[1].CharacterIDs != nil || edges[0].Label != "x" {
		t.Fatalf("not canonical: %+v %+v", nodes, edges)
	}
	data, _ := json.Marshal(nodes)
	want := `[{"id":"e","kind":"event","x":0,"y":0,"title":"t","summary":"","timeLabel":"now","characterIds":[]},` +
		`{"id":"n","kind":"note","x":0,"y":0,"title":"","summary":""},` +
		`{"id":"c","kind":"character","x":0,"y":0,"title":"","summary":"","characterId":"c"}]`
	if string(data) != want {
		t.Fatalf("json:\n got %s\nwant %s", data, want)
	}
}
