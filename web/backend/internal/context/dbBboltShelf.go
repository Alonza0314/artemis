package context

// The bbolt implementation of the bookshelves of DbIf: shelf groups and
// shelf entries (part of bboltDb, see dbBbolt.go).

import (
	"encoding/json"
	"errors"
	"fmt"
	"slices"
	"sort"
	"time"

	"go.etcd.io/bbolt"
)

var (
	// shelf_groups: compositeKey(userId, groupId) -> ShelfGroupRecord JSON;
	// a member's groups are a prefix scan
	bucketShelfGroups = []byte("shelf_groups")
	// shelf_group_ids: groupId -> userId; keeps group ids unique
	bucketShelfGroupIDs = []byte("shelf_group_ids")
	// shelf_entries: compositeKey(userId, novelId) -> ShelfEntryRecord JSON
	bucketShelfEntries = []byte("shelf_entries")
	// shelf_by_novel: compositeKey(novelId, userId) -> empty; the members
	// who shelved a novel are a prefix scan
	bucketShelfByNovel = []byte("shelf_by_novel")
)

func listShelfGroupsTx(tx *bbolt.Tx, userID string) ([]*ShelfGroupRecord, error) {
	out := []*ShelfGroupRecord{}
	err := scanPrefix(tx.Bucket(bucketShelfGroups), compositeKey(userID, ""), func(k, v []byte) error {
		var g ShelfGroupRecord
		if err := json.Unmarshal(v, &g); err != nil {
			return fmt.Errorf("failed to decode shelf group %x: %v", k, err)
		}
		out = append(out, &g)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return shelfGroupLess(out[i], out[j]) })
	return out, nil
}

func putShelfGroupTx(tx *bbolt.Tx, g *ShelfGroupRecord) error {
	data, err := json.Marshal(g)
	if err != nil {
		return fmt.Errorf("failed to encode shelf group %s: %v", g.ID, err)
	}
	if err := tx.Bucket(bucketShelfGroupIDs).Put([]byte(g.ID), []byte(g.UserID)); err != nil {
		return err
	}
	return tx.Bucket(bucketShelfGroups).Put(compositeKey(g.UserID, g.ID), data)
}

func getShelfEntryTx(tx *bbolt.Tx, userID, novelID string) (*ShelfEntryRecord, error) {
	data := tx.Bucket(bucketShelfEntries).Get(compositeKey(userID, novelID))
	if data == nil {
		return nil, ErrShelfEntryNotFound
	}
	var e ShelfEntryRecord
	if err := json.Unmarshal(data, &e); err != nil {
		return nil, fmt.Errorf("failed to decode shelf entry %s/%s: %v", userID, novelID, err)
	}
	return &e, nil
}

func putShelfEntryTx(tx *bbolt.Tx, e *ShelfEntryRecord) error {
	data, err := json.Marshal(e)
	if err != nil {
		return fmt.Errorf("failed to encode shelf entry %s/%s: %v", e.UserID, e.NovelID, err)
	}
	if err := tx.Bucket(bucketShelfByNovel).Put(compositeKey(e.NovelID, e.UserID), []byte{}); err != nil {
		return err
	}
	return tx.Bucket(bucketShelfEntries).Put(compositeKey(e.UserID, e.NovelID), data)
}

func listShelfEntriesTx(tx *bbolt.Tx, userID string) ([]*ShelfEntryRecord, error) {
	out := []*ShelfEntryRecord{}
	err := scanPrefix(tx.Bucket(bucketShelfEntries), compositeKey(userID, ""), func(k, v []byte) error {
		var e ShelfEntryRecord
		if err := json.Unmarshal(v, &e); err != nil {
			return fmt.Errorf("failed to decode shelf entry %x: %v", k, err)
		}
		out = append(out, &e)
		return nil
	})
	return out, err
}

func countShelfEntriesTx(tx *bbolt.Tx, userID string) (int, error) {
	n := 0
	err := scanPrefix(tx.Bucket(bucketShelfEntries), compositeKey(userID, ""), func(_, _ []byte) error {
		n++
		return nil
	})
	return n, err
}

// shelfNameTaken reports whether another group than exceptID among groups has
// name, case-insensitively.
func shelfNameTaken(groups []*ShelfGroupRecord, name, exceptID string) bool {
	key := shelfGroupNameKey(name)
	for _, g := range groups {
		if g.ID != exceptID && shelfGroupNameKey(g.Name) == key {
			return true
		}
	}
	return false
}

// deleteNovelShelfTx removes every member's shelf entry of novelID and its
// index entries.
func deleteNovelShelfTx(tx *bbolt.Tx, novelID string) error {
	prefix := compositeKey(novelID, "")
	var users []string
	if err := scanPrefix(tx.Bucket(bucketShelfByNovel), prefix, func(k, _ []byte) error {
		users = append(users, string(k[len(prefix):]))
		return nil
	}); err != nil {
		return err
	}
	entries := tx.Bucket(bucketShelfEntries)
	for _, u := range users {
		if err := entries.Delete(compositeKey(u, novelID)); err != nil {
			return err
		}
	}
	return deletePrefix(tx.Bucket(bucketShelfByNovel), prefix)
}

func (b *bboltDb) ListShelfGroups(userID string) ([]*ShelfGroupRecord, error) {
	var out []*ShelfGroupRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = listShelfGroupsTx(tx, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) CreateShelfGroup(g *ShelfGroupRecord) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, g.UserID); err != nil {
			return err
		}
		if tx.Bucket(bucketShelfGroupIDs).Get([]byte(g.ID)) != nil {
			return fmt.Errorf("%w: %s", ErrDuplicateShelfGroup, g.ID)
		}
		groups, err := listShelfGroupsTx(tx, g.UserID)
		if err != nil {
			return err
		}
		if shelfNameTaken(groups, g.Name, "") {
			return ErrShelfGroupExists
		}
		if len(groups) >= MaxShelfGroupsPerUser {
			return ErrTooManyShelfGroups
		}
		g.Position = len(groups)
		return putShelfGroupTx(tx, g)
	})
}

func (b *bboltDb) RenameShelfGroup(userID, groupID, name string, now time.Time) (*ShelfGroupRecord, error) {
	var out *ShelfGroupRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		groups, err := listShelfGroupsTx(tx, userID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(groups, func(g *ShelfGroupRecord) bool { return g.ID == groupID })
		if i < 0 {
			return ErrShelfGroupNotFound
		}
		if shelfNameTaken(groups, name, groupID) {
			return ErrShelfGroupExists
		}
		g := groups[i]
		g.Name, g.UpdatedAt = name, now
		out = g
		return putShelfGroupTx(tx, g)
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) DeleteShelfGroup(userID, groupID string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		groups, err := listShelfGroupsTx(tx, userID)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(groups, func(g *ShelfGroupRecord) bool { return g.ID == groupID })
		if i < 0 {
			return ErrShelfGroupNotFound
		}
		entries, err := listShelfEntriesTx(tx, userID)
		if err != nil {
			return err
		}
		for _, e := range entries {
			if e.GroupID != groupID {
				continue
			}
			e.GroupID, e.UpdatedAt = "", now
			if err := putShelfEntryTx(tx, e); err != nil {
				return err
			}
		}
		if err := tx.Bucket(bucketShelfGroups).Delete(compositeKey(userID, groupID)); err != nil {
			return err
		}
		if err := tx.Bucket(bucketShelfGroupIDs).Delete([]byte(groupID)); err != nil {
			return err
		}
		rest := slices.Delete(groups, i, i+1)
		for pos, g := range rest {
			if g.Position == pos {
				continue
			}
			g.Position = pos
			if err := putShelfGroupTx(tx, g); err != nil {
				return err
			}
		}
		return nil
	})
}

func (b *bboltDb) ReorderShelfGroups(userID string, groupIDs []string) ([]*ShelfGroupRecord, error) {
	var out []*ShelfGroupRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		groups, err := listShelfGroupsTx(tx, userID)
		if err != nil {
			return err
		}
		if len(groupIDs) != len(groups) {
			return ErrShelfOrderMismatch
		}
		byID := make(map[string]*ShelfGroupRecord, len(groups))
		for _, g := range groups {
			byID[g.ID] = g
		}
		out = make([]*ShelfGroupRecord, 0, len(groups))
		for pos, id := range groupIDs {
			g, ok := byID[id]
			if !ok {
				// unknown or listed twice
				return ErrShelfOrderMismatch
			}
			delete(byID, id)
			out = append(out, g)
			if g.Position == pos {
				continue
			}
			g.Position = pos
			if err := putShelfGroupTx(tx, g); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) PutShelfEntry(e *ShelfEntryRecord) (*ShelfEntryRecord, bool, error) {
	var out *ShelfEntryRecord
	added := false
	err := b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getUserTx(tx, e.UserID); err != nil {
			return err
		}
		if _, err := getNovelTx(tx, e.NovelID); err != nil {
			return err
		}
		if e.GroupID != "" && tx.Bucket(bucketShelfGroups).Get(compositeKey(e.UserID, e.GroupID)) == nil {
			return ErrShelfGroupNotFound
		}
		stored, err := getShelfEntryTx(tx, e.UserID, e.NovelID)
		switch {
		case err == nil:
			if stored.GroupID == e.GroupID {
				out = stored
				return nil
			}
			stored.GroupID, stored.UpdatedAt = e.GroupID, e.UpdatedAt
		case errors.Is(err, ErrShelfEntryNotFound):
			n, err := countShelfEntriesTx(tx, e.UserID)
			if err != nil {
				return err
			}
			if n >= MaxShelfEntriesPerUser {
				return ErrTooManyShelfEntries
			}
			stored = &ShelfEntryRecord{UserID: e.UserID, NovelID: e.NovelID, GroupID: e.GroupID, AddedAt: e.UpdatedAt, UpdatedAt: e.UpdatedAt}
			added = true
		default:
			return err
		}
		out = stored
		return putShelfEntryTx(tx, stored)
	})
	if err != nil {
		return nil, false, err
	}
	return out, added, nil
}

func (b *bboltDb) GetShelfEntry(userID, novelID string) (*ShelfEntryRecord, error) {
	var out *ShelfEntryRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = getShelfEntryTx(tx, userID, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (b *bboltDb) DeleteShelfEntry(userID, novelID string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if _, err := getShelfEntryTx(tx, userID, novelID); err != nil {
			return err
		}
		if err := tx.Bucket(bucketShelfByNovel).Delete(compositeKey(novelID, userID)); err != nil {
			return err
		}
		return tx.Bucket(bucketShelfEntries).Delete(compositeKey(userID, novelID))
	})
}

func (b *bboltDb) ListShelfEntries(userID string) ([]*ShelfEntryRecord, error) {
	var out []*ShelfEntryRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		out, err = listShelfEntriesTx(tx, userID)
		return err
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(out, func(i, j int) bool { return shelfEntryLess(out[i], out[j]) })
	return out, nil
}

func (b *bboltDb) ListNovelShelvers(novelID string) ([]string, error) {
	out := []string{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		prefix := compositeKey(novelID, "")
		return scanPrefix(tx.Bucket(bucketShelfByNovel), prefix, func(k, _ []byte) error {
			out = append(out, string(k[len(prefix):]))
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.Strings(out)
	return out, nil
}

func (b *bboltDb) CountNovelShelves(novelIDs []string) (map[string]int, error) {
	counts := make(map[string]int, len(novelIDs))
	err := b.db.View(func(tx *bbolt.Tx) error {
		bucket := tx.Bucket(bucketShelfByNovel)
		for _, id := range novelIDs {
			n := 0
			if err := scanPrefix(bucket, compositeKey(id, ""), func(_, _ []byte) error {
				n++
				return nil
			}); err != nil {
				return err
			}
			counts[id] = n
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return counts, nil
}

// ---- snapshot / restore ----

func snapshotShelfTx(tx *bbolt.Tx, groups *[]*ShelfGroupRecord, entries *[]*ShelfEntryRecord) error {
	if err := tx.Bucket(bucketShelfGroups).ForEach(func(k, v []byte) error {
		var g ShelfGroupRecord
		if err := json.Unmarshal(v, &g); err != nil {
			return fmt.Errorf("failed to decode shelf group %x: %v", k, err)
		}
		*groups = append(*groups, &g)
		return nil
	}); err != nil {
		return err
	}
	if err := tx.Bucket(bucketShelfEntries).ForEach(func(k, v []byte) error {
		var e ShelfEntryRecord
		if err := json.Unmarshal(v, &e); err != nil {
			return fmt.Errorf("failed to decode shelf entry %x: %v", k, err)
		}
		*entries = append(*entries, &e)
		return nil
	}); err != nil {
		return err
	}
	// keys are length-prefixed, so their byte order is not the documented
	// order; sort explicitly
	sort.SliceStable(*groups, func(i, j int) bool {
		a, b := (*groups)[i], (*groups)[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		return shelfGroupLess(a, b)
	})
	sort.SliceStable(*entries, func(i, j int) bool {
		a, b := (*entries)[i], (*entries)[j]
		if a.UserID != b.UserID {
			return a.UserID < b.UserID
		}
		return a.NovelID < b.NovelID
	})
	return nil
}

func restoreShelfTx(tx *bbolt.Tx, s *Snapshot) error {
	for _, g := range s.ShelfGroups {
		if err := putShelfGroupTx(tx, g); err != nil {
			return err
		}
	}
	for _, e := range s.ShelfEntries {
		if err := putShelfEntryTx(tx, e); err != nil {
			return err
		}
	}
	return nil
}
