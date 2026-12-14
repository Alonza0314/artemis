package context

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
	"time"

	"backend/model"
)

// contract tests of the bookshelves (shelf groups and entries). They run for
// every implementation through TestDbContract.

var shelfSeq int

// shelfFixture is an author with two novels and a reader.
type shelfFixture struct {
	author, reader *UserRecord
	novel, other   *NovelRecord
}

func newShelfFixture(t *testing.T, db DbIf) *shelfFixture {
	t.Helper()
	shelfSeq++
	f := &shelfFixture{
		author: newAuthor(t, db, fmt.Sprintf("sh-author%d", shelfSeq)),
		reader: mustCreate(t, db, newRecord(fmt.Sprintf("sh-reader%d", shelfSeq), model.AdminRoleNone)),
	}
	f.novel = mustCreateNovel(t, db, newNovelRec(f.author.ID, "n"))
	f.other = mustCreateNovel(t, db, newNovelRec(f.author.ID, "o"))
	return f
}

var shelfBase = time.Date(2026, 6, 1, 8, 0, 0, 0, time.UTC)

func mustGroup(t *testing.T, db DbIf, userID, id, name string) *ShelfGroupRecord {
	t.Helper()
	g := &ShelfGroupRecord{ID: id, UserID: userID, Name: name, CreatedAt: shelfBase, UpdatedAt: shelfBase}
	if err := db.CreateShelfGroup(g); err != nil {
		t.Fatalf("create group %s: %v", name, err)
	}
	return g
}

func mustShelve(t *testing.T, db DbIf, userID, novelID, groupID string, at time.Time) (*ShelfEntryRecord, bool) {
	t.Helper()
	e, added, err := db.PutShelfEntry(&ShelfEntryRecord{UserID: userID, NovelID: novelID, GroupID: groupID, UpdatedAt: at})
	if err != nil {
		t.Fatalf("shelve %s: %v", novelID, err)
	}
	return e, added
}

func groupIDs(t *testing.T, db DbIf, userID string) []string {
	t.Helper()
	groups, err := db.ListShelfGroups(userID)
	if err != nil {
		t.Fatal(err)
	}
	ids := make([]string, len(groups))
	for i, g := range groups {
		if g.Position != i {
			t.Fatalf("group %s at position %d, want %d", g.ID, g.Position, i)
		}
		ids[i] = g.ID
	}
	return ids
}

var shelfContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"shelf groups: create at the end, unique names per user, rename", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		if groups, err := db.ListShelfGroups(f.reader.ID); err != nil || groups == nil || len(groups) != 0 {
			t.Fatalf("empty list: %+v %v", groups, err)
		}
		mustGroup(t, db, f.reader.ID, "g1", "Fantasy")
		mustGroup(t, db, f.reader.ID, "g2", "Later")
		if got := groupIDs(t, db, f.reader.ID); !reflect.DeepEqual(got, []string{"g1", "g2"}) {
			t.Fatalf("order %v", got)
		}
		dup := &ShelfGroupRecord{ID: "g3", UserID: f.reader.ID, Name: "fantasy", CreatedAt: shelfBase, UpdatedAt: shelfBase}
		if err := db.CreateShelfGroup(dup); !errors.Is(err, ErrShelfGroupExists) {
			t.Fatalf("duplicate name: %v", err)
		}
		// another member may use the same name; ids stay unique
		mustGroup(t, db, f.author.ID, "a1", "Fantasy")
		taken := &ShelfGroupRecord{ID: "g1", UserID: f.author.ID, Name: "Other", CreatedAt: shelfBase, UpdatedAt: shelfBase}
		if err := db.CreateShelfGroup(taken); err == nil {
			t.Fatal("a taken group id was accepted")
		}
		ghost := &ShelfGroupRecord{ID: "gx", UserID: "ghost", Name: "x", CreatedAt: shelfBase, UpdatedAt: shelfBase}
		if err := db.CreateShelfGroup(ghost); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown user: %v", err)
		}

		later := shelfBase.Add(time.Hour)
		g, err := db.RenameShelfGroup(f.reader.ID, "g1", "FANTASY", later)
		if err != nil || g.Name != "FANTASY" || !g.UpdatedAt.Equal(later) || !g.CreatedAt.Equal(shelfBase) || g.Position != 0 {
			t.Fatalf("rename to own name in another casing: %+v %v", g, err)
		}
		if _, err := db.RenameShelfGroup(f.reader.ID, "g2", "fantasy", later); !errors.Is(err, ErrShelfGroupExists) {
			t.Fatalf("rename to a taken name: %v", err)
		}
		if _, err := db.RenameShelfGroup(f.reader.ID, "a1", "Mine", later); !errors.Is(err, ErrShelfGroupNotFound) {
			t.Fatalf("rename another member's group: %v", err)
		}
		if _, err := db.RenameShelfGroup(f.reader.ID, "nope", "x", later); !errors.Is(err, ErrShelfGroupNotFound) {
			t.Fatalf("rename unknown: %v", err)
		}
	}},
	{"shelf groups: at most MaxShelfGroupsPerUser", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		for i := range MaxShelfGroupsPerUser {
			mustGroup(t, db, f.reader.ID, fmt.Sprintf("lim%d", i), fmt.Sprintf("Group %d", i))
		}
		extra := &ShelfGroupRecord{ID: "lim-extra", UserID: f.reader.ID, Name: "One more", CreatedAt: shelfBase, UpdatedAt: shelfBase}
		if err := db.CreateShelfGroup(extra); !errors.Is(err, ErrTooManyShelfGroups) {
			t.Fatalf("over the limit: %v", err)
		}
		// the limit is per member
		mustGroup(t, db, f.author.ID, "lim-author", "Group 0")
	}},
	{"shelf groups: reorder takes every group once", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		for _, id := range []string{"r1", "r2", "r3"} {
			mustGroup(t, db, f.reader.ID, id, "name "+id)
		}
		mustGroup(t, db, f.author.ID, "ra", "author's")
		groups, err := db.ReorderShelfGroups(f.reader.ID, []string{"r3", "r1", "r2"})
		if err != nil || len(groups) != 3 || groups[0].ID != "r3" || groups[0].Position != 0 || groups[2].Position != 2 {
			t.Fatalf("reorder: %+v %v", groups, err)
		}
		if got := groupIDs(t, db, f.reader.ID); !reflect.DeepEqual(got, []string{"r3", "r1", "r2"}) {
			t.Fatalf("stored order %v", got)
		}
		for name, ids := range map[string][]string{
			"missing one":       {"r3", "r1"},
			"one twice":         {"r3", "r1", "r1"},
			"unknown":           {"r3", "r1", "zz"},
			"another member's":  {"r3", "r1", "ra"},
			"one too many":      {"r3", "r1", "r2", "r2"},
			"empty for a shelf": {},
		} {
			if _, err := db.ReorderShelfGroups(f.reader.ID, ids); !errors.Is(err, ErrShelfOrderMismatch) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if got := groupIDs(t, db, f.reader.ID); !reflect.DeepEqual(got, []string{"r3", "r1", "r2"}) {
			t.Fatalf("a refused reorder changed the order: %v", got)
		}
	}},
	{"shelf entries: add, move, idempotent, private", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		mustGroup(t, db, f.reader.ID, "e1", "Fantasy")
		mustGroup(t, db, f.author.ID, "ea", "Author's")
		if list, err := db.ListShelfEntries(f.reader.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty list: %+v %v", list, err)
		}
		e, added := mustShelve(t, db, f.reader.ID, f.novel.ID, "", shelfBase)
		want := &ShelfEntryRecord{UserID: f.reader.ID, NovelID: f.novel.ID, AddedAt: shelfBase, UpdatedAt: shelfBase}
		if !added || !reflect.DeepEqual(e, want) {
			t.Fatalf("add: %+v %v", e, added)
		}
		// the same again changes nothing
		e, added = mustShelve(t, db, f.reader.ID, f.novel.ID, "", shelfBase.Add(time.Minute))
		if added || !reflect.DeepEqual(e, want) {
			t.Fatalf("idempotent add: %+v %v", e, added)
		}
		// a move keeps AddedAt
		moved := shelfBase.Add(time.Hour)
		e, added = mustShelve(t, db, f.reader.ID, f.novel.ID, "e1", moved)
		if added || e.GroupID != "e1" || !e.AddedAt.Equal(shelfBase) || !e.UpdatedAt.Equal(moved) {
			t.Fatalf("move: %+v %v", e, added)
		}
		if got, err := db.GetShelfEntry(f.reader.ID, f.novel.ID); err != nil || !reflect.DeepEqual(got, e) {
			t.Fatalf("get: %+v %v", got, err)
		}
		mustShelve(t, db, f.reader.ID, f.other.ID, "", shelfBase.Add(2*time.Hour))
		list, _ := db.ListShelfEntries(f.reader.ID)
		if len(list) != 2 || list[0].NovelID != f.other.ID || list[1].NovelID != f.novel.ID {
			t.Fatalf("list not AddedAt descending: %+v", list)
		}
		// another member's shelf is separate
		if list, _ := db.ListShelfEntries(f.author.ID); len(list) != 0 {
			t.Fatalf("author sees: %+v", list)
		}
		if _, err := db.GetShelfEntry(f.author.ID, f.novel.ID); !errors.Is(err, ErrShelfEntryNotFound) {
			t.Fatalf("get of another member: %v", err)
		}

		for name, tc := range map[string]struct {
			e    ShelfEntryRecord
			want error
		}{
			"unknown user":            {ShelfEntryRecord{UserID: "ghost", NovelID: f.novel.ID}, ErrUserNotFound},
			"unknown novel":           {ShelfEntryRecord{UserID: f.reader.ID, NovelID: "ghost"}, ErrNovelNotFound},
			"unknown group":           {ShelfEntryRecord{UserID: f.reader.ID, NovelID: f.novel.ID, GroupID: "nope"}, ErrShelfGroupNotFound},
			"another member's group":  {ShelfEntryRecord{UserID: f.reader.ID, NovelID: f.novel.ID, GroupID: "ea"}, ErrShelfGroupNotFound},
			"new entry unknown group": {ShelfEntryRecord{UserID: f.author.ID, NovelID: f.novel.ID, GroupID: "e1"}, ErrShelfGroupNotFound},
		} {
			e := tc.e
			e.UpdatedAt = shelfBase
			if _, _, err := db.PutShelfEntry(&e); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if got, _ := db.GetShelfEntry(f.reader.ID, f.novel.ID); got.GroupID != "e1" {
			t.Fatalf("a refused move changed the entry: %+v", got)
		}

		if err := db.DeleteShelfEntry(f.reader.ID, f.novel.ID); err != nil {
			t.Fatal(err)
		}
		if err := db.DeleteShelfEntry(f.reader.ID, f.novel.ID); !errors.Is(err, ErrShelfEntryNotFound) {
			t.Fatalf("delete twice: %v", err)
		}
		if shelvers, _ := db.ListNovelShelvers(f.novel.ID); len(shelvers) != 0 {
			t.Fatalf("index kept after delete: %v", shelvers)
		}
	}},
	{"shelf entries: at most MaxShelfEntriesPerUser", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		novels := []*NovelRecord{f.novel, f.other}
		for len(novels) < MaxShelfEntriesPerUser+1 {
			novels = append(novels, mustCreateNovel(t, db, newNovelRec(f.author.ID, fmt.Sprintf("n%d", len(novels)))))
		}
		for _, n := range novels[:MaxShelfEntriesPerUser] {
			mustShelve(t, db, f.reader.ID, n.ID, "", shelfBase)
		}
		last := novels[MaxShelfEntriesPerUser]
		if _, _, err := db.PutShelfEntry(&ShelfEntryRecord{UserID: f.reader.ID, NovelID: last.ID, UpdatedAt: shelfBase}); !errors.Is(err, ErrTooManyShelfEntries) {
			t.Fatalf("over the limit: %v", err)
		}
		// moving one that is there still works at the limit
		mustGroup(t, db, f.reader.ID, "full", "Full")
		if _, added := mustShelve(t, db, f.reader.ID, f.novel.ID, "full", shelfBase); added {
			t.Fatal("move reported as added")
		}
	}},
	{"shelf: deleting a group ungroups its entries and renumbers the rest", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		mustGroup(t, db, f.reader.ID, "d1", "One")
		mustGroup(t, db, f.reader.ID, "d2", "Two")
		mustGroup(t, db, f.reader.ID, "d3", "Three")
		mustShelve(t, db, f.reader.ID, f.novel.ID, "d2", shelfBase)
		mustShelve(t, db, f.reader.ID, f.other.ID, "d3", shelfBase)
		later := shelfBase.Add(time.Hour)
		if err := db.DeleteShelfGroup(f.reader.ID, "d2", later); err != nil {
			t.Fatal(err)
		}
		if got := groupIDs(t, db, f.reader.ID); !reflect.DeepEqual(got, []string{"d1", "d3"}) {
			t.Fatalf("groups after delete %v", got)
		}
		e, _ := db.GetShelfEntry(f.reader.ID, f.novel.ID)
		if e.GroupID != "" || !e.UpdatedAt.Equal(later) || !e.AddedAt.Equal(shelfBase) {
			t.Fatalf("entry of the deleted group: %+v", e)
		}
		if e, _ := db.GetShelfEntry(f.reader.ID, f.other.ID); e.GroupID != "d3" {
			t.Fatalf("entry of another group moved: %+v", e)
		}
		if err := db.DeleteShelfGroup(f.reader.ID, "d2", later); !errors.Is(err, ErrShelfGroupNotFound) {
			t.Fatalf("delete twice: %v", err)
		}
		if err := db.DeleteShelfGroup(f.author.ID, "d1", later); !errors.Is(err, ErrShelfGroupNotFound) {
			t.Fatalf("delete another member's group: %v", err)
		}
		// the freed id and name can be used again
		mustGroup(t, db, f.reader.ID, "d2", "Two")
		if got := groupIDs(t, db, f.reader.ID); !reflect.DeepEqual(got, []string{"d1", "d3", "d2"}) {
			t.Fatalf("groups after re-create %v", got)
		}
	}},
	{"shelf: shelvers and counts, deleting a novel removes its entries", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		third := mustCreate(t, db, newRecord(fmt.Sprintf("sh-third%d", shelfSeq), model.AdminRoleNone))
		mustShelve(t, db, f.reader.ID, f.novel.ID, "", shelfBase)
		mustShelve(t, db, third.ID, f.novel.ID, "", shelfBase)
		mustShelve(t, db, f.author.ID, f.novel.ID, "", shelfBase)
		mustShelve(t, db, f.reader.ID, f.other.ID, "", shelfBase)
		shelvers, err := db.ListNovelShelvers(f.novel.ID)
		if err != nil || len(shelvers) != 3 || shelvers[0] > shelvers[1] || shelvers[1] > shelvers[2] {
			t.Fatalf("shelvers: %v %v", shelvers, err)
		}
		if s, _ := db.ListNovelShelvers("ghost"); s == nil || len(s) != 0 {
			t.Fatalf("shelvers of unknown: %v", s)
		}
		counts, err := db.CountNovelShelves([]string{f.novel.ID, f.other.ID, "ghost"})
		if err != nil || counts[f.novel.ID] != 3 || counts[f.other.ID] != 1 || counts["ghost"] != 0 {
			t.Fatalf("counts: %v %v", counts, err)
		}
		if err := db.DeleteNovel(f.novel.ID); err != nil {
			t.Fatal(err)
		}
		if list, _ := db.ListShelfEntries(f.reader.ID); len(list) != 1 || list[0].NovelID != f.other.ID {
			t.Fatalf("reader's shelf after delete: %+v", list)
		}
		if list, _ := db.ListShelfEntries(third.ID); len(list) != 0 {
			t.Fatalf("third's shelf after delete: %+v", list)
		}
		if counts, _ := db.CountNovelShelves([]string{f.novel.ID}); counts[f.novel.ID] != 0 {
			t.Fatalf("count after delete: %v", counts)
		}
		if snap, _ := db.Snapshot(); len(snap.ShelfEntries) != 1 {
			t.Fatalf("snapshot after delete: %+v", snap.ShelfEntries)
		}
	}},
	{"snapshot and restore of shelves", func(t *testing.T, db DbIf) {
		f := newShelfFixture(t, db)
		mustGroup(t, db, f.reader.ID, "s1", "One")
		mustGroup(t, db, f.reader.ID, "s2", "Two")
		mustGroup(t, db, f.author.ID, "s3", "Mine")
		mustShelve(t, db, f.reader.ID, f.novel.ID, "s2", shelfBase)
		mustShelve(t, db, f.reader.ID, f.other.ID, "", shelfBase)
		mustShelve(t, db, f.author.ID, f.novel.ID, "s3", shelfBase)
		snap, err := db.Snapshot()
		if err != nil || len(snap.ShelfGroups) != 3 || len(snap.ShelfEntries) != 3 {
			t.Fatalf("snapshot: %+v %+v %v", snap.ShelfGroups, snap.ShelfEntries, err)
		}
		for i := 1; i < len(snap.ShelfEntries); i++ {
			a, b := snap.ShelfEntries[i-1], snap.ShelfEntries[i]
			if a.UserID > b.UserID || (a.UserID == b.UserID && a.NovelID > b.NovelID) {
				t.Fatal("entries not ordered by user, novel")
			}
		}
		for i := 1; i < len(snap.ShelfGroups); i++ {
			a, b := snap.ShelfGroups[i-1], snap.ShelfGroups[i]
			if a.UserID > b.UserID || (a.UserID == b.UserID && a.Position > b.Position) {
				t.Fatal("groups not ordered by user, position")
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
			if !reflect.DeepEqual(again.ShelfGroups, snap.ShelfGroups) || !reflect.DeepEqual(again.ShelfEntries, snap.ShelfEntries) {
				t.Fatalf("%s: round trip:\n got %+v %+v\nwant %+v %+v", name, again.ShelfGroups, again.ShelfEntries, snap.ShelfGroups, snap.ShelfEntries)
			}
			// the indexes are rebuilt
			if shelvers, _ := fresh.ListNovelShelvers(f.novel.ID); len(shelvers) != 2 {
				t.Fatalf("%s: by-novel index not rebuilt: %v", name, shelvers)
			}
			dup := &ShelfGroupRecord{ID: "s1", UserID: f.author.ID, Name: "x", CreatedAt: shelfBase, UpdatedAt: shelfBase}
			if err := fresh.CreateShelfGroup(dup); err == nil {
				t.Fatalf("%s: group id index not rebuilt", name)
			}
			_ = fresh.Release()
		}
		bad := map[string]struct {
			mutate func(s *Snapshot)
			want   error
		}{
			"group of unknown user": {func(s *Snapshot) { s.ShelfGroups[0].UserID = "ghost" }, ErrOrphanShelfGroup},
			"duplicate group id": {func(s *Snapshot) {
				c := *s.ShelfGroups[0]
				c.Name = "different"
				s.ShelfGroups = append(s.ShelfGroups, &c)
			}, ErrDuplicateShelfGroup},
			"duplicate group name": {func(s *Snapshot) {
				c := *s.ShelfGroups[0]
				c.ID = "fresh-id"
				s.ShelfGroups = append(s.ShelfGroups, &c)
			}, ErrDuplicateShelfGroup},
			"entry of unknown user":  {func(s *Snapshot) { s.ShelfEntries[0].UserID = "ghost" }, ErrOrphanShelfEntry},
			"entry of unknown novel": {func(s *Snapshot) { s.ShelfEntries[0].NovelID = "ghost" }, ErrOrphanShelfEntry},
			"entry of unknown group": {func(s *Snapshot) { s.ShelfEntries[0].GroupID = "ghost" }, ErrOrphanShelfEntry},
			"entry in another member's group": {func(s *Snapshot) {
				for _, e := range s.ShelfEntries {
					if e.UserID == f.reader.ID {
						e.GroupID = "s3"
					}
				}
			}, ErrOrphanShelfEntry},
			"duplicate entry": {func(s *Snapshot) {
				c := *s.ShelfEntries[0]
				s.ShelfEntries = append(s.ShelfEntries, &c)
			}, ErrDuplicateShelfEntry},
		}
		for name, tc := range bad {
			s, _ := db.Snapshot()
			tc.mutate(s)
			if err := db.Restore(s); !errors.Is(err, tc.want) {
				t.Fatalf("%s: %v", name, err)
			}
		}
		if again, _ := db.Snapshot(); !reflect.DeepEqual(again.ShelfGroups, snap.ShelfGroups) || !reflect.DeepEqual(again.ShelfEntries, snap.ShelfEntries) {
			t.Fatal("refused restore changed data")
		}
		// nil means none
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatal(err)
		}
		if again, _ := db.Snapshot(); len(again.ShelfGroups) != 0 || len(again.ShelfEntries) != 0 {
			t.Fatalf("restore without shelves kept some: %+v %+v", again.ShelfGroups, again.ShelfEntries)
		}
		if shelvers, _ := db.ListNovelShelvers(f.novel.ID); len(shelvers) != 0 {
			t.Fatalf("index kept: %v", shelvers)
		}
	}},
}
