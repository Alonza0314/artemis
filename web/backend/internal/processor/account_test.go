package processor

import (
	"backend/internal/context"
	"backend/logger"
	"backend/model"
	"net/http"
	"path/filepath"
	"strings"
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
	resp, errDetail := p.Register(&model.RequestRegister{Username: username, Password: password, AcceptTerms: true})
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

	resp, errDetail := p.Register(&model.RequestRegister{Username: "  Reader01 ", Password: "password", AcceptTerms: true})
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

	_, errDetail = p.Register(&model.RequestRegister{Username: "reader01", Password: "password", AcceptTerms: true})
	expectErr(t, errDetail, http.StatusConflict, model.ErrCodeUsernameTaken)
	_, errDetail = p.Register(&model.RequestRegister{Username: "ADMIN", Password: "password", AcceptTerms: true})
	expectErr(t, errDetail, http.StatusConflict, model.ErrCodeUsernameTaken)

	_, errDetail = p.Register(&model.RequestRegister{Username: "   ", Password: "password", AcceptTerms: true})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
	_, errDetail = p.Register(&model.RequestRegister{Username: "bob", Password: "", AcceptTerms: true})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWeakPassword)
	_, errDetail = p.Register(&model.RequestRegister{Username: "bob", Password: "short", AcceptTerms: true})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWeakPassword)
	if errDetail.Field != "password" {
		t.Fatalf("field = %q, want password", errDetail.Field)
	}

	resp, errDetail = p.Register(&model.RequestRegister{Username: "carol", Password: "password", DisplayName: " Carol C ", AcceptTerms: true})
	if errDetail != nil || resp.User.DisplayName != "Carol C" {
		t.Fatalf("displayName: %+v %+v", resp, errDetail)
	}
}

func TestLogin(t *testing.T) {
	p := newTestProcessor(t)
	reader := mustRegister(t, p, "Reader", "secret-pw")

	resp, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "secret-pw"})
	if errDetail != nil || resp.User.ID != reader.ID || resp.Token == "" {
		t.Fatalf("login: %+v %+v", resp, errDetail)
	}

	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "wrong"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	_, errDetail = p.Login(&model.RequestLogin{Username: "nobody", Password: "secret-pw"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)

	admin := adminUser(t, p)
	if _, errDetail := p.AdminSetUserStatus(admin.ID, reader.ID, true); errDetail != nil {
		t.Fatalf("disable: %+v", errDetail)
	}
	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "secret-pw"})
	expectErr(t, errDetail, http.StatusForbidden, model.ErrCodeAccountDisabled)
	// a wrong password on a disabled account does not reveal it is disabled
	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "wrong"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)

	if _, errDetail := p.AdminSetUserStatus(admin.ID, reader.ID, false); errDetail != nil {
		t.Fatalf("enable: %+v", errDetail)
	}
	if _, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "secret-pw"}); errDetail != nil {
		t.Fatalf("login after re-enable: %+v", errDetail)
	}
}

func TestUpdateProfile(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "password")

	updated, errDetail := p.UpdateProfile(u.ID, &model.RequestUpdateProfile{DisplayName: "  月下  "})
	if errDetail != nil || updated.DisplayName != "月下" || updated.Username != "reader" {
		t.Fatalf("update: %+v %+v", updated, errDetail)
	}
	_, errDetail = p.UpdateProfile(u.ID, &model.RequestUpdateProfile{DisplayName: "  "})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeInvalidRequest)
}

func TestChangePassword(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "old-password")

	_, errDetail := p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "nope", NewPassword: "new-password"})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWrongPassword)

	_, errDetail = p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old-password", NewPassword: ""})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWeakPassword)
	_, errDetail = p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old-password", NewPassword: "1234567"})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodeWeakPassword)
	if errDetail.Field != "newPassword" {
		t.Fatalf("field = %q, want newPassword", errDetail.Field)
	}
	_, errDetail = p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old-password", NewPassword: strings.Repeat("a", 73)})
	expectErr(t, errDetail, http.StatusBadRequest, model.ErrCodePasswordTooLong)

	resp, errDetail := p.ChangePassword(u.ID, &model.RequestChangePassword{CurrentPassword: "old-password", NewPassword: "new-password"})
	if errDetail != nil {
		t.Fatalf("change: %+v", errDetail)
	}
	// the fresh token carries the bumped version and works
	claims, err := util.ValidateJWT(resp.Token, testSecret)
	if err != nil || claims["sub"] != u.ID || claims[TokenVersionClaim] != float64(1) {
		t.Fatalf("fresh token claims %v, err %v", claims, err)
	}
	if _, errDetail := p.AuthenticateUser(u.ID, 1); errDetail != nil {
		t.Fatalf("fresh token version: %+v", errDetail)
	}
	_, errDetail = p.AuthenticateUser(u.ID, 0)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)

	_, errDetail = p.Login(&model.RequestLogin{Username: "reader", Password: "old-password"})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	if _, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "new-password"}); errDetail != nil {
		t.Fatalf("login with new password: %+v", errDetail)
	}
}

func TestPasswordRules(t *testing.T) {
	cases := []struct {
		password string
		code     model.ErrorCode
	}{
		{"", model.ErrCodeWeakPassword},
		{"1234567", model.ErrCodeWeakPassword},
		{"        ", model.ErrCodeWeakPassword},
		{"12345678", ""},
		{"月光月光月光月光", ""}, // 8 characters, 24 bytes
		{"月光月光月光月", model.ErrCodeWeakPassword},
		{strings.Repeat("a", 72), ""},
		{strings.Repeat("a", 73), model.ErrCodePasswordTooLong},
		{strings.Repeat("月", 24), ""},                           // 72 bytes
		{strings.Repeat("月", 25), model.ErrCodePasswordTooLong}, // 75 bytes
	}
	for _, tc := range cases {
		errDetail := validateNewPassword(tc.password, "password")
		switch {
		case tc.code == "" && errDetail != nil:
			t.Errorf("%q: unexpected %s", tc.password, errDetail.Code)
		case tc.code != "" && (errDetail == nil || errDetail.Code != tc.code || errDetail.HttpStatus != http.StatusBadRequest || errDetail.Field != "password"):
			t.Errorf("%q: got %+v, want 400 %s", tc.password, errDetail, tc.code)
		}
	}
}

func TestLogoutAllAndTokenVersion(t *testing.T) {
	p := newTestProcessor(t)
	reg, errDetail := p.Register(&model.RequestRegister{Username: "reader", Password: "password", AcceptTerms: true})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	claims, _ := util.ValidateJWT(reg.Token, testSecret)
	if claims[TokenVersionClaim] != float64(0) {
		t.Fatalf("new account token version %v, want 0", claims[TokenVersionClaim])
	}

	resp, errDetail := p.LogoutAll(reg.User.ID)
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	claims, _ = util.ValidateJWT(resp.Token, testSecret)
	if claims[TokenVersionClaim] != float64(1) {
		t.Fatalf("token version after logout-all %v, want 1", claims[TokenVersionClaim])
	}
	_, errDetail = p.AuthenticateUser(reg.User.ID, 0)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
	if _, errDetail := p.AuthenticateUser(reg.User.ID, 1); errDetail != nil {
		t.Fatal(errDetail)
	}
	// a fresh login gets the current version
	login, errDetail := p.Login(&model.RequestLogin{Username: "reader", Password: "password"})
	if errDetail != nil {
		t.Fatal(errDetail)
	}
	claims, _ = util.ValidateJWT(login.Token, testSecret)
	if claims[TokenVersionClaim] != float64(1) {
		t.Fatalf("login token version %v, want 1", claims[TokenVersionClaim])
	}

	// disabling bumps it, so re-enabling does not revive old tokens;
	// re-enabling does not bump it again
	admin := adminUser(t, p)
	if _, errDetail := p.AdminSetUserStatus(admin.ID, reg.User.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserStatus(admin.ID, reg.User.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserStatus(admin.ID, reg.User.ID, false); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, errDetail = p.AuthenticateUser(reg.User.ID, 1)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
	if _, errDetail := p.AuthenticateUser(reg.User.ID, 2); errDetail != nil {
		t.Fatalf("version after one disable: %+v", errDetail)
	}

	_, errDetail = p.LogoutAll("no-such-user")
	expectErr(t, errDetail, http.StatusNotFound, model.ErrCodeUserNotFound)
}

func TestAuthorToggle(t *testing.T) {
	p := newTestProcessor(t)
	u := mustRegister(t, p, "reader", "password")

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
	other := mustRegister(t, p, "other", "password")
	if _, errDetail := p.AdminSetUserRole(admin.ID, other.ID, model.AdminRoleManager); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.AdminSetUserRole(other.ID, admin.ID, model.AdminRoleReviewer); errDetail != nil {
		t.Fatal(errDetail)
	}
	if _, errDetail := p.ChangePassword(admin.ID, &model.RequestChangePassword{CurrentPassword: testAdminPass, NewPassword: "changed-password"}); errDetail != nil {
		t.Fatal(errDetail)
	}
	p.Release()

	// second start: the existing account is left alone
	p = newTestProcessorAt(t, dbPath)
	defer p.Release()
	_, errDetail := p.Login(&model.RequestLogin{Username: testAdminName, Password: testAdminPass})
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeInvalidCredentials)
	resp, errDetail := p.Login(&model.RequestLogin{Username: testAdminName, Password: "changed-password"})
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
	mustRegister(t, p, "b", "password")
	mustRegister(t, p, "a", "password")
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
	u := mustRegister(t, p, "reader", "password")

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
	other := mustRegister(t, p, "other", "password")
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
	m2 := mustRegister(t, p, "m2", "password")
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
	m2 := mustRegister(t, p, "m2", "password")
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
	u := mustRegister(t, p, "reader", "password")

	got, errDetail := p.AuthenticateUser(u.ID, 0)
	if errDetail != nil || got.ID != u.ID {
		t.Fatalf("authenticate: %+v %+v", got, errDetail)
	}
	_, errDetail = p.AuthenticateUser("missing", 0)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)

	if _, errDetail := p.AdminSetUserStatus(admin.ID, u.ID, true); errDetail != nil {
		t.Fatal(errDetail)
	}
	_, errDetail = p.AuthenticateUser(u.ID, 1)
	expectErr(t, errDetail, http.StatusUnauthorized, model.ErrCodeUnauthorized)
}
