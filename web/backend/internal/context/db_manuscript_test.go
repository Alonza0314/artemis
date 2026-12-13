package context

import (
	"backend/model"
	"errors"
	"fmt"
	"reflect"
	"sync"
	"testing"
	"time"
)

// contract tests of covers, volumes and chapters. They run for every
// implementation through TestDbContract.

var volSeq, chapSeq int

func newVolumeRec(novelID, title string) *VolumeRecord {
	volSeq++
	at := novelBase.Add(time.Duration(volSeq) * time.Second)
	return &VolumeRecord{ID: fmt.Sprintf("vol-%04d", volSeq), NovelID: novelID, Title: title, CreatedAt: at, UpdatedAt: at}
}

func mustCreateVolume(t *testing.T, db DbIf, v *VolumeRecord) *VolumeRecord {
	t.Helper()
	if err := db.CreateVolume(v); err != nil {
		t.Fatalf("create volume %s: %v", v.Title, err)
	}
	return v
}

func newChapterRec(novelID, volumeID, title, content string) *ChapterRecord {
	chapSeq++
	at := novelBase.Add(time.Duration(chapSeq) * time.Second)
	return &ChapterRecord{
		ID: fmt.Sprintf("chap-%04d", chapSeq), NovelID: novelID, VolumeID: volumeID, Title: title, Content: content,
		Status: model.ChapterStatusDraft, Version: 1, CreatedAt: at, UpdatedAt: at,
	}
}

func mustCreateChapter(t *testing.T, db DbIf, c *ChapterRecord) *ChapterRecord {
	t.Helper()
	if err := db.CreateChapter(c); err != nil {
		t.Fatalf("create chapter %s: %v", c.Title, err)
	}
	return c
}

// toc returns the manuscript of novelID as "volume:chapter,chapter|volume:..."
func toc(t *testing.T, db DbIf, novelID string) string {
	t.Helper()
	vols, err := db.ListVolumes(novelID)
	if err != nil {
		t.Fatalf("list volumes: %v", err)
	}
	chapters, err := db.ListChapters(novelID)
	if err != nil {
		t.Fatalf("list chapters: %v", err)
	}
	out := ""
	for i, v := range vols {
		if i > 0 {
			out += "|"
		}
		out += v.Title + ":"
		first := true
		for _, c := range chapters {
			if c.VolumeID == v.ID {
				if !first {
					out += ","
				}
				out += c.Title
				first = false
			}
		}
	}
	return out
}

var manuscriptContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"cover put, get, replace, delete and novel fields", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		if got := mustGetNovel(t, db, n.ID); got.HasCover || !got.CoverUpdatedAt.IsZero() {
			t.Fatalf("no cover yet: %+v", got)
		}
		if _, err := db.GetCover(n.ID); !errors.Is(err, ErrCoverNotFound) {
			t.Fatalf("missing cover: %v", err)
		}
		if _, err := db.GetCover("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		at := novelBase.Add(time.Hour)
		if err := db.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/png", Data: []byte{1, 2, 3}, UpdatedAt: at}); err != nil {
			t.Fatalf("put: %v", err)
		}
		got, err := db.GetCover(n.ID)
		if err != nil || got.ContentType != "image/png" || !reflect.DeepEqual(got.Data, []byte{1, 2, 3}) || !got.UpdatedAt.Equal(at) {
			t.Fatalf("get: %+v, %v", got, err)
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.HasCover || !nv.CoverUpdatedAt.Equal(at) || !nv.UpdatedAt.Equal(at) {
			t.Fatalf("novel after put: %+v", nv)
		}
		later := at.Add(time.Hour)
		if err := db.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/jpeg", Data: []byte{9}, UpdatedAt: later}); err != nil {
			t.Fatalf("replace: %v", err)
		}
		if got, _ := db.GetCover(n.ID); got.ContentType != "image/jpeg" || !reflect.DeepEqual(got.Data, []byte{9}) {
			t.Fatalf("replaced: %+v", got)
		}
		// UpdateNovel keeps the derived cover fields
		if upd, err := db.UpdateNovel(n.ID, func(r *NovelRecord) error { r.HasCover = false; return nil }); err != nil || !upd.HasCover {
			t.Fatalf("update novel: %+v, %v", upd, err)
		}
		if err := db.PutCover(&CoverRecord{NovelID: "missing", UpdatedAt: later}); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("put on missing novel: %v", err)
		}
		end := later.Add(time.Hour)
		if err := db.DeleteCover(n.ID, end); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if nv := mustGetNovel(t, db, n.ID); nv.HasCover || !nv.UpdatedAt.Equal(end) {
			t.Fatalf("novel after delete: %+v", nv)
		}
		if err := db.DeleteCover(n.ID, end); !errors.Is(err, ErrCoverNotFound) {
			t.Fatalf("delete again: %v", err)
		}
		if err := db.DeleteCover("missing", end); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("delete on missing novel: %v", err)
		}
	}},
	{"volume create, list order, update, delete", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		if list, err := db.ListVolumes(n.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty: %v, %v", list, err)
		}
		v1 := mustCreateVolume(t, db, newVolumeRec(n.ID, "one"))
		v2 := newVolumeRec(n.ID, "two")
		v2.Position = 99 // ignored
		mustCreateVolume(t, db, v2)
		mustCreateVolume(t, db, newVolumeRec(other.ID, "x"))
		if v1.Position >= v2.Position || v2.Position == 99 {
			t.Fatalf("positions %d %d", v1.Position, v2.Position)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(v2.UpdatedAt) {
			t.Fatalf("novel updatedAt: %v", got.UpdatedAt)
		}
		if got := toc(t, db, n.ID); got != "one:|two:" {
			t.Fatalf("toc: %s", got)
		}
		if got, err := db.GetVolume(n.ID, v1.ID); err != nil || !reflect.DeepEqual(got, v1) {
			t.Fatalf("get: %+v, %v", got, err)
		}
		if _, err := db.GetVolume(other.ID, v1.ID); !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("other novel's volume: %v", err)
		}
		if _, err := db.GetVolume("missing", v1.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		if _, err := db.ListVolumes("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("list missing novel: %v", err)
		}
		dup := newVolumeRec(n.ID, "dup")
		dup.ID = v1.ID
		if err := db.CreateVolume(dup); err == nil {
			t.Fatal("duplicate volume id accepted")
		}
		if err := db.CreateVolume(newVolumeRec("missing", "x")); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("create on missing novel: %v", err)
		}

		later := novelBase.Add(48 * time.Hour)
		upd, err := db.UpdateVolume(n.ID, v1.ID, func(v *VolumeRecord) error {
			v.Title, v.Position, v.UpdatedAt = "renamed", 50, later
			return nil
		})
		if err != nil || upd.Title != "renamed" || upd.Position != v1.Position {
			t.Fatalf("update: %+v, %v", upd, err)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(later) {
			t.Fatalf("novel updatedAt after update: %v", got.UpdatedAt)
		}
		for name, mutate := range map[string]func(v *VolumeRecord){
			"id":        func(v *VolumeRecord) { v.ID = "x" },
			"novel":     func(v *VolumeRecord) { v.NovelID = other.ID },
			"createdAt": func(v *VolumeRecord) { v.CreatedAt = later },
		} {
			if _, err := db.UpdateVolume(n.ID, v1.ID, func(v *VolumeRecord) error { mutate(v); return nil }); !errors.Is(err, ErrImmutableField) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		sentinel := errors.New("nope")
		if _, err := db.UpdateVolume(n.ID, v1.ID, func(*VolumeRecord) error { return sentinel }); !errors.Is(err, sentinel) {
			t.Fatalf("mutate error: %v", err)
		}
		if _, err := db.UpdateVolume(n.ID, "missing", func(*VolumeRecord) error { return nil }); !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("update missing: %v", err)
		}

		// delete: refused while a chapter is in it, removes the AI mark
		c := mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "c", ""))
		if err := db.SetAIPending(n.ID, []AIPendingItem{mark(AIPendingVolume, v1.ID)}, true); err != nil {
			t.Fatal(err)
		}
		if err := db.DeleteVolume(n.ID, v1.ID, later); !errors.Is(err, ErrVolumeNotEmpty) {
			t.Fatalf("delete non-empty: %v", err)
		}
		if err := db.DeleteChapter(n.ID, c.ID, later); err != nil {
			t.Fatal(err)
		}
		end := later.Add(time.Hour)
		if err := db.DeleteVolume(n.ID, v1.ID, end); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(end) {
			t.Fatalf("novel updatedAt after delete: %v", got.UpdatedAt)
		}
		if marks := mustMarks(t, db, n.ID); len(marks) != 0 {
			t.Fatalf("mark left: %v", marks)
		}
		if err := db.DeleteVolume(n.ID, v1.ID, end); !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("delete again: %v", err)
		}
		// a new volume goes after the remaining one
		v3 := mustCreateVolume(t, db, newVolumeRec(n.ID, "three"))
		if got := toc(t, db, n.ID); got != "two:|three:" || v3.Position <= v2.Position {
			t.Fatalf("toc: %s", got)
		}
	}},
	{"volume limit counted in the transaction", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		var wg sync.WaitGroup
		for i := 0; i < MaxVolumesPerNovel+5; i++ {
			wg.Add(1)
			go func(v *VolumeRecord) {
				defer wg.Done()
				if err := db.CreateVolume(v); err != nil && !errors.Is(err, ErrTooManyVolumes) {
					t.Errorf("create: %v", err)
				}
			}(newVolumeRec(n.ID, "v"))
		}
		wg.Wait()
		if vols, _ := db.ListVolumes(n.ID); len(vols) != MaxVolumesPerNovel {
			t.Fatalf("got %d volumes", len(vols))
		}
		if err := db.CreateVolume(newVolumeRec(n.ID, "more")); !errors.Is(err, ErrTooManyVolumes) {
			t.Fatalf("over the limit: %v", err)
		}
	}},
	{"chapter create, get, list order, counts", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		v1 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v1"))
		v2 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v2"))
		ov := mustCreateVolume(t, db, newVolumeRec(other.ID, "ov"))
		if list, err := db.ListChapters(n.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty: %v, %v", list, err)
		}
		content := "  第一段　月光\n\n\tSecond line \r\n"
		c1 := newChapterRec(n.ID, v2.ID, "c1", content)
		c1.WordCount, c1.Position = 1000, 50 // computed / assigned
		mustCreateChapter(t, db, c1)
		mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "c2", "ab"))
		c3 := mustCreateChapter(t, db, newChapterRec(n.ID, v2.ID, "c3", ""))
		if c1.WordCount != CountWords(content) || c1.WordCount != 15 || c1.Position == 50 || c3.Position <= c1.Position {
			t.Fatalf("c1 %+v c3 %+v", c1, c3)
		}
		if got := toc(t, db, n.ID); got != "v1:c2|v2:c1,c3" {
			t.Fatalf("toc: %s", got)
		}
		got, err := db.GetChapter(n.ID, c1.ID)
		if err != nil || !reflect.DeepEqual(got, c1) {
			t.Fatalf("get:\n got %+v\nwant %+v (%v)", got, c1, err)
		}
		list, _ := db.ListChapters(n.ID)
		for _, c := range list {
			if c.Content != "" {
				t.Fatalf("list has content: %+v", c)
			}
		}
		if list[1].ID != c1.ID || list[1].WordCount != 15 {
			t.Fatalf("list: %+v", list[1])
		}
		nv := mustGetNovel(t, db, n.ID)
		if nv.ChapterCount != 3 || nv.WordCount != 17 || !nv.UpdatedAt.Equal(c3.UpdatedAt) {
			t.Fatalf("novel counts: %+v", nv)
		}
		if novels, _ := db.ListNovelsByAuthor(a.ID); novels[0].ChapterCount+novels[1].ChapterCount != 3 {
			t.Fatalf("listed novels without counts: %+v", novels)
		}
		if err := db.CreateChapter(newChapterRec(n.ID, ov.ID, "x", "")); !errors.Is(err, ErrVolumeNotFound) {
			t.Fatalf("other novel's volume: %v", err)
		}
		if err := db.CreateChapter(newChapterRec("missing", v1.ID, "x", "")); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		dup := newChapterRec(n.ID, v1.ID, "dup", "")
		dup.ID = c1.ID
		if err := db.CreateChapter(dup); err == nil {
			t.Fatal("duplicate chapter id accepted")
		}
		if _, err := db.GetChapter(other.ID, c1.ID); !errors.Is(err, ErrChapterNotFound) {
			t.Fatalf("other novel's chapter: %v", err)
		}
		if _, err := db.GetChapter("missing", c1.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("get missing novel: %v", err)
		}
		if _, err := db.ListChapters("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("list missing novel: %v", err)
		}
	}},
	{"chapter update: version, immutables, content kept exactly", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		v1 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v1"))
		v2 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v2"))
		c := mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "c", "abc"))
		later := novelBase.Add(48 * time.Hour)
		content := "\n 新 內容 \n\n"
		upd, err := db.UpdateChapter(n.ID, c.ID, 1, func(r *ChapterRecord) error {
			r.Title, r.Content, r.Status, r.UpdatedAt = "t", content, model.ChapterStatusDraft, later
			r.Version, r.Position, r.WordCount = 77, 77, 77
			return nil
		})
		if err != nil || upd.Version != 2 || upd.Position != c.Position || upd.WordCount != 3 || upd.Content != content {
			t.Fatalf("update: %+v, %v", upd, err)
		}
		if got, _ := db.GetChapter(n.ID, c.ID); !reflect.DeepEqual(got, upd) {
			t.Fatalf("stored:\n got %+v\nwant %+v", got, upd)
		}
		if nv := mustGetNovel(t, db, n.ID); nv.WordCount != 3 || !nv.UpdatedAt.Equal(later) {
			t.Fatalf("novel: %+v", nv)
		}
		if _, err := db.UpdateChapter(n.ID, c.ID, 1, func(r *ChapterRecord) error { r.Title = "stale"; return nil }); !errors.Is(err, ErrChapterConflict) {
			t.Fatalf("stale: %v", err)
		}
		for name, mutate := range map[string]func(r *ChapterRecord){
			"id":        func(r *ChapterRecord) { r.ID = "x" },
			"novel":     func(r *ChapterRecord) { r.NovelID = "x" },
			"volume":    func(r *ChapterRecord) { r.VolumeID = v2.ID },
			"createdAt": func(r *ChapterRecord) { r.CreatedAt = later },
		} {
			if _, err := db.UpdateChapter(n.ID, c.ID, 2, func(r *ChapterRecord) error { mutate(r); return nil }); !errors.Is(err, ErrImmutableField) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		sentinel := errors.New("nope")
		if _, err := db.UpdateChapter(n.ID, c.ID, 2, func(*ChapterRecord) error { return sentinel }); !errors.Is(err, sentinel) {
			t.Fatalf("mutate error: %v", err)
		}
		if got, _ := db.GetChapter(n.ID, c.ID); got.Version != 2 || got.Title != "t" {
			t.Fatalf("refused updates stored: %+v", got)
		}
		if _, err := db.UpdateChapter(n.ID, "missing", 1, func(*ChapterRecord) error { return nil }); !errors.Is(err, ErrChapterNotFound) {
			t.Fatalf("missing: %v", err)
		}
		if _, err := db.UpdateChapter("missing", c.ID, 1, func(*ChapterRecord) error { return nil }); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
	}},
	{"concurrent chapter updates of one version: exactly one wins", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		v := mustCreateVolume(t, db, newVolumeRec(n.ID, "v"))
		c := mustCreateChapter(t, db, newChapterRec(n.ID, v.ID, "c", ""))
		var wg sync.WaitGroup
		var mu sync.Mutex
		wins := 0
		for i := 0; i < 8; i++ {
			wg.Add(1)
			go func(i int) {
				defer wg.Done()
				_, err := db.UpdateChapter(n.ID, c.ID, 1, func(r *ChapterRecord) error { r.Content = fmt.Sprint(i); return nil })
				switch {
				case err == nil:
					mu.Lock()
					wins++
					mu.Unlock()
				case !errors.Is(err, ErrChapterConflict):
					t.Errorf("update: %v", err)
				}
			}(i)
		}
		wg.Wait()
		if wins != 1 {
			t.Fatalf("%d winners", wins)
		}
	}},
	{"chapter delete removes it, its content and its mark", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		v := mustCreateVolume(t, db, newVolumeRec(n.ID, "v"))
		c := mustCreateChapter(t, db, newChapterRec(n.ID, v.ID, "c", "abc"))
		kept := mustCreateChapter(t, db, newChapterRec(n.ID, v.ID, "kept", "de"))
		if err := db.SetAIPending(n.ID, []AIPendingItem{mark(AIPendingChapter, c.ID), mark(AIPendingChapter, kept.ID)}, true); err != nil {
			t.Fatal(err)
		}
		now := novelBase.Add(72 * time.Hour)
		if err := db.DeleteChapter(n.ID, c.ID, now); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := db.GetChapter(n.ID, c.ID); !errors.Is(err, ErrChapterNotFound) {
			t.Fatalf("still there: %v", err)
		}
		if nv := mustGetNovel(t, db, n.ID); nv.ChapterCount != 1 || nv.WordCount != 2 || !nv.UpdatedAt.Equal(now) {
			t.Fatalf("novel: %+v", nv)
		}
		if marks := mustMarks(t, db, n.ID); !reflect.DeepEqual(marks, []AIPendingItem{mark(AIPendingChapter, kept.ID)}) {
			t.Fatalf("marks: %v", marks)
		}
		if err := db.DeleteChapter(n.ID, c.ID, now); !errors.Is(err, ErrChapterNotFound) {
			t.Fatalf("again: %v", err)
		}
		if err := db.DeleteChapter("missing", c.ID, now); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		if err := db.DeleteChapter(n.ID, kept.ID, now); err != nil {
			t.Fatal(err)
		}
		if nv := mustGetNovel(t, db, n.ID); nv.ChapterCount != 0 || nv.WordCount != 0 {
			t.Fatalf("novel after last delete: %+v", nv)
		}
	}},
	{"chapter limit counted in the transaction", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		v := mustCreateVolume(t, db, newVolumeRec(n.ID, "v"))
		for i := 0; i < MaxChaptersPerNovel-4; i++ {
			mustCreateChapter(t, db, newChapterRec(n.ID, v.ID, "c", ""))
		}
		var wg sync.WaitGroup
		for i := 0; i < 10; i++ {
			wg.Add(1)
			go func(c *ChapterRecord) {
				defer wg.Done()
				if err := db.CreateChapter(c); err != nil && !errors.Is(err, ErrTooManyChapters) {
					t.Errorf("create: %v", err)
				}
			}(newChapterRec(n.ID, v.ID, "c", ""))
		}
		wg.Wait()
		if nv := mustGetNovel(t, db, n.ID); nv.ChapterCount != MaxChaptersPerNovel {
			t.Fatalf("got %d chapters", nv.ChapterCount)
		}
	}},
	{"reorder manuscript: moves, positions, mismatches", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		v1 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v1"))
		v2 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v2"))
		ov := mustCreateVolume(t, db, newVolumeRec(other.ID, "ov"))
		a1 := mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "a1", "x"))
		a2 := mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "a2", ""))
		b1 := mustCreateChapter(t, db, newChapterRec(n.ID, v2.ID, "b1", ""))
		oc := mustCreateChapter(t, db, newChapterRec(other.ID, ov.ID, "oc", ""))
		now := novelBase.Add(96 * time.Hour)
		order := []VolumeOrder{{v2.ID, []string{a2.ID, b1.ID, a1.ID}}, {v1.ID, nil}}
		if err := db.ReorderManuscript(n.ID, order, now); err != nil {
			t.Fatalf("reorder: %v", err)
		}
		if got := toc(t, db, n.ID); got != "v2:a2,b1,a1|v1:" {
			t.Fatalf("toc: %s", got)
		}
		moved, _ := db.GetChapter(n.ID, a1.ID)
		if moved.VolumeID != v2.ID || moved.Version != 1 || !moved.UpdatedAt.Equal(a1.UpdatedAt) || moved.Content != "x" {
			t.Fatalf("moved chapter: %+v", moved)
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(now) {
			t.Fatalf("novel updatedAt: %v", nv.UpdatedAt)
		}
		// a new chapter goes to the end of its volume, a new volume to the end
		mustCreateChapter(t, db, newChapterRec(n.ID, v2.ID, "b2", ""))
		mustCreateVolume(t, db, newVolumeRec(n.ID, "v3"))
		if got := toc(t, db, n.ID); got != "v2:a2,b1,a1,b2|v1:|v3:" {
			t.Fatalf("toc after creates: %s", got)
		}

		before := toc(t, db, n.ID)
		vols, _ := db.ListVolumes(n.ID)
		chapters, _ := db.ListChapters(n.ID)
		all := make([]string, len(chapters))
		for i, c := range chapters {
			all[i] = c.ID
		}
		full := func(ids []string) []VolumeOrder {
			return []VolumeOrder{{vols[0].ID, ids}, {vols[1].ID, nil}, {vols[2].ID, nil}}
		}
		for name, bad := range map[string][]VolumeOrder{
			"missing chapter":      full(all[1:]),
			"duplicate chapter":    full(append(append([]string{}, all...), all[0])),
			"unknown chapter":      full(append(append([]string{}, all...), "ghost")),
			"other novel chapter":  full(append(append([]string{}, all...), oc.ID)),
			"missing volume":       {{vols[0].ID, all}, {vols[1].ID, nil}},
			"duplicate volume":     {{vols[0].ID, all}, {vols[1].ID, nil}, {vols[1].ID, nil}},
			"unknown volume":       {{vols[0].ID, all}, {vols[1].ID, nil}, {"ghost", nil}},
			"other novel's volume": {{vols[0].ID, all}, {vols[1].ID, nil}, {ov.ID, nil}},
		} {
			if err := db.ReorderManuscript(n.ID, bad, now); !errors.Is(err, ErrManuscriptOrderMismatch) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		if got := toc(t, db, n.ID); got != before {
			t.Fatalf("refused reorder changed the manuscript: %s", got)
		}
		if err := db.ReorderManuscript("missing", nil, now); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
	}},
	{"delete novel removes its cover, volumes and chapters only", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		gone := mustCreateNovel(t, db, newNovelRec(a.ID, "gone"))
		kept := mustCreateNovel(t, db, newNovelRec(a.ID, "kept"))
		for _, n := range []*NovelRecord{gone, kept} {
			if err := db.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/png", Data: []byte{1}, UpdatedAt: novelBase}); err != nil {
				t.Fatal(err)
			}
			v := mustCreateVolume(t, db, newVolumeRec(n.ID, "v"))
			mustCreateChapter(t, db, newChapterRec(n.ID, v.ID, "c", "abc"))
		}
		if err := db.DeleteNovel(gone.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		snap, _ := db.Snapshot()
		if len(snap.Covers) != 1 || snap.Covers[0].NovelID != kept.ID || len(snap.Volumes) != 1 || snap.Volumes[0].NovelID != kept.ID ||
			len(snap.Chapters) != 1 || snap.Chapters[0].NovelID != kept.ID {
			t.Fatalf("left over: %+v %+v %+v", snap.Covers, snap.Volumes, snap.Chapters)
		}
		// a novel created again with the same id starts empty
		again := newNovelRec(a.ID, "again")
		again.ID = gone.ID
		mustCreateNovel(t, db, again)
		if nv := mustGetNovel(t, db, gone.ID); nv.HasCover || nv.ChapterCount != 0 || nv.WordCount != 0 {
			t.Fatalf("recreated novel: %+v", nv)
		}
	}},
	{"snapshot and restore of covers, volumes and chapters", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		m := mustCreateNovel(t, db, newNovelRec(a.ID, "m"))
		empty, _ := db.Snapshot()
		if empty.Covers == nil || empty.Volumes == nil || empty.Chapters == nil {
			t.Fatalf("nil slices: %+v", empty)
		}
		if err := db.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/webp", Data: []byte("RIFF"), UpdatedAt: novelBase}); err != nil {
			t.Fatal(err)
		}
		v1 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v1"))
		v2 := mustCreateVolume(t, db, newVolumeRec(n.ID, "v2"))
		mv := mustCreateVolume(t, db, newVolumeRec(m.ID, "mv"))
		mustCreateChapter(t, db, newChapterRec(n.ID, v2.ID, "c1", " 一 二 "))
		mustCreateChapter(t, db, newChapterRec(n.ID, v1.ID, "c2", "abc"))
		mustCreateChapter(t, db, newChapterRec(m.ID, mv.ID, "c3", "z"))
		if err := db.ReorderManuscript(n.ID, []VolumeOrder{{v2.ID, nil}, {v1.ID, nil}}, novelBase); err == nil {
			t.Fatal("mismatch accepted")
		}
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if len(snap.Covers) != 1 || string(snap.Covers[0].Data) != "RIFF" || len(snap.Volumes) != 3 || len(snap.Chapters) != 3 {
			t.Fatalf("snapshot: %+v %+v %+v", snap.Covers, snap.Volumes, snap.Chapters)
		}
		for _, c := range snap.Chapters {
			if c.Content == "" {
				t.Fatalf("snapshot chapter without content: %+v", c)
			}
		}
		beforeToc, beforeNovel := toc(t, db, n.ID), mustGetNovel(t, db, n.ID)

		fresh := dbFactories["bbolt"](t)
		t.Cleanup(func() { _ = fresh.Release() })
		if err := fresh.Restore(snap); err != nil {
			t.Fatalf("restore: %v", err)
		}
		again, _ := fresh.Snapshot()
		if !reflect.DeepEqual(again.Covers, snap.Covers) || !reflect.DeepEqual(again.Volumes, snap.Volumes) ||
			!reflect.DeepEqual(again.Chapters, snap.Chapters) {
			t.Fatalf("round trip mismatch")
		}
		if got := toc(t, fresh, n.ID); got != beforeToc {
			t.Fatalf("toc: %s, want %s", got, beforeToc)
		}
		if got := mustGetNovel(t, fresh, n.ID); !reflect.DeepEqual(got, beforeNovel) || got.WordCount != 5 || got.ChapterCount != 2 {
			t.Fatalf("restored novel: %+v, want %+v", got, beforeNovel)
		}

		// refused snapshots change nothing
		cp := func() *Snapshot { s, _ := db.Snapshot(); return s }
		cases := map[string]struct {
			edit func(s *Snapshot)
			want error
		}{
			"orphan cover": {func(s *Snapshot) { s.Covers[0].NovelID = "ghost" }, ErrOrphanCover},
			"duplicate cover": {func(s *Snapshot) {
				c := *s.Covers[0]
				s.Covers = append(s.Covers, &c)
			}, ErrDuplicateCover},
			"orphan volume": {func(s *Snapshot) { s.Volumes[0].NovelID = "ghost" }, ErrOrphanVolume},
			"duplicate volume": {func(s *Snapshot) {
				v := *s.Volumes[0]
				s.Volumes = append(s.Volumes, &v)
			}, ErrDuplicateVolume},
			"orphan chapter": {func(s *Snapshot) { s.Chapters[0].NovelID = "ghost" }, ErrOrphanChapter},
			"unknown volume": {func(s *Snapshot) { s.Chapters[0].VolumeID = "ghost" }, ErrOrphanChapter},
			"other novel's volume": {func(s *Snapshot) {
				for _, c := range s.Chapters {
					if c.NovelID == n.ID {
						c.VolumeID = mv.ID
					}
				}
			}, ErrOrphanChapter},
			"duplicate chapter": {func(s *Snapshot) {
				c := *s.Chapters[0]
				s.Chapters = append(s.Chapters, &c)
			}, ErrDuplicateChapter},
		}
		for name, tc := range cases {
			s := cp()
			tc.edit(s)
			if err := fresh.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", name, err, tc.want)
			}
		}
		if got := toc(t, fresh, n.ID); got != beforeToc {
			t.Fatalf("refused restore changed data: %s", got)
		}
		// restoring without them clears them
		s := cp()
		s.Covers, s.Volumes, s.Chapters = nil, nil, nil
		if err := fresh.Restore(s); err != nil {
			t.Fatal(err)
		}
		if got := mustGetNovel(t, fresh, n.ID); got.HasCover || got.ChapterCount != 0 || got.WordCount != 0 {
			t.Fatalf("after restore without manuscript: %+v", got)
		}
	}},
}
