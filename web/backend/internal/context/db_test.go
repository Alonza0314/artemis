package context

import (
	"backend/model"
	"errors"
	"fmt"
	"path/filepath"
	"reflect"
	"sync"
	"testing"
	"time"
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
			for _, tc := range contractTests {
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
		mustCreate(t, db, u)

		got, err := db.GetUserByID(u.ID)
		if err != nil {
			t.Fatalf("get: %v", err)
		}
		if *got != *u {
			t.Fatalf("round-trip mismatch:\n got %+v\nwant %+v", *got, *u)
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
		if len(snap.Users) != 2 || *snap.Users[0] != *a || *snap.Users[1] != *b {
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
		if err != nil || *got != *first {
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
		if len(after.Users) != len(before.Users) || *after.Users[0] != *before.Users[0] {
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
				if *again.Users[i] != *snap.Users[i] {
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
