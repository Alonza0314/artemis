package processor

import (
	"backend/internal/context"
	"backend/logger"
	"backend/model"
	"net/http"
	"path/filepath"
	"sync"
	"testing"
	"time"

	"github.com/free-ran-ue/util"
	"golang.org/x/crypto/bcrypt"
)

const (
	testAdminName = "admin"
	testAdminPass = "0000"
	testSecret    = "test-secret"
)

func newTestProcessorAt(t *testing.T, dbPath string) *Processor {
	t.Helper()
	lg := logger.NewBackendLogger("error", "", true)
	sysCtx := context.NewSystemContext(&context.SystemContextIE{
		DbType:        "bbolt",
		DbPath:        dbPath,
		BackendLogger: lg,
	})
	if sysCtx == nil {
		t.Fatal("failed to create SystemContext")
	}
	p := NewProcessor(&ProcessorIE{
		Username:      testAdminName,
		Password:      testAdminPass,
		JwtSecret:     testSecret,
		JwtExpiresIn:  time.Hour,
		SystemContext: sysCtx,
		BackendLogger: lg,
	})
	p.bcryptCost = bcrypt.MinCost
	if err := p.EnsureBootstrapManager(); err != nil {
		t.Fatalf("bootstrap: %v", err)
	}
	return p
}

func newTestProcessor(t *testing.T) *Processor {
	t.Helper()
	p := newTestProcessorAt(t, filepath.Join(t.TempDir(), "test.db"))
	t.Cleanup(p.Release)
	return p
}

func mustRegister(t *testing.T, p *Processor, username, password string) *model.User {
	t.Helper()
	resp, errDetail := p.Register(&model.RequestRegister{Username: username, Password: password})
	if errDetail != nil {
		t.Fatalf("register %s: %+v", username, errDetail)
	}
	return &resp.User
}

func adminUser(t *testing.T, p *Processor) *model.User {
	t.Helper()
	resp, errDetail := p.Login(&model.RequestLogin{Username: testAdminName, Password: testAdminPass})
	if errDetail != nil {
		t.Fatalf("admin login: %+v", errDetail)
	}
	return &resp.User
}

func expectErr(t *testing.T, errDetail *model.ErrorDetail, status int, code model.ErrorCode) {
	t.Helper()
	if errDetail == nil {
		t.Fatalf("expected %d %s, got success", status, code)
	}
	if errDetail.HttpStatus != status || errDetail.Code != code {
		t.Fatalf("expected %d %s, got %d %s (%s)", status, code, errDetail.HttpStatus, errDetail.Code, errDetail.Detail)
	}
}

func TestRegister(t *testing.T) {
	p := newTestProcessor(t)

	resp, errDetail := p.Register(&model.RequestRegister{Username: "  Reader01 ", Password: "pw"})
	if errDetail != nil {
		t.Fatalf("register: %+v", errDetail)
	}
	u := resp.User
	if u.Username != "Reader01" || u.DisplayName != "Reader01" || u.AdminRole != model.AdminRoleNone || u.IsAuthor || u.Disabled || u.ID == "" {
		t.Fatalf("unexpected user: %+v", u)
	}
	claims, err := util.ValidateJWT(resp.Token, testSecret)
	if err != nil || claims["sub"] != u.ID {
		t.Fatalf("token sub = %v, err = %v, want %s", claims["sub"], err, u.ID)
	}

	_, errDetail = p.Register(&model.RequestRegister{Username: "reader01", Password: "x"})
	expectErr(t, errDetail, http.StatusConflict, model.ErrCodeUsernameTaken)
	_, errDetail = p.Register(&model.RequestRegister{Username: "ADMIN", Password: "x"})
	expectErr(t, errDetail, http.StatusConflict, model.ErrCodeUsernameTaken)

	_, errDetail = p.Register(&model.RequestRegister{Username: "   ", Password: "x"})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
	_, errDetail = p.Register(&model.RequestRegister{Username: "bob", Password: ""})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)

	resp, errDetail = p.Register(&model.RequestRegister{Username: "carol", Password: "pw", DisplayName: " Carol C "})
	if errDetail != nil || resp.User.DisplayName != "Carol C" {
		t.Fatalf("displayName: %+v %+v", resp, errDetail)
	}
}

func TestLogin(t *testing.T) {
	p := newTestProcessor(t)
	reader := mustRegister(t, p, "Reader", "secret")

	resp, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "secret"})
	if errDetail != nil || resp.User.ID != reader.ID || resp.Token == "" {
		t.Fatalf("login: %+v %+v", resp, errDetail)
	}

	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "wrong"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	_, errDetail = p.Login(&model.RequestLogin{Username: "nobody", Password: "secret"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)

	admin := adminUser(t, p)
	if _, errDetail := p.AdminSetUserStatus(admin.ID, reader.ID, true); errDetail != nil {
		t.Fatalf("disable: %+v", errDetail)
	}
	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "secret"})
	expectErr(t, errDetail, http.StatusForbidden, model.ErrCodeAccountDisabled)
	// a wrong password on a disabled account does not reveal it is disabled
	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "wrong"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)

	if _, errDetail := p.AdminSetUserStatus(admin.ID, reader.ID, false); errDetail != nil {
		t.Fatalf("enable: %+v", errDetail)
	}
	if _, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "secret"}); errDetail != nil {
		t.Fatalf("login after re-enable: %+v", errDetail)
	}
}

func TestUpdateProfile(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "pw")

	updated, errDetail := p.UpdateProfile(u.ID, &model.RequestUpdateProfile{DisplayName: "  月下  "})
	if errDetail != nil || updated.DisplayName != "月下" || updated.Username != "reader" {
		t.Fatalf("update: %+v %+v", updated, errDetail)
	}
	_, errDetail = p.UpdateProfile(u.ID, &model.RequestUpdateProfile{DisplayName: "  "})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
}

func TestChangePassword(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "old")

	errDetail := p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "nope", NewPassword: "new"})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWrongPassword)

	errDetail = p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old", NewPassword: ""})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)

	if errDetail := p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old", NewPassword: "new"}); errDetail != nil {
		t.Fatalf("change: %+v", errDetail)
	}
	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "old"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	if _, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "new"}); errDetail != nil {
		t.Fatalf("login with new password: %+v", errDetail)
	}
}

func TestAuthorToggle(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "pw")

	for i := 0; i < 2; i++ { // idempotent
		got, errDetail := p.SetAuthor(u.ID, true)
		if errDetail != nil || !got.IsAuthor {
			t.Fatalf("enable author: %+v %+v", got, errDetail)
		}
	}
	for i := 0; i < 2; i++ {
		got, errDetail := p.SetAuthor(u.ID, false)
		if errDetail != nil || got.IsAuthor {
			t.Fatalf("disable author: %+v %+v", got, errDetail)
		}
	}
}

func TestBootstrapManager(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "boot.db")
	p := newTestProcessorAt(t, dbPath)

	admin := adminUser(t, p)
	if admin.AdminRole != model.AdminRoleManager || admin.DisplayName != testAdminName {
		t.Fatalf("unexpected bootstrap user: %+v", admin)
	}
	// change the password and demote to reviewer (with another manager around)
	other := mustRegister(t, p, "other", "pw")
	if _, errDetail := p.AdminSetUserRole(admin.ID, other.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserRole(other.ID, admin.ID, model.AdminRoleReviewer); errDetail != nil {
		t.Fatal(errDetail)
	}
	if errDetail := p.ChangePassword(admin.ID, &model.RequestChangePassword{CurrentPassword: testAdminPass, NewPassword: "changed"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	p.Release()

	// second start: the existing account is left alone
	p = newTestProcessorAt(t, dbPath)
	defer p.Release()
	_, errDetail := p.Login(&model.RequestLogin{Username: testAdminName, Password: testAdminPass})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	resp, errDetail := p.Login(&model.RequestLogin{Username: testAdminName, Password: "changed"})
	if errDetail != nil || resp.User.AdminRole != model.AdminRoleReviewer || resp.User.ID != admin.ID {
		t.Fatalf("after restart: %+v %+v", resp, errDetail)
	}
	users, _ := p.AdminListUsers()
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestListUsersOrdered(t *testing.T) {
	p := newTestProcessor(t)
	mustRegister(t, p, "b", "pw")
	mustRegister(t, p, "a", "pw")
	users, errDetail := p.AdminListUsers()
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	names := []string{}
	for _, u := range users {
		names = append(names, u.Username)
	}
	if len(names) != 3 || names[0] != testAdminName || names[1] != "b" || names[2] != "a" {
		t.Fatalf("unexpected order: %v", names)
	}
}

func TestSetRole(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	u := mustRegister(t, p, "reader", "pw")

	got, errDetail := p.AdminSetUserRole(admin.ID, u.ID, model.AdminRoleReviewer)
	if errDetail != nil || got.AdminRole != model.AdminRoleReviewer {
		t.Fatalf("set role: %+v %+v", got, errDetail)
	}
	_, errDetail = p.AdminSetUserRole(admin.ID, u.ID, "superuser")
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
	_, errDetail = p.AdminSetUserRole(admin.ID, "deadbeef", model.AdminRoleReviewer)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeUserNotFound)
	_, errDetail = p.AdminSetUserStatus(admin.ID, "deadbeef", true)
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeUserNotFound)
}

func TestCannotModifySelf(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	// even with another manager around
	other := mustRegister(t, p, "other", "pw")
	if _, errDetail := p.AdminSetUserRole(admin.ID, other.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}

	_, errDetail := p.AdminSetUserRole(admin.ID, admin.ID, model.AdminRoleNone)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeCannotModifySelf)
	_, errDetail = p.AdminSetUserStatus(admin.ID, admin.ID, true)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeCannotModifySelf)
}

func TestLastManager(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	m2 := mustRegister(t, p, "m2", "pw")
	if _, errDetail := p.AdminSetUserRole(admin.ID, m2.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}

	// m2 demotes admin: allowed, m2 is still a manager
	if _, errDetail := p.AdminSetUserRole(m2.ID, admin.ID, model.AdminRoleNone); errDetail != nil {
		t.Fatalf("demote with another manager: %+v", errDetail)
	}
	// now m2 is the last manager; the storage invariant blocks demoting or
	// disabling it (here via a second actor id, since self is blocked earlier)
	_, errDetail := p.AdminSetUserRole("someone-else", m2.ID, model.AdminRoleReviewer)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeLastManager)
	_, errDetail = p.AdminSetUserStatus("someone-else", m2.ID, true)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeLastManager)

	// nothing was written by the refused updates
	u, err := p.GetUserByID(m2.ID)
	if err != nil || u.AdminRole != model.AdminRoleManager || u.Disabled {
		t.Fatalf("m2 changed: %+v %v", u, err)
	}

	// a disabled manager does not count
	if _, errDetail := p.AdminSetUserRole(m2.ID, admin.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserStatus(m2.ID, admin.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, errDetail = p.AdminSetUserRole("someone-else", m2.ID, model.AdminRoleNone)
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeLastManager)
}

func TestLastManagerConcurrent(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	m2 := mustRegister(t, p, "m2", "pw")
	if _, errDetail := p.AdminSetUserRole(admin.ID, m2.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}

	// two managers demote each other at the same time: exactly one may win
	var wg sync.WaitGroup
	results := make([]*model.ErrorDetail, 2)
	pairs := [][2]string{{admin.ID, m2.ID}, {m2.ID, admin.ID}}
	for i, pair := range pairs {
		wg.Add(1)
		go func(i int, actor, target string) {
			defer wg.Done()
			_, results[i] = p.AdminSetUserRole(actor, target, model.AdminRoleNone)
		}(i, pair[0], pair[1])
	}
	wg.Wait()

	ok := 0
	for _, r := range results {
		if r == nil {
			ok++
		} else if r.Code != model.ErrCodeLastManager {
			t.Fatalf("unexpected error: %+v", r)
		}
	}
	if ok != 1 {
		t.Fatalf("expected exactly one demotion to succeed, got %d", ok)
	}
}

func TestAuthenticateUser(t *testing.T) {
	p := newTestProcessor(t)
	admin := adminUser(t, p)
	u := mustRegister(t, p, "reader", "pw")

	got, errDetail := p.AuthenticateUser(u.ID)
	if errDetail != nil || got.ID != u.ID {
		t.Fatalf("authenticate: %+v %+v", got, errDetail)
	}
	_, errDetail = p.AuthenticateUser("missing")
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)

	if _, errDetail := p.AdminSetUserStatus(admin.ID, u.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, errDetail = p.AuthenticateUser(u.ID)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
}
