package context

import (
	"backend/model"
	"bytes"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.etcd.io/bbolt"
)

// dbFactories lists every DbIf implementation. Each one runs the same
// contract tests below; a new database adds one line here.
var dbFactories = map[string]func(t *testing.T) DbIf{
	"bbolt": func(t *testing.T) DbIf {
		db, err := newDb("bbolt", filepath.Join(t.TempDir(), "test.db"))
		if err != nil {
			t.Fatalf("open bbolt: %v", err)
		}
		return db
	},
}

func TestNewDbUnsupportedType(t *testing.T) {
	if _, err := newDb("nope", ""); err == nil {
		t.Fatal("expected an error for an unknown db type")
	}
}

func TestDbContract(t *testing.T) {
	for name, open := range dbFactories {
		t.Run(name, func(t *testing.T) {
			for _, tc := range slices.Concat(contractTests, novelContractTests, noteContractTests, aiContractTests, manuscriptContractTests, publishContractTests, statsContractTests, levelContractTests, shelfContractTests, analyticsContractTests, maintenanceContractTests, streamContractTests, identityContractTests) {
				t.Run(tc.name, func(t *testing.T) {
					db := open(t)
					t.Cleanup(func() {
						if err := db.Release(); err != nil {
							t.Errorf("release: %v", err)
						}
					})
					tc.run(t, db)
				})
			}
		})
	}
}

var userSeq int

func newRecord(username string, role model.AdminRole) *UserRecord {
	userSeq++
	return &UserRecord{
		ID:           fmt.Sprintf("id-%03d", userSeq),
		Username:     username,
		DisplayName:  username,
		PasswordHash: "hash",
		AdminRole:    role,
		// distinct, increasing timestamps so ordering is deterministic
		CreatedAt: time.Date(2026, 1, 1, 0, 0, userSeq, 0, time.UTC),
	}
}

func mustCreate(t *testing.T, db DbIf, u *UserRecord) *UserRecord {
	t.Helper()
	if err := db.CreateUser(u); err != nil {
		t.Fatalf("create %s: %v", u.Username, err)
	}
	return u
}

func newProfile(userID, penName string) *AuthorProfileRecord {
	return &AuthorProfileRecord{
		UserID:    userID,
		PenName:   penName,
		Genres:    []string{},
		Links:     []model.AuthorLink{},
		UpdatedAt: time.Date(2026, 2, 1, 0, 0, 0, 0, time.UTC),
	}
}

func mustPutProfile(t *testing.T, db DbIf, p *AuthorProfileRecord) *AuthorProfileRecord {
	t.Helper()
	stored, err := db.PutAuthorProfile(p)
	if err != nil {
		t.Fatalf("put profile %s: %v", p.PenName, err)
	}
	return stored
}

// newAuthor creates a user and returns it.
func newAuthor(t *testing.T, db DbIf, username string) *UserRecord {
	t.Helper()
	u := newRecord(username, model.AdminRoleNone)
	u.IsAuthor = true
	return mustCreate(t, db, u)
}

var contractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"create and get by id round-trips every field", func(t *testing.T, db DbIf) {
		u := newRecord("Alice", model.AdminRoleReviewer)
		u.IsAuthor = true
		u.Disabled = true
		u.TokenVersion = 7
		mustCreate(t, db, u)

		got, err := db.GetUserByID(u.ID)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if !reflect.DeepEqual(*got, *u) {
			t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", *got, *u)
		}
	}},
	{"update persists the token version", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("Alice", model.AdminRoleNone))
		if u.TokenVersion != 0 {
			t.Fatalf("new user token version %d, want 0", u.TokenVersion)
		}
		if _, err := db.UpdateUser(u.ID, func(r *UserRecord) error { r.TokenVersion++; return nil }); err != nil {
			t.Fatalf("update: %v", err)
		}
		got, err := db.GetUserByUsername("alice")
		if err != nil || got.TokenVersion != 1 {
			t.Fatalf("token version %+v, err %v; want 1", got, err)
		}
	}},
	{"unknown id and username are ErrUserNotFound", func(t *testing.T, db DbIf) {
		if _, err := db.GetUserByID("missing"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("by id: got %v", err)
		}
		if _, err := db.GetUserByUsername("missing"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("by username: got %v", err)
		}
		_, err := db.UpdateUser("missing", func(*UserRecord) error { return nil })
		if !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("update: got %v", err)
		}
	}},
	{"usernames are unique case-insensitively", func(t *testing.T, db DbIf) {
		mustCreate(t, db, newRecord("Reader01", model.AdminRoleNone))
		if err := db.CreateUser(newRecord("reader01", model.AdminRoleNone)); !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("got %v, want ErrUsernameTaken", err)
		}
	}},
	{"get by username ignores case and keeps original casing", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("Reader01", model.AdminRoleNone))
		got, err := db.GetUserByUsername("READER01")
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if got.ID != u.ID || got.Username != "Reader01" {
			t.Fatalf("got %+v", got)
		}
	}},
	{"list is ordered by CreatedAt ascending", func(t *testing.T, db DbIf) {
		empty, err := db.ListUsers()
		if err != nil || empty == nil || len(empty) != 0 {
			t.Fatalf("empty list: got %v, %v (want non-nil empty slice)", empty, err)
		}
		c := newRecord("c", model.AdminRoleNone)
		a := newRecord("a", model.AdminRoleNone)
		b := newRecord("b", model.AdminRoleNone)
		// created out of order: c first, then a and b with earlier timestamps
		a.CreatedAt = c.CreatedAt.Add(-2 * time.Hour)
		b.CreatedAt = c.CreatedAt.Add(-time.Hour)
		for _, u := range []*UserRecord{c, a, b} {
			mustCreate(t, db, u)
		}
		users, err := db.ListUsers()
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var got []string
		for _, u := range users {
			got = append(got, u.Username)
		}
		if fmt.Sprint(got) != "[a b c]" {
			t.Fatalf("order: got %v", got)
		}
	}},
	{"update stores the mutation", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("writer", model.AdminRoleNone))
		updated, err := db.UpdateUser(u.ID, func(r *UserRecord) error {
			r.IsAuthor = true
			r.DisplayName = "Writer"
			return nil
		})
		if err != nil {
			t.Fatalf("update: %v", err)
		}
		got, _ := db.GetUserByID(u.ID)
		if !updated.IsAuthor || !got.IsAuthor || got.DisplayName != "Writer" {
			t.Fatalf("not stored: returned %+v, stored %+v", updated, got)
		}
	}},
	{"an error from mutate aborts the update", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("writer", model.AdminRoleNone))
		boom := errors.New("boom")
		_, err := db.UpdateUser(u.ID, func(r *UserRecord) error {
			r.IsAuthor = true
			return boom
		})
		if !errors.Is(err, boom) {
			t.Fatalf("got %v, want the mutate error", err)
		}
		if got, _ := db.GetUserByID(u.ID); got.IsAuthor {
			t.Fatal("aborted update was stored")
		}
	}},
	{"id and username cannot change", func(t *testing.T, db DbIf) {
		u := mustCreate(t, db, newRecord("writer", model.AdminRoleNone))
		if _, err := db.UpdateUser(u.ID, func(r *UserRecord) error { r.Username = "other"; return nil }); !errors.Is(err, ErrUsernameImmutable) {
			t.Fatalf("username: got %v", err)
		}
		if _, err := db.UpdateUser(u.ID, func(r *UserRecord) error { r.ID = "other"; return nil }); !errors.Is(err, ErrUsernameImmutable) {
			t.Fatalf("id: got %v", err)
		}
	}},
	{"the last enabled manager cannot be demoted or disabled", func(t *testing.T, db DbIf) {
		m := mustCreate(t, db, newRecord("boss", model.AdminRoleManager))
		// a disabled manager does not count
		off := newRecord("retired", model.AdminRoleManager)
		off.Disabled = true
		mustCreate(t, db, off)

		if _, err := db.UpdateUser(m.ID, func(r *UserRecord) error { r.AdminRole = model.AdminRoleReviewer; return nil }); !errors.Is(err, ErrLastManager) {
			t.Fatalf("demote: got %v", err)
		}
		if _, err := db.UpdateUser(m.ID, func(r *UserRecord) error { r.Disabled = true; return nil }); !errors.Is(err, ErrLastManager) {
			t.Fatalf("disable: got %v", err)
		}
		if got, _ := db.GetUserByID(m.ID); !got.IsEnabledManager() {
			t.Fatalf("refused update was stored: %+v", got)
		}
		// other changes to the last manager are fine
		if _, err := db.UpdateUser(m.ID, func(r *UserRecord) error { r.IsAuthor = true; return nil }); err != nil {
			t.Fatalf("unrelated change: %v", err)
		}
	}},
	{"a manager can step down while another enabled manager remains", func(t *testing.T, db DbIf) {
		a := mustCreate(t, db, newRecord("a", model.AdminRoleManager))
		mustCreate(t, db, newRecord("b", model.AdminRoleManager))
		if _, err := db.UpdateUser(a.ID, func(r *UserRecord) error { r.AdminRole = model.AdminRoleNone; return nil }); err != nil {
			t.Fatalf("demote: %v", err)
		}
	}},
	{"concurrent demotions of the last two managers: exactly one succeeds", func(t *testing.T, db DbIf) {
		a := mustCreate(t, db, newRecord("a", model.AdminRoleManager))
		b := mustCreate(t, db, newRecord("b", model.AdminRoleManager))
		var wg sync.WaitGroup
		errs := make([]error, 2)
		for i, id := range []string{a.ID, b.ID} {
			wg.Go(func() {
				_, errs[i] = db.UpdateUser(id, func(r *UserRecord) error { r.AdminRole = model.AdminRoleNone; return nil })
			})
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrLastManager):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d demotions succeeded, want exactly 1 (errs: %v)", ok, errs)
		}
	}},
	{"concurrent creates of the same username: exactly one succeeds", func(t *testing.T, db DbIf) {
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Go(func() {
				errs[i] = db.CreateUser(&UserRecord{ID: fmt.Sprintf("dup-%d", i), Username: "Same", CreatedAt: time.Now()})
			})
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrUsernameTaken):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d creates succeeded, want exactly 1", ok)
		}
	}},
	{"snapshot returns all users with every field, ordered like ListUsers", func(t *testing.T, db DbIf) {
		empty, err := db.Snapshot()
		if err != nil || empty == nil || empty.Users == nil || len(empty.Users) != 0 {
			t.Fatalf("empty snapshot: got %+v, %v (want non-nil empty users)", empty, err)
		}
		b := newRecord("b", model.AdminRoleManager)
		a := newRecord("a", model.AdminRoleReviewer)
		a.CreatedAt = b.CreatedAt.Add(-time.Hour)
		a.IsAuthor = true
		a.Disabled = true
		a.PasswordHash = "secret-hash"
		mustCreate(t, db, b)
		mustCreate(t, db, a)

		snap, err := db.Snapshot()
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		if len(snap.Users) != 2 || !reflect.DeepEqual(*snap.Users[0], *a) || !reflect.DeepEqual(*snap.Users[1], *b) {
			t.Fatalf("snapshot mismatch: %+v", snap.Users)
		}
	}},
	{"restore replaces all data", func(t *testing.T, db DbIf) {
		old := mustCreate(t, db, newRecord("Old", model.AdminRoleManager))
		kept := mustCreate(t, db, newRecord("Kept", model.AdminRoleNone))

		later := newRecord("Later", model.AdminRoleNone)
		first := newRecord("First", model.AdminRoleManager)
		first.CreatedAt = later.CreatedAt.Add(-time.Hour)
		keptAgain := *kept
		keptAgain.DisplayName = "changed"
		if err := db.Restore(&Snapshot{Users: []*UserRecord{later, &keptAgain, first}}); err != nil {
			t.Fatalf("restore: %v", err)
		}

		if _, err := db.GetUserByID(old.ID); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("user not in the snapshot still there by id: %v", err)
		}
		if _, err := db.GetUserByUsername("old"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("user not in the snapshot still there by username: %v", err)
		}
		got, err := db.GetUserByUsername("FIRST")
		if err != nil || !reflect.DeepEqual(*got, *first) {
			t.Fatalf("case-insensitive lookup on restored data: got %+v, %v", got, err)
		}
		if got, _ := db.GetUserByID(kept.ID); got.DisplayName != "changed" {
			t.Fatalf("restored record not stored as given: %+v", got)
		}
		users, err := db.ListUsers()
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var names []string
		for _, u := range users {
			names = append(names, u.Username)
		}
		if fmt.Sprint(names) != "[First Kept Later]" {
			t.Fatalf("order after restore: got %v", names)
		}
		// the index is rebuilt: freed names are free, restored names are taken
		if err := db.CreateUser(newRecord("old", model.AdminRoleNone)); err != nil {
			t.Fatalf("freed username: %v", err)
		}
		if err := db.CreateUser(newRecord("later", model.AdminRoleNone)); !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("restored username: got %v, want ErrUsernameTaken", err)
		}
	}},
	{"restore with duplicates fails and changes nothing", func(t *testing.T, db DbIf) {
		mustCreate(t, db, newRecord("existing", model.AdminRoleManager))
		before, _ := db.Snapshot()

		dupName := []*UserRecord{newRecord("Same", model.AdminRoleManager), newRecord("same", model.AdminRoleNone)}
		if err := db.Restore(&Snapshot{Users: dupName}); !errors.Is(err, ErrUsernameTaken) {
			t.Fatalf("duplicate username: got %v, want ErrUsernameTaken", err)
		}
		x := newRecord("x", model.AdminRoleManager)
		y := newRecord("y", model.AdminRoleNone)
		y.ID = x.ID
		if err := db.Restore(&Snapshot{Users: []*UserRecord{x, y}}); !errors.Is(err, ErrDuplicateUserID) {
			t.Fatalf("duplicate id: got %v, want ErrDuplicateUserID", err)
		}

		after, _ := db.Snapshot()
		if len(after.Users) != len(before.Users) || !reflect.DeepEqual(*after.Users[0], *before.Users[0]) {
			t.Fatalf("data changed: before %+v, after %+v", before.Users, after.Users)
		}
		if _, err := db.GetUserByUsername("EXISTING"); err != nil {
			t.Fatalf("username index damaged: %v", err)
		}
		if _, err := db.GetUserByUsername("same"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("partial restore visible: %v", err)
		}
	}},
	{"snapshot restored into a fresh db round-trips", func(t *testing.T, db DbIf) {
		u1 := newRecord("One", model.AdminRoleManager)
		u1.PasswordHash = "h1"
		u2 := newRecord("Two", model.AdminRoleReviewer)
		u2.IsAuthor = true
		u3 := newRecord("Three", model.AdminRoleNone)
		u3.Disabled = true
		for _, u := range []*UserRecord{u1, u2, u3} {
			mustCreate(t, db, u)
		}
		p2 := newProfile(u2.ID, "Two Pen")
		p2.Genres = []string{"scifi"}
		p2.Links = []model.AuthorLink{{Label: "site", URL: "https://two.example"}}
		mustPutProfile(t, db, p2)
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}

		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, err := fresh.Snapshot()
			if err != nil {
				t.Fatalf("%s: snapshot: %v", name, err)
			}
			if len(again.Users) != len(snap.Users) {
				t.Fatalf("%s: got %d users, want %d", name, len(again.Users), len(snap.Users))
			}
			for i := range snap.Users {
				if !reflect.DeepEqual(*again.Users[i], *snap.Users[i]) {
					t.Fatalf("%s: user %d:\n got %+v\nwant %+v", name, i, *again.Users[i], *snap.Users[i])
				}
			}
			if !reflect.DeepEqual(again.AuthorProfiles, snap.AuthorProfiles) {
				t.Fatalf("%s: profiles:\n got %+v\nwant %+v", name, again.AuthorProfiles, snap.AuthorProfiles)
			}
			if _, err := fresh.PutAuthorProfile(newProfile(u1.ID, "TWO PEN")); !errors.Is(err, ErrPenNameTaken) {
				t.Fatalf("%s: pen-name index not rebuilt: %v", name, err)
			}
			if _, err := fresh.GetUserByUsername("two"); err != nil {
				t.Fatalf("%s: lookup on restored db: %v", name, err)
			}
			if err := fresh.Release(); err != nil {
				t.Fatalf("%s: release: %v", name, err)
			}
		}
	}},
	{"author profile put and get round-trips every field", func(t *testing.T, db DbIf) {
		u := newAuthor(t, db, "writer")
		created := time.Date(2026, 3, 1, 8, 0, 0, 0, time.UTC)
		p := &AuthorProfileRecord{
			UserID:       u.ID,
			PenName:      "月下獨酌",
			Bio:          "bio\nwith lines",
			Genres:       []string{"wuxia", "fantasy"},
			Announcement: "on break",
			ContactEmail: "me@example.com",
			Links:        []model.AuthorLink{{Label: "Blog", URL: "https://example.com/blog"}},
			CreatedAt:    time.Date(1999, 1, 1, 0, 0, 0, 0, time.UTC), // ignored
			UpdatedAt:    created,
		}
		stored := mustPutProfile(t, db, p)
		want := *p
		want.CreatedAt = created
		if !reflect.DeepEqual(*stored, want) {
			t.Fatalf("returned record:\n got %+v\nwant %+v", *stored, want)
		}
		got, err := db.GetAuthorProfile(u.ID)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", *got, want)
		}

		// an update keeps CreatedAt and takes the new UpdatedAt
		later := created.Add(time.Hour)
		p2 := newProfile(u.ID, "New Name")
		p2.UpdatedAt = later
		mustPutProfile(t, db, p2)
		got, _ = db.GetAuthorProfile(u.ID)
		if !got.CreatedAt.Equal(created) || !got.UpdatedAt.Equal(later) || got.PenName != "New Name" || len(got.Genres) != 0 || len(got.Links) != 0 {
			t.Fatalf("upsert: got %+v", *got)
		}
	}},
	{"author profile not found", func(t *testing.T, db DbIf) {
		u := newAuthor(t, db, "writer")
		if _, err := db.GetAuthorProfile(u.ID); !errors.Is(err, ErrAuthorProfileNotFound) {
			t.Fatalf("existing user without profile: got %v", err)
		}
		if _, err := db.GetAuthorProfile("missing"); !errors.Is(err, ErrAuthorProfileNotFound) {
			t.Fatalf("unknown user: got %v", err)
		}
		if _, err := db.PutAuthorProfile(newProfile("missing", "Ghost")); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("put for unknown user: got %v, want ErrUserNotFound", err)
		}
		if _, err := db.GetAuthorProfile("missing"); !errors.Is(err, ErrAuthorProfileNotFound) {
			t.Fatalf("refused put was stored: %v", err)
		}
	}},
	{"pen names are unique case-insensitively; own pen name can be re-saved", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		mustPutProfile(t, db, newProfile(a.ID, "Moon Writer"))
		if _, err := db.PutAuthorProfile(newProfile(b.ID, "moon WRITER")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("other user, other casing: got %v, want ErrPenNameTaken", err)
		}
		if _, err := db.GetAuthorProfile(b.ID); !errors.Is(err, ErrAuthorProfileNotFound) {
			t.Fatalf("refused put was stored: %v", err)
		}
		mustPutProfile(t, db, newProfile(a.ID, "Moon Writer"))
		mustPutProfile(t, db, newProfile(a.ID, "MOON writer"))
		if got, _ := db.GetAuthorProfile(a.ID); got.PenName != "MOON writer" {
			t.Fatalf("casing change not stored: %+v", got)
		}
		if _, err := db.PutAuthorProfile(newProfile(b.ID, "Moon Writer")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("after casing change: got %v, want ErrPenNameTaken", err)
		}
	}},
	{"changing a pen name frees the old one", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		mustPutProfile(t, db, newProfile(a.ID, "Old Name"))
		mustPutProfile(t, db, newProfile(a.ID, "New Name"))
		mustPutProfile(t, db, newProfile(b.ID, "old name"))
		if _, err := db.PutAuthorProfile(newProfile(b.ID, "new name")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("new name: got %v, want ErrPenNameTaken", err)
		}
		// a cannot take back the name b now holds
		if _, err := db.PutAuthorProfile(newProfile(a.ID, "OLD NAME")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("taking back: got %v, want ErrPenNameTaken", err)
		}
		if got, _ := db.GetAuthorProfile(a.ID); got.PenName != "New Name" {
			t.Fatalf("refused change was stored: %+v", got)
		}
	}},
	{"concurrent saves of the same pen name: exactly one succeeds", func(t *testing.T, db DbIf) {
		var ids []string
		for i := range 8 {
			ids = append(ids, newAuthor(t, db, fmt.Sprintf("w%d", i)).ID)
		}
		var wg sync.WaitGroup
		errs := make([]error, len(ids))
		for i, id := range ids {
			wg.Go(func() {
				_, errs[i] = db.PutAuthorProfile(newProfile(id, "Same"))
			})
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrPenNameTaken):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d saves succeeded, want exactly 1 (errs: %v)", ok, errs)
		}
	}},
	{"snapshot includes author profiles ordered by user id", func(t *testing.T, db DbIf) {
		empty, err := db.Snapshot()
		if err != nil || empty.AuthorProfiles == nil || len(empty.AuthorProfiles) != 0 {
			t.Fatalf("empty snapshot: got %+v, %v (want non-nil empty profiles)", empty, err)
		}
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		pb := newProfile(b.ID, "B")
		pb.Genres = []string{"horror"}
		pb.Links = []model.AuthorLink{{Label: "x", URL: "http://x.example"}}
		// stored out of order
		sb := mustPutProfile(t, db, pb)
		sa := mustPutProfile(t, db, newProfile(a.ID, "A"))

		snap, err := db.Snapshot()
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		want := []*AuthorProfileRecord{sa, sb}
		if a.ID > b.ID {
			want = []*AuthorProfileRecord{sb, sa}
		}
		if !reflect.DeepEqual(snap.AuthorProfiles, want) {
			t.Fatalf("snapshot profiles:\n got %+v\nwant %+v", snap.AuthorProfiles, want)
		}
	}},
	{"restore replaces author profiles and the pen-name index", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		c := newAuthor(t, db, "c")
		mustPutProfile(t, db, newProfile(a.ID, "Freed"))
		mustPutProfile(t, db, newProfile(b.ID, "Kept"))
		snap, _ := db.Snapshot()

		// a's profile is dropped, b's changes, c gets one
		pb := newProfile(b.ID, "Kept Changed")
		pb.CreatedAt = pb.UpdatedAt
		pc := newProfile(c.ID, "Restored")
		pc.CreatedAt = pc.UpdatedAt
		if err := db.Restore(&Snapshot{Users: snap.Users, AuthorProfiles: []*AuthorProfileRecord{pb, pc}}); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if _, err := db.GetAuthorProfile(a.ID); !errors.Is(err, ErrAuthorProfileNotFound) {
			t.Fatalf("profile not in the snapshot still there: %v", err)
		}
		if got, err := db.GetAuthorProfile(b.ID); err != nil || !reflect.DeepEqual(got, pb) {
			t.Fatalf("restored profile: got %+v, %v", got, err)
		}
		// freed names are free, restored names are taken
		mustPutProfile(t, db, newProfile(a.ID, "freed"))
		mustPutProfile(t, db, newProfile(a.ID, "kept")) // b's old name is free too
		if _, err := db.PutAuthorProfile(newProfile(a.ID, "RESTORED")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("restored pen name: got %v, want ErrPenNameTaken", err)
		}

		// a snapshot without profiles (nil) removes them all
		if err := db.Restore(&Snapshot{Users: snap.Users}); err != nil {
			t.Fatalf("restore without profiles: %v", err)
		}
		after, _ := db.Snapshot()
		if len(after.AuthorProfiles) != 0 {
			t.Fatalf("profiles left: %+v", after.AuthorProfiles)
		}
		mustPutProfile(t, db, newProfile(b.ID, "Restored"))
	}},
	{"restore with bad author profiles fails and changes nothing", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		mustPutProfile(t, db, newProfile(a.ID, "Existing"))
		before, _ := db.Snapshot()

		cases := []struct {
			name     string
			profiles []*AuthorProfileRecord
			want     error
		}{
			{"duplicate pen name", []*AuthorProfileRecord{newProfile(a.ID, "Same"), newProfile(b.ID, "SAME")}, ErrPenNameTaken},
			{"orphan", []*AuthorProfileRecord{newProfile("ghost", "Ghost")}, ErrOrphanAuthorProfile},
			{"duplicate user", []*AuthorProfileRecord{newProfile(b.ID, "One"), newProfile(b.ID, "Two")}, ErrDuplicateAuthorProfile},
		}
		for _, tc := range cases {
			if err := db.Restore(&Snapshot{Users: before.Users, AuthorProfiles: tc.profiles}); !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, err, tc.want)
			}
		}

		after, _ := db.Snapshot()
		if !reflect.DeepEqual(after, before) {
			t.Fatalf("data changed:\nbefore %+v\n after %+v", before, after)
		}
		if _, err := db.PutAuthorProfile(newProfile(b.ID, "existing")); !errors.Is(err, ErrPenNameTaken) {
			t.Fatalf("pen-name index damaged: %v", err)
		}
		mustPutProfile(t, db, newProfile(b.ID, "Same"))
	}},
}

// ---- novels, characters, outlines ----

var novelSeq, charSeq int

var novelBase = time.Date(2026, 5, 1, 0, 0, 0, 0, time.UTC)

func newNovelRec(authorID, title string) *NovelRecord {
	novelSeq++
	at := novelBase.Add(time.Duration(novelSeq) * time.Minute)
	return &NovelRecord{
		ID:        fmt.Sprintf("novel-%03d", novelSeq),
		AuthorID:  authorID,
		Title:     title,
		Genres:    []string{},
		Tags:      []string{},
		Status:    model.NovelStatusDraft,
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func mustCreateNovel(t *testing.T, db DbIf, n *NovelRecord) *NovelRecord {
	t.Helper()
	if err := db.CreateNovel(n); err != nil {
		t.Fatalf("create novel %s: %v", n.Title, err)
	}
	return n
}

func newCharRec(novelID, name string) *CharacterRecord {
	charSeq++
	at := novelBase.Add(time.Duration(charSeq) * time.Second)
	return &CharacterRecord{
		ID:        fmt.Sprintf("char-%04d", charSeq),
		NovelID:   novelID,
		Name:      name,
		Aliases:   []string{},
		Role:      model.CharacterRoleSupporting,
		Color:     model.CharacterColorTeal,
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func mustCreateChar(t *testing.T, db DbIf, c *CharacterRecord) *CharacterRecord {
	t.Helper()
	if err := db.CreateCharacter(c); err != nil {
		t.Fatalf("create character %s: %v", c.Name, err)
	}
	return c
}

func mustGetNovel(t *testing.T, db DbIf, id string) *NovelRecord {
	t.Helper()
	n, err := db.GetNovel(id)
	if err != nil {
		t.Fatalf("get novel %s: %v", id, err)
	}
	return n
}

func mustGetOutline(t *testing.T, db DbIf, novelID string) *OutlineRecord {
	t.Helper()
	o, err := db.GetOutline(novelID)
	if err != nil {
		t.Fatalf("get outline %s: %v", novelID, err)
	}
	return o
}

func eventNode(id string, chars ...string) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: model.OutlineNodeEvent, X: 1.5, Y: -2, Title: id, CharacterIDs: append([]string{}, chars...)}
}

func charNode(id, charID string) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: model.OutlineNodeCharacter, CharacterID: charID}
}

func worldNode(id string) model.OutlineNode {
	return model.OutlineNode{ID: id, Kind: model.OutlineNodeWorld, Category: model.WorldCategoryLocation}
}

func edge(id, src, dst string, kind model.OutlineEdgeKind, charID string) model.OutlineEdge {
	return model.OutlineEdge{ID: id, Source: src, Target: dst, Kind: kind, CharacterID: charID}
}

// danglingRefs returns the character references of o that are not characters
// of its novel in db, plus edges to missing nodes.
func danglingRefs(t *testing.T, db DbIf, o *OutlineRecord) []string {
	t.Helper()
	chars, err := db.ListCharacters(o.NovelID)
	if err != nil {
		t.Fatalf("list characters: %v", err)
	}
	ids := map[string]bool{}
	for _, c := range chars {
		ids[c.ID] = true
	}
	var bad []string
	_ = outlineCharacterRefs(o, func(el, c string) error {
		if !ids[c] {
			bad = append(bad, el+"->"+c)
		}
		return nil
	})
	nodes := map[string]bool{}
	for _, n := range o.Nodes {
		nodes[n.ID] = true
	}
	for _, e := range o.Edges {
		if !nodes[e.Source] || !nodes[e.Target] {
			bad = append(bad, "edge "+e.ID)
		}
	}
	return bad
}

var novelContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"novel create and get round-trips every field", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "writer")
		n := newNovelRec(a.ID, "月下")
		n.Synopsis = "story"
		n.Genres = []string{"wuxia"}
		n.Tags = []string{"Tag", "標籤"}
		n.Status = model.NovelStatusSerializing
		n.CharacterCount = 42 // ignored
		mustCreateNovel(t, db, n)

		got := mustGetNovel(t, db, n.ID)
		want := *n
		want.CharacterCount = 0
		if !reflect.DeepEqual(*got, want) {
			t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", *got, want)
		}
		if _, err := db.GetNovel("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: got %v", err)
		}
		if err := db.CreateNovel(newNovelRec("ghost", "x")); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown author: got %v, want ErrUserNotFound", err)
		}
		dup := newNovelRec(a.ID, "dup")
		dup.ID = n.ID
		if err := db.CreateNovel(dup); err == nil {
			t.Fatal("duplicate novel id accepted")
		}
	}},
	{"list novels by author: own only, most recently updated first", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		if list, err := db.ListNovelsByAuthor(a.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty list: got %v, %v", list, err)
		}
		n1 := mustCreateNovel(t, db, newNovelRec(a.ID, "one"))
		n2 := mustCreateNovel(t, db, newNovelRec(a.ID, "two"))
		n3 := mustCreateNovel(t, db, newNovelRec(a.ID, "three"))
		mustCreateNovel(t, db, newNovelRec(b.ID, "other"))
		// a character added to n1 makes it the most recent
		c := newCharRec(n1.ID, "hero")
		c.CreatedAt = novelBase.Add(time.Hour)
		c.UpdatedAt = c.CreatedAt
		mustCreateChar(t, db, c)

		list, err := db.ListNovelsByAuthor(a.ID)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		var got []string
		for _, n := range list {
			got = append(got, fmt.Sprintf("%s:%d", n.Title, n.CharacterCount))
		}
		if fmt.Sprint(got) != "[one:1 three:0 two:0]" {
			t.Fatalf("order: got %v (ids %s %s %s)", got, n1.ID, n2.ID, n3.ID)
		}
	}},
	{"update novel: mutate, immutables, errors", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "old"))
		mustCreateChar(t, db, newCharRec(n.ID, "c"))
		later := novelBase.Add(48 * time.Hour)
		updated, err := db.UpdateNovel(n.ID, func(r *NovelRecord) error {
			r.Title, r.Tags, r.Status, r.UpdatedAt = "new", []string{"x"}, model.NovelStatusCompleted, later
			return nil
		})
		if err != nil || updated.Title != "new" || updated.CharacterCount != 1 || !updated.UpdatedAt.Equal(later) {
			t.Fatalf("update: %+v, %v", updated, err)
		}
		if got := mustGetNovel(t, db, n.ID); !reflect.DeepEqual(got, updated) {
			t.Fatalf("stored:\n got %+v\nwant %+v", got, updated)
		}
		sentinel := errors.New("nope")
		if _, err := db.UpdateNovel(n.ID, func(r *NovelRecord) error { r.Title = "x"; return sentinel }); !errors.Is(err, sentinel) {
			t.Fatalf("mutate error: got %v", err)
		}
		for name, mutate := range map[string]func(r *NovelRecord){
			"id":        func(r *NovelRecord) { r.ID = "other" },
			"author":    func(r *NovelRecord) { r.AuthorID = "other" },
			"createdAt": func(r *NovelRecord) { r.CreatedAt = later },
		} {
			if _, err := db.UpdateNovel(n.ID, func(r *NovelRecord) error { mutate(r); return nil }); !errors.Is(err, ErrImmutableField) {
				t.Fatalf("%s change: got %v, want ErrImmutableField", name, err)
			}
		}
		if got := mustGetNovel(t, db, n.ID); got.Title != "new" {
			t.Fatalf("refused update stored: %+v", got)
		}
		if _, err := db.UpdateNovel("missing", func(*NovelRecord) error { return nil }); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing: got %v", err)
		}
	}},
	{"delete novel removes its characters and outline only", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		gone := mustCreateNovel(t, db, newNovelRec(a.ID, "gone"))
		kept := mustCreateNovel(t, db, newNovelRec(a.ID, "kept"))
		gc := mustCreateChar(t, db, newCharRec(gone.ID, "g"))
		kc := mustCreateChar(t, db, newCharRec(kept.ID, "k"))
		if _, err := db.PutOutline(gone.ID, 0, []model.OutlineNode{charNode("n", gc.ID)}, nil, novelBase); err != nil {
			t.Fatalf("put: %v", err)
		}
		if _, err := db.PutOutline(kept.ID, 0, []model.OutlineNode{charNode("n", kc.ID)}, nil, novelBase); err != nil {
			t.Fatalf("put: %v", err)
		}

		if err := db.DeleteNovel(gone.ID); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := db.GetNovel(gone.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("novel still there: %v", err)
		}
		if _, err := db.ListCharacters(gone.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("characters: %v", err)
		}
		if _, err := db.GetOutline(gone.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("outline: %v", err)
		}
		snap, _ := db.Snapshot()
		if len(snap.Novels) != 1 || len(snap.Characters) != 1 || snap.Characters[0].ID != kc.ID ||
			len(snap.Outlines) != 1 || snap.Outlines[0].NovelID != kept.ID {
			t.Fatalf("left over: %+v %+v %+v", snap.Novels, snap.Characters, snap.Outlines)
		}
		if list, _ := db.ListNovelsByAuthor(a.ID); len(list) != 1 || list[0].ID != kept.ID {
			t.Fatalf("author index: %+v", list)
		}
		if err := db.DeleteNovel(gone.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("delete again: %v", err)
		}
	}},
	{"character create, list order, update, count and novel updatedAt", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		if list, err := db.ListCharacters(n.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty: %v, %v", list, err)
		}
		c1 := newCharRec(n.ID, "late")
		c2 := newCharRec(n.ID, "early")
		c2.CreatedAt = c1.CreatedAt.Add(-time.Minute)
		c2.UpdatedAt = c1.UpdatedAt.Add(time.Hour)
		c2.Aliases = []string{"x", "y"}
		c2.Notes = "notes"
		mustCreateChar(t, db, c1)
		mustCreateChar(t, db, c2)
		c3 := newCharRec(n.ID, "same time")
		c3.CreatedAt = c1.CreatedAt
		c3.ID = "char-0000" // sorts before c1 on a tie
		mustCreateChar(t, db, c3)

		list, err := db.ListCharacters(n.ID)
		if err != nil || !reflect.DeepEqual(list, []*CharacterRecord{c2, c3, c1}) {
			t.Fatalf("list:\n got %+v\n err %v", list, err)
		}
		got := mustGetNovel(t, db, n.ID)
		if got.CharacterCount != 3 || !got.UpdatedAt.Equal(c3.UpdatedAt) {
			t.Fatalf("novel after creates: %+v", got)
		}
		if o := mustGetNovel(t, db, other.ID); o.CharacterCount != 0 {
			t.Fatalf("other novel count: %+v", o)
		}

		later := novelBase.Add(72 * time.Hour)
		updated, err := db.UpdateCharacter(n.ID, c1.ID, func(c *CharacterRecord) error {
			c.Name, c.UpdatedAt = "renamed", later
			return nil
		})
		if err != nil || updated.Name != "renamed" {
			t.Fatalf("update: %+v, %v", updated, err)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(later) {
			t.Fatalf("novel updatedAt not bumped: %+v", got)
		}
		for name, mutate := range map[string]func(c *CharacterRecord){
			"id":        func(c *CharacterRecord) { c.ID = "x" },
			"novel":     func(c *CharacterRecord) { c.NovelID = other.ID },
			"createdAt": func(c *CharacterRecord) { c.CreatedAt = later },
		} {
			if _, err := db.UpdateCharacter(n.ID, c1.ID, func(c *CharacterRecord) error { mutate(c); return nil }); !errors.Is(err, ErrImmutableField) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		if _, err := db.UpdateCharacter(other.ID, c1.ID, func(*CharacterRecord) error { return nil }); !errors.Is(err, ErrCharacterNotFound) {
			t.Fatalf("via other novel: got %v", err)
		}
		if _, err := db.UpdateCharacter("missing", c1.ID, func(*CharacterRecord) error { return nil }); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: got %v", err)
		}
		if err := db.CreateCharacter(newCharRec("missing", "x")); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("create in missing novel: got %v", err)
		}
		if err := db.DeleteCharacter(other.ID, c1.ID, later); !errors.Is(err, ErrCharacterNotFound) {
			t.Fatalf("delete via other novel: got %v", err)
		}
		if err := db.DeleteCharacter(n.ID, c1.ID, later.Add(time.Hour)); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if got := mustGetNovel(t, db, n.ID); got.CharacterCount != 2 || !got.UpdatedAt.Equal(later.Add(time.Hour)) {
			t.Fatalf("novel after delete: %+v", got)
		}
		if err := db.DeleteCharacter(n.ID, c1.ID, later); !errors.Is(err, ErrCharacterNotFound) {
			t.Fatalf("delete again: %v", err)
		}
	}},
	{"at most MaxCharactersPerNovel characters, also under concurrency", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		snap, _ := db.Snapshot()
		n := newNovelRec(a.ID, "crowded")
		snap.Novels = []*NovelRecord{n}
		for range MaxCharactersPerNovel - 1 {
			snap.Characters = append(snap.Characters, newCharRec(n.ID, "c"))
		}
		if err := db.Restore(snap); err != nil {
			t.Fatalf("seed: %v", err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 8)
		extra := make([]*CharacterRecord, len(errs))
		for i := range extra {
			extra[i] = newCharRec(n.ID, "extra") // not in the goroutines: newCharRec is not thread-safe
		}
		for i := range errs {
			wg.Go(func() { errs[i] = db.CreateCharacter(extra[i]) })
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrTooManyCharacters):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d creates succeeded, want 1", ok)
		}
		if got := mustGetNovel(t, db, n.ID); got.CharacterCount != MaxCharactersPerNovel {
			t.Fatalf("count %d", got.CharacterCount)
		}
		if err := db.CreateCharacter(newCharRec(n.ID, "one more")); !errors.Is(err, ErrTooManyCharacters) {
			t.Fatalf("over the limit: got %v", err)
		}
	}},
	{"delete character cascades into the outline", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		c1 := mustCreateChar(t, db, newCharRec(n.ID, "one"))
		c2 := mustCreateChar(t, db, newCharRec(n.ID, "two"))
		c3 := mustCreateChar(t, db, newCharRec(n.ID, "unused"))
		nodes := []model.OutlineNode{
			charNode("n1", c1.ID), charNode("n1b", c1.ID), charNode("n2", c2.ID),
			eventNode("e1", c1.ID, c2.ID), eventNode("e2", c1.ID), worldNode("w"),
		}
		edges := []model.OutlineEdge{
			edge("x1", "n1", "e1", model.OutlineEdgeRelation, ""),     // touches c1's node
			edge("x2", "e1", "n1b", model.OutlineEdgeTimeline, ""),    // touches c1's node
			edge("x3", "e1", "w", model.OutlineEdgeTimeline, ""),      // kept
			edge("x4", "w", "n2", model.OutlineEdgeCharacter, c1.ID),  // c1's line
			edge("x5", "e1", "e2", model.OutlineEdgeCharacter, c2.ID), // kept
			edge("x6", "n2", "e2", model.OutlineEdgeBranch, ""),       // kept
		}
		saved := novelBase.Add(time.Hour)
		if _, err := db.PutOutline(n.ID, 0, nodes, edges, saved); err != nil {
			t.Fatalf("put: %v", err)
		}

		now := novelBase.Add(2 * time.Hour)
		if err := db.DeleteCharacter(n.ID, c1.ID, now); err != nil {
			t.Fatalf("delete: %v", err)
		}
		o := mustGetOutline(t, db, n.ID)
		wantNodes := []model.OutlineNode{charNode("n2", c2.ID), eventNode("e1", c2.ID), eventNode("e2"), worldNode("w")}
		wantEdges := []model.OutlineEdge{edges[2], edges[4], edges[5]}
		if o.Version != 2 || !o.UpdatedAt.Equal(now) || !reflect.DeepEqual(o.Nodes, wantNodes) || !reflect.DeepEqual(o.Edges, wantEdges) {
			t.Fatalf("outline after delete:\n got %+v\nwant nodes %+v\nwant edges %+v", o, wantNodes, wantEdges)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(now) {
			t.Fatalf("novel updatedAt: %+v", got)
		}

		// a character the outline does not reference: no version bump
		later := now.Add(time.Hour)
		if err := db.DeleteCharacter(n.ID, c3.ID, later); err != nil {
			t.Fatalf("delete unused: %v", err)
		}
		if o2 := mustGetOutline(t, db, n.ID); o2.Version != 2 || !o2.UpdatedAt.Equal(now) {
			t.Fatalf("outline changed by an unrelated delete: %+v", o2)
		}
		if got := mustGetNovel(t, db, n.ID); !got.UpdatedAt.Equal(later) {
			t.Fatalf("novel updatedAt: %+v", got)
		}

		// without a saved outline nothing is created
		n2 := mustCreateNovel(t, db, newNovelRec(a.ID, "no outline"))
		c := mustCreateChar(t, db, newCharRec(n2.ID, "c"))
		if err := db.DeleteCharacter(n2.ID, c.ID, later); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if o3 := mustGetOutline(t, db, n2.ID); o3.Version != 0 {
			t.Fatalf("outline created: %+v", o3)
		}
	}},
	{"outline: empty, round trip, version conflict, unknown character", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		c := mustCreateChar(t, db, newCharRec(n.ID, "c"))
		foreign := mustCreateChar(t, db, newCharRec(other.ID, "f"))

		empty := mustGetOutline(t, db, n.ID)
		if empty.NovelID != n.ID || empty.Version != 0 || empty.Nodes == nil || len(empty.Nodes) != 0 ||
			empty.Edges == nil || len(empty.Edges) != 0 || !empty.UpdatedAt.IsZero() {
			t.Fatalf("empty outline: %+v", empty)
		}
		if _, err := db.GetOutline("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing: %v", err)
		}
		if _, err := db.PutOutline("missing", 0, nil, nil, novelBase); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("put missing: %v", err)
		}

		nodes := []model.OutlineNode{eventNode("e", c.ID), charNode("cn", c.ID), worldNode("w"),
			{ID: "note", Kind: model.OutlineNodeNote, X: 10, Y: 20, Summary: "text"}}
		edges := []model.OutlineEdge{edge("l", "e", "cn", model.OutlineEdgeCharacter, c.ID), edge("t", "e", "w", model.OutlineEdgeTimeline, "")}
		now := novelBase.Add(time.Hour)
		stored, err := db.PutOutline(n.ID, 0, nodes, edges, now)
		if err != nil || stored.Version != 1 || !stored.UpdatedAt.Equal(now) {
			t.Fatalf("put: %+v, %v", stored, err)
		}
		got := mustGetOutline(t, db, n.ID)
		if !reflect.DeepEqual(got, stored) || !reflect.DeepEqual(got.Nodes, nodes) || !reflect.DeepEqual(got.Edges, edges) {
			t.Fatalf("round trip:\n got %+v\nwant %+v", got, stored)
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(now) {
			t.Fatalf("novel updatedAt: %+v", nv)
		}

		if _, err := db.PutOutline(n.ID, 0, nil, nil, now.Add(time.Hour)); !errors.Is(err, ErrOutlineConflict) {
			t.Fatalf("stale version: got %v", err)
		}
		if _, err := db.PutOutline(n.ID, 5, nil, nil, now.Add(time.Hour)); !errors.Is(err, ErrOutlineConflict) {
			t.Fatalf("future version: got %v", err)
		}
		cases := []struct {
			nodes   []model.OutlineNode
			edges   []model.OutlineEdge
			element string
		}{
			{[]model.OutlineNode{charNode("cn", "ghost")}, nil, "cn"},
			{[]model.OutlineNode{eventNode("e", c.ID, foreign.ID)}, nil, "e"},
			{[]model.OutlineNode{eventNode("a"), eventNode("b")}, []model.OutlineEdge{edge("l", "a", "b", model.OutlineEdgeCharacter, foreign.ID)}, "l"},
		}
		for _, tc := range cases {
			_, err := db.PutOutline(n.ID, 1, tc.nodes, tc.edges, now.Add(time.Hour))
			var unknown *UnknownCharacterError
			if !errors.Is(err, ErrUnknownCharacter) || !errors.As(err, &unknown) || unknown.ElementID != tc.element {
				t.Fatalf("%s: got %v", tc.element, err)
			}
		}
		if after := mustGetOutline(t, db, n.ID); !reflect.DeepEqual(after, stored) {
			t.Fatalf("refused puts changed the outline: %+v", after)
		}

		// version 1 -> 2, and an empty graph is fine
		if s2, err := db.PutOutline(n.ID, 1, nil, nil, now.Add(2*time.Hour)); err != nil || s2.Version != 2 || len(s2.Nodes) != 0 || s2.Nodes == nil {
			t.Fatalf("second put: %+v, %v", s2, err)
		}
	}},
	{"concurrent PutOutline of one version: exactly one succeeds", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Go(func() {
				_, errs[i] = db.PutOutline(n.ID, 0, []model.OutlineNode{eventNode(fmt.Sprintf("e%d", i))}, nil, novelBase)
			})
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrOutlineConflict):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d puts succeeded, want 1", ok)
		}
		if o := mustGetOutline(t, db, n.ID); o.Version != 1 || len(o.Nodes) != 1 {
			t.Fatalf("outline: %+v", o)
		}
	}},
	{"concurrent DeleteCharacter and PutOutline never leave a dangling reference", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		keep := mustCreateChar(t, db, newCharRec(n.ID, "keep"))
		for i := range 25 {
			c := mustCreateChar(t, db, newCharRec(n.ID, fmt.Sprintf("victim%d", i)))
			version := mustGetOutline(t, db, n.ID).Version
			nodes := []model.OutlineNode{charNode("cn", c.ID), charNode("kn", keep.ID), eventNode("e", keep.ID, c.ID)}
			edges := []model.OutlineEdge{
				edge("l", "kn", "e", model.OutlineEdgeCharacter, c.ID),
				edge("r", "cn", "kn", model.OutlineEdgeRelation, ""),
			}
			var wg sync.WaitGroup
			var delErr, putErr error
			wg.Go(func() { delErr = db.DeleteCharacter(n.ID, c.ID, novelBase) })
			wg.Go(func() { _, putErr = db.PutOutline(n.ID, version, nodes, edges, novelBase) })
			wg.Wait()
			if delErr != nil {
				t.Fatalf("delete: %v", delErr)
			}
			if putErr != nil && !errors.Is(putErr, ErrUnknownCharacter) {
				t.Fatalf("put: %v", putErr)
			}
			o := mustGetOutline(t, db, n.ID)
			if bad := danglingRefs(t, db, o); len(bad) != 0 {
				t.Fatalf("round %d: dangling references %v in %+v", i, bad, o)
			}
		}
	}},
	{"snapshot includes novels, characters and outlines", func(t *testing.T, db DbIf) {
		empty, err := db.Snapshot()
		if err != nil || empty.Novels == nil || empty.Characters == nil || empty.Outlines == nil {
			t.Fatalf("empty snapshot: %+v, %v", empty, err)
		}
		a := newAuthor(t, db, "a")
		n2 := newNovelRec(a.ID, "second")
		n1 := newNovelRec(a.ID, "first")
		n1.ID, n2.ID = "novel-a", "novel-b"
		mustCreateNovel(t, db, n2)
		mustCreateNovel(t, db, n1)
		cb := mustCreateChar(t, db, newCharRec(n2.ID, "b"))
		ca := mustCreateChar(t, db, newCharRec(n1.ID, "a"))
		if _, err := db.PutOutline(n2.ID, 0, []model.OutlineNode{charNode("x", cb.ID)}, nil, novelBase); err != nil {
			t.Fatal(err)
		}
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		if len(snap.Novels) != 2 || snap.Novels[0].ID != "novel-a" || snap.Novels[1].ID != "novel-b" || snap.Novels[0].CharacterCount != 0 {
			t.Fatalf("novels: %+v", snap.Novels)
		}
		if !reflect.DeepEqual(snap.Characters, []*CharacterRecord{ca, cb}) {
			t.Fatalf("characters: %+v", snap.Characters)
		}
		if len(snap.Outlines) != 1 || snap.Outlines[0].NovelID != n2.ID || snap.Outlines[0].Version != 1 {
			t.Fatalf("outlines: %+v", snap.Outlines)
		}
	}},
	{"restore replaces novel data and its indexes", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		b := newAuthor(t, db, "b")
		old := mustCreateNovel(t, db, newNovelRec(a.ID, "old"))
		mustCreateChar(t, db, newCharRec(old.ID, "old char"))
		users, _ := db.Snapshot()

		n := newNovelRec(b.ID, "restored")
		c := newCharRec(n.ID, "c")
		o := &OutlineRecord{NovelID: n.ID, Version: 7, UpdatedAt: novelBase,
			Nodes: []model.OutlineNode{charNode("cn", c.ID), eventNode("e", c.ID)},
			Edges: []model.OutlineEdge{edge("l", "cn", "e", model.OutlineEdgeCharacter, c.ID)}}
		if err := db.Restore(&Snapshot{Users: users.Users, Novels: []*NovelRecord{n}, Characters: []*CharacterRecord{c}, Outlines: []*OutlineRecord{o}}); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if _, err := db.GetNovel(old.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("old novel: %v", err)
		}
		if list, _ := db.ListNovelsByAuthor(a.ID); len(list) != 0 {
			t.Fatalf("old index entry: %+v", list)
		}
		list, _ := db.ListNovelsByAuthor(b.ID)
		if len(list) != 1 || list[0].ID != n.ID || list[0].CharacterCount != 1 {
			t.Fatalf("restored index: %+v", list)
		}
		if got := mustGetOutline(t, db, n.ID); !reflect.DeepEqual(got, o) {
			t.Fatalf("outline:\n got %+v\nwant %+v", got, o)
		}
		if _, err := db.PutOutline(n.ID, 7, nil, nil, novelBase); err != nil {
			t.Fatalf("put on restored version: %v", err)
		}
		// round trip into a fresh db
		snap, _ := db.Snapshot()
		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, _ := fresh.Snapshot()
			if !reflect.DeepEqual(again.Novels, snap.Novels) || !reflect.DeepEqual(again.Characters, snap.Characters) ||
				!reflect.DeepEqual(again.Outlines, snap.Outlines) {
				t.Fatalf("%s: round trip mismatch:\n got %+v\nwant %+v", name, again, snap)
			}
			_ = fresh.Release()
		}
		// nil slices mean none
		if err := db.Restore(&Snapshot{Users: users.Users}); err != nil {
			t.Fatalf("restore without novels: %v", err)
		}
		if after, _ := db.Snapshot(); len(after.Novels)+len(after.Characters)+len(after.Outlines) != 0 {
			t.Fatalf("left over: %+v", after)
		}
	}},
	{"restore with bad novel data fails and changes nothing", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		c := mustCreateChar(t, db, newCharRec(n.ID, "c"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		oc := mustCreateChar(t, db, newCharRec(other.ID, "oc"))
		if _, err := db.PutOutline(n.ID, 0, []model.OutlineNode{charNode("cn", c.ID)}, nil, novelBase); err != nil {
			t.Fatal(err)
		}
		before, _ := db.Snapshot()

		outline := func(nodes []model.OutlineNode, edges []model.OutlineEdge) []*OutlineRecord {
			return []*OutlineRecord{{NovelID: n.ID, Version: 1, Nodes: nodes, Edges: edges, UpdatedAt: novelBase}}
		}
		dupChar := *c
		ghostNovel := *n
		ghostNovel.AuthorID = "ghost"
		cases := []struct {
			name     string
			novels   []*NovelRecord
			chars    []*CharacterRecord
			outlines []*OutlineRecord
			want     error
		}{
			{"novel of a missing user", []*NovelRecord{&ghostNovel}, nil, nil, ErrOrphanNovel},
			{"duplicate novel", []*NovelRecord{n, n}, nil, nil, ErrDuplicateNovel},
			{"character of a missing novel", []*NovelRecord{n}, []*CharacterRecord{oc}, nil, ErrOrphanCharacter},
			{"duplicate character", []*NovelRecord{n}, []*CharacterRecord{c, &dupChar}, nil, ErrDuplicateCharacter},
			{"outline of a missing novel", []*NovelRecord{other}, []*CharacterRecord{oc}, outline(nil, nil), ErrOrphanOutline},
			{"duplicate outline", []*NovelRecord{n}, nil, append(outline(nil, nil), outline(nil, nil)...), ErrDuplicateOutline},
			{"dangling character node", []*NovelRecord{n, other}, []*CharacterRecord{c, oc}, outline([]model.OutlineNode{charNode("cn", oc.ID)}, nil), ErrInvalidOutlineRef},
			{"dangling event character", []*NovelRecord{n}, nil, outline([]model.OutlineNode{eventNode("e", c.ID)}, nil), ErrInvalidOutlineRef},
			{"dangling edge character", []*NovelRecord{n}, nil, outline([]model.OutlineNode{eventNode("a"), eventNode("b")},
				[]model.OutlineEdge{edge("l", "a", "b", model.OutlineEdgeCharacter, c.ID)}), ErrInvalidOutlineRef},
			{"edge to a missing node", []*NovelRecord{n}, nil, outline([]model.OutlineNode{eventNode("a")},
				[]model.OutlineEdge{edge("l", "a", "zzz", model.OutlineEdgeTimeline, "")}), ErrInvalidOutlineRef},
			{"duplicate node id", []*NovelRecord{n}, nil, outline([]model.OutlineNode{eventNode("a"), eventNode("a")}, nil), ErrInvalidOutlineRef},
		}
		for _, tc := range cases {
			err := db.Restore(&Snapshot{Users: before.Users, Novels: tc.novels, Characters: tc.chars, Outlines: tc.outlines})
			if !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, err, tc.want)
			}
		}
		if after, _ := db.Snapshot(); !reflect.DeepEqual(after, before) {
			t.Fatalf("data changed:\nbefore %+v\n after %+v", before, after)
		}
	}},
}

// ---- notes ----

var noteSeq int

func newNoteRec(novelID, title string) *NoteRecord {
	noteSeq++
	at := novelBase.Add(time.Duration(noteSeq) * time.Second)
	return &NoteRecord{
		ID:        fmt.Sprintf("note-%04d", noteSeq),
		NovelID:   novelID,
		Title:     title,
		Content:   "  # " + title + "\n\nbody  \n",
		Version:   1,
		CreatedAt: at,
		UpdatedAt: at,
	}
}

func mustCreateNote(t *testing.T, db DbIf, n *NoteRecord) *NoteRecord {
	t.Helper()
	if err := db.CreateNote(n); err != nil {
		t.Fatalf("create note %s: %v", n.Title, err)
	}
	return n
}

func noteIDs(notes []*NoteRecord) []string {
	ids := make([]string, len(notes))
	for i, n := range notes {
		ids[i] = n.ID
	}
	return ids
}

var noteContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"note create, get, list order and novel updatedAt", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		if list, err := db.ListNotes(n.ID); err != nil || list == nil || len(list) != 0 {
			t.Fatalf("empty: %v, %v", list, err)
		}
		old := newNoteRec(n.ID, "old")
		mid := newNoteRec(n.ID, "mid")
		pinnedOld := newNoteRec(n.ID, "pinned old")
		pinnedOld.Pinned = true
		recent := newNoteRec(n.ID, "recent")
		tie := newNoteRec(n.ID, "tie")
		tie.UpdatedAt = recent.UpdatedAt
		tie.ID = "note-0000" // sorts before recent on a tie
		for _, note := range []*NoteRecord{mid, recent, old, pinnedOld, tie} {
			mustCreateNote(t, db, note)
		}
		// old is touched last but created first: updatedAt decides, not createdAt
		old.UpdatedAt = novelBase.Add(time.Hour)
		if _, err := db.UpdateNote(n.ID, old.ID, 1, func(r *NoteRecord) error { r.UpdatedAt = old.UpdatedAt; return nil }); err != nil {
			t.Fatalf("touch: %v", err)
		}
		mustCreateNote(t, db, newNoteRec(other.ID, "elsewhere"))

		list, err := db.ListNotes(n.ID)
		if err != nil {
			t.Fatalf("list: %v", err)
		}
		want := []string{pinnedOld.ID, old.ID, tie.ID, recent.ID, mid.ID}
		if got := noteIDs(list); !reflect.DeepEqual(got, want) {
			t.Fatalf("order: got %v, want %v", got, want)
		}

		got, err := db.GetNote(n.ID, mid.ID)
		if err != nil || !reflect.DeepEqual(got, mid) {
			t.Fatalf("get:\n got %+v\nwant %+v (%v)", got, mid, err)
		}
		if _, err := db.GetNote(other.ID, mid.ID); !errors.Is(err, ErrNoteNotFound) {
			t.Fatalf("via other novel: %v", err)
		}
		if _, err := db.GetNote("missing", mid.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		if _, err := db.ListNotes("missing"); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("list missing novel: %v", err)
		}
		if err := db.CreateNote(newNoteRec("missing", "x")); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("create in missing novel: %v", err)
		}
		dup := newNoteRec(n.ID, "dup")
		dup.ID = mid.ID
		if err := db.CreateNote(dup); err == nil {
			t.Fatal("duplicate note id accepted")
		}

		// create bumps the novel's updatedAt
		bump := newNoteRec(n.ID, "bump")
		bump.CreatedAt = novelBase.Add(2 * time.Hour)
		bump.UpdatedAt = bump.CreatedAt
		mustCreateNote(t, db, bump)
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(bump.UpdatedAt) {
			t.Fatalf("novel updatedAt after create: %+v", nv)
		}
	}},
	{"note update: version, conflict, immutables, novel updatedAt", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		other := mustCreateNovel(t, db, newNovelRec(a.ID, "other"))
		note := mustCreateNote(t, db, newNoteRec(n.ID, "t"))

		later := novelBase.Add(24 * time.Hour)
		updated, err := db.UpdateNote(n.ID, note.ID, 1, func(r *NoteRecord) error {
			r.Title, r.Content, r.Pinned, r.UpdatedAt = "new", "\n  new body\n", true, later
			r.Version = 99 // overwritten
			return nil
		})
		if err != nil || updated.Version != 2 || updated.Title != "new" || updated.Content != "\n  new body\n" ||
			!updated.Pinned || !updated.UpdatedAt.Equal(later) || !updated.CreatedAt.Equal(note.CreatedAt) {
			t.Fatalf("update: %+v, %v", updated, err)
		}
		if got, _ := db.GetNote(n.ID, note.ID); !reflect.DeepEqual(got, updated) {
			t.Fatalf("stored:\n got %+v\nwant %+v", got, updated)
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(later) {
			t.Fatalf("novel updatedAt: %+v", nv)
		}

		called := false
		for _, v := range []int{1, 3, 0} {
			if _, err := db.UpdateNote(n.ID, note.ID, v, func(r *NoteRecord) error { called = true; r.Title = "x"; return nil }); !errors.Is(err, ErrNoteConflict) {
				t.Fatalf("version %d: got %v, want ErrNoteConflict", v, err)
			}
		}
		if called {
			t.Fatal("mutate called on a conflict")
		}
		sentinel := errors.New("nope")
		if _, err := db.UpdateNote(n.ID, note.ID, 2, func(r *NoteRecord) error { r.Title = "x"; return sentinel }); !errors.Is(err, sentinel) {
			t.Fatalf("mutate error: got %v", err)
		}
		for name, mutate := range map[string]func(r *NoteRecord){
			"id":        func(r *NoteRecord) { r.ID = "x" },
			"novel":     func(r *NoteRecord) { r.NovelID = other.ID },
			"createdAt": func(r *NoteRecord) { r.CreatedAt = later },
		} {
			if _, err := db.UpdateNote(n.ID, note.ID, 2, func(r *NoteRecord) error { mutate(r); return nil }); !errors.Is(err, ErrImmutableField) {
				t.Fatalf("%s: got %v", name, err)
			}
		}
		if got, _ := db.GetNote(n.ID, note.ID); !reflect.DeepEqual(got, updated) {
			t.Fatalf("refused updates changed the note: %+v", got)
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(later) {
			t.Fatalf("refused updates bumped the novel: %+v", nv)
		}
		if _, err := db.UpdateNote(other.ID, note.ID, 2, func(*NoteRecord) error { return nil }); !errors.Is(err, ErrNoteNotFound) {
			t.Fatalf("via other novel: %v", err)
		}
		if _, err := db.UpdateNote("missing", note.ID, 2, func(*NoteRecord) error { return nil }); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
	}},
	{"concurrent UpdateNote of one version: exactly one succeeds", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		note := mustCreateNote(t, db, newNoteRec(n.ID, "t"))
		var wg sync.WaitGroup
		errs := make([]error, 8)
		for i := range errs {
			wg.Go(func() {
				_, errs[i] = db.UpdateNote(n.ID, note.ID, 1, func(r *NoteRecord) error {
					r.Content = fmt.Sprintf("writer %d", i)
					return nil
				})
			})
		}
		wg.Wait()
		winner := -1
		for i, err := range errs {
			switch {
			case err == nil:
				if winner >= 0 {
					t.Fatalf("writers %d and %d both succeeded", winner, i)
				}
				winner = i
			case !errors.Is(err, ErrNoteConflict):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if winner < 0 {
			t.Fatal("no update succeeded")
		}
		got, _ := db.GetNote(n.ID, note.ID)
		if got.Version != 2 || got.Content != fmt.Sprintf("writer %d", winner) {
			t.Fatalf("note: %+v (winner %d)", got, winner)
		}
	}},
	{"at most MaxNotesPerNovel notes, also under concurrency", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		snap, _ := db.Snapshot()
		n := newNovelRec(a.ID, "crowded")
		other := newNovelRec(a.ID, "other")
		snap.Novels = []*NovelRecord{n, other}
		for range MaxNotesPerNovel - 1 {
			snap.Notes = append(snap.Notes, newNoteRec(n.ID, "seed"))
		}
		if err := db.Restore(snap); err != nil {
			t.Fatalf("seed: %v", err)
		}
		var wg sync.WaitGroup
		errs := make([]error, 8)
		extra := make([]*NoteRecord, len(errs))
		for i := range extra {
			extra[i] = newNoteRec(n.ID, "extra") // not in the goroutines: newNoteRec is not thread-safe
		}
		for i := range errs {
			wg.Go(func() { errs[i] = db.CreateNote(extra[i]) })
		}
		wg.Wait()
		ok := 0
		for _, err := range errs {
			switch {
			case err == nil:
				ok++
			case !errors.Is(err, ErrTooManyNotes):
				t.Fatalf("unexpected error: %v", err)
			}
		}
		if ok != 1 {
			t.Fatalf("%d creates succeeded, want 1", ok)
		}
		if list, _ := db.ListNotes(n.ID); len(list) != MaxNotesPerNovel {
			t.Fatalf("count %d", len(list))
		}
		if err := db.CreateNote(newNoteRec(n.ID, "one more")); !errors.Is(err, ErrTooManyNotes) {
			t.Fatalf("over the limit: got %v", err)
		}
		// the limit is per novel
		mustCreateNote(t, db, newNoteRec(other.ID, "fine"))
	}},
	{"delete note, novel updatedAt, and DeleteNovel cascades notes", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		kept := mustCreateNovel(t, db, newNovelRec(a.ID, "kept"))
		gone := mustCreateNote(t, db, newNoteRec(n.ID, "gone"))
		stay := mustCreateNote(t, db, newNoteRec(n.ID, "stay"))
		keptNote := mustCreateNote(t, db, newNoteRec(kept.ID, "kept"))

		now := novelBase.Add(5 * time.Hour)
		if err := db.DeleteNote(kept.ID, gone.ID, now); !errors.Is(err, ErrNoteNotFound) {
			t.Fatalf("via other novel: %v", err)
		}
		if err := db.DeleteNote("missing", gone.ID, now); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("missing novel: %v", err)
		}
		if err := db.DeleteNote(n.ID, gone.ID, now); err != nil {
			t.Fatalf("delete: %v", err)
		}
		if _, err := db.GetNote(n.ID, gone.ID); !errors.Is(err, ErrNoteNotFound) {
			t.Fatalf("still there: %v", err)
		}
		if list, _ := db.ListNotes(n.ID); !reflect.DeepEqual(noteIDs(list), []string{stay.ID}) {
			t.Fatalf("left: %v", noteIDs(list))
		}
		if nv := mustGetNovel(t, db, n.ID); !nv.UpdatedAt.Equal(now) {
			t.Fatalf("novel updatedAt: %+v", nv)
		}
		if err := db.DeleteNote(n.ID, gone.ID, now); !errors.Is(err, ErrNoteNotFound) {
			t.Fatalf("delete again: %v", err)
		}

		if err := db.DeleteNovel(n.ID); err != nil {
			t.Fatalf("delete novel: %v", err)
		}
		if _, err := db.ListNotes(n.ID); !errors.Is(err, ErrNovelNotFound) {
			t.Fatalf("notes of a deleted novel: %v", err)
		}
		snap, _ := db.Snapshot()
		if len(snap.Notes) != 1 || snap.Notes[0].ID != keptNote.ID {
			t.Fatalf("left over: %+v", snap.Notes)
		}
		// a novel re-created with the same id starts without notes
		again := newNovelRec(a.ID, "again")
		again.ID = n.ID
		mustCreateNovel(t, db, again)
		if list, _ := db.ListNotes(n.ID); len(list) != 0 {
			t.Fatalf("notes came back: %+v", list)
		}
	}},
	{"snapshot includes notes; restore replaces them", func(t *testing.T, db DbIf) {
		empty, err := db.Snapshot()
		if err != nil || empty.Notes == nil {
			t.Fatalf("empty snapshot: %+v, %v", empty, err)
		}
		a := newAuthor(t, db, "a")
		nb := newNovelRec(a.ID, "b")
		na := newNovelRec(a.ID, "a")
		na.ID, nb.ID = "novel-a", "novel-b"
		mustCreateNovel(t, db, nb)
		mustCreateNovel(t, db, na)
		b2 := mustCreateNote(t, db, newNoteRec(nb.ID, "b2"))
		b1 := newNoteRec(nb.ID, "b1")
		b1.CreatedAt = b2.CreatedAt.Add(-time.Hour) // created earlier, stored later
		mustCreateNote(t, db, b1)
		a1 := mustCreateNote(t, db, newNoteRec(na.ID, "a1"))
		a1.Pinned = true
		if _, err := db.UpdateNote(na.ID, a1.ID, 1, func(r *NoteRecord) error { r.Pinned = true; return nil }); err != nil {
			t.Fatal(err)
		}
		a1.Version = 2
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatalf("snapshot: %v", err)
		}
		if !reflect.DeepEqual(snap.Notes, []*NoteRecord{a1, b1, b2}) {
			t.Fatalf("notes: %+v", snap.Notes)
		}

		// restore into a fresh db round-trips
		for name, open := range dbFactories {
			fresh := open(t)
			if err := fresh.Restore(snap); err != nil {
				t.Fatalf("%s: restore: %v", name, err)
			}
			again, _ := fresh.Snapshot()
			if !reflect.DeepEqual(again.Notes, snap.Notes) {
				t.Fatalf("%s: round trip:\n got %+v\nwant %+v", name, again.Notes, snap.Notes)
			}
			// the restored version continues
			if _, err := fresh.UpdateNote(na.ID, a1.ID, 2, func(*NoteRecord) error { return nil }); err != nil {
				t.Fatalf("%s: update restored note: %v", name, err)
			}
			_ = fresh.Release()
		}

		// restore replaces: notes not in the snapshot are gone
		replacement := newNoteRec(na.ID, "replacement")
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels, Notes: []*NoteRecord{replacement}}); err != nil {
			t.Fatalf("restore: %v", err)
		}
		if list, _ := db.ListNotes(na.ID); !reflect.DeepEqual(list, []*NoteRecord{replacement}) {
			t.Fatalf("novel a notes: %+v", list)
		}
		if list, _ := db.ListNotes(nb.ID); len(list) != 0 {
			t.Fatalf("novel b notes: %+v", list)
		}
		// nil means none
		if err := db.Restore(&Snapshot{Users: snap.Users, Novels: snap.Novels}); err != nil {
			t.Fatalf("restore without notes: %v", err)
		}
		if after, _ := db.Snapshot(); len(after.Notes) != 0 {
			t.Fatalf("left over: %+v", after.Notes)
		}
	}},
	{"restore with bad notes fails and changes nothing", func(t *testing.T, db DbIf) {
		a := newAuthor(t, db, "a")
		n := mustCreateNovel(t, db, newNovelRec(a.ID, "n"))
		note := mustCreateNote(t, db, newNoteRec(n.ID, "t"))
		before, _ := db.Snapshot()

		orphan := newNoteRec("ghost", "orphan")
		dup := *note
		cases := []struct {
			name  string
			notes []*NoteRecord
			want  error
		}{
			{"note of a missing novel", []*NoteRecord{note, orphan}, ErrOrphanNote},
			{"duplicate note", []*NoteRecord{note, &dup}, ErrDuplicateNote},
		}
		for _, tc := range cases {
			err := db.Restore(&Snapshot{Users: before.Users, Novels: before.Novels, Notes: tc.notes})
			if !errors.Is(err, tc.want) {
				t.Fatalf("%s: got %v, want %v", tc.name, err, tc.want)
			}
		}
		if err := db.Restore(&Snapshot{Users: before.Users, Novels: before.Novels, Notes: []*NoteRecord{nil}}); err == nil {
			t.Fatal("nil note accepted")
		}
		if after, _ := db.Snapshot(); !reflect.DeepEqual(after, before) {
			t.Fatalf("data changed:\nbefore %+v\n after %+v", before, after)
		}
	}},
}

// ---- streaming snapshots and restores (backups of many covers) ----

// coverFixture creates an author with three novels, covers on the first two.
func coverFixture(t *testing.T, db DbIf) (withCover []*NovelRecord, without *NovelRecord) {
	t.Helper()
	a := newAuthor(t, db, "coverowner")
	for i, title := range []string{"n1", "n2"} {
		n := mustCreateNovel(t, db, newNovelRec(a.ID, title))
		data := []byte(fmt.Sprintf("image-%d-%s", i, n.ID))
		if err := db.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/png", Data: data, UpdatedAt: novelBase}); err != nil {
			t.Fatal(err)
		}
		withCover = append(withCover, n)
	}
	return withCover, mustCreateNovel(t, db, newNovelRec(a.ID, "n3"))
}

var errStop = errors.New("stop")

var streamContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"view snapshot reads cover images one at a time", func(t *testing.T, db DbIf) {
		covered, plain := coverFixture(t, db)
		full, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		done := make(chan error, 1)
		if full.CoverData != nil {
			t.Fatal("Snapshot set CoverData")
		}
		err = db.ViewSnapshot(func(s *Snapshot) error {
			if s.CoverData == nil || len(s.Covers) != 2 {
				t.Fatalf("view snapshot: %+v", s.Covers)
			}
			for i, c := range s.Covers {
				if c.Data != nil {
					t.Fatalf("cover %s carries its data", c.NovelID)
				}
				data, err := s.CoverData(c.NovelID)
				if err != nil || !reflect.DeepEqual(data, full.Covers[i].Data) {
					t.Fatalf("CoverData(%s) = %q, %v; want %q", c.NovelID, data, err, full.Covers[i].Data)
				}
			}
			if _, err := s.CoverData(plain.ID); !errors.Is(err, ErrCoverNotFound) {
				t.Fatalf("novel without cover: %v", err)
			}
			if _, err := s.CoverData("ghost"); !errors.Is(err, ErrCoverNotFound) {
				t.Fatalf("unknown novel: %v", err)
			}
			// everything else is what Snapshot returns
			view := *s
			view.CoverData = nil
			view.Covers = full.Covers
			if !reflect.DeepEqual(&view, full) {
				t.Fatalf("view snapshot differs from Snapshot")
			}

			// a write while fn runs is not seen (one read transaction);
			// it may wait until fn returns
			go func() {
				done <- db.PutCover(&CoverRecord{NovelID: covered[0].ID, ContentType: "image/png", Data: []byte("changed"), UpdatedAt: novelBase.Add(time.Hour)})
			}()
			select {
			case err := <-done:
				done <- err // for the check below
			case <-time.After(500 * time.Millisecond):
			}
			if data, _ := s.CoverData(covered[0].ID); !reflect.DeepEqual(data, full.Covers[0].Data) {
				t.Fatalf("saw a later write: %q", data)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
		if err := <-done; err != nil {
			t.Fatalf("put cover: %v", err)
		}
		if got, _ := db.GetCover(covered[0].ID); string(got.Data) != "changed" {
			t.Fatalf("write lost: %q", got.Data)
		}
		// fn's error comes back as is
		if err := db.ViewSnapshot(func(*Snapshot) error { return errStop }); err != errStop {
			t.Fatalf("fn error: %v", err)
		}
	}},
	{"restore takes cover images from CoverData", func(t *testing.T, db DbIf) {
		coverFixture(t, db)
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		calls := map[string]int{}
		for _, c := range snap.Covers {
			c.Data = []byte("ignored")
		}
		snap.CoverData = func(novelID string) ([]byte, error) {
			calls[novelID]++
			return []byte("streamed-" + novelID), nil
		}
		fresh := dbFactories["bbolt"](t)
		t.Cleanup(func() { _ = fresh.Release() })
		if err := fresh.Restore(snap); err != nil {
			t.Fatalf("restore: %v", err)
		}
		for _, c := range snap.Covers {
			got, err := fresh.GetCover(c.NovelID)
			if err != nil || string(got.Data) != "streamed-"+c.NovelID || got.ContentType != c.ContentType || !got.UpdatedAt.Equal(c.UpdatedAt) {
				t.Fatalf("restored cover %s: %+v, %v", c.NovelID, got, err)
			}
			if calls[c.NovelID] != 1 {
				t.Fatalf("CoverData(%s) called %d times", c.NovelID, calls[c.NovelID])
			}
			if n := mustGetNovel(t, fresh, c.NovelID); !n.HasCover {
				t.Fatalf("novel %s lost its cover", c.NovelID)
			}
		}
	}},
	{"a failing CoverData changes nothing", func(t *testing.T, db DbIf) {
		coverFixture(t, db)
		before, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		// a different platform to restore: one cover read fails
		other := dbFactories["bbolt"](t)
		t.Cleanup(func() { _ = other.Release() })
		coverFixture(t, other)
		mustCreate(t, other, newRecord("extra", model.AdminRoleNone))
		snap, err := other.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		n := 0
		snap.CoverData = func(novelID string) ([]byte, error) {
			if n++; n == 2 {
				return nil, errStop
			}
			return []byte("x"), nil
		}
		if err := db.Restore(snap); !errors.Is(err, errStop) {
			t.Fatalf("restore: %v", err)
		}
		after, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if !reflect.DeepEqual(after, before) {
			t.Fatal("a failed restore changed the data")
		}
	}},
}

// bboltBuckets lists the root buckets of a bbolt DbIf.
func bboltBuckets(t *testing.T, db DbIf) []string {
	t.Helper()
	var names []string
	if err := db.(*bboltDb).db.View(func(tx *bbolt.Tx) error {
		return tx.ForEach(func(name []byte, _ *bbolt.Bucket) error {
			names = append(names, string(name))
			return nil
		})
	}); err != nil {
		t.Fatal(err)
	}
	return names
}

func hasStaging(names []string) bool {
	return slices.ContainsFunc(names, func(n string) bool { return strings.HasPrefix(n, string(restoreStagingPrefix)) })
}

func TestBboltRestoreStagesCoversInBatches(t *testing.T) {
	old := restoreCoverBatchBytes
	restoreCoverBatchBytes = 10 // several staging transactions
	t.Cleanup(func() { restoreCoverBatchBytes = old })

	src := dbFactories["bbolt"](t)
	t.Cleanup(func() { _ = src.Release() })
	a := newAuthor(t, src, "many")
	for i := range 25 {
		n := mustCreateNovel(t, src, newNovelRec(a.ID, fmt.Sprintf("novel %d", i)))
		if err := src.PutCover(&CoverRecord{NovelID: n.ID, ContentType: "image/png", Data: bytes.Repeat([]byte{byte(i)}, i+1), UpdatedAt: novelBase}); err != nil {
			t.Fatal(err)
		}
	}
	snap, err := src.Snapshot()
	if err != nil {
		t.Fatal(err)
	}

	dst := dbFactories["bbolt"](t)
	t.Cleanup(func() { _ = dst.Release() })
	if err := dst.Restore(snap); err != nil {
		t.Fatal(err)
	}
	again, err := dst.Snapshot()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(again.Covers, snap.Covers) {
		t.Fatal("covers differ after the round trip")
	}
	if hasStaging(bboltBuckets(t, dst)) {
		t.Fatal("staging bucket left after a restore")
	}

	// a failure after some batches were committed leaves nothing behind
	n := 0
	snap.CoverData = func(novelID string) ([]byte, error) {
		if n++; n == 20 {
			return nil, errStop
		}
		return []byte("0123456789"), nil
	}
	if err := dst.Restore(snap); !errors.Is(err, errStop) {
		t.Fatalf("restore: %v", err)
	}
	if hasStaging(bboltBuckets(t, dst)) {
		t.Fatal("staging bucket left after a failed restore")
	}
	if after, _ := dst.Snapshot(); !reflect.DeepEqual(after.Covers, again.Covers) {
		t.Fatal("a failed restore changed the covers")
	}
}

func TestBboltDropsStaleStagingOnOpen(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := newDb("bbolt", path)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.(*bboltDb).db.Update(func(tx *bbolt.Tx) error {
		_, err := tx.CreateBucket(append(bytes.Clone(restoreStagingPrefix), "dead"...))
		return err
	}); err != nil {
		t.Fatal(err)
	}
	_ = db.Release()
	db, err = newDb("bbolt", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Release() })
	if hasStaging(bboltBuckets(t, db)) {
		t.Fatal("stale staging bucket survived a reopen")
	}
}

func TestBboltOpenInUse(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.db")
	db, err := newDb("bbolt", path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Release() })
	if _, err := newDb("bbolt", path); !errors.Is(err, ErrDbInUse) {
		t.Fatalf("second open: %v", err)
	}
}
