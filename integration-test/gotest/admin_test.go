// Admin tests: platform admin roles (reviewers, managers) and user management.
package integrationtest

import (
	"net/http"
	"sync"
	"testing"
)

func TestAdminManagerListsUsers(t *testing.T) {
	admin := AdminToken(t)
	name := UniqueName("listed")
	Register(t, name, "password")

	users := ListUsers(t, admin)
	if len(users) < 2 || users[0].Username != AdminUsername {
		t.Fatalf("expected the bootstrap admin first: %+v", users)
	}
	found := false
	for _, u := range users {
		found = found || u.Username == name
	}
	if !found {
		t.Fatalf("%s not listed", name)
	}
}

func TestAdminReviewerCanReviewButNotManage(t *testing.T) {
	admin := AdminToken(t)
	reviewer := Register(t, UniqueName("reviewer"), "password")

	Expect(t, SetRole(t, admin, reviewer.User.ID, "reviewer"), http.StatusOK, "")

	// the reviewer's existing token picks up the role immediately
	r := Do(t, http.MethodGet, "/api/admin/review/queue", reviewer.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var queue struct {
		Items []any `json:"items"`
	}
	r.JSON(t, &queue)
	if queue.Items == nil {
		t.Fatal("items must be an array, not null")
	}

	for _, path := range []string{"/api/admin/users", "/api/admin/backup"} {
		r = Do(t, http.MethodGet, path, reviewer.Token, nil)
		Expect(t, r, http.StatusForbidden, "FORBIDDEN")
	}

	// demoting takes effect immediately as well
	Expect(t, SetRole(t, admin, reviewer.User.ID, "none"), http.StatusOK, "")
	r = Do(t, http.MethodGet, "/api/admin/review/queue", reviewer.Token, nil)
	Expect(t, r, http.StatusForbidden, "FORBIDDEN")
}

func TestAdminManagerCanReviewAndManage(t *testing.T) {
	admin := AdminToken(t)
	m := Register(t, UniqueName("manager"), "password")
	Expect(t, SetRole(t, admin, m.User.ID, "manager"), http.StatusOK, "")

	Expect(t, Do(t, http.MethodGet, "/api/admin/review/queue", m.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/admin/users", m.Token, nil), http.StatusOK, "")

	// leave the bootstrap admin as the only manager again
	Expect(t, SetRole(t, admin, m.User.ID, "none"), http.StatusOK, "")
}

func TestAdminManagersCannotModifyThemselves(t *testing.T) {
	admin := Login(t, AdminUsername, AdminPassword)
	Expect(t, SetRole(t, admin.Token, admin.User.ID, "reviewer"), http.StatusBadRequest, "CANNOT_MODIFY_SELF")
	Expect(t, SetDisabled(t, admin.Token, admin.User.ID, true), http.StatusBadRequest, "CANNOT_MODIFY_SELF")
}

// Through the API the last-manager rule can only be reached by a race: a
// manager cannot demote itself (CANNOT_MODIFY_SELF), and any other manager
// acting is itself an enabled manager. So two managers demote each other at
// the same moment, many times: exactly one may win, and the platform must
// always keep an enabled manager.
func TestAdminConcurrentMutualDemotionKeepsAManager(t *testing.T) {
	admin := Login(t, AdminUsername, AdminPassword)
	other := Register(t, UniqueName("rival"), "password")

	for round := 0; round < 10; round++ {
		Expect(t, SetRole(t, admin.Token, other.User.ID, "manager"), http.StatusOK, "")

		var wg sync.WaitGroup
		results := make([]*Response, 2)
		wg.Go(func() { results[0] = SetRole(t, admin.Token, other.User.ID, "none") })
		wg.Go(func() { results[1] = SetRole(t, other.Token, admin.User.ID, "none") })
		wg.Wait()

		wins := 0
		for _, r := range results {
			switch {
			case r.Status == http.StatusOK:
				wins++
			// the loser either got past the role check before the winner
			// committed (LAST_MANAGER) or after it (FORBIDDEN)
			case r.Status == http.StatusBadRequest && r.ErrorCode() == "LAST_MANAGER":
			case r.Status == http.StatusForbidden && r.ErrorCode() == "FORBIDDEN":
			default:
				t.Fatalf("round %d: unexpected response %d %s", round, r.Status, r.Body)
			}
		}
		if wins != 1 {
			t.Fatalf("round %d: %d demotions succeeded, want exactly 1", round, wins)
		}

		// whoever is still a manager puts admin back and steps the other down
		if results[0].Status == http.StatusOK {
			continue // admin is still the manager; other was demoted
		}
		Expect(t, SetRole(t, other.Token, admin.User.ID, "manager"), http.StatusOK, "")
		Expect(t, SetRole(t, admin.Token, other.User.ID, "none"), http.StatusOK, "")
	}

	managers := 0
	for _, u := range ListUsers(t, admin.Token) {
		if u.AdminRole == "manager" && !u.Disabled {
			managers++
		}
	}
	if managers != 1 {
		t.Fatalf("expected exactly one enabled manager at the end, got %d", managers)
	}
}

func TestAdminDisablingAUserEndsTheirSession(t *testing.T) {
	admin := AdminToken(t)
	name := UniqueName("banned")
	user := Register(t, name, "password")

	r := SetDisabled(t, admin, user.User.ID, true)
	Expect(t, r, http.StatusOK, "")
	var u User
	r.JSON(t, &u)
	if !u.Disabled {
		t.Fatal("not disabled")
	}

	Expect(t, Do(t, http.MethodGet, "/api/me", user.Token, nil), http.StatusUnauthorized, "UNAUTHORIZED")
	r = Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": name, "password": "password"})
	Expect(t, r, http.StatusForbidden, "ACCOUNT_DISABLED")
	// a wrong password still says nothing about the account's state
	r = Do(t, http.MethodPost, "/api/login", "", map[string]string{"username": name, "password": "wrong"})
	Expect(t, r, http.StatusUnauthorized, "INVALID_CREDENTIALS")

	Expect(t, SetDisabled(t, admin, user.User.ID, false), http.StatusOK, "")
	Login(t, name, "password")
}

func TestAdminUserManagementValidation(t *testing.T) {
	admin := AdminToken(t)
	user := Register(t, UniqueName("target"), "password")

	Expect(t, SetRole(t, admin, user.User.ID, "superuser"), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, SetRole(t, admin, "no-such-user", "reviewer"), http.StatusNotFound, "USER_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, "no-such-user", true), http.StatusNotFound, "USER_NOT_FOUND")
}
