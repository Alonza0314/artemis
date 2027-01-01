package context

// The bbolt implementation of the covers, volumes and chapters of DbIf (part
// of bboltDb, see dbBbolt.go).

import (
	"backend/model"
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// covers: novel id -> CoverRecord JSON (without Data)
	bucketCovers = []byte("covers")
	// cover_data: novel id -> the image bytes
	bucketCoverData = []byte("cover_data")
	// volumes: compositeKey(novelId, volumeId) -> VolumeRecord JSON
	bucketVolumes = []byte("volumes")
	// chapters: compositeKey(novelId, chapterId) -> chapterMeta JSON (no
	// content), so the table of contents and the counts never decode content
	bucketChapters = []byte("chapters")
	// chapter_contents: compositeKey(novelId, chapterId) -> content bytes
	bucketChapterContents = []byte("chapter_contents")
	// chapter_published: compositeKey(novelId, chapterId) -> the content of
	// the published copy; absent when the chapter was never published
	bucketChapterPublished = []byte("chapter_published")
	// manuscript_stats: novel id -> manuscriptStats JSON, rewritten by every
	// chapter write and rebuilt by Restore; absent means no chapters
	bucketManuscriptStats = []byte("manuscript_stats")
)

// chapterMeta is a chapter as stored in bucketChapters: everything but the
// content and the published content, plus the derived fields.
type chapterMeta struct {
	ID                    string               `json:"id"`
	NovelID               string               `json:"novelId"`
	VolumeID              string               `json:"volumeId"`
	Position              int                  `json:"position"`
	Title                 string               `json:"title"`
	Status                model.ChapterStatus  `json:"status"`
	Version               int                  `json:"version"`
	WordCount             int                  `json:"wordCount"`
	CreatedAt             time.Time            `json:"createdAt"`
	UpdatedAt             time.Time            `json:"updatedAt"`
	Review                *ChapterReviewRecord `json:"review,omitempty"`
	PublishedTitle        string               `json:"publishedTitle,omitempty"`
	PublishedAt           time.Time            `json:"publishedAt,omitzero"`
	PublishedWordCount    int                  `json:"publishedWordCount,omitempty"`
	HasUnpublishedChanges bool                 `json:"hasUnpublishedChanges,omitempty"`
}

func (m *chapterMeta) record() *ChapterRecord {
	return &ChapterRecord{
		ID: m.ID, NovelID: m.NovelID, VolumeID: m.VolumeID, Position: m.Position, Title: m.Title,
		Status: m.Status, Version: m.Version, WordCount: m.WordCount, CreatedAt: m.CreatedAt, UpdatedAt: m.UpdatedAt,
		Review: m.Review, PublishedTitle: m.PublishedTitle, PublishedAt: m.PublishedAt,
		PublishedWordCount: m.PublishedWordCount, HasUnpublishedChanges: m.HasUnpublishedChanges,
	}
}

type manuscriptStats struct {
	ChapterCount          int       `json:"chapterCount"`
	WordCount             int       `json:"wordCount"`
	PublishedChapterCount int       `json:"publishedChapterCount,omitempty"`
	PublishedWordCount    int       `json:"publishedWordCount,omitempty"`
	LastPublishedAt       time.Time `json:"lastPublishedAt,omitzero"`
}

// fillNovelDerivedTx sets the derived cover and manuscript fields of n.
func fillNovelDerivedTx(tx *bbolt.Tx, n *NovelRecord) error {
	n.HasCover, n.CoverUpdatedAt, n.ChapterCount, n.WordCount = false, time.Time{}, 0, 0
	n.PublishedChapterCount, n.PublishedWordCount, n.LastPublishedAt = 0, 0, time.Time{}
	if data := tx.Bucket(bucketCovers).Get([]byte(n.ID)); data != nil {
		var c CoverRecord
		if err := json.Unmarshal(data, &c); err != nil {
			return fmt.Errorf("failed to decode cover %s: %v", n.ID, err)
		}
		n.HasCover, n.CoverUpdatedAt = true, c.UpdatedAt
	}
	if data := tx.Bucket(bucketManuscriptStats).Get([]byte(n.ID)); data != nil {
		var st manuscriptStats
		if err := json.Unmarshal(data, &st); err != nil {
			return fmt.Errorf("failed to decode manuscript stats %s: %v", n.ID, err)
		}
		n.ChapterCount, n.WordCount = st.ChapterCount, st.WordCount
		n.PublishedChapterCount, n.PublishedWordCount, n.LastPublishedAt = st.PublishedChapterCount, st.PublishedWordCount, st.LastPublishedAt
	}
	return nil
}

// ---- covers ----

func (b *bboltDb) GetCover(novelID string) (*CoverRecord, error) {
	var c *CoverRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		meta := tx.Bucket(bucketCovers).Get([]byte(novelID))
		if meta == nil {
			return ErrCoverNotFound
		}
		var rec CoverRecord
		if err := json.Unmarshal(meta, &rec); err != nil {
			return fmt.Errorf("failed to decode cover %s: %v", novelID, err)
		}
		rec.Data = bytes.Clone(tx.Bucket(bucketCoverData).Get([]byte(novelID)))
		c = &rec
		return nil
	})
	return c, err
}

// putCoverMetaTx writes the cover's metadata (everything but Data).
func putCoverMetaTx(tx *bbolt.Tx, c *CoverRecord) error {
	meta, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to encode cover %s: %v", c.NovelID, err)
	}
	return tx.Bucket(bucketCovers).Put([]byte(c.NovelID), meta)
}

func putCoverTx(tx *bbolt.Tx, c *CoverRecord) error {
	if err := putCoverMetaTx(tx, c); err != nil {
		return err
	}
	data := c.Data
	if data == nil {
		data = []byte{}
	}
	return tx.Bucket(bucketCoverData).Put([]byte(c.NovelID), data)
}

func deleteCoverTx(tx *bbolt.Tx, novelID string) error {
	if err := tx.Bucket(bucketCovers).Delete([]byte(novelID)); err != nil {
		return err
	}
	return tx.Bucket(bucketCoverData).Delete([]byte(novelID))
}

func (b *bboltDb) PutCover(c *CoverRecord) error {
	if c == nil {
		return fmt.Errorf("nil cover")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, c.NovelID)
		if err != nil {
			return err
		}
		if err := putCoverTx(tx, c); err != nil {
			return err
		}
		n.UpdatedAt = c.UpdatedAt
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) DeleteCover(novelID string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		if tx.Bucket(bucketCovers).Get([]byte(novelID)) == nil {
			return ErrCoverNotFound
		}
		if err := deleteCoverTx(tx, novelID); err != nil {
			return err
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
}

// ---- volumes ----

func getVolumeTx(tx *bbolt.Tx, novelID, id string) (*VolumeRecord, error) {
	data := tx.Bucket(bucketVolumes).Get(compositeKey(novelID, id))
	if data == nil {
		return nil, ErrVolumeNotFound
	}
	var v VolumeRecord
	if err := json.Unmarshal(data, &v); err != nil {
		return nil, fmt.Errorf("failed to decode volume %s: %v", id, err)
	}
	return &v, nil
}

func putVolumeTx(tx *bbolt.Tx, v *VolumeRecord) error {
	data, err := json.Marshal(v)
	if err != nil {
		return fmt.Errorf("failed to encode volume %s: %v", v.ID, err)
	}
	return tx.Bucket(bucketVolumes).Put(compositeKey(v.NovelID, v.ID), data)
}

func listVolumesTx(tx *bbolt.Tx, novelID string) ([]*VolumeRecord, error) {
	vols := []*VolumeRecord{}
	err := scanPrefix(tx.Bucket(bucketVolumes), compositeKey(novelID, ""), func(k, v []byte) error {
		var rec VolumeRecord
		if err := json.Unmarshal(v, &rec); err != nil {
			return fmt.Errorf("failed to decode volume %x: %v", k, err)
		}
		vols = append(vols, &rec)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(vols, func(i, j int) bool { return volumeLess(vols[i], vols[j]) })
	return vols, nil
}

func (b *bboltDb) ListVolumes(novelID string) ([]*VolumeRecord, error) {
	var vols []*VolumeRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		vols, err = listVolumesTx(tx, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return vols, nil
}

func (b *bboltDb) GetVolume(novelID, id string) (*VolumeRecord, error) {
	var v *VolumeRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		v, err = getVolumeTx(tx, novelID, id)
		return err
	})
	return v, err
}

func (b *bboltDb) CreateVolume(v *VolumeRecord) error {
	if v == nil {
		return fmt.Errorf("nil volume")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, v.NovelID)
		if err != nil {
			return err
		}
		vols, err := listVolumesTx(tx, v.NovelID)
		if err != nil {
			return err
		}
		if len(vols) >= MaxVolumesPerNovel {
			return ErrTooManyVolumes
		}
		if tx.Bucket(bucketVolumes).Get(compositeKey(v.NovelID, v.ID)) != nil {
			return fmt.Errorf("volume id %s already exists", v.ID)
		}
		v.Position = 0
		if len(vols) > 0 {
			v.Position = vols[len(vols)-1].Position + 1
		}
		if err := putVolumeTx(tx, v); err != nil {
			return err
		}
		n.UpdatedAt = v.UpdatedAt
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) UpdateVolume(novelID, id string, mutate func(v *VolumeRecord) error) (*VolumeRecord, error) {
	var updated *VolumeRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		v, err := getVolumeTx(tx, novelID, id)
		if err != nil {
			return err
		}
		createdAt, position := v.CreatedAt, v.Position
		if err := mutate(v); err != nil {
			return err
		}
		if v.ID != id || v.NovelID != novelID || !v.CreatedAt.Equal(createdAt) {
			return ErrImmutableField
		}
		v.Position = position
		if err := putVolumeTx(tx, v); err != nil {
			return err
		}
		n.UpdatedAt = v.UpdatedAt
		if err := putNovelTx(tx, n); err != nil {
			return err
		}
		updated = v
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (b *bboltDb) DeleteVolume(novelID, id string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		if _, err := getVolumeTx(tx, novelID, id); err != nil {
			return err
		}
		metas, err := listChapterMetasTx(tx, novelID)
		if err != nil {
			return err
		}
		for _, m := range metas {
			if m.VolumeID == id {
				return ErrVolumeNotEmpty
			}
		}
		if err := tx.Bucket(bucketVolumes).Delete(compositeKey(novelID, id)); err != nil {
			return err
		}
		if err := setAIPendingTx(tx, novelID, []AIPendingItem{{Target: AIPendingVolume, TargetID: id}}, false); err != nil {
			return err
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
}

// ---- chapters ----

func listChapterMetasTx(tx *bbolt.Tx, novelID string) ([]*chapterMeta, error) {
	metas := []*chapterMeta{}
	err := scanPrefix(tx.Bucket(bucketChapters), compositeKey(novelID, ""), func(k, v []byte) error {
		var m chapterMeta
		if err := json.Unmarshal(v, &m); err != nil {
			return fmt.Errorf("failed to decode chapter %x: %v", k, err)
		}
		metas = append(metas, &m)
		return nil
	})
	return metas, err
}

func getChapterMetaTx(tx *bbolt.Tx, novelID, id string) (*chapterMeta, error) {
	data := tx.Bucket(bucketChapters).Get(compositeKey(novelID, id))
	if data == nil {
		return nil, ErrChapterNotFound
	}
	var m chapterMeta
	if err := json.Unmarshal(data, &m); err != nil {
		return nil, fmt.Errorf("failed to decode chapter %s: %v", id, err)
	}
	return &m, nil
}

func putChapterMetaTx(tx *bbolt.Tx, m *chapterMeta) error {
	data, err := json.Marshal(m)
	if err != nil {
		return fmt.Errorf("failed to encode chapter %s: %v", m.ID, err)
	}
	return tx.Bucket(bucketChapters).Put(compositeKey(m.NovelID, m.ID), data)
}

// putChapterTx stores c (meta, content and published content), computing
// its derived fields.
func putChapterTx(tx *bbolt.Tx, c *ChapterRecord) error {
	if !c.IsPublished() {
		c.PublishedTitle, c.PublishedContent = "", ""
	}
	deriveChapterFields(c)
	m := &chapterMeta{
		ID: c.ID, NovelID: c.NovelID, VolumeID: c.VolumeID, Position: c.Position, Title: c.Title,
		Status: c.Status, Version: c.Version, WordCount: c.WordCount, CreatedAt: c.CreatedAt, UpdatedAt: c.UpdatedAt,
		Review: c.Review, PublishedTitle: c.PublishedTitle, PublishedAt: c.PublishedAt,
		PublishedWordCount: c.PublishedWordCount, HasUnpublishedChanges: c.HasUnpublishedChanges,
	}
	if err := putChapterMetaTx(tx, m); err != nil {
		return err
	}
	key := compositeKey(c.NovelID, c.ID)
	if err := tx.Bucket(bucketChapterContents).Put(key, []byte(c.Content)); err != nil {
		return err
	}
	if c.IsPublished() {
		return tx.Bucket(bucketChapterPublished).Put(key, []byte(c.PublishedContent))
	}
	return tx.Bucket(bucketChapterPublished).Delete(key)
}

func getChapterTx(tx *bbolt.Tx, novelID, id string) (*ChapterRecord, error) {
	m, err := getChapterMetaTx(tx, novelID, id)
	if err != nil {
		return nil, err
	}
	c := m.record()
	key := compositeKey(novelID, id)
	c.Content = string(tx.Bucket(bucketChapterContents).Get(key))
	c.PublishedContent = string(tx.Bucket(bucketChapterPublished).Get(key))
	return c, nil
}

// adjustManuscriptStatsTx adds dChapters and dWords to the counts of novelID.
func adjustManuscriptStatsTx(tx *bbolt.Tx, novelID string, dChapters, dWords int) error {
	stats := tx.Bucket(bucketManuscriptStats)
	var st manuscriptStats
	if data := stats.Get([]byte(novelID)); data != nil {
		if err := json.Unmarshal(data, &st); err != nil {
			return fmt.Errorf("failed to decode manuscript stats %s: %v", novelID, err)
		}
	}
	st.ChapterCount += dChapters
	st.WordCount += dWords
	if st.ChapterCount <= 0 {
		return stats.Delete([]byte(novelID))
	}
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return stats.Put([]byte(novelID), data)
}

// refreshManuscriptStatsTx recomputes the counts of novelID from its
// chapters.
func refreshManuscriptStatsTx(tx *bbolt.Tx, novelID string) error {
	metas, err := listChapterMetasTx(tx, novelID)
	if err != nil {
		return err
	}
	stats := tx.Bucket(bucketManuscriptStats)
	if len(metas) == 0 {
		return stats.Delete([]byte(novelID))
	}
	st := manuscriptStats{ChapterCount: len(metas)}
	for _, m := range metas {
		st.WordCount += m.WordCount
		if !m.PublishedAt.IsZero() {
			st.PublishedChapterCount++
			st.PublishedWordCount += m.PublishedWordCount
			if m.PublishedAt.After(st.LastPublishedAt) {
				st.LastPublishedAt = m.PublishedAt
			}
		}
	}
	data, err := json.Marshal(st)
	if err != nil {
		return err
	}
	return stats.Put([]byte(novelID), data)
}

func (b *bboltDb) ListChapters(novelID string) ([]*ChapterRecord, error) {
	var chapters []*ChapterRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		vols, err := listVolumesTx(tx, novelID)
		if err != nil {
			return err
		}
		metas, err := listChapterMetasTx(tx, novelID)
		if err != nil {
			return err
		}
		chapters = make([]*ChapterRecord, 0, len(metas))
		for _, m := range metas {
			chapters = append(chapters, m.record())
		}
		sortChapters(chapters, vols)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return chapters, nil
}

func (b *bboltDb) GetChapter(novelID, id string) (*ChapterRecord, error) {
	var c *ChapterRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		c, err = getChapterTx(tx, novelID, id)
		return err
	})
	return c, err
}

func (b *bboltDb) CreateChapter(c *ChapterRecord) error {
	if c == nil {
		return fmt.Errorf("nil chapter")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, c.NovelID)
		if err != nil {
			return err
		}
		if _, err := getVolumeTx(tx, c.NovelID, c.VolumeID); err != nil {
			return err
		}
		metas, err := listChapterMetasTx(tx, c.NovelID)
		if err != nil {
			return err
		}
		if len(metas) >= MaxChaptersPerNovel {
			return ErrTooManyChapters
		}
		if tx.Bucket(bucketChapters).Get(compositeKey(c.NovelID, c.ID)) != nil {
			return fmt.Errorf("chapter id %s already exists", c.ID)
		}
		pos := 0
		for _, m := range metas {
			if m.VolumeID == c.VolumeID && m.Position >= pos {
				pos = m.Position + 1
			}
		}
		c.Position = pos
		c.Status, c.Review = model.ChapterStatusDraft, nil
		c.PublishedTitle, c.PublishedContent, c.PublishedAt = "", "", time.Time{}
		if err := putChapterTx(tx, c); err != nil {
			return err
		}
		if err := adjustManuscriptStatsTx(tx, c.NovelID, 1, c.WordCount); err != nil {
			return err
		}
		n.UpdatedAt = c.UpdatedAt
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) UpdateChapter(novelID, id string, expectedVersion int, mutate func(c *ChapterRecord) error) (*ChapterRecord, error) {
	var updated *ChapterRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		c, err := getChapterTx(tx, novelID, id)
		if err != nil {
			return err
		}
		if c.Version != expectedVersion {
			return ErrChapterConflict
		}
		if c.Status == model.ChapterStatusPending {
			return ErrChapterInReview
		}
		createdAt, volumeID, position, words, status := c.CreatedAt, c.VolumeID, c.Position, c.WordCount, c.Status
		review, pubTitle, pubContent, pubAt := c.Review, c.PublishedTitle, c.PublishedContent, c.PublishedAt
		if err := mutate(c); err != nil {
			return err
		}
		if c.ID != id || c.NovelID != novelID || c.VolumeID != volumeID || !c.CreatedAt.Equal(createdAt) ||
			(c.Status != status && c.Status != model.ChapterStatusDraft) {
			return ErrImmutableField
		}
		c.Version, c.Position = expectedVersion+1, position
		c.Review, c.PublishedTitle, c.PublishedContent, c.PublishedAt = review, pubTitle, pubContent, pubAt
		if err := putChapterTx(tx, c); err != nil {
			return err
		}
		if err := adjustManuscriptStatsTx(tx, novelID, 0, c.WordCount-words); err != nil {
			return err
		}
		n.UpdatedAt = c.UpdatedAt
		if err := putNovelTx(tx, n); err != nil {
			return err
		}
		updated = c
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (b *bboltDb) DeleteChapter(novelID, id string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		key := compositeKey(novelID, id)
		m, err := getChapterMetaTx(tx, novelID, id)
		if err != nil {
			return err
		}
		if m.Status == model.ChapterStatusPending {
			return ErrChapterInReview
		}
		for _, bucket := range [][]byte{bucketChapters, bucketChapterContents, bucketChapterPublished} {
			if err := tx.Bucket(bucket).Delete(key); err != nil {
				return err
			}
		}
		if err := setAIPendingTx(tx, novelID, []AIPendingItem{{Target: AIPendingChapter, TargetID: id}}, false); err != nil {
			return err
		}
		if err := deleteCommentsTx(tx, commentThreadPrefix(novelID, id)); err != nil {
			return err
		}
		if !m.PublishedAt.IsZero() {
			err = refreshManuscriptStatsTx(tx, novelID)
		} else {
			err = adjustManuscriptStatsTx(tx, novelID, -1, -m.WordCount)
		}
		if err != nil {
			return err
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) ReorderManuscript(novelID string, order []VolumeOrder, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		vols, err := listVolumesTx(tx, novelID)
		if err != nil {
			return err
		}
		metas, err := listChapterMetasTx(tx, novelID)
		if err != nil {
			return err
		}
		recs := make([]*ChapterRecord, len(metas))
		for i, m := range metas {
			recs[i] = m.record()
		}
		volPos, chapVol, chapPos, err := checkManuscriptOrder(order, vols, recs)
		if err != nil {
			return err
		}
		for _, v := range vols {
			if v.Position != volPos[v.ID] {
				v.Position = volPos[v.ID]
				if err := putVolumeTx(tx, v); err != nil {
					return err
				}
			}
		}
		for _, m := range metas {
			if m.VolumeID != chapVol[m.ID] || m.Position != chapPos[m.ID] {
				m.VolumeID, m.Position = chapVol[m.ID], chapPos[m.ID]
				if err := putChapterMetaTx(tx, m); err != nil {
					return err
				}
			}
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
}

// ---- snapshot / restore ----

// snapshotManuscriptTx reads covers (without Data), volumes and chapters.
func snapshotManuscriptTx(tx *bbolt.Tx, covers *[]*CoverRecord, vols *[]*VolumeRecord, chapters *[]*ChapterRecord) error {
	if err := tx.Bucket(bucketCovers).ForEach(func(k, v []byte) error {
		var c CoverRecord
		if err := json.Unmarshal(v, &c); err != nil {
			return fmt.Errorf("failed to decode cover %s: %v", k, err)
		}
		*covers = append(*covers, &c)
		return nil
	}); err != nil {
		return err
	}
	if err := tx.Bucket(bucketVolumes).ForEach(func(k, v []byte) error {
		var rec VolumeRecord
		if err := json.Unmarshal(v, &rec); err != nil {
			return fmt.Errorf("failed to decode volume %x: %v", k, err)
		}
		*vols = append(*vols, &rec)
		return nil
	}); err != nil {
		return err
	}
	contents, published := tx.Bucket(bucketChapterContents), tx.Bucket(bucketChapterPublished)
	return tx.Bucket(bucketChapters).ForEach(func(k, v []byte) error {
		var m chapterMeta
		if err := json.Unmarshal(v, &m); err != nil {
			return fmt.Errorf("failed to decode chapter %x: %v", k, err)
		}
		c := m.record()
		c.Content = string(contents.Get(k))
		c.PublishedContent = string(published.Get(k))
		*chapters = append(*chapters, c)
		return nil
	})
}

// sortSnapshotManuscript puts covers, volumes and chapters in the documented
// Snapshot order.
func sortSnapshotManuscript(covers []*CoverRecord, vols []*VolumeRecord, chapters []*ChapterRecord) {
	sort.SliceStable(covers, func(i, j int) bool { return covers[i].NovelID < covers[j].NovelID })
	sort.SliceStable(vols, func(i, j int) bool {
		if vols[i].NovelID != vols[j].NovelID {
			return vols[i].NovelID < vols[j].NovelID
		}
		return volumeLess(vols[i], vols[j])
	})
	byNovel := map[string][]*VolumeRecord{}
	for _, v := range vols {
		byNovel[v.NovelID] = append(byNovel[v.NovelID], v)
	}
	sort.SliceStable(chapters, func(i, j int) bool { return chapters[i].NovelID < chapters[j].NovelID })
	for start := 0; start < len(chapters); {
		end := start
		for end < len(chapters) && chapters[end].NovelID == chapters[start].NovelID {
			end++
		}
		sortChapters(chapters[start:end], byNovel[chapters[start].NovelID])
		start = end
	}
}

// restoreManuscriptTx writes covers (metadata only: Restore staged the
// images already), volumes and chapters.
func restoreManuscriptTx(tx *bbolt.Tx, s *Snapshot) error {
	for _, c := range s.Covers {
		if err := putCoverMetaTx(tx, c); err != nil {
			return err
		}
	}
	for _, v := range s.Volumes {
		if err := putVolumeTx(tx, v); err != nil {
			return err
		}
	}
	novels := map[string]struct{}{}
	for _, c := range s.Chapters {
		if err := putChapterTx(tx, c); err != nil {
			return err
		}
		novels[c.NovelID] = struct{}{}
	}
	for id := range novels {
		if err := refreshManuscriptStatsTx(tx, id); err != nil {
			return err
		}
	}
	return nil
}
