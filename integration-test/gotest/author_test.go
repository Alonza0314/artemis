// Author tests: the author profile (pen name and public information) and the
// public author page.
package integrationtest

import (
	"net/http"
	"strings"
	"sync"
	"testing"
)

type authorLink struct {
	Label string `json:"label"`
	URL   string `json:"url"`
}

type authorProfile struct {
	UserID       string       `json:"userId"`
	PenName      string       `json:"penName"`
	Bio          string       `json:"bio"`
	Genres       []string     `json:"genres"`
	Announcement string       `json:"announcement"`
	ContactEmail string       `json:"contactEmail"`
	Links        []authorLink `json:"links"`
	MemberSince  string       `json:"memberSince"`
	CreatedAt    string       `json:"createdAt"`
	UpdatedAt    string       `json:"updatedAt"`
}

func profileInput(penName string) map[string]any {
	return map[string]any{
		"penName":      penName,
		"bio":          "",
		"genres":       []string{},
		"announcement": "",
		"contactEmail": "",
		"links":        []authorLink{},
	}
}

// newAuthor registers a user and turns the author area on.
func newAuthor(t *testing.T, prefix string) AuthResponse {
	t.Helper()
	auth := Register(t, UniqueName(prefix), "password")
	Expect(t, Do(t, http.MethodPost, "/api/me/author", auth.Token, nil), http.StatusOK, "")
	return auth
}

func putProfile(t *testing.T, token string, body map[string]any) *Response {
	t.Helper()
	return Do(t, http.MethodPut, "/api/me/author/profile", token, body)
}

func TestAuthorProfileNeedsTheAuthorArea(t *testing.T) {
	reader := Register(t, UniqueName("reader"), "password")
	Expect(t, Do(t, http.MethodGet, "/api/me/author/profile", reader.Token, nil), http.StatusForbidden, "NOT_AUTHOR")
	Expect(t, putProfile(t, reader.Token, profileInput(UniqueName("pen"))), http.StatusForbidden, "NOT_AUTHOR")
}

func TestAuthorProfileSetUpAndUpdate(t *testing.T) {
	author := newAuthor(t, "writer")

	// not set up yet
	Expect(t, Do(t, http.MethodGet, "/api/me/author/profile", author.Token, nil), http.StatusNotFound, "AUTHOR_PROFILE_NOT_FOUND")

	pen := UniqueName("月下")
	body := map[string]any{
		"penName":      "  " + pen + "  ",
		"bio":          "第一行\n第二行",
		"genres":       []string{"fantasy", "wuxia"},
		"announcement": "每週三更新",
		"contactEmail": "writer@example.com",
		"links":        []authorLink{{Label: " 部落格 ", URL: "https://example.com/blog"}},
	}
	r := putProfile(t, author.Token, body)
	Expect(t, r, http.StatusOK, "")
	var saved authorProfile
	r.JSON(t, &saved)
	if saved.PenName != pen || saved.UserID != author.User.ID {
		t.Fatalf("pen name not trimmed or wrong owner: %+v", saved)
	}
	if saved.Bio != "第一行\n第二行" || len(saved.Genres) != 2 || saved.Links[0].Label != "部落格" {
		t.Fatalf("fields not stored as sent: %+v", saved)
	}
	if saved.CreatedAt == "" || saved.UpdatedAt == "" {
		t.Fatalf("timestamps missing: %+v", saved)
	}

	r = Do(t, http.MethodGet, "/api/me/author/profile", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got authorProfile
	r.JSON(t, &got)
	if got.PenName != pen || got.ContactEmail != "writer@example.com" {
		t.Fatalf("GET differs from PUT: %+v", got)
	}

	// clearing the optional fields: empty arrays come back as [], not null
	r = putProfile(t, author.Token, profileInput(pen))
	Expect(t, r, http.StatusOK, "")
	if !strings.Contains(string(r.Body), `"genres":[]`) || !strings.Contains(string(r.Body), `"links":[]`) {
		t.Fatalf("empty arrays must be []: %s", r.Body)
	}
	var cleared authorProfile
	r.JSON(t, &cleared)
	if cleared.CreatedAt != saved.CreatedAt {
		t.Fatalf("createdAt changed on update: %s -> %s", saved.CreatedAt, cleared.CreatedAt)
	}
}

func TestAuthorProfileValidation(t *testing.T) {
	author := newAuthor(t, "validator")
	tooLong := func(n int) string { return strings.Repeat("字", n) }
	link := func(label, url string) []authorLink { return []authorLink{{Label: label, URL: url}} }

	cases := []struct {
		name  string
		edit  func(b map[string]any)
		field string
	}{
		{"empty pen name", func(b map[string]any) { b["penName"] = "   " }, "penName"},
		{"pen name over 30 chars", func(b map[string]any) { b["penName"] = tooLong(31) }, "penName"},
		{"bio over 1000 chars", func(b map[string]any) { b["bio"] = tooLong(1001) }, "bio"},
		{"announcement over 200 chars", func(b map[string]any) { b["announcement"] = tooLong(201) }, "announcement"},
		{"unknown genre", func(b map[string]any) { b["genres"] = []string{"cooking"} }, "genres"},
		{"duplicate genre", func(b map[string]any) { b["genres"] = []string{"fantasy", "fantasy"} }, "genres"},
		{"six genres", func(b map[string]any) {
			b["genres"] = []string{"fantasy", "scifi", "wuxia", "xianxia", "romance", "mystery"}
		}, "genres"},
		{"bad email", func(b map[string]any) { b["contactEmail"] = "not-an-email" }, "contactEmail"},
		{"empty link label", func(b map[string]any) { b["links"] = link(" ", "https://example.com") }, "links"},
		{"non-http link", func(b map[string]any) { b["links"] = link("x", "javascript:alert(1)") }, "links"},
		{"relative link", func(b map[string]any) { b["links"] = link("x", "/relative") }, "links"},
		{"six links", func(b map[string]any) {
			b["links"] = []authorLink{{"a", "https://a.example"}, {"b", "https://b.example"}, {"c", "https://c.example"},
				{"d", "https://d.example"}, {"e", "https://e.example"}, {"f", "https://f.example"}}
		}, "links"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			body := profileInput(UniqueName("ok"))
			tc.edit(body)
			r := putProfile(t, author.Token, body)
			Expect(t, r, http.StatusBadRequest, "INVALID_AUTHOR_PROFILE")
			var e struct {
				Field string `json:"field"`
			}
			r.JSON(t, &e)
			if e.Field != tc.field {
				t.Fatalf("field %q, want %q", e.Field, tc.field)
			}
		})
	}

	// limits count characters, not bytes: 30 Chinese characters are fine
	Expect(t, putProfile(t, author.Token, profileInput(tooLong(29)+"甲")), http.StatusOK, "")
}

func TestAuthorPenNamesAreUnique(t *testing.T) {
	first := newAuthor(t, "first")
	second := newAuthor(t, "second")
	pen := UniqueName("Moon")

	Expect(t, putProfile(t, first.Token, profileInput(pen)), http.StatusOK, "")
	Expect(t, putProfile(t, second.Token, profileInput(strings.ToUpper(pen))), http.StatusConflict, "PEN_NAME_TAKEN")

	// the owner may re-save it, or change its casing
	Expect(t, putProfile(t, first.Token, profileInput(strings.ToLower(pen))), http.StatusOK, "")

	// changing it frees the old name for others
	Expect(t, putProfile(t, first.Token, profileInput(UniqueName("renamed"))), http.StatusOK, "")
	Expect(t, putProfile(t, second.Token, profileInput(pen)), http.StatusOK, "")
}

func TestAuthorConcurrentSamePenName(t *testing.T) {
	pen := UniqueName("race")
	authors := make([]AuthResponse, 6)
	for i := range authors {
		authors[i] = newAuthor(t, "racer")
	}
	results := make([]*Response, len(authors))
	var wg sync.WaitGroup
	for i, a := range authors {
		wg.Go(func() { results[i] = putProfile(t, a.Token, profileInput(pen)) })
	}
	wg.Wait()
	ok := 0
	for _, r := range results {
		switch {
		case r.Status == http.StatusOK:
			ok++
		case r.Status == http.StatusConflict && r.ErrorCode() == "PEN_NAME_TAKEN":
		default:
			t.Fatalf("unexpected response %d %s", r.Status, r.Body)
		}
	}
	if ok != 1 {
		t.Fatalf("%d authors got the same pen name, want exactly 1", ok)
	}
}

func TestAuthorPublicPage(t *testing.T) {
	author := newAuthor(t, "public")
	reader := Register(t, UniqueName("fan"), "password")
	pen := UniqueName("公開")

	// no profile yet
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil), http.StatusNotFound, "AUTHOR_NOT_FOUND")

	body := profileInput(pen)
	body["bio"] = "hello"
	Expect(t, putProfile(t, author.Token, body), http.StatusOK, "")

	r := Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var pub authorProfile
	r.JSON(t, &pub)
	if pub.PenName != pen || pub.Bio != "hello" || pub.MemberSince == "" {
		t.Fatalf("public profile %+v", pub)
	}

	// signed-out visitors are not served
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+author.User.ID, "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	// unknown id and a plain reader are not authors
	Expect(t, Do(t, http.MethodGet, "/api/authors/no-such-user", reader.Token, nil), http.StatusNotFound, "AUTHOR_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+reader.User.ID, reader.Token, nil), http.StatusNotFound, "AUTHOR_NOT_FOUND")
}

func TestAuthorTurningTheAreaOffHidesButKeepsTheProfile(t *testing.T) {
	author := newAuthor(t, "pause")
	reader := Register(t, UniqueName("fan"), "password")
	pen := UniqueName("pause")
	Expect(t, putProfile(t, author.Token, profileInput(pen)), http.StatusOK, "")

	Expect(t, Do(t, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil), http.StatusNotFound, "AUTHOR_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, "/api/me/author/profile", author.Token, nil), http.StatusForbidden, "NOT_AUTHOR")

	// back on: everything is still there
	Expect(t, Do(t, http.MethodPost, "/api/me/author", author.Token, nil), http.StatusOK, "")
	r := Do(t, http.MethodGet, "/api/me/author/profile", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got authorProfile
	r.JSON(t, &got)
	if got.PenName != pen {
		t.Fatalf("profile lost: %+v", got)
	}
}

func TestAuthorDisabledAccountIsHidden(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "hidden")
	reader := Register(t, UniqueName("fan"), "password")
	Expect(t, putProfile(t, author.Token, profileInput(UniqueName("hidden"))), http.StatusOK, "")

	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil), http.StatusNotFound, "AUTHOR_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, author.User.ID, false), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil), http.StatusOK, "")
}

func TestAuthorProfilesAreBackedUpAndRestored(t *testing.T) {
	admin := AdminToken(t)
	author := newAuthor(t, "backed")
	pen := UniqueName("backed")
	Expect(t, putProfile(t, author.Token, profileInput(pen)), http.StatusOK, "")

	r := Do(t, http.MethodGet, "/api/admin/backup", admin, nil)
	Expect(t, r, http.StatusOK, "")
	backup := r.Body

	// change it after the backup, then restore
	Expect(t, putProfile(t, author.Token, profileInput(UniqueName("changed"))), http.StatusOK, "")
	r = Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			Users          int `json:"users"`
			AuthorProfiles int `json:"authorProfiles"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.AuthorProfiles < 1 {
		t.Fatalf("restore counts %+v", resp.Counts)
	}

	r = Do(t, http.MethodGet, "/api/me/author/profile", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var got authorProfile
	r.JSON(t, &got)
	if got.PenName != pen {
		t.Fatalf("pen name %q after restore, want %q", got.PenName, pen)
	}
}
