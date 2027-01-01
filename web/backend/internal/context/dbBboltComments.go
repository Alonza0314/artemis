package context

// The bbolt implementation of the comments of DbIf (part of bboltDb, see
// dbBbolt.go).

import (
	"bytes"
	"encoding/json"
	"fmt"
	"sort"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// comments: compositeKey(novelId, compositeKey(chapterId, commentId)) ->
	// CommentRecord JSON (chapterId "" for the novel's own thread); a
	// thread, and a novel with all its threads, are a prefix scan
	bucketComments = []byte("comments")
	// comment_ids: commentId -> its key in comments; lookups by id and
	// unique ids
	bucketCommentIDs = []byte("comment_ids")
)

// commentNovelPrefix is the prefix of every comment of novelID.
func commentNovelPrefix(novelID string) []byte {
	return compositeKey(novelID, "")
}

// commentThreadPrefix is the prefix of the comments of one thread.
func commentThreadPrefix(novelID, chapterID string) []byte {
	return compositeKey(novelID, string(compositeKey(chapterID, "")))
}

func commentKey(c *CommentRecord) []byte {
	return compositeKey(c.NovelID, string(compositeKey(c.ChapterID, c.ID)))
}

func putCommentTx(tx *bbolt.Tx, c *CommentRecord) error {
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to encode comment %s: %v", c.ID, err)
	}
	key := commentKey(c)
	if err := tx.Bucket(bucketCommentIDs).Put([]byte(c.ID), key); err != nil {
		return err
	}
	return tx.Bucket(bucketComments).Put(key, data)
}

func getCommentTx(tx *bbolt.Tx, id string) (*CommentRecord, error) {
	key := tx.Bucket(bucketCommentIDs).Get([]byte(id))
	if key == nil {
		return nil, ErrCommentNotFound
	}
	data := tx.Bucket(bucketComments).Get(key)
	if data == nil {
		return nil, ErrCommentNotFound
	}
	var c CommentRecord
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("failed to decode comment %s: %v", id, err)
	}
	return &c, nil
}

func listCommentsTx(tx *bbolt.Tx, prefix []byte) ([]*CommentRecord, error) {
	out := []*CommentRecord{}
	err := scanPrefix(tx.Bucket(bucketComments), prefix, func(k, v []byte) error {
		var c CommentRecord
		if err := json.Unmarshal(v, &c); err != nil {
			return fmt.Errorf("failed to decode comment %x: %v", k, err)
		}
		out = append(out, &c)
		return nil
	})
	return out, err
}

// deleteCommentsTx removes every comment under prefix (a novel or a thread)
// and its id entry.
func deleteCommentsTx(tx *bbolt.Tx, prefix []byte) error {
	comments, err := listCommentsTx(tx, prefix)
	if err != nil {
		return err
	}
	ids := tx.Bucket(bucketCommentIDs)
	for _, c := range comments {
		if err := ids.Delete([]byte(c.ID)); err != nil {
			return err
		}
	}
	return deletePrefix(tx.Bucket(bucketComments), prefix)
}

func (b *bboltDb) CreateComment(c *CommentRecord) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketCommentIDs).Get([]byte(c.ID)) != nil {
			return fmt.Errorf("%w: %s", ErrDuplicateComment, c.ID)
		}
		if _, err := getUserTx(tx, c.UserID); err != nil {
			return err
		}
		if _, err := getNovelTx(tx, c.NovelID); err != nil {
			return err
		}
		if c.ChapterID != "" {
			if _, err := getChapterMetaTx(tx, c.NovelID, c.ChapterID); err != nil {
				return err
			}
		}
		if c.ParentID != "" {
			parent, err := getCommentTx(tx, c.ParentID)
			if err != nil {
				return err
			}
			if parent.ParentID != "" || parent.NovelID != c.NovelID || parent.ChapterID != c.ChapterID {
				return ErrInvalidCommentReply
			}
		}
		return putCommentTx(tx, c)
	})
}

func (b *bboltDb) GetComment(id string) (*CommentRecord, error) {
	var out *CommentRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = getCommentTx(tx, id)
		return err
	})
	return out, err
}

func (b *bboltDb) UpdateCommentContent(id, content string, now time.Time) (*CommentRecord, error) {
	var out *CommentRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		c, err := getCommentTx(tx, id)
		if err != nil {
			return err
		}
		c.Content, c.UpdatedAt = content, now
		out = c
		return putCommentTx(tx, c)
	})
	return out, err
}

func (b *bboltDb) DeleteComment(id string) (int, error) {
	removed := 0
	err := b.db.Update(func(tx *bbolt.Tx) error {
		c, err := getCommentTx(tx, id)
		if err != nil {
			return err
		}
		doomed := []*CommentRecord{c}
		if c.ParentID == "" {
			thread, err := listCommentsTx(tx, commentThreadPrefix(c.NovelID, c.ChapterID))
			if err != nil {
				return err
			}
			for _, r := range thread {
				if r.ParentID == c.ID {
					doomed = append(doomed, r)
				}
			}
		}
		comments, ids := tx.Bucket(bucketComments), tx.Bucket(bucketCommentIDs)
		for _, d := range doomed {
			if err := comments.Delete(commentKey(d)); err != nil {
				return err
			}
			if err := ids.Delete([]byte(d.ID)); err != nil {
				return err
			}
		}
		removed = len(doomed)
		return nil
	})
	return removed, err
}

func (b *bboltDb) ListComments(novelID, chapterID string) ([]*CommentRecord, error) {
	var out []*CommentRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = listCommentsTx(tx, commentThreadPrefix(novelID, chapterID))
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return commentLess(out[i], out[j]) })
	return out, nil
}

func (b *bboltDb) CountComments(novelID string) (map[string]int, error) {
	out := map[string]int{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		prefix := commentNovelPrefix(novelID)
		return scanPrefix(tx.Bucket(bucketComments), prefix, func(k, _ []byte) error {
			// the rest of the key is compositeKey(chapterId, commentId)
			rest := k[len(prefix):]
			if len(rest) < 4 {
				return fmt.Errorf("malformed comment key %x", k)
			}
			n := int(uint32(rest[0])<<24 | uint32(rest[1])<<16 | uint32(rest[2])<<8 | uint32(rest[3]))
			if len(rest) < 4+n {
				return fmt.Errorf("malformed comment key %x", k)
			}
			out[string(bytes.Clone(rest[4:4+n]))]++
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func snapshotCommentsTx(tx *bbolt.Tx, out *[]*CommentRecord) error {
	if err := tx.Bucket(bucketComments).ForEach(func(k, v []byte) error {
		var c CommentRecord
		if err := json.Unmarshal(v, &c); err != nil {
			return fmt.Errorf("failed to decode comment %x: %v", k, err)
		}
		*out = append(*out, &c)
		return nil
	}); err != nil {
		return err
	}
	// keys are length-prefixed: sort explicitly, by novel, thread, then the
	// thread's order
	sort.SliceStable(*out, func(i, j int) bool {
		a, b := (*out)[i], (*out)[j]
		if a.NovelID != b.NovelID {
			return a.NovelID < b.NovelID
		}
		if a.ChapterID != b.ChapterID {
			return a.ChapterID < b.ChapterID
		}
		return commentLess(a, b)
	})
	return nil
}
