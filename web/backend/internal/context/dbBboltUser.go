package context

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"

	"go.etcd.io/bbolt"
)

var (
	// users: id -> UserRecord JSON
	bucketUsers = []byte("users")
	// usernames: lowercase username -> id
	bucketUsernames = []byte("usernames")
)

func usernameKey(username string) []byte {
	return []byte(strings.ToLower(username))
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
	sort.SliceStable(users, func(i, j int) bool {
		if !users[i].CreatedAt.Equal(users[j].CreatedAt) {
			return users[i].CreatedAt.Before(users[j].CreatedAt)
		}
		return users[i].ID < users[j].ID
	})
	return users, nil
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

		if err := mutate(u); err != nil {
			return err
		}
		if u.ID != id || !strings.EqualFold(u.Username, oldUsername) {
			return ErrUsernameImmutable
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
