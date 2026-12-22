package context

// bboltDb is the bbolt implementation of DbIf (db.type: "bbolt" in
// config.yaml). Everything bbolt-specific lives in this file.

import (
	"backend/model"
	"bytes"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"time"

	"go.etcd.io/bbolt"
	bbolterrors "go.etcd.io/bbolt/errors"
)

// bboltDb must satisfy the full storage interface
var _ DbIf = (*bboltDb)(nil)

type bboltDb struct {
	db *bbolt.DB
}

func newBboltDb(dbPath string) (*bboltDb, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, fmt.Errorf("failed to create DB directory: %v", err)
	}

	db, err := bbolt.Open(dbPath, 0600, &bbolt.Options{Timeout: 1 * time.Second})
	if err != nil {
		// bbolt locks the file for the whole time it is open
		if errors.Is(err, bbolterrors.ErrTimeout) {
			return nil, fmt.Errorf("%w: %s is open in another process", ErrDbInUse, dbPath)
		}
		return nil, fmt.Errorf("failed to open DB: %v", err)
	}

	if err := db.Update(func(tx *bbolt.Tx) error {
		for _, name := range slices.Concat(allBuckets, operationalBuckets) {
			if _, err := tx.CreateBucketIfNotExists(name); err != nil {
				return fmt.Errorf("failed to create bucket %s: %v", name, err)
			}
		}
		// cover images staged by a Restore that never finished (the
		// process died in between); they were never part of the data
		var stale [][]byte
		if err := tx.ForEach(func(name []byte, _ *bbolt.Bucket) error {
			if bytes.HasPrefix(name, restoreStagingPrefix) {
				stale = append(stale, bytes.Clone(name))
			}
			return nil
		}); err != nil {
			return err
		}
		for _, name := range stale {
			if err := tx.DeleteBucket(name); err != nil {
				return fmt.Errorf("failed to drop staging bucket %s: %v", name, err)
			}
		}
		return nil
	}); err != nil {
		_ = db.Close()
		return nil, err
	}

	return &bboltDb{
		db: db,
	}, nil
}

func (b *bboltDb) Release() error {
	if b.db != nil {
		return b.db.Close()
	}
	return nil
}

// allBuckets is every bucket of platform data; all are created on open and
// cleared by Restore. Operational state (operationalBuckets) is not in it.
var allBuckets = [][]byte{
	bucketUsers, bucketUsernames, bucketIdentities, bucketAuthorProfiles, bucketPenNames,
	bucketNovels, bucketNovelsByAuthor, bucketCharacters, bucketOutlines,
	bucketNotes, bucketApiTokens, bucketApiTokenHashes, bucketRevisions,
	bucketRevisionSeqs, bucketAIPending, bucketCovers, bucketCoverData,
	bucketVolumes, bucketChapters, bucketChapterContents, bucketManuscriptStats,
	bucketChapterPublished, bucketSubmissions, bucketSubmissionsByNovel,
	bucketReadingProgress, bucketReadingByUser, bucketDailyActivity,
	bucketLevelCredits, bucketLevelTotals, bucketLevelRecent,
	bucketShelfGroups, bucketShelfGroupIDs, bucketShelfEntries, bucketShelfByNovel,
	bucketAnalyticsDays, bucketAnalyticsMemberDays,
}

// ---- users ----

var (
	// users: id -> UserRecord JSON
	bucketUsers = []byte("users")
	// usernames: lowercase username -> id
	bucketUsernames = []byte("usernames")
	// identities: provider \x00 subject -> id (UserRecord.Identities)
	bucketIdentities = []byte("identities")
)

func usernameKey(username string) []byte {
	return []byte(strings.ToLower(username))
}

func identityKey(provider, subject string) []byte {
	return []byte(provider + "\x00" + subject)
}

// putIdentitiesTx makes the identity index of user u match ids (its new
// Identities), given old (its previous ones): ErrIdentityTaken when one of
// ids is another user's or is listed twice.
func putIdentitiesTx(tx *bbolt.Tx, userID string, old, ids []IdentityRecord) error {
	index := tx.Bucket(bucketIdentities)
	seen := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		key := identityKey(id.Provider, id.Subject)
		if _, dup := seen[string(key)]; dup {
			return ErrIdentityTaken
		}
		seen[string(key)] = struct{}{}
		if owner := index.Get(key); owner != nil && string(owner) != userID {
			return ErrIdentityTaken
		}
	}
	for _, id := range old {
		key := identityKey(id.Provider, id.Subject)
		if _, kept := seen[string(key)]; !kept {
			if err := index.Delete(key); err != nil {
				return err
			}
		}
	}
	for key := range seen {
		if err := index.Put([]byte(key), []byte(userID)); err != nil {
			return err
		}
	}
	return nil
}

func getUserTx(tx *bbolt.Tx, id string) (*UserRecord, error) {
	data := tx.Bucket(bucketUsers).Get([]byte(id))
	if data == nil {
		return nil, ErrUserNotFound
	}
	var u UserRecord
	if err := json.Unmarshal(data, &u); err != nil {
		return nil, fmt.Errorf("failed to decode user %s: %v", id, err)
	}
	return &u, nil
}

func putUserTx(tx *bbolt.Tx, u *UserRecord) error {
	data, err := json.Marshal(u)
	if err != nil {
		return fmt.Errorf("failed to encode user %s: %v", u.ID, err)
	}
	return tx.Bucket(bucketUsers).Put([]byte(u.ID), data)
}

func countEnabledManagersTx(tx *bbolt.Tx) (int, error) {
	count := 0
	err := tx.Bucket(bucketUsers).ForEach(func(k, v []byte) error {
		var u UserRecord
		if err := json.Unmarshal(v, &u); err != nil {
			return fmt.Errorf("failed to decode user %s: %v", k, err)
		}
		if u.IsEnabledManager() {
			count++
		}
		return nil
	})
	return count, err
}

func (b *bboltDb) CreateUser(u *UserRecord) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		names := tx.Bucket(bucketUsernames)
		key := usernameKey(u.Username)
		if names.Get(key) != nil {
			return ErrUsernameTaken
		}
		if tx.Bucket(bucketUsers).Get([]byte(u.ID)) != nil {
			return fmt.Errorf("user id %s already exists", u.ID)
		}
		if err := putIdentitiesTx(tx, u.ID, nil, u.Identities); err != nil {
			return err
		}
		if err := names.Put(key, []byte(u.ID)); err != nil {
			return err
		}
		return putUserTx(tx, u)
	})
}

func (b *bboltDb) GetUserByID(id string) (*UserRecord, error) {
	var u *UserRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		u, err = getUserTx(tx, id)
		return err
	})
	return u, err
}

func (b *bboltDb) GetUserByIdentity(provider, subject string) (*UserRecord, error) {
	var u *UserRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		id := tx.Bucket(bucketIdentities).Get(identityKey(provider, subject))
		if id == nil {
			return ErrUserNotFound
		}
		var err error
		u, err = getUserTx(tx, string(id))
		return err
	})
	return u, err
}

func (b *bboltDb) GetUserByUsername(username string) (*UserRecord, error) {
	var u *UserRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		id := tx.Bucket(bucketUsernames).Get(usernameKey(username))
		if id == nil {
			return ErrUserNotFound
		}
		var err error
		u, err = getUserTx(tx, string(id))
		return err
	})
	return u, err
}

func (b *bboltDb) ListUsers() ([]*UserRecord, error) {
	users := []*UserRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return tx.Bucket(bucketUsers).ForEach(func(k, v []byte) error {
			var u UserRecord
			if err := json.Unmarshal(v, &u); err != nil {
				return fmt.Errorf("failed to decode user %s: %v", k, err)
			}
			users = append(users, &u)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sortUsers(users)
	return users, nil
}

// sortUsers orders users by CreatedAt ascending, then by ID.
func sortUsers(users []*UserRecord) {
	sort.SliceStable(users, func(i, j int) bool {
		if !users[i].CreatedAt.Equal(users[j].CreatedAt) {
			return users[i].CreatedAt.Before(users[j].CreatedAt)
		}
		return users[i].ID < users[j].ID
	})
}

func (b *bboltDb) UpdateUser(id string, mutate func(u *UserRecord) error) (*UserRecord, error) {
	var updated *UserRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		u, err := getUserTx(tx, id)
		if err != nil {
			return err
		}
		wasEnabledManager := u.IsEnabledManager()
		oldUsername := u.Username
		oldIdentities := append([]IdentityRecord(nil), u.Identities...)

		if err := mutate(u); err != nil {
			return err
		}
		if u.ID != id || !strings.EqualFold(u.Username, oldUsername) {
			return ErrUsernameImmutable
		}
		if err := putIdentitiesTx(tx, u.ID, oldIdentities, u.Identities); err != nil {
			return err
		}

		if err := putUserTx(tx, u); err != nil {
			return err
		}

		// checked after the write, inside the same transaction, so two
		// concurrent demotions cannot both pass
		if wasEnabledManager && !u.IsEnabledManager() {
			count, err := countEnabledManagersTx(tx)
			if err != nil {
				return err
			}
			if count == 0 {
				return ErrLastManager
			}
		}

		updated = u
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

// ---- author profiles ----

var (
	// author_profiles: user id -> AuthorProfileRecord JSON
	bucketAuthorProfiles = []byte("author_profiles")
	// pen_names: lowercase pen name -> user id
	bucketPenNames = []byte("pen_names")
)

func penNameKey(penName string) []byte {
	return []byte(strings.ToLower(penName))
}

func getAuthorProfileTx(tx *bbolt.Tx, userID string) (*AuthorProfileRecord, error) {
	data := tx.Bucket(bucketAuthorProfiles).Get([]byte(userID))
	if data == nil {
		return nil, ErrAuthorProfileNotFound
	}
	var p AuthorProfileRecord
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("failed to decode author profile %s: %v", userID, err)
	}
	return &p, nil
}

func putAuthorProfileTx(tx *bbolt.Tx, p *AuthorProfileRecord) error {
	data, err := json.Marshal(p)
	if err != nil {
		return fmt.Errorf("failed to encode author profile %s: %v", p.UserID, err)
	}
	return tx.Bucket(bucketAuthorProfiles).Put([]byte(p.UserID), data)
}

func (b *bboltDb) GetAuthorProfile(userID string) (*AuthorProfileRecord, error) {
	var p *AuthorProfileRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		p, err = getAuthorProfileTx(tx, userID)
		return err
	})
	return p, err
}

func (b *bboltDb) PutAuthorProfile(p *AuthorProfileRecord) (*AuthorProfileRecord, error) {
	if p == nil {
		return nil, fmt.Errorf("nil author profile")
	}
	stored := *p
	err := b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketUsers).Get([]byte(stored.UserID)) == nil {
			return ErrUserNotFound
		}

		penNames := tx.Bucket(bucketPenNames)
		key := penNameKey(stored.PenName)
		if owner := penNames.Get(key); owner != nil && string(owner) != stored.UserID {
			return ErrPenNameTaken
		}

		old, err := getAuthorProfileTx(tx, stored.UserID)
		switch {
		case err == nil:
			stored.CreatedAt = old.CreatedAt
			if oldKey := penNameKey(old.PenName); string(oldKey) != string(key) {
				if err := penNames.Delete(oldKey); err != nil {
					return err
				}
			}
		case errors.Is(err, ErrAuthorProfileNotFound):
			stored.CreatedAt = stored.UpdatedAt
		default:
			return err
		}

		if err := penNames.Put(key, []byte(stored.UserID)); err != nil {
			return err
		}
		return putAuthorProfileTx(tx, &stored)
	})
	if err != nil {
		return nil, err
	}
	return &stored, nil
}

// ---- novels, characters, outlines ----

var (
	// novels: novel id -> NovelRecord JSON (CharacterCount is not stored)
	bucketNovels = []byte("novels")
	// novels_by_author: compositeKey(authorId, novelId) -> novel id; an index
	// so listing one author's novels is a prefix scan, not a full scan
	bucketNovelsByAuthor = []byte("novels_by_author")
	// characters: compositeKey(novelId, characterId) -> CharacterRecord JSON;
	// a novel's characters are a prefix scan
	bucketCharacters = []byte("characters")
	// outlines: novel id -> OutlineRecord JSON; absent until the first save
	bucketOutlines = []byte("outlines")
	// notes: compositeKey(novelId, noteId) -> NoteRecord JSON; a novel's notes
	// are a prefix scan
	bucketNotes = []byte("notes")
)

// compositeKey is a 4-byte big-endian length of parent, parent, then child.
// The length prefix keeps keys unambiguous whatever bytes the ids contain
// (ids come from backups too), so compositeKey(parent, "") is an exact prefix
// of all of parent's children and of nobody else's.
func compositeKey(parent, child string) []byte {
	k := make([]byte, 4, 4+len(parent)+len(child))
	binary.BigEndian.PutUint32(k, uint32(len(parent)))
	k = append(k, parent...)
	return append(k, child...)
}

// scanPrefix calls fn for every key of bucket that starts with prefix.
func scanPrefix(bucket *bbolt.Bucket, prefix []byte, fn func(k, v []byte) error) error {
	c := bucket.Cursor()
	for k, v := c.Seek(prefix); k != nil && bytes.HasPrefix(k, prefix); k, v = c.Next() {
		if err := fn(k, v); err != nil {
			return err
		}
	}
	return nil
}

// deletePrefix removes every key of bucket that starts with prefix.
func deletePrefix(bucket *bbolt.Bucket, prefix []byte) error {
	// collect first: deleting while a cursor walks the bucket skips keys
	var keys [][]byte
	if err := scanPrefix(bucket, prefix, func(k, _ []byte) error {
		keys = append(keys, bytes.Clone(k))
		return nil
	}); err != nil {
		return err
	}
	for _, k := range keys {
		if err := bucket.Delete(k); err != nil {
			return err
		}
	}
	return nil
}

// characterLess orders characters by CreatedAt ascending, then by ID.
func characterLess(a, b *CharacterRecord) bool {
	if !a.CreatedAt.Equal(b.CreatedAt) {
		return a.CreatedAt.Before(b.CreatedAt)
	}
	return a.ID < b.ID
}

func countCharactersTx(tx *bbolt.Tx, novelID string) (int, error) {
	count := 0
	err := scanPrefix(tx.Bucket(bucketCharacters), compositeKey(novelID, ""), func(_, _ []byte) error {
		count++
		return nil
	})
	return count, err
}

// getNovelTx loads a novel with its derived fields.
func getNovelTx(tx *bbolt.Tx, id string) (*NovelRecord, error) {
	data := tx.Bucket(bucketNovels).Get([]byte(id))
	if data == nil {
		return nil, ErrNovelNotFound
	}
	var n NovelRecord
	if err := json.Unmarshal(data, &n); err != nil {
		return nil, fmt.Errorf("failed to decode novel %s: %v", id, err)
	}
	count, err := countCharactersTx(tx, id)
	if err != nil {
		return nil, err
	}
	n.CharacterCount = count
	if err := fillNovelDerivedTx(tx, &n); err != nil {
		return nil, err
	}
	return &n, nil
}

func putNovelTx(tx *bbolt.Tx, n *NovelRecord) error {
	data, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("failed to encode novel %s: %v", n.ID, err)
	}
	return tx.Bucket(bucketNovels).Put([]byte(n.ID), data)
}

func getCharacterTx(tx *bbolt.Tx, novelID, id string) (*CharacterRecord, error) {
	data := tx.Bucket(bucketCharacters).Get(compositeKey(novelID, id))
	if data == nil {
		return nil, ErrCharacterNotFound
	}
	var c CharacterRecord
	if err := json.Unmarshal(data, &c); err != nil {
		return nil, fmt.Errorf("failed to decode character %s: %v", id, err)
	}
	return &c, nil
}

func putCharacterTx(tx *bbolt.Tx, c *CharacterRecord) error {
	data, err := json.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to encode character %s: %v", c.ID, err)
	}
	return tx.Bucket(bucketCharacters).Put(compositeKey(c.NovelID, c.ID), data)
}

func listCharactersTx(tx *bbolt.Tx, novelID string) ([]*CharacterRecord, error) {
	characters := []*CharacterRecord{}
	err := scanPrefix(tx.Bucket(bucketCharacters), compositeKey(novelID, ""), func(k, v []byte) error {
		var c CharacterRecord
		if err := json.Unmarshal(v, &c); err != nil {
			return fmt.Errorf("failed to decode character %x: %v", k, err)
		}
		characters = append(characters, &c)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(characters, func(i, j int) bool { return characterLess(characters[i], characters[j]) })
	return characters, nil
}

// getOutlineTx returns the stored outline, or nil when it was never saved.
func getOutlineTx(tx *bbolt.Tx, novelID string) (*OutlineRecord, error) {
	data := tx.Bucket(bucketOutlines).Get([]byte(novelID))
	if data == nil {
		return nil, nil
	}
	var o OutlineRecord
	if err := json.Unmarshal(data, &o); err != nil {
		return nil, fmt.Errorf("failed to decode outline %s: %v", novelID, err)
	}
	return &o, nil
}

func putOutlineTx(tx *bbolt.Tx, o *OutlineRecord) error {
	data, err := json.Marshal(o)
	if err != nil {
		return fmt.Errorf("failed to encode outline %s: %v", o.NovelID, err)
	}
	return tx.Bucket(bucketOutlines).Put([]byte(o.NovelID), data)
}

func emptyOutline(novelID string) *OutlineRecord {
	return &OutlineRecord{NovelID: novelID, Nodes: []model.OutlineNode{}, Edges: []model.OutlineEdge{}}
}

func (b *bboltDb) CreateNovel(n *NovelRecord) error {
	if n == nil {
		return fmt.Errorf("nil novel")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketUsers).Get([]byte(n.AuthorID)) == nil {
			return ErrUserNotFound
		}
		if tx.Bucket(bucketNovels).Get([]byte(n.ID)) != nil {
			return fmt.Errorf("novel id %s already exists", n.ID)
		}
		if err := tx.Bucket(bucketNovelsByAuthor).Put(compositeKey(n.AuthorID, n.ID), []byte(n.ID)); err != nil {
			return err
		}
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) GetNovel(id string) (*NovelRecord, error) {
	var n *NovelRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		var err error
		n, err = getNovelTx(tx, id)
		return err
	})
	return n, err
}

func (b *bboltDb) ListNovelsByAuthor(authorID string) ([]*NovelRecord, error) {
	novels := []*NovelRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return scanPrefix(tx.Bucket(bucketNovelsByAuthor), compositeKey(authorID, ""), func(_, v []byte) error {
			n, err := getNovelTx(tx, string(v))
			if err != nil {
				return err
			}
			novels = append(novels, n)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(novels, func(i, j int) bool {
		if !novels[i].UpdatedAt.Equal(novels[j].UpdatedAt) {
			return novels[i].UpdatedAt.After(novels[j].UpdatedAt)
		}
		return novels[i].ID < novels[j].ID
	})
	return novels, nil
}

func (b *bboltDb) ListListedNovels() ([]*NovelRecord, error) {
	novels := []*NovelRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		// novels are keyed by id, so this is ID order
		return tx.Bucket(bucketNovels).ForEach(func(k, _ []byte) error {
			n, err := getNovelTx(tx, string(k))
			if err != nil {
				return err
			}
			if !n.ListedAt.IsZero() {
				novels = append(novels, n)
			}
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	return novels, nil
}

func (b *bboltDb) UpdateNovel(id string, mutate func(n *NovelRecord) error) (*NovelRecord, error) {
	var updated *NovelRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, id)
		if err != nil {
			return err
		}
		authorID, createdAt, derived := n.AuthorID, n.CreatedAt, *n
		if err := mutate(n); err != nil {
			return err
		}
		if n.ID != id || n.AuthorID != authorID || !n.CreatedAt.Equal(createdAt) {
			return ErrImmutableField
		}
		n.CharacterCount, n.HasCover, n.CoverUpdatedAt = derived.CharacterCount, derived.HasCover, derived.CoverUpdatedAt
		n.ChapterCount, n.WordCount = derived.ChapterCount, derived.WordCount
		n.PublishedChapterCount, n.PublishedWordCount, n.LastPublishedAt = derived.PublishedChapterCount, derived.PublishedWordCount, derived.LastPublishedAt
		n.ListedAt = derived.ListedAt
		if err := putNovelTx(tx, n); err != nil {
			return err
		}
		updated = n
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (b *bboltDb) DeleteNovel(id string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, id)
		if err != nil {
			return err
		}
		if err := deletePrefix(tx.Bucket(bucketCharacters), compositeKey(id, "")); err != nil {
			return err
		}
		if err := deletePrefix(tx.Bucket(bucketNotes), compositeKey(id, "")); err != nil {
			return err
		}
		if err := tx.Bucket(bucketOutlines).Delete([]byte(id)); err != nil {
			return err
		}
		if err := deleteCoverTx(tx, id); err != nil {
			return err
		}
		for _, bucket := range [][]byte{bucketVolumes, bucketChapters, bucketChapterContents, bucketChapterPublished} {
			if err := deletePrefix(tx.Bucket(bucket), compositeKey(id, "")); err != nil {
				return err
			}
		}
		if err := deleteNovelSubmissionsTx(tx, id); err != nil {
			return err
		}
		if err := deleteNovelReadingTx(tx, id); err != nil {
			return err
		}
		if err := deleteNovelShelfTx(tx, id); err != nil {
			return err
		}
		if err := tx.Bucket(bucketManuscriptStats).Delete([]byte(id)); err != nil {
			return err
		}
		if err := deletePrefix(tx.Bucket(bucketRevisions), compositeKey(id, "")); err != nil {
			return err
		}
		if err := tx.Bucket(bucketRevisionSeqs).Delete([]byte(id)); err != nil {
			return err
		}
		if err := deletePrefix(tx.Bucket(bucketAIPending), compositeKey(id, "")); err != nil {
			return err
		}
		if err := tx.Bucket(bucketNovelsByAuthor).Delete(compositeKey(n.AuthorID, id)); err != nil {
			return err
		}
		return tx.Bucket(bucketNovels).Delete([]byte(id))
	})
}

func (b *bboltDb) ListCharacters(novelID string) ([]*CharacterRecord, error) {
	var characters []*CharacterRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		characters, err = listCharactersTx(tx, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return characters, nil
}

func (b *bboltDb) CreateCharacter(c *CharacterRecord) error {
	if c == nil {
		return fmt.Errorf("nil character")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, c.NovelID)
		if err != nil {
			return err
		}
		if n.CharacterCount >= MaxCharactersPerNovel {
			return ErrTooManyCharacters
		}
		if tx.Bucket(bucketCharacters).Get(compositeKey(c.NovelID, c.ID)) != nil {
			return fmt.Errorf("character id %s already exists", c.ID)
		}
		if err := putCharacterTx(tx, c); err != nil {
			return err
		}
		n.UpdatedAt = c.UpdatedAt
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) UpdateCharacter(novelID, id string, mutate func(c *CharacterRecord) error) (*CharacterRecord, error) {
	var updated *CharacterRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		c, err := getCharacterTx(tx, novelID, id)
		if err != nil {
			return err
		}
		createdAt := c.CreatedAt
		if err := mutate(c); err != nil {
			return err
		}
		if c.ID != id || c.NovelID != novelID || !c.CreatedAt.Equal(createdAt) {
			return ErrImmutableField
		}
		if err := putCharacterTx(tx, c); err != nil {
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

func (b *bboltDb) DeleteCharacter(novelID, id string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		if _, err := getCharacterTx(tx, novelID, id); err != nil {
			return err
		}
		if err := tx.Bucket(bucketCharacters).Delete(compositeKey(novelID, id)); err != nil {
			return err
		}
		if err := setAIPendingTx(tx, novelID, []AIPendingItem{{Target: AIPendingCharacter, TargetID: id}}, false); err != nil {
			return err
		}
		o, err := getOutlineTx(tx, novelID)
		if err != nil {
			return err
		}
		if o != nil {
			oldNodes := o.Nodes
			if removeCharacterFromOutline(o, id) {
				o.Version++
				o.UpdatedAt = now
				if err := putOutlineTx(tx, o); err != nil {
					return err
				}
				if err := dropRemovedNodeMarksTx(tx, novelID, oldNodes, o.Nodes); err != nil {
					return err
				}
			}
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
}

func (b *bboltDb) GetOutline(novelID string) (*OutlineRecord, error) {
	var o *OutlineRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		o, err = getOutlineTx(tx, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	if o == nil {
		return emptyOutline(novelID), nil
	}
	return o, nil
}

func (b *bboltDb) PutOutline(novelID string, expectedVersion int, nodes []model.OutlineNode, edges []model.OutlineEdge, now time.Time) (*OutlineRecord, error) {
	stored := &OutlineRecord{
		NovelID:   novelID,
		Version:   expectedVersion + 1,
		Nodes:     nonNil(nodes),
		Edges:     nonNil(edges),
		UpdatedAt: now,
	}
	err := b.db.Update(func(tx *bbolt.Tx) error {
		n, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		old, err := getOutlineTx(tx, novelID)
		if err != nil {
			return err
		}
		current := 0
		if old != nil {
			current = old.Version
		}
		if current != expectedVersion {
			return ErrOutlineConflict
		}

		chars := tx.Bucket(bucketCharacters)
		if err := outlineCharacterRefs(stored, func(elementID, characterID string) error {
			if chars.Get(compositeKey(novelID, characterID)) == nil {
				return &UnknownCharacterError{ElementID: elementID, CharacterID: characterID}
			}
			return nil
		}); err != nil {
			return err
		}

		if err := putOutlineTx(tx, stored); err != nil {
			return err
		}
		if old != nil {
			if err := dropRemovedNodeMarksTx(tx, novelID, old.Nodes, stored.Nodes); err != nil {
				return err
			}
		}
		n.UpdatedAt = now
		return putNovelTx(tx, n)
	})
	if err != nil {
		return nil, err
	}
	return stored, nil
}

// ---- notes ----

func getNoteTx(tx *bbolt.Tx, novelID, id string) (*NoteRecord, error) {
	data := tx.Bucket(bucketNotes).Get(compositeKey(novelID, id))
	if data == nil {
		return nil, ErrNoteNotFound
	}
	var n NoteRecord
	if err := json.Unmarshal(data, &n); err != nil {
		return nil, fmt.Errorf("failed to decode note %s: %v", id, err)
	}
	return &n, nil
}

func putNoteTx(tx *bbolt.Tx, n *NoteRecord) error {
	data, err := json.Marshal(n)
	if err != nil {
		return fmt.Errorf("failed to encode note %s: %v", n.ID, err)
	}
	return tx.Bucket(bucketNotes).Put(compositeKey(n.NovelID, n.ID), data)
}

func countNotesTx(tx *bbolt.Tx, novelID string) (int, error) {
	count := 0
	err := scanPrefix(tx.Bucket(bucketNotes), compositeKey(novelID, ""), func(_, _ []byte) error {
		count++
		return nil
	})
	return count, err
}

func (b *bboltDb) ListNotes(novelID string) ([]*NoteRecord, error) {
	notes := []*NoteRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		return scanPrefix(tx.Bucket(bucketNotes), compositeKey(novelID, ""), func(k, v []byte) error {
			var n NoteRecord
			if err := json.Unmarshal(v, &n); err != nil {
				return fmt.Errorf("failed to decode note %x: %v", k, err)
			}
			notes = append(notes, &n)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(notes, func(i, j int) bool { return noteListLess(notes[i], notes[j]) })
	return notes, nil
}

func (b *bboltDb) GetNote(novelID, id string) (*NoteRecord, error) {
	var n *NoteRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		n, err = getNoteTx(tx, novelID, id)
		return err
	})
	return n, err
}

func (b *bboltDb) CreateNote(n *NoteRecord) error {
	if n == nil {
		return fmt.Errorf("nil note")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		novel, err := getNovelTx(tx, n.NovelID)
		if err != nil {
			return err
		}
		count, err := countNotesTx(tx, n.NovelID)
		if err != nil {
			return err
		}
		if count >= MaxNotesPerNovel {
			return ErrTooManyNotes
		}
		if tx.Bucket(bucketNotes).Get(compositeKey(n.NovelID, n.ID)) != nil {
			return fmt.Errorf("note id %s already exists", n.ID)
		}
		if err := putNoteTx(tx, n); err != nil {
			return err
		}
		novel.UpdatedAt = n.UpdatedAt
		return putNovelTx(tx, novel)
	})
}

func (b *bboltDb) UpdateNote(novelID, id string, expectedVersion int, mutate func(n *NoteRecord) error) (*NoteRecord, error) {
	var updated *NoteRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		novel, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		n, err := getNoteTx(tx, novelID, id)
		if err != nil {
			return err
		}
		if n.Version != expectedVersion {
			return ErrNoteConflict
		}
		createdAt := n.CreatedAt
		if err := mutate(n); err != nil {
			return err
		}
		if n.ID != id || n.NovelID != novelID || !n.CreatedAt.Equal(createdAt) {
			return ErrImmutableField
		}
		n.Version = expectedVersion + 1
		if err := putNoteTx(tx, n); err != nil {
			return err
		}
		novel.UpdatedAt = n.UpdatedAt
		if err := putNovelTx(tx, novel); err != nil {
			return err
		}
		updated = n
		return nil
	})
	if err != nil {
		return nil, err
	}
	return updated, nil
}

func (b *bboltDb) DeleteNote(novelID, id string, now time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		novel, err := getNovelTx(tx, novelID)
		if err != nil {
			return err
		}
		key := compositeKey(novelID, id)
		notes := tx.Bucket(bucketNotes)
		if notes.Get(key) == nil {
			return ErrNoteNotFound
		}
		if err := notes.Delete(key); err != nil {
			return err
		}
		if err := setAIPendingTx(tx, novelID, []AIPendingItem{{Target: AIPendingNote, TargetID: id}}, false); err != nil {
			return err
		}
		novel.UpdatedAt = now
		return putNovelTx(tx, novel)
	})
}

// ---- snapshot / restore ----

func (b *bboltDb) Snapshot() (*Snapshot, error) {
	var snap *Snapshot
	err := b.ViewSnapshot(func(s *Snapshot) error {
		for _, c := range s.Covers {
			data, err := s.CoverData(c.NovelID)
			if err != nil {
				return err
			}
			// the transaction's memory is gone once ViewSnapshot returns
			c.Data = bytes.Clone(data)
		}
		s.CoverData = nil
		snap = s
		return nil
	})
	return snap, err
}

func (b *bboltDb) ViewSnapshot(fn func(s *Snapshot) error) error {
	return b.db.View(func(tx *bbolt.Tx) error {
		s, err := snapshotTx(tx)
		if err != nil {
			return err
		}
		covers := make(map[string]struct{}, len(s.Covers))
		for _, c := range s.Covers {
			covers[c.NovelID] = struct{}{}
		}
		data := tx.Bucket(bucketCoverData)
		s.CoverData = func(novelID string) ([]byte, error) {
			if _, ok := covers[novelID]; !ok {
				return nil, ErrCoverNotFound
			}
			// straight from the memory map: no copy, valid until the
			// transaction ends
			if v := data.Get([]byte(novelID)); v != nil {
				return v, nil
			}
			return []byte{}, nil
		}
		return fn(s)
	})
}

// snapshotTx reads all data in tx; covers come without Data.
func snapshotTx(tx *bbolt.Tx) (*Snapshot, error) {
	users := []*UserRecord{}
	profiles := []*AuthorProfileRecord{}
	novels := []*NovelRecord{}
	characters := []*CharacterRecord{}
	outlines := []*OutlineRecord{}
	notes := []*NoteRecord{}
	tokens := []*ApiTokenRecord{}
	revisions := []*RevisionRecord{}
	marks := []*AIPendingRecord{}
	covers := []*CoverRecord{}
	volumes := []*VolumeRecord{}
	chapters := []*ChapterRecord{}
	submissions := []*SubmissionRecord{}
	progress := []*ReadingProgressRecord{}
	activity := []*DailyActivityRecord{}
	credits := []*LevelCreditRecord{}
	shelfGroups := []*ShelfGroupRecord{}
	shelfEntries := []*ShelfEntryRecord{}
	analyticsDays := []*AnalyticsDayRecord{}
	analyticsMembers := []*AnalyticsMemberDayRecord{}
	err := func() error {
		if err := snapshotAnalyticsTx(tx, &analyticsDays, &analyticsMembers); err != nil {
			return err
		}
		if err := snapshotShelfTx(tx, &shelfGroups, &shelfEntries); err != nil {
			return err
		}
		if err := snapshotLevelsTx(tx, &credits); err != nil {
			return err
		}
		if err := snapshotReadingTx(tx, &progress, &activity); err != nil {
			return err
		}
		if err := snapshotSubmissionsTx(tx, &submissions); err != nil {
			return err
		}
		if err := snapshotAITx(tx, &tokens, &revisions, &marks); err != nil {
			return err
		}
		if err := snapshotManuscriptTx(tx, &covers, &volumes, &chapters); err != nil {
			return err
		}
		if err := tx.Bucket(bucketUsers).ForEach(func(k, v []byte) error {
			var u UserRecord
			if err := json.Unmarshal(v, &u); err != nil {
				return fmt.Errorf("failed to decode user %s: %v", k, err)
			}
			users = append(users, &u)
			return nil
		}); err != nil {
			return err
		}
		// bbolt iterates in key (user id) order, which is the documented order
		if err := tx.Bucket(bucketAuthorProfiles).ForEach(func(k, v []byte) error {
			var p AuthorProfileRecord
			if err := json.Unmarshal(v, &p); err != nil {
				return fmt.Errorf("failed to decode author profile %s: %v", k, err)
			}
			profiles = append(profiles, &p)
			return nil
		}); err != nil {
			return err
		}
		// novels are keyed by id, so this is ID order too
		if err := tx.Bucket(bucketNovels).ForEach(func(k, v []byte) error {
			var n NovelRecord
			if err := json.Unmarshal(v, &n); err != nil {
				return fmt.Errorf("failed to decode novel %s: %v", k, err)
			}
			novels = append(novels, &n)
			return nil
		}); err != nil {
			return err
		}
		if err := tx.Bucket(bucketCharacters).ForEach(func(k, v []byte) error {
			var c CharacterRecord
			if err := json.Unmarshal(v, &c); err != nil {
				return fmt.Errorf("failed to decode character %x: %v", k, err)
			}
			characters = append(characters, &c)
			return nil
		}); err != nil {
			return err
		}
		if err := tx.Bucket(bucketOutlines).ForEach(func(k, v []byte) error {
			var o OutlineRecord
			if err := json.Unmarshal(v, &o); err != nil {
				return fmt.Errorf("failed to decode outline %s: %v", k, err)
			}
			outlines = append(outlines, &o)
			return nil
		}); err != nil {
			return err
		}
		return tx.Bucket(bucketNotes).ForEach(func(k, v []byte) error {
			var n NoteRecord
			if err := json.Unmarshal(v, &n); err != nil {
				return fmt.Errorf("failed to decode note %x: %v", k, err)
			}
			notes = append(notes, &n)
			return nil
		})
	}()
	if err != nil {
		return nil, err
	}
	sortUsers(users)
	sortSnapshotManuscript(covers, volumes, chapters)
	// character keys are length-prefixed, so their byte order is not NovelID
	// order; sort explicitly
	sort.SliceStable(characters, func(i, j int) bool {
		if characters[i].NovelID != characters[j].NovelID {
			return characters[i].NovelID < characters[j].NovelID
		}
		return characterLess(characters[i], characters[j])
	})
	sort.SliceStable(notes, func(i, j int) bool { return noteSnapshotLess(notes[i], notes[j]) })
	sort.SliceStable(tokens, func(i, j int) bool {
		if tokens[i].UserID != tokens[j].UserID {
			return tokens[i].UserID < tokens[j].UserID
		}
		return apiTokenLess(tokens[i], tokens[j])
	})
	sort.SliceStable(revisions, func(i, j int) bool {
		if revisions[i].NovelID != revisions[j].NovelID {
			return revisions[i].NovelID < revisions[j].NovelID
		}
		return revisions[i].Seq < revisions[j].Seq
	})
	sort.SliceStable(marks, func(i, j int) bool {
		if marks[i].NovelID != marks[j].NovelID {
			return marks[i].NovelID < marks[j].NovelID
		}
		return aiPendingLess(AIPendingItem{marks[i].Target, marks[i].TargetID}, AIPendingItem{marks[j].Target, marks[j].TargetID})
	})
	return &Snapshot{
		Users:          users,
		AuthorProfiles: profiles,
		Novels:         novels,
		Characters:     characters,
		Outlines:       outlines,
		Notes:          notes,
		ApiTokens:      tokens,
		Revisions:      revisions,
		AIPending:      marks,
		Covers:         covers,
		Volumes:        volumes,
		Chapters:       chapters,
		Submissions:    submissions,

		ReadingProgress: progress,
		Activity:        activity,
		LevelCredits:    credits,
		ShelfGroups:     shelfGroups,
		ShelfEntries:    shelfEntries,

		AnalyticsDays:       analyticsDays,
		AnalyticsMemberDays: analyticsMembers,
	}, nil
}

func (b *bboltDb) Restore(s *Snapshot) error {
	if s == nil {
		return fmt.Errorf("nil snapshot")
	}
	// check everything before the transaction starts, so a bad snapshot never
	// touches the stored data
	ids := make(map[string]struct{}, len(s.Users))
	names := make(map[string]struct{}, len(s.Users))
	identities := make(map[string]struct{}, len(s.Users))
	for i, u := range s.Users {
		if u == nil {
			return fmt.Errorf("user %d is nil", i)
		}
		if _, dup := ids[u.ID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateUserID, u.ID)
		}
		ids[u.ID] = struct{}{}
		key := string(usernameKey(u.Username))
		if _, dup := names[key]; dup {
			return fmt.Errorf("%w: %s", ErrUsernameTaken, u.Username)
		}
		names[key] = struct{}{}
		for _, id := range u.Identities {
			key := string(identityKey(id.Provider, id.Subject))
			if _, dup := identities[key]; dup {
				return fmt.Errorf("%w: %s sign-in of user %s", ErrIdentityTaken, id.Provider, u.ID)
			}
			identities[key] = struct{}{}
		}
	}
	profileIDs := make(map[string]struct{}, len(s.AuthorProfiles))
	penNames := make(map[string]struct{}, len(s.AuthorProfiles))
	for i, p := range s.AuthorProfiles {
		if p == nil {
			return fmt.Errorf("author profile %d is nil", i)
		}
		if _, ok := ids[p.UserID]; !ok {
			return fmt.Errorf("%w: %s", ErrOrphanAuthorProfile, p.UserID)
		}
		if _, dup := profileIDs[p.UserID]; dup {
			return fmt.Errorf("%w: %s", ErrDuplicateAuthorProfile, p.UserID)
		}
		profileIDs[p.UserID] = struct{}{}
		key := string(penNameKey(p.PenName))
		if _, dup := penNames[key]; dup {
			return fmt.Errorf("%w: %s", ErrPenNameTaken, p.PenName)
		}
		penNames[key] = struct{}{}
	}
	if err := checkSnapshotNovels(s, ids); err != nil {
		return err
	}
	if err := checkSnapshotAI(s, ids); err != nil {
		return err
	}
	if err := checkSnapshotManuscript(s); err != nil {
		return err
	}
	if err := checkSnapshotSubmissions(s); err != nil {
		return err
	}
	if err := checkSnapshotReading(s, ids); err != nil {
		return err
	}
	if err := checkSnapshotLevels(s, ids); err != nil {
		return err
	}
	if err := checkSnapshotShelf(s, ids); err != nil {
		return err
	}
	if err := checkSnapshotAnalytics(s, ids); err != nil {
		return err
	}

	// the cover images go into a staging bucket first, in several small
	// transactions, so they are never all in memory at once (a bbolt write
	// transaction keeps everything it wrote in memory until it commits);
	// the restore transaction below moves the staged bucket into place,
	// so the data still changes all at once
	var staging []byte
	if len(s.Covers) > 0 {
		var err error
		if staging, err = b.stageCoverData(s); err != nil {
			return err
		}
	}

	err := b.db.Update(func(tx *bbolt.Tx) error {
		// dropping and recreating the buckets clears the data and its indexes
		// together; any error below rolls the whole thing back
		for _, name := range allBuckets {
			if err := tx.DeleteBucket(name); err != nil && !errors.Is(err, bbolterrors.ErrBucketNotFound) {
				return fmt.Errorf("failed to clear bucket %s: %v", name, err)
			}
			if staging != nil && bytes.Equal(name, bucketCoverData) {
				if err := tx.MoveBucket(name, tx.Bucket(staging), nil); err != nil {
					return fmt.Errorf("failed to move the staged cover images: %v", err)
				}
				continue
			}
			if _, err := tx.CreateBucket(name); err != nil {
				return fmt.Errorf("failed to create bucket %s: %v", name, err)
			}
		}
		if staging != nil {
			if err := tx.DeleteBucket(staging); err != nil {
				return fmt.Errorf("failed to drop staging bucket %s: %v", staging, err)
			}
		}
		usernames := tx.Bucket(bucketUsernames)
		for _, u := range s.Users {
			if err := usernames.Put(usernameKey(u.Username), []byte(u.ID)); err != nil {
				return err
			}
			if err := putIdentitiesTx(tx, u.ID, nil, u.Identities); err != nil {
				return err
			}
			if err := putUserTx(tx, u); err != nil {
				return err
			}
		}
		penNameIndex := tx.Bucket(bucketPenNames)
		for _, p := range s.AuthorProfiles {
			if err := penNameIndex.Put(penNameKey(p.PenName), []byte(p.UserID)); err != nil {
				return err
			}
			if err := putAuthorProfileTx(tx, p); err != nil {
				return err
			}
		}
		byAuthor := tx.Bucket(bucketNovelsByAuthor)
		for _, n := range s.Novels {
			if err := byAuthor.Put(compositeKey(n.AuthorID, n.ID), []byte(n.ID)); err != nil {
				return err
			}
			if err := putNovelTx(tx, n); err != nil {
				return err
			}
		}
		for _, c := range s.Characters {
			if err := putCharacterTx(tx, c); err != nil {
				return err
			}
		}
		for _, o := range s.Outlines {
			if err := putOutlineTx(tx, o); err != nil {
				return err
			}
		}
		for _, n := range s.Notes {
			if err := putNoteTx(tx, n); err != nil {
				return err
			}
		}
		if err := restoreManuscriptTx(tx, s); err != nil {
			return err
		}
		if err := restoreSubmissionsTx(tx, s); err != nil {
			return err
		}
		if err := restoreReadingTx(tx, s); err != nil {
			return err
		}
		if err := restoreLevelsTx(tx, s); err != nil {
			return err
		}
		if err := restoreShelfTx(tx, s); err != nil {
			return err
		}
		if err := restoreAnalyticsTx(tx, s); err != nil {
			return err
		}
		return restoreAITx(tx, s)
	})
	if err != nil && staging != nil {
		b.dropStaging(staging)
	}
	return err
}

// restoreStagingPrefix starts the name of the root bucket a Restore stages
// cover images in; leftovers are dropped on open.
var restoreStagingPrefix = []byte("restore_staging_")

// restoreCoverBatchBytes is how many bytes of cover images one staging
// transaction of Restore writes at most (plus one image); a variable so
// tests can lower it.
var restoreCoverBatchBytes = 8 << 20

// stageCoverData writes the image of every cover of s (from s.CoverData
// when set, else c.Data) into <staging>/cover_data, a new root bucket, in
// transactions of about restoreCoverBatchBytes each, and returns the
// staging bucket's name. On error nothing is left behind.
func (b *bboltDb) stageCoverData(s *Snapshot) ([]byte, error) {
	suffix := make([]byte, 8)
	if _, err := rand.Read(suffix); err != nil {
		return nil, err
	}
	staging := fmt.Appendf(bytes.Clone(restoreStagingPrefix), "%x", suffix)
	if err := b.db.Update(func(tx *bbolt.Tx) error {
		root, err := tx.CreateBucket(staging)
		if err != nil {
			return err
		}
		_, err = root.CreateBucket(bucketCoverData)
		return err
	}); err != nil {
		return nil, fmt.Errorf("failed to create staging bucket: %v", err)
	}
	for next := 0; next < len(s.Covers); {
		if err := b.db.Update(func(tx *bbolt.Tx) error {
			bucket := tx.Bucket(staging).Bucket(bucketCoverData)
			for size := 0; next < len(s.Covers) && size < restoreCoverBatchBytes; next++ {
				c := s.Covers[next]
				data := c.Data
				if s.CoverData != nil {
					var err error
					if data, err = s.CoverData(c.NovelID); err != nil {
						return fmt.Errorf("failed to read the image of the cover of novel %s: %w", c.NovelID, err)
					}
				}
				if data == nil {
					data = []byte{}
				}
				if err := bucket.Put([]byte(c.NovelID), data); err != nil {
					return err
				}
				size += len(data)
			}
			return nil
		}); err != nil {
			b.dropStaging(staging)
			return nil, err
		}
	}
	return staging, nil
}

// dropStaging removes a staging bucket of stageCoverData, if it is still
// there; best effort (a leftover is dropped on the next open).
func (b *bboltDb) dropStaging(staging []byte) {
	_ = b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(staging) == nil {
			return nil
		}
		return tx.DeleteBucket(staging)
	})
}

// ---- AI access tokens ----

var (
	// api_tokens: compositeKey(userId, tokenId) -> ApiTokenRecord JSON; a
	// user's tokens are a prefix scan
	bucketApiTokens = []byte("api_tokens")
	// api_token_hashes: token hash -> compositeKey(userId, tokenId)
	bucketApiTokenHashes = []byte("api_token_hashes")
)

func getApiTokenTx(tx *bbolt.Tx, key []byte) (*ApiTokenRecord, error) {
	data := tx.Bucket(bucketApiTokens).Get(key)
	if data == nil {
		return nil, ErrApiTokenNotFound
	}
	var t ApiTokenRecord
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("failed to decode api token %x: %v", key, err)
	}
	return &t, nil
}

func putApiTokenTx(tx *bbolt.Tx, t *ApiTokenRecord) error {
	data, err := json.Marshal(t)
	if err != nil {
		return fmt.Errorf("failed to encode api token %s: %v", t.ID, err)
	}
	return tx.Bucket(bucketApiTokens).Put(compositeKey(t.UserID, t.ID), data)
}

func (b *bboltDb) CreateApiToken(t *ApiTokenRecord) error {
	if t == nil {
		return fmt.Errorf("nil api token")
	}
	return b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketUsers).Get([]byte(t.UserID)) == nil {
			return ErrUserNotFound
		}
		count := 0
		if err := scanPrefix(tx.Bucket(bucketApiTokens), compositeKey(t.UserID, ""), func(_, _ []byte) error {
			count++
			return nil
		}); err != nil {
			return err
		}
		if count >= MaxApiTokensPerUser {
			return ErrTooManyApiTokens
		}
		hashes := tx.Bucket(bucketApiTokenHashes)
		if hashes.Get([]byte(t.TokenHash)) != nil {
			return ErrApiTokenHashTaken
		}
		key := compositeKey(t.UserID, t.ID)
		if tx.Bucket(bucketApiTokens).Get(key) != nil {
			return fmt.Errorf("api token id %s already exists", t.ID)
		}
		if err := hashes.Put([]byte(t.TokenHash), key); err != nil {
			return err
		}
		return putApiTokenTx(tx, t)
	})
}

func (b *bboltDb) GetApiTokenByHash(hash string) (*ApiTokenRecord, error) {
	var t *ApiTokenRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		key := tx.Bucket(bucketApiTokenHashes).Get([]byte(hash))
		if key == nil {
			return ErrApiTokenNotFound
		}
		var err error
		t, err = getApiTokenTx(tx, key)
		return err
	})
	return t, err
}

func (b *bboltDb) ListApiTokens(userID string) ([]*ApiTokenRecord, error) {
	tokens := []*ApiTokenRecord{}
	err := b.db.View(func(tx *bbolt.Tx) error {
		return scanPrefix(tx.Bucket(bucketApiTokens), compositeKey(userID, ""), func(k, v []byte) error {
			var t ApiTokenRecord
			if err := json.Unmarshal(v, &t); err != nil {
				return fmt.Errorf("failed to decode api token %x: %v", k, err)
			}
			tokens = append(tokens, &t)
			return nil
		})
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(tokens, func(i, j int) bool { return apiTokenLess(tokens[i], tokens[j]) })
	return tokens, nil
}

func (b *bboltDb) DeleteApiToken(userID, id string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		key := compositeKey(userID, id)
		t, err := getApiTokenTx(tx, key)
		if err != nil {
			return err
		}
		if err := tx.Bucket(bucketApiTokenHashes).Delete([]byte(t.TokenHash)); err != nil {
			return err
		}
		return tx.Bucket(bucketApiTokens).Delete(key)
	})
}

func (b *bboltDb) TouchApiToken(userID, id string, at time.Time) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		t, err := getApiTokenTx(tx, compositeKey(userID, id))
		if err != nil {
			return err
		}
		t.LastUsedAt = &at
		return putApiTokenTx(tx, t)
	})
}

// ---- revisions ----

var (
	// revisions: compositeKey(novelId, seq as 8-byte big-endian) ->
	// RevisionRecord JSON; a novel's revisions are a prefix scan in seq order
	bucketRevisions = []byte("revisions")
	// revision_seqs: novel id -> 8-byte big-endian highest seq ever assigned
	bucketRevisionSeqs = []byte("revision_seqs")
)

func seqBytes(seq int64) []byte {
	b := make([]byte, 8)
	binary.BigEndian.PutUint64(b, uint64(seq))
	return b
}

func revisionKey(novelID string, seq int64) []byte {
	return compositeKey(novelID, string(seqBytes(seq)))
}

func putRevisionTx(tx *bbolt.Tx, r *RevisionRecord) error {
	data, err := json.Marshal(r)
	if err != nil {
		return fmt.Errorf("failed to encode revision %s: %v", r.ID, err)
	}
	return tx.Bucket(bucketRevisions).Put(revisionKey(r.NovelID, r.Seq), data)
}

// listRevisionsTx returns the revisions of novelID in seq order (oldest first).
func listRevisionsTx(tx *bbolt.Tx, novelID string) ([]*RevisionRecord, error) {
	revisions := []*RevisionRecord{}
	err := scanPrefix(tx.Bucket(bucketRevisions), compositeKey(novelID, ""), func(k, v []byte) error {
		var r RevisionRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode revision %x: %v", k, err)
		}
		revisions = append(revisions, &r)
		return nil
	})
	return revisions, err
}

// latestRevisionTx returns the novel's revision with the highest seq, or nil.
func latestRevisionTx(tx *bbolt.Tx, novelID string) (*RevisionRecord, error) {
	prefix := compositeKey(novelID, "")
	c := tx.Bucket(bucketRevisions).Cursor()
	// seek to the largest possible seq of the novel (-1 is 0xFF.. as uint64),
	// then step back to the last key of the novel
	var v []byte
	k, _ := c.Seek(revisionKey(novelID, -1))
	if k == nil {
		k, v = c.Last()
	} else {
		k, v = c.Prev()
	}
	if k == nil || !bytes.HasPrefix(k, prefix) {
		return nil, nil
	}
	var r RevisionRecord
	if err := json.Unmarshal(v, &r); err != nil {
		return nil, fmt.Errorf("failed to decode revision %x: %v", k, err)
	}
	return &r, nil
}

func (b *bboltDb) AddRevision(r *RevisionRecord, mergeSince time.Time) (*RevisionRecord, error) {
	if r == nil {
		return nil, fmt.Errorf("nil revision")
	}
	var stored *RevisionRecord
	err := b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(r.NovelID)) == nil {
			return ErrNovelNotFound
		}
		latest, err := latestRevisionTx(tx, r.NovelID)
		if err != nil {
			return err
		}
		if latest != nil && revisionMerges(latest, r, mergeSince) {
			latest.After, latest.Summary, latest.UpdatedAt = r.After, r.Summary, r.UpdatedAt
			stored = latest
			return putRevisionTx(tx, latest)
		}

		seqs := tx.Bucket(bucketRevisionSeqs)
		var seq int64
		if v := seqs.Get([]byte(r.NovelID)); len(v) == 8 {
			seq = int64(binary.BigEndian.Uint64(v))
		}
		seq++
		if err := seqs.Put([]byte(r.NovelID), seqBytes(seq)); err != nil {
			return err
		}
		rec := *r
		rec.Seq = seq
		if err := putRevisionTx(tx, &rec); err != nil {
			return err
		}
		stored = &rec

		// prune the oldest beyond the limit
		var keys [][]byte
		if err := scanPrefix(tx.Bucket(bucketRevisions), compositeKey(r.NovelID, ""), func(k, _ []byte) error {
			keys = append(keys, bytes.Clone(k))
			return nil
		}); err != nil {
			return err
		}
		for i := 0; i < len(keys)-MaxRevisionsPerNovel; i++ {
			if err := tx.Bucket(bucketRevisions).Delete(keys[i]); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return stored, nil
}

func (b *bboltDb) ListRevisions(novelID string, q RevisionQuery) ([]*RevisionRecord, int64, bool, error) {
	items := []*RevisionRecord{}
	var latestSeq int64
	hasMore := false
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		all, err := listRevisionsTx(tx, novelID)
		if err != nil {
			return err
		}
		if len(all) > 0 {
			latestSeq = all[len(all)-1].Seq
		}
		for i := len(all) - 1; i >= 0; i-- {
			if !revisionMatches(all[i], q) {
				continue
			}
			if q.Limit > 0 && len(items) == q.Limit {
				hasMore = true
				break
			}
			items = append(items, all[i])
		}
		return nil
	})
	if err != nil {
		return nil, 0, false, err
	}
	return items, latestSeq, hasMore, nil
}

func (b *bboltDb) GetRevision(novelID, id string) (*RevisionRecord, error) {
	var found *RevisionRecord
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		all, err := listRevisionsTx(tx, novelID)
		if err != nil {
			return err
		}
		for _, r := range all {
			if r.ID == id {
				found = r
				return nil
			}
		}
		return ErrRevisionNotFound
	})
	if err != nil {
		return nil, err
	}
	return found, nil
}

// ---- AI marks ----

// ai_pending: compositeKey(novelId, target + "\x00" + targetId) ->
// AIPendingItem JSON; a novel's marks are a prefix scan in Target, TargetID
// order
var bucketAIPending = []byte("ai_pending")

func aiPendingKey(novelID string, item AIPendingItem) []byte {
	return compositeKey(novelID, string(item.Target)+"\x00"+item.TargetID)
}

func setAIPendingTx(tx *bbolt.Tx, novelID string, items []AIPendingItem, pending bool) error {
	bucket := tx.Bucket(bucketAIPending)
	for _, item := range items {
		key := aiPendingKey(novelID, item)
		if !pending {
			if err := bucket.Delete(key); err != nil {
				return err
			}
			continue
		}
		data, err := json.Marshal(item)
		if err != nil {
			return err
		}
		if err := bucket.Put(key, data); err != nil {
			return err
		}
	}
	return nil
}

// dropRemovedNodeMarksTx removes the marks of the nodes in oldNodes that are
// not in newNodes.
func dropRemovedNodeMarksTx(tx *bbolt.Tx, novelID string, oldNodes, newNodes []model.OutlineNode) error {
	kept := make(map[string]struct{}, len(newNodes))
	for _, n := range newNodes {
		kept[n.ID] = struct{}{}
	}
	var removed []AIPendingItem
	for _, n := range oldNodes {
		if _, ok := kept[n.ID]; !ok {
			removed = append(removed, AIPendingItem{Target: AIPendingOutlineNode, TargetID: n.ID})
		}
	}
	return setAIPendingTx(tx, novelID, removed, false)
}

func listAIPendingTx(tx *bbolt.Tx, novelID string) ([]AIPendingItem, error) {
	items := []AIPendingItem{}
	err := scanPrefix(tx.Bucket(bucketAIPending), compositeKey(novelID, ""), func(k, v []byte) error {
		var item AIPendingItem
		if err := json.Unmarshal(v, &item); err != nil {
			return fmt.Errorf("failed to decode ai mark %x: %v", k, err)
		}
		items = append(items, item)
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.SliceStable(items, func(i, j int) bool { return aiPendingLess(items[i], items[j]) })
	return items, nil
}

func (b *bboltDb) SetAIPending(novelID string, items []AIPendingItem, pending bool) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		return setAIPendingTx(tx, novelID, items, pending)
	})
}

func (b *bboltDb) ListAIPending(novelID string) ([]AIPendingItem, error) {
	var items []AIPendingItem
	err := b.db.View(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		var err error
		items, err = listAIPendingTx(tx, novelID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return items, nil
}

func (b *bboltDb) ClearAIPending(novelID string) error {
	return b.db.Update(func(tx *bbolt.Tx) error {
		if tx.Bucket(bucketNovels).Get([]byte(novelID)) == nil {
			return ErrNovelNotFound
		}
		return deletePrefix(tx.Bucket(bucketAIPending), compositeKey(novelID, ""))
	})
}

// ---- snapshot / restore of the AI data ----

func snapshotAITx(tx *bbolt.Tx, tokens *[]*ApiTokenRecord, revisions *[]*RevisionRecord, marks *[]*AIPendingRecord) error {
	if err := tx.Bucket(bucketApiTokens).ForEach(func(k, v []byte) error {
		var t ApiTokenRecord
		if err := json.Unmarshal(v, &t); err != nil {
			return fmt.Errorf("failed to decode api token %x: %v", k, err)
		}
		*tokens = append(*tokens, &t)
		return nil
	}); err != nil {
		return err
	}
	if err := tx.Bucket(bucketRevisions).ForEach(func(k, v []byte) error {
		var r RevisionRecord
		if err := json.Unmarshal(v, &r); err != nil {
			return fmt.Errorf("failed to decode revision %x: %v", k, err)
		}
		*revisions = append(*revisions, &r)
		return nil
	}); err != nil {
		return err
	}
	return tx.Bucket(bucketAIPending).ForEach(func(k, v []byte) error {
		// the novel id is the first part of the key
		if len(k) < 4 {
			return fmt.Errorf("bad ai mark key %x", k)
		}
		n := binary.BigEndian.Uint32(k[:4])
		if uint64(len(k)) < 4+uint64(n) {
			return fmt.Errorf("bad ai mark key %x", k)
		}
		var item AIPendingItem
		if err := json.Unmarshal(v, &item); err != nil {
			return fmt.Errorf("failed to decode ai mark %x: %v", k, err)
		}
		*marks = append(*marks, &AIPendingRecord{NovelID: string(k[4 : 4+n]), Target: item.Target, TargetID: item.TargetID})
		return nil
	})
}

func restoreAITx(tx *bbolt.Tx, s *Snapshot) error {
	hashes := tx.Bucket(bucketApiTokenHashes)
	for _, t := range s.ApiTokens {
		if err := hashes.Put([]byte(t.TokenHash), compositeKey(t.UserID, t.ID)); err != nil {
			return err
		}
		if err := putApiTokenTx(tx, t); err != nil {
			return err
		}
	}
	maxSeq := map[string]int64{}
	for _, r := range s.Revisions {
		if err := putRevisionTx(tx, r); err != nil {
			return err
		}
		if r.Seq > maxSeq[r.NovelID] {
			maxSeq[r.NovelID] = r.Seq
		}
	}
	seqs := tx.Bucket(bucketRevisionSeqs)
	for novelID, seq := range maxSeq {
		if err := seqs.Put([]byte(novelID), seqBytes(seq)); err != nil {
			return err
		}
	}
	for _, m := range s.AIPending {
		if err := setAIPendingTx(tx, m.NovelID, []AIPendingItem{{Target: m.Target, TargetID: m.TargetID}}, true); err != nil {
			return err
		}
	}
	return nil
}
