package context

import (
	"backend/model"
	"errors"
	"testing"
	"time"
)

func googleID(subject string) IdentityRecord {
	return IdentityRecord{Provider: IdentityProviderGoogle, Subject: subject, Email: subject + "@example.com", LinkedAt: time.Date(2026, 1, 2, 0, 0, 0, 0, time.UTC)}
}

// identityContractTests: a linked sign-in belongs to one user at most, and
// the lookup follows linking, unlinking and restore.
var identityContractTests = []struct {
	name string
	run  func(t *testing.T, db DbIf)
}{
	{"create with an identity, look it up, round-trip the record", func(t *testing.T, db DbIf) {
		u := newRecord("Gina", model.AdminRoleNone)
		u.PasswordHash = ""
		u.Identities = []IdentityRecord{googleID("g-1")}
		mustCreate(t, db, u)
		got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1")
		if err != nil || got.ID != u.ID {
			t.Fatalf("lookup: %v, %v", got, err)
		}
		if got.HasPassword() || len(got.Identities) != 1 || got.Identities[0] != u.Identities[0] {
			t.Fatalf("round trip: %+v", got)
		}
		if _, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-2"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("unknown subject: %v", err)
		}
		if _, err := db.GetUserByIdentity("other", "g-1"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("other provider, same subject: %v", err)
		}
	}},
	{"an identity links to one user at most", func(t *testing.T, db DbIf) {
		a := newRecord("Ann", model.AdminRoleNone)
		a.Identities = []IdentityRecord{googleID("g-1")}
		mustCreate(t, db, a)

		b := newRecord("Ben", model.AdminRoleNone)
		b.Identities = []IdentityRecord{googleID("g-1")}
		if err := db.CreateUser(b); !errors.Is(err, ErrIdentityTaken) {
			t.Fatalf("create with a taken identity: %v", err)
		}
		if _, err := db.GetUserByUsername("Ben"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("a refused create stored the user: %v", err)
		}

		b.Identities = nil
		mustCreate(t, db, b)
		if _, err := db.UpdateUser(b.ID, func(u *UserRecord) error {
			u.Identities = append(u.Identities, googleID("g-1"))
			return nil
		}); !errors.Is(err, ErrIdentityTaken) {
			t.Fatalf("link a taken identity: %v", err)
		}
		if _, err := db.UpdateUser(b.ID, func(u *UserRecord) error {
			u.Identities = []IdentityRecord{googleID("g-2"), googleID("g-2")}
			return nil
		}); !errors.Is(err, ErrIdentityTaken) {
			t.Fatalf("the same identity twice: %v", err)
		}
		if got, _ := db.GetUserByID(b.ID); len(got.Identities) != 0 {
			t.Fatalf("a refused update linked: %+v", got.Identities)
		}
	}},
	{"link, unlink and relink to another user", func(t *testing.T, db DbIf) {
		a := mustCreate(t, db, newRecord("Ann", model.AdminRoleNone))
		b := mustCreate(t, db, newRecord("Ben", model.AdminRoleNone))
		link := func(id string, ids []IdentityRecord) {
			t.Helper()
			if _, err := db.UpdateUser(id, func(u *UserRecord) error {
				u.Identities = ids
				return nil
			}); err != nil {
				t.Fatalf("update %s: %v", id, err)
			}
		}
		link(a.ID, []IdentityRecord{googleID("g-1")})
		if got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); err != nil || got.ID != a.ID {
			t.Fatalf("after link: %v, %v", got, err)
		}
		// an unrelated update keeps the link
		if _, err := db.UpdateUser(a.ID, func(u *UserRecord) error {
			u.DisplayName = "Annie"
			return nil
		}); err != nil {
			t.Fatal(err)
		}
		if got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); err != nil || got.DisplayName != "Annie" {
			t.Fatalf("after another update: %v, %v", got, err)
		}
		link(a.ID, nil)
		if _, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("after unlink: %v", err)
		}
		link(b.ID, []IdentityRecord{googleID("g-1")})
		if got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); err != nil || got.ID != b.ID {
			t.Fatalf("relinked: %v, %v", got, err)
		}
	}},
	{"restore rebuilds the identity index and refuses duplicates", func(t *testing.T, db DbIf) {
		old := newRecord("Old", model.AdminRoleManager)
		old.Identities = []IdentityRecord{googleID("g-old")}
		mustCreate(t, db, old)

		a := newRecord("Ann", model.AdminRoleManager)
		a.Identities = []IdentityRecord{googleID("g-1")}
		if err := db.Restore(&Snapshot{Users: []*UserRecord{a}}); err != nil {
			t.Fatal(err)
		}
		if got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); err != nil || got.ID != a.ID {
			t.Fatalf("restored identity: %v, %v", got, err)
		}
		if _, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-old"); !errors.Is(err, ErrUserNotFound) {
			t.Fatalf("the index kept a link from before the restore: %v", err)
		}

		b := newRecord("Ben", model.AdminRoleNone)
		b.Identities = []IdentityRecord{googleID("g-1")}
		if err := db.Restore(&Snapshot{Users: []*UserRecord{a, b}}); !errors.Is(err, ErrIdentityTaken) {
			t.Fatalf("restore with a shared identity: %v", err)
		}
		if got, err := db.GetUserByIdentity(IdentityProviderGoogle, "g-1"); err != nil || got.ID != a.ID {
			t.Fatalf("a refused restore changed the data: %v, %v", got, err)
		}
	}},
	{"snapshot carries identities", func(t *testing.T, db DbIf) {
		u := newRecord("Gina", model.AdminRoleNone)
		u.Identities = []IdentityRecord{googleID("g-1")}
		mustCreate(t, db, u)
		snap, err := db.Snapshot()
		if err != nil {
			t.Fatal(err)
		}
		if len(snap.Users) != 1 || len(snap.Users[0].Identities) != 1 || snap.Users[0].Identities[0].Subject != "g-1" {
			t.Fatalf("snapshot: %+v", snap.Users)
		}
	}},
}
