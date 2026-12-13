package context

// The bbolt implementation of review submissions and publishing of DbIf
// (part of bboltDb, see dbBbolt.go).

import (
	"backend/model"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// submissions: submission id -> SubmissionRecord JSON
	bucketSubmissions = []byte("submissions")
	// submissions_by_novel: compositeKey(novelId, submissionId) -> submission
	// id
	bucketSubmissionsByNovel = []byte("submissions_by_novel")
)

func getSubmissionTx(tx *bbolt.Tx, id string) (*SubmissionRecord, error) {
	data := tx.Bucket(bucketSubmissions).Get([]byte(id))
	if data == nil {
		return nil, ErrSubmissionNotFound
	}
	var s SubmissionRecord
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, fmt.Errorf("failed to decode submission %s: %v", id, err)
	}
	if s.Items == nil {
		s.Items = []SubmissionItemRecord{}
	}
	return &s, nil
}

func putSubmissionTx(tx *bbolt.Tx, s *SubmissionRecord) error {
	data, err := json.Marshal(s)
	if err != nil {
		return fmt.Errorf("failed to encode submission %s: %v", s.ID, err)
	}
	if err := tx.Bucket(bucketSubmissions).Put([]byte(s.ID), data); err != nil {
		return err
	}
	return tx.Bucket(bucketSubmissionsByNovel).Put(compositeKey(s.NovelID, s.ID), []byte(s.ID))
}

func listNovelSubmissionsTx(tx *bbolt.Tx, novelID string) ([]*SubmissionRecord, error) {
	subs := []*SubmissionRecord{}
	err := scanPrefix(tx.Bucket(bucketSubmissionsByNovel), compositeKey(novelID, ""), func(_, v []byte) error {
		s, err := getSubmissionTx(tx, string(v))
		if err != nil {
			return err
		}
		subs = append(subs, s)
		return nil
	})
	return subs, err
}

func deleteNovelSubmissionsTx(tx *bbolt.Tx, novelID string) error {
	subs, err := listNovelSubmissionsTx(tx, novelID)
	if err != nil {
		return err
	}
	for _, s := range subs {
		if err := tx.Bucket(bucketSubmissions).Delete([]byte(s.ID)); err != nil {
			return err
		}
	}
	return deletePrefix(tx.Bucket(bucketSubmissionsByNovel), compositeKey(novelID, ""))
}

// sortedChaptersTx returns the chapters of novelID (no content) like
// ListChapters.
func sortedChaptersTx(tx *bbolt.Tx, novelID string) ([]*ChapterRecord, error) {
	vols, err := listVolumesTx(tx, novelID)
	if err != nil {
		return nil, err
	}
	metas, err := listChapterMetasTx(tx, novelID)
	if err != nil {
		return nil, err
	}
	chapters := make([]*ChapterRecord, 0, len(metas))
	for _, m := range metas {
		chapters = append(chapters, m.record())
	}
	sortChapters(chapters, vols)
	return chapters, nil
}

func (b *bboltDb) CreateSubmission(s *SubmissionRecord, check func(n *NovelRecord, chapters []*ChapterRecord) error) error {
	if s == nil {
		return fmt.Errorf("nil submission")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, s.NovelID)
		if err != nil {
			return err
		}
		chapters, err := sortedChaptersTx(tx, s.NovelID)
		if err != nil {
			return err
		}
		if check != nil {
			if err := check(n, chapters); err != nil {
				return err
			}
		}
		if len(s.Items) == 0 {
			return ErrEmptySubmission
		}
		if tx.Bucket(bucketSubmissions).Get([]byte(s.ID)) != nil {
			return fmt.Errorf("%w: %s", ErrDuplicateSubmission, s.ID)
		}
		wanted := make(map[string]int, len(s.Items))
		for _, it := range s.Items {
			wanted[it.ChapterID]++
		}
		byID := make(map[string]*ChapterRecord, len(chapters))
		for _, c := range chapters {
			byID[c.ID] = c
		}
		for _, it := range s.Items {
			c, ok := byID[it.ChapterID]
			if !ok {
				return fmt.Errorf("%w: %s", ErrChapterNotFound, it.ChapterID)
			}
			if st := c.Status.Normalize(); (st != model.ChapterStatusDraft && st != model.ChapterStatusRejected) || wanted[it.ChapterID] > 1 {
				return fmt.Errorf("%w: %s", ErrChapterNotSubmittable, it.ChapterID)
			}
		}
		items := make([]SubmissionItemRecord, 0, len(s.Items))
		for _, c := range chapters {
			if wanted[c.ID] == 0 {
				continue
			}
			items = append(items, SubmissionItemRecord{
				ChapterID: c.ID, ChapterTitle: c.Title, WordCount: c.WordCount,
				PrevStatus: c.Status.Normalize(), Decision: model.ReviewDecisionPending,
			})
			m, err := getChapterMetaTx(tx, s.NovelID, c.ID)
			if err != nil {
				return err
			}
			m.Status = model.ChapterStatusPending
			if err := putChapterMetaTx(tx, m); err != nil {
				return err
			}
		}
		s.Items, s.Status, s.ClosedAt = items, model.SubmissionStatusPending, time.Time{}
		return putSubmissionTx(tx, s)
	})
}

func (b *bboltDb) GetSubmission(id string) (*SubmissionRecord, error) {
	var s *SubmissionRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		s, err = getSubmissionTx(tx, id)
		return err
	})
	return s, err
}

func (b *bboltDb) ListSubmissions(novelID string) ([]*SubmissionRecord, error) {
	var subs []*SubmissionRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		subs, err = listNovelSubmissionsTx(tx, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(subs, func(i, j int) bool { return submissionNewestFirst(subs[i], subs[j]) })
	return subs, nil
}

func (b *bboltDb) ListPendingSubmissions() ([]*SubmissionRecord, error) {
	subs := []*SubmissionRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketSubmissions).ForEach(func(k, _ []byte) error {
			s, err := getSubmissionTx(tx, string(k))
			if err != nil {
				return err
			}
			if s.Status == model.SubmissionStatusPending {
				subs = append(subs, s)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(subs, func(i, j int) bool { return submissionNewestFirst(subs[j], subs[i]) })
	return subs, nil
}

func (b *bboltDb) WithdrawSubmission(novelID, id string, now time.Time) (*SubmissionRecord, error) {
	var out *SubmissionRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		s, err := getSubmissionTx(tx, id)
		if err != nil {
			return err
		}
		if s.NovelID != novelID {
			return ErrSubmissionNotFound
		}
		if s.Status != model.SubmissionStatusPending {
			return ErrSubmissionClosed
		}
		for i := range s.Items {
			it := &s.Items[i]
			if it.Decision != model.ReviewDecisionPending {
				continue
			}
			it.Decision, it.DecidedAt = model.ReviewDecisionWithdrawn, now
			m, err := getChapterMetaTx(tx, novelID, it.ChapterID)
			if errors.Is(err, ErrChapterNotFound) {
				continue
			}
			if err != nil {
				return err
			}
			if m.Status == model.ChapterStatusPending {
				m.Status = it.PrevStatus.Normalize()
				if err := putChapterMetaTx(tx, m); err != nil {
					return err
				}
			}
		}
		s.Status, s.ClosedAt = model.SubmissionStatusClosed, now
		if err := putSubmissionTx(tx, s); err != nil {
			return err
		}
		out = s
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) DecideSubmission(id, reviewerID string, decisions []ReviewDecisionInput, now time.Time) (*SubmissionRecord, error) {
	var out *SubmissionRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		s, err := getSubmissionTx(tx, id)
		if err != nil {
			return err
		}
		index := make(map[string]int, len(s.Items))
		for i, it := range s.Items {
			index[it.ChapterID] = i
		}
		for _, d := range decisions {
			if d.Decision != model.ReviewDecisionApproved && d.Decision != model.ReviewDecisionRejected {
				return fmt.Errorf("%w: %q", ErrInvalidReviewDecision, d.Decision)
			}
			i, ok := index[d.ChapterID]
			if !ok {
				return fmt.Errorf("%w: %s", ErrReviewItemNotFound, d.ChapterID)
			}
			it := &s.Items[i]
			if it.Decision != model.ReviewDecisionPending {
				return fmt.Errorf("%w: %s", ErrReviewItemDecided, d.ChapterID)
			}
			it.Decision, it.Feedback, it.ReviewerID, it.DecidedAt = d.Decision, d.Feedback, reviewerID, now
			m, err := getChapterMetaTx(tx, s.NovelID, d.ChapterID)
			if err != nil {
				return err
			}
			m.Status = model.ChapterStatusApproved
			if d.Decision == model.ReviewDecisionRejected {
				m.Status = model.ChapterStatusRejected
			}
			m.Review = &ChapterReviewRecord{SubmissionID: s.ID, Decision: d.Decision, Feedback: d.Feedback, ReviewerID: reviewerID, DecidedAt: now}
			if err := putChapterMetaTx(tx, m); err != nil {
				return err
			}
		}
		if !s.HasPending() {
			s.Status, s.ClosedAt = model.SubmissionStatusClosed, now
		}
		if err := putSubmissionTx(tx, s); err != nil {
			return err
		}
		out = s
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) PublishChapters(novelID string, chapterIDs []string, now time.Time, check func(n *NovelRecord, chapters []*ChapterRecord) (bool, error)) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		chapters, err := sortedChaptersTx(tx, novelID)
		if err != nil {
			return err
		}
		list := false
		if check != nil {
			if list, err = check(n, chapters); err != nil {
				return err
			}
		}
		byID := make(map[string]*ChapterRecord, len(chapters))
		for _, c := range chapters {
			byID[c.ID] = c
		}
		seen := make(map[string]bool, len(chapterIDs))
		for _, id := range chapterIDs {
			c, ok := byID[id]
			if !ok {
				return fmt.Errorf("%w: %s", ErrChapterNotFound, id)
			}
			if c.Status != model.ChapterStatusApproved || seen[id] {
				return fmt.Errorf("%w: %s", ErrChapterNotApproved, id)
			}
			seen[id] = true
		}
		for _, id := range chapterIDs {
			c, err := getChapterTx(tx, novelID, id)
			if err != nil {
				return err
			}
			c.Status = model.ChapterStatusPublished
			c.PublishedTitle, c.PublishedContent, c.PublishedAt = c.Title, c.Content, now
			if err := putChapterTx(tx, c); err != nil {
				return err
			}
		}
		if err := refreshManuscriptStatsTx(tx, novelID); err != nil {
			return err
		}
		if list && n.ListedAt.IsZero() {
			n.ListedAt = now
			return putNovelTx(tx, n)
		}
		return nil
	})
}

// ---- snapshot / restore ----

func snapshotSubmissionsTx(tx *bbolt.Tx, subs *[]*SubmissionRecord) error {
	if err := tx.Bucket(bucketSubmissions).ForEach(func(k, _ []byte) error {
		s, err := getSubmissionTx(tx, string(k))
		if err != nil {
			return err
		}
		*subs = append(*subs, s)
		return nil
	}); err != nil {
		return err
	}
	sort.SliceStable(*subs, func(i, j int) bool {
		a, b := (*subs)[i], (*subs)[j]
		if a.NovelID != b.NovelID {
			return a.NovelID < b.NovelID
		}
		return submissionNewestFirst(b, a)
	})
	return nil
}

func restoreSubmissionsTx(tx *bbolt.Tx, s *Snapshot) error {
	for _, sub := range s.Submissions {
		if sub.Items == nil {
			sub.Items = []SubmissionItemRecord{}
		}
		if err := putSubmissionTx(tx, sub); err != nil {
			return err
		}
	}
	return nil
}
