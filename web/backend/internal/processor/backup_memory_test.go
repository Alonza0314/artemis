package processor

import (
	"archive/zip"
	"backend/internal/context"
	"bytes"
	"encoding/json"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"io"
	"math/rand/v2"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// noisePNG is a w x w PNG of random pixels: it barely compresses, so it is
// about 4*w*w bytes.
func noisePNG(t *testing.T, w int) []byte {
	t.Helper()
	img := image.NewNRGBA(image.Rect(0, 0, w, w))
	r := rand.New(rand.NewPCG(1, 2))
	for i := range img.Pix {
		img.Pix[i] = byte(r.Uint32())
	}
	img.Set(0, 0, color.NRGBA{A: 255})
	var buf bytes.Buffer
	if err := (&png.Encoder{CompressionLevel: png.NoCompression}).Encode(&buf, img); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// peakHeap runs fn and returns the highest HeapAlloc seen while it ran,
// above the HeapAlloc before it.
func peakHeap(t *testing.T, fn func()) uint64 {
	t.Helper()
	runtime.GC()
	var ms runtime.MemStats
	runtime.ReadMemStats(&ms)
	base := ms.HeapAlloc
	var peak atomic.Uint64
	stop := make(chan struct{})
	var wg sync.WaitGroup
	wg.Go(func() {
		var s runtime.MemStats
		for {
			runtime.ReadMemStats(&s)
			if s.HeapAlloc > peak.Load() {
				peak.Store(s.HeapAlloc)
			}
			select {
			case <-stop:
				return
			case <-time.After(2 * time.Millisecond):
			}
		}
	})
	fn()
	close(stop)
	wg.Wait()
	if p := peak.Load(); p > base {
		return p - base
	}
	return 0
}

// A backup of many large covers is exported and restored with a heap that
// does not grow with the covers: they are copied one at a time, never all
// in memory (the old export held every image twice).
func TestBackupMemoryStaysFlatWithManyCovers(t *testing.T) {
	if testing.Short() {
		t.Skip("writes a 200 MiB database")
	}
	const covers = 200
	img := noisePNG(t, 512) // ~1 MiB
	if len(img) < 1<<20 || len(img) > MaxCoverBytes {
		t.Fatalf("cover is %d bytes", len(img))
	}
	total := uint64(covers * len(img))

	p := newTestProcessor(t)
	alice := mustAuthor(t, p, "alice")
	actor := AuthorActor(alice.ID)
	for i := range covers {
		n := mustNovel(t, p, actor, fmt.Sprintf("novel %d", i))
		if err := p.PutCover(&context.CoverRecord{NovelID: n.ID, ContentType: "image/png", Data: img, UpdatedAt: time.Now().UTC()}); err != nil {
			t.Fatal(err)
		}
	}

	path := filepath.Join(t.TempDir(), "backup.zip")
	f, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = f.Close() }()
	exportPeak := peakHeap(t, func() {
		if _, counts, errDetail := p.ExportBackup(f); errDetail != nil || counts.Covers != covers {
			t.Fatalf("export: %+v %+v", counts, errDetail)
		}
	})
	info, _ := f.Stat()
	if uint64(info.Size()) < total {
		t.Fatalf("backup is %d bytes, covers alone %d", info.Size(), total)
	}

	restorePeak := peakHeap(t, func() {
		if resp, errDetail := p.RestoreBackup(f, info.Size()); errDetail != nil || resp.Counts.Covers != covers {
			t.Fatalf("restore: %+v", errDetail)
		}
	})
	t.Logf("covers %d MiB: export peak heap +%d MiB, restore peak heap +%d MiB", total>>20, exportPeak>>20, restorePeak>>20)
	// generous bounds, far below the covers' size: export copies one image
	// at a time (straight from the database's memory map); restore stages
	// about 8 MiB of images per bbolt transaction, which keeps what it wrote
	// in memory (values and pages) until it commits
	if exportPeak > 32<<20 {
		t.Errorf("export peak heap +%d MiB for %d MiB of covers", exportPeak>>20, total>>20)
	}
	if restorePeak > 96<<20 {
		t.Errorf("restore peak heap +%d MiB for %d MiB of covers", restorePeak>>20, total>>20)
	}
	if got, err := p.GetCover(mustFirstNovel(t, p)); err != nil || !bytes.Equal(got.Data, img) {
		t.Fatalf("restored cover: %v", err)
	}
}

func mustFirstNovel(t *testing.T, p *Processor) string {
	t.Helper()
	snap, err := p.Snapshot()
	if err != nil || len(snap.Covers) == 0 {
		t.Fatalf("snapshot: %v", err)
	}
	return snap.Covers[0].NovelID
}

// Structural: the export reads cover images only through CoverData, one at
// a time (each is released before the next is read).
func TestBackupExportReadsCoversOneAtATime(t *testing.T) {
	snap := &context.Snapshot{
		Users: []*context.UserRecord{},
		Covers: []*context.CoverRecord{
			{NovelID: "a", ContentType: "image/png"},
			{NovelID: "b", ContentType: "image/png"},
		},
	}
	var order []string
	snap.CoverData = func(id string) ([]byte, error) {
		order = append(order, id)
		return []byte("img-" + id), nil
	}
	var buf bytes.Buffer
	if err := writeBackupZip(&buf, &backupManifest{Format: backupFormat, Version: backupVersion}, snap); err != nil {
		t.Fatal(err)
	}
	if fmt.Sprint(order) != "[a b]" {
		t.Fatalf("CoverData calls %v", order)
	}
	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range zr.File {
		if f.Name == "covers/b" {
			rc, _ := f.Open()
			data, _ := io.ReadAll(rc)
			_ = rc.Close()
			if string(data) != "img-b" || f.Method != zip.Store {
				t.Fatalf("covers/b: %q method %d", data, f.Method)
			}
			return
		}
	}
	t.Fatal("covers/b missing")
}

// The streamed JSON is byte for byte what json.MarshalIndent produced
// before, so backups look the same as ever.
func TestWriteIndentedJSONMatchesMarshalIndent(t *testing.T) {
	type rec struct {
		ID    string         `json:"id"`
		Tags  []string       `json:"tags"`
		Meta  map[string]any `json:"meta,omitempty"`
		Inner *rec           `json:"inner,omitempty"`
		HTML  string         `json:"html"`
	}
	values := []any{
		[]*rec{},
		[]*rec(nil),
		[]*rec{{ID: "1", Tags: []string{}}, nil, {ID: "2", Tags: []string{"a", "b"}, Meta: map[string]any{"k": []int{1, 2}}, Inner: &rec{ID: "3"}, HTML: "<a>&"}},
		[]string{"x"},
		backupShelf{Groups: []*context.ShelfGroupRecord{}, Entries: []*context.ShelfEntryRecord{}},
		backupShelf{
			Groups:  []*context.ShelfGroupRecord{{ID: "g", UserID: "u", Name: "書", CreatedAt: time.Unix(0, 0).UTC()}},
			Entries: []*context.ShelfEntryRecord{{UserID: "u", NovelID: "n", GroupID: "g"}, {UserID: "u", NovelID: "m"}},
		},
		backupManifest{Format: backupFormat, Version: 1},
	}
	for i, v := range values {
		want, err := json.MarshalIndent(v, "", "  ")
		if err != nil {
			t.Fatal(err)
		}
		var got bytes.Buffer
		if err := writeIndentedJSON(&got, v); err != nil {
			t.Fatal(err)
		}
		if got.String() != string(want) {
			t.Errorf("value %d:\n got %s\nwant %s", i, got.String(), want)
		}
	}
}
