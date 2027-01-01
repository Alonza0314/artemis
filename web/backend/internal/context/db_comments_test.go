package context

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the comments. They run for every implementation through
// TestDbContract.

var commentSeq int

// commentFixture is an author with a novel of two chapters (and another
// novel) and a reader.
type commentFixture struct {
	author, reader *UserRecord
	novel, other   *NovelRecord
	ch1, ch2       *ChapterRecord
}

func newCommentFixture(t *testing.T, db DbIf) *commentFixture {
	t.Helper()
	commentSeq++
	f := &commentFixture{
		author: newAuthor(t, db, fmt.Sprintf("cm-author%d", commentSeq)),
		reader: mustCreate(t, db, newRecord(fmt.Sprintf("cm-reader%d", commentSeq), model.AdminRoleNone)),
	}
	f.novel = mustCreateNovel(t, db, newNovelRec(f.author.ID, "n"))
	f.other = mustCreateNovel(t, db, newNovelRec(f.author.ID, "o"))
	v := mustCreateVolume(t, db, newVolumeRec(f.novel.ID, "v"))
	f.ch1 = mustCreateChapter(t, db, newChapterRec(f.novel.ID, v.ID, "c1", "one"))
	f.ch2 = mustCreateChapter(t, db, newChapterRec(f.novel.ID, v.ID, "c2", "two"))
	return f
}

var commentBase = time.Date(2026, 7, 1, 8, 0, 0, 0, time.UTC)

func newComment(id, userID, novelID, chapterID, parentID string, at time.Time) *CommentRecord {
	return &CommentRecord{ID: id, NovelID: novelID, ChapterID: chapterID, ParentID: parentID, UserID: userID, Content: "hi " + id, CreatedAt: at, UpdatedAt: at}
}

func mustComment(t *testing.T, db DbIf, c *CommentRecord) *CommentRecord {
	t.Helper()
	if err := db.CreateComment(c); err != nil {
		t.Fatalf("create comment %s: %v", c.ID, err)
	}
	return c
}

func commentIDs(t *testing.T, db DbIf, novelID, chapterID string) []string {
	t.Helper()
	list, err := db.ListComments(novelID, chapterID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(list))
	for i, c := range list {
		ids[i] = c.ID
	}
	return ids
}

var commentContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"comments: threads per novel and chapter, order, counts", func(t *testing.T, db DbIf) {
		f := newCommentFixture(t, db)
		if list, err := db.ListComments(f.novel.ID, ""); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty list: %+v %v", list, err)
		}
		if counts, err := db.CountComments(f.novel.ID); err != nil || counts == nil || len(counts) != 0 {
			t.Fatalf("empty counts: %+v %v", counts, err)
		}
		mustComment(t, db, newComment("cm-b", f.reader.ID, f.novel.ID, "", "", commentBase.Add(2*time.Second)))
		mustComment(t, db, newComment("cm-a", f.author.ID, f.novel.ID, "", "", commentBase.Add(2*time.Second)))
		mustComment(t, db, newComment("cm-c", f.reader.ID, f.novel.ID, "", "", commentBase))
		mustComment(t, db, newComment("cm-d", f.reader.ID, f.novel.ID, f.ch1.ID, "", commentBase))
		mustComment(t, db, newComment("cm-e", f.author.ID, f.novel.ID, f.ch1.ID, "cm-d", commentBase.Add(time.Second)))
		mustComment(t, db, newComment("cm-f", f.reader.ID, f.other.ID, "", "", commentBase))
		// CreatedAt, then id
		if got := commentIDs(t, db, f.novel.ID, ""); !reflect.DeepEqual(got, []string{"cm-c", "cm-a", "cm-b"}) {
			t.Fatalf("novel thread: %v", got)
		}
		if got := commentIDs(t, db, f.novel.ID, f.ch1.ID); !reflect.DeepEqual(got, []string{"cm-d", "cm-e"}) {
			t.Fatalf("chapter thread: %v", got)
		}
		if got := commentIDs(t, db, f.novel.ID, f.ch2.ID); len(got) != 0 {
			t.Fatalf("other chapter: %v", got)
		}
		if got := commentIDs(t, db, f.other.ID, ""); !reflect.DeepEqual(got, []string{"cm-f"}) {
			t.Fatalf("other novel: %v", got)
		}
		counts, err := db.CountComments(f.novel.ID)
		if err != nil || !reflect.DeepEqual(counts, map[string]int{"": 3, f.ch1.ID: 2}) {
			t.Fatalf("counts: %v %v", counts, err)
		}
		got, err := db.GetComment("cm-e")
		if err != nil || got.ParentID != "cm-d" || got.ChapterID != f.ch1.ID || got.Content != "hi cm-e" || !got.CreatedAt.Equal(commentBase.Add(time.Second)) {
			t.Fatalf("get: %+v %v", got, err)
		}
		if _, err := db.GetComment("ghost"); !errors.Is(err, ErrCommentNotFound) {
			t.Fatalf("unknown: %v", err)
		}
	}},
	{"comments: create checks user, novel, chapter, parent and id", func(t *testing.T, db DbIf) {
		f := newCommentFixture(t, db)
		mustComment(t, db, newComment("cp-top", f.reader.ID, f.novel.ID, f.ch1.ID, "", commentBase))
		mustComment(t, db, newComment("cp-reply", f.reader.ID, f.novel.ID, f.ch1.ID, "cp-top", commentBase))
		mustComment(t, db, newComment("cp-novel", f.reader.ID, f.novel.ID, "", "", commentBase))
		for name, tc := range map[string]struct {
			c    *CommentRecord
			want error
		}{
			"unknown user":           {newComment("x1", "ghost", f.novel.ID, "", "", commentBase), ErrUserNotFound},
			"unknown novel":          {newComment("x2", f.reader.ID, "ghost", "", "", commentBase), ErrNovelNotFound},
			"unknown chapter":        {newComment("x3", f.reader.ID, f.novel.ID, "ghost", "", commentBase), ErrChapterNotFound},
			"chapter of other novel": {newComment("x4", f.reader.ID, f.other.ID, f.ch1.ID, "", commentBase), ErrChapterNotFound},
			"unknown parent":         {newComment("x5", f.reader.ID, f.novel.ID, f.ch1.ID, "ghost", commentBase), ErrCommentNotFound},
			"reply to a reply":       {newComment("x6", f.reader.ID, f.novel.ID, f.ch1.ID, "cp-reply", commentBase), ErrInvalidCommentReply},
			"parent of other thread": {newComment("x7", f.reader.ID, f.novel.ID, f.ch2.ID, "cp-top", commentBase), ErrInvalidCommentReply},
			"parent of novel thread": {newComment("x8", f.reader.ID, f.novel.ID, f.ch1.ID, "cp-novel", commentBase), ErrInvalidCommentReply},
		} {
			if err := db.CreateComment(tc.c); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if err := db.CreateComment(newComment("cp-top", f.author.ID, f.novel.ID, "", "", commentBase)); err == nil {
			t.Fatal("taken id accepted")
		}
		if got := commentIDs(t, db, f.novel.ID, f.ch1.ID); !reflect.DeepEqual(got, []string{"cp-reply", "cp-top"}) && !reflect.DeepEqual(got, []string{"cp-top", "cp-reply"}) {
			t.Fatalf("refused creates changed the thread: %v", got)
		}
	}},
	{"comments: edit, delete with replies", func(t *testing.T, db DbIf) {
		f := newCommentFixture(t, db)
		mustComment(t, db, newComment("cd-top", f.reader.ID, f.novel.ID, f.ch2.ID, "", commentBase))
		mustComment(t, db, newComment("cd-r1", f.author.ID, f.novel.ID, f.ch2.ID, "cd-top", commentBase.Add(time.Second)))
		mustComment(t, db, newComment("cd-r2", f.reader.ID, f.novel.ID, f.ch2.ID, "cd-top", commentBase.Add(2*time.Second)))
		mustComment(t, db, newComment("cd-keep", f.reader.ID, f.novel.ID, f.ch2.ID, "", commentBase.Add(3*time.Second)))
		later := commentBase.Add(time.Hour)
		c, err := db.UpdateCommentContent("cd-r1", "edited", later)
		if err != nil || c.Content != "edited" || !c.UpdatedAt.Equal(later) || !c.CreatedAt.Equal(commentBase.Add(time.Second)) {
			t.Fatalf("update: %+v %v", c, err)
		}
		if got, _ := db.GetComment("cd-r1"); got.Content != "edited" {
			t.Fatalf("update not stored: %+v", got)
		}
		if _, err := db.UpdateCommentContent("ghost", "x", later); !errors.Is(err, ErrCommentNotFound) {
			t.Fatalf("update unknown: %v", err)
		}
		// a reply alone
		if n, err := db.DeleteComment("cd-r2"); err != nil || n != 1 {
			t.Fatalf("delete reply: %d %v", n, err)
		}
		// a top-level comment takes its replies
		if n, err := db.DeleteComment("cd-top"); err != nil || n != 2 {
			t.Fatalf("delete top: %d %v", n, err)
		}
		if got := commentIDs(t, db, f.novel.ID, f.ch2.ID); !reflect.DeepEqual(got, []string{"cd-keep"}) {
			t.Fatalf("after delete: %v", got)
		}
		for _, id := range []string{"cd-top", "cd-r1", "cd-r2"} {
			if _, err := db.GetComment(id); !errors.Is(err, ErrCommentNotFound) {
				t.Fatalf("%s still there: %v", id, err)
			}
		}
		if _, err := db.DeleteComment("cd-top"); !errors.Is(err, ErrCommentNotFound) {
			t.Fatalf("delete twice: %v", err)
		}
		// the id is free again
		mustComment(t, db, newComment("cd-top", f.reader.ID, f.novel.ID, "", "", commentBase))
	}},
	{"comments: deleting a chapter or a novel deletes its comments", func(t *testing.T, db DbIf) {
		f := newCommentFixture(t, db)
		mustComment(t, db, newComment("cx-1", f.reader.ID, f.novel.ID, f.ch1.ID, "", commentBase))
		mustComment(t, db, newComment("cx-2", f.reader.ID, f.novel.ID, f.ch1.ID, "cx-1", commentBase))
		mustComment(t, db, newComment("cx-3", f.reader.ID, f.novel.ID, f.ch2.ID, "", commentBase))
		mustComment(t, db, newComment("cx-4", f.reader.ID, f.novel.ID, "", "", commentBase))
		mustComment(t, db, newComment("cx-5", f.reader.ID, f.other.ID, "", "", commentBase))
		if err := db.DeleteChapter(f.novel.ID, f.ch1.ID, commentBase); err != nil {
			t.Fatal(err)
		}
		if counts, _ := db.CountComments(f.novel.ID); !reflect.DeepEqual(counts, map[string]int{"": 1, f.ch2.ID: 1}) {
			t.Fatalf("after chapter delete: %v", counts)
		}
		if _, err := db.GetComment("cx-2"); !errors.Is(err, ErrCommentNotFound) {
			t.Fatalf("reply of a deleted chapter: %v", err)
		}
		if err := db.DeleteNovel(f.novel.ID); err != nil {
			t.Fatal(err)
		}
		if counts, _ := db.CountComments(f.novel.ID); len(counts) != 0 {
			t.Fatalf("after novel delete: %v", counts)
		}
		for _, id := range []string{"cx-3", "cx-4"} {
			if _, err := db.GetComment(id); !errors.Is(err, ErrCommentNotFound) {
				t.Fatalf("%s kept: %v", id, err)
			}
		}
		if got := commentIDs(t, db, f.other.ID, ""); !reflect.DeepEqual(got, []string{"cx-5"}) {
			t.Fatalf("other novel touched: %v", got)
		}
	}},
	{"snapshot and restore of comments", func(t *testing.T, db DbIf) {
		f := newCommentFixture(t, db)
		mustComment(t, db, newComment("cs-1", f.reader.ID, f.novel.ID, f.ch1.ID, "", commentBase))
		mustComment(t, db, newComment("cs-2", f.author.ID, f.novel.ID, f.ch1.ID, "cs-1", commentBase.Add(time.Second)))
		mustComment(t, db, newComment("cs-3", f.reader.ID, f.novel.ID, "", "", commentBase))
		mustComment(t, db, newComment("cs-4", f.reader.ID, f.other.ID, "", "", commentBase))
		snap, err := db.Snapshot()
		if err != nil || len(snap.Comments) != 4 {
			t.Fatalf("snapshot: %+v %v", snap.Comments, err)
		}
		for i := 1; i < len(snap.Comments); i++ {
			a, b := snap.Comments[i-1], snap.Comments[i]
			if a.NovelID > b.NovelID || (a.NovelID == b.NovelID && a.ChapterID > b.ChapterID) ||
				(a.NovelID == b.NovelID && a.ChapterID == b.ChapterID && commentLess(b, a)) {
				t.Fatal("comments not ordered by novel, chapter, time")
			}
		}
		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, err := fresh.Snapshot()
			if err != nil {
				t.Fatal(err)
			}
			if !reflect.DeepEqual(again.Comments, snap.Comments) {
				t.Fatalf("%s: round trip:\n got %+v\nwant %+v", name, again.Comments, snap.Comments)
			}
			// the id index is rebuilt
			if c, err := fresh.GetComment("cs-2"); err != nil || c.ParentID != "cs-1" {
				t.Fatalf("%s: id index not rebuilt: %+v %v", name, c, err)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"unknown user":    {func(s *Snapshot) { s.Comments[0].UserID = "ghost" }, ErrOrphanComment},
			"unknown novel":   {func(s *Snapshot) { s.Comments[0].NovelID = "ghost" }, ErrOrphanComment},
			"unknown chapter": {func(s *Snapshot) { s.Comments[0].ChapterID = "ghost" }, ErrOrphanComment},
			"unknown parent": {func(s *Snapshot) {
				for _, c := range s.Comments {
					if c.ID == "cs-2" {
						c.ParentID = "ghost"
					}
				}
			}, ErrOrphanComment},
			"reply to a reply": {func(s *Snapshot) {
				c := *s.Comments[0]
				for _, r := range s.Comments {
					if r.ID == "cs-2" {
						c = *r
					}
				}
				c.ID, c.ParentID = "cs-9", "cs-2"
				s.Comments = append(s.Comments, &c)
			}, ErrInvalidCommentReply},
			"duplicate id": {func(s *Snapshot) {
				c := *s.Comments[0]
				s.Comments = append(s.Comments, &c)
			}, ErrDuplicateComment},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if again, _ := db.Snapshot(); !reflect.DeepEqual(again.Comments, snap.Comments) {
			t.Fatal("refused restore changed data")
		}
		// nil means none
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatal(err)
		}
		if again, _ := db.Snapshot(); len(again.Comments) != 0 {
			t.Fatalf("restore without comments kept some: %+v", again.Comments)
		}
		if _, err := db.GetComment("cs-1"); !errors.Is(err, ErrCommentNotFound) {
			t.Fatalf("id index kept: %v", err)
		}
	}},
}
