package processor

import (
	"backend/model"
	"bytes"
	"image"
	"image/png"
	"reflect"
	"testing"
)

func order(vols ...model.ManuscriptOrderVolume) model.ManuscriptOrder {
	return model.ManuscriptOrder{Volumes: vols}
}

func vol(id string, chapters ...string) model.ManuscriptOrderVolume {
	if chapters == nil {
		chapters = []string{}
	}
	return model.ManuscriptOrderVolume{ID: id, ChapterIDs: chapters}
}

func TestMergeManuscriptOrder(t *testing.T) {
	cases := []struct {
		name            string
		want, cur, expt model.ManuscriptOrder
	}{
		{"identical", order(vol("a", "1"), vol("b", "2")), order(vol("a", "1"), vol("b", "2")), order(vol("a", "1"), vol("b", "2"))},
		{"swap back", order(vol("a", "1", "2"), vol("b")), order(vol("b", "2"), vol("a", "1")), order(vol("a", "1", "2"), vol("b"))},
		{"gone items are dropped", order(vol("x", "9"), vol("a", "8", "1")), order(vol("a", "1")), order(vol("a", "1"))},
		{"new items keep their place at the end", order(vol("a", "1")), order(vol("b", "3"), vol("a", "2", "1")),
			order(vol("a", "1", "2"), vol("b", "3"))},
		{"chapter whose volume is gone stays where it is", order(vol("x", "1"), vol("a")), order(vol("a", "1")), order(vol("a", "1"))},
		{"duplicates in the snapshot count once", order(vol("a", "1", "1"), vol("a")), order(vol("a", "1")), order(vol("a", "1"))},
	}
	for _, tc := range cases {
		if got := mergeManuscriptOrder(tc.want, tc.cur); !reflect.DeepEqual(got, tc.expt) {
			t.Errorf("%s: got %+v, want %+v", tc.name, got, tc.expt)
		}
	}
}

func TestDetectCover(t *testing.T) {
	enc := func(w, h int) []byte {
		var buf bytes.Buffer
		_ = png.Encode(&buf, image.NewGray(image.Rect(0, 0, w, h)))
		return buf.Bytes()
	}
	if ct, reason, _ := detectCover(enc(5000, 5000)); ct != "image/png" || reason != "" {
		t.Fatalf("5000x5000: %q %q", ct, reason)
	}
	for name, data := range map[string][]byte{
		"text":   []byte("hello, I am a PNG"),
		"empty":  nil,
		"wide":   enc(5001, 1),
		"broken": []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\x0dIHDR"),
	} {
		if _, reason, tooLarge := detectCover(data); reason == "" || tooLarge {
			t.Errorf("%s accepted (%q, %v)", name, reason, tooLarge)
		}
	}
	if _, _, tooLarge := detectCover(make([]byte, MaxCoverBytes+1)); !tooLarge {
		t.Error("oversized not refused as too large")
	}
}
