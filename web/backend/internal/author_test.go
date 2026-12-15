package internal

import (
	"backend/model"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

const authorProfilePath = "/api/me/author/profile"

func validProfileInput() map[string]any {
	return map[string]any{
		"penName":      "Moon Writer",
		"bio":          "",
		"genres":       []string{},
		"announcement": "",
		"contactEmail": "",
		"links":        []any{},
	}
}

func withField(key string, value any) map[string]any {
	in := validProfileInput()
	in[key] = value
	return in
}

// newAuthorUser registers username and turns the author area on.
func newAuthorUser(t *testing.T, b *backend, username string) model.AuthResponse {
	t.Helper()
	reg := register(t, b, username, "password")
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/author", reg.Token, nil), http.StatusOK, "")
	return reg
}

func putProfile(t *testing.T, b *backend, token string, body any) *httptest.ResponseRecorder {
	t.Helper()
	return doRequest(t, b, http.MethodPut, authorProfilePath, token, body)
}

func expectField(t *testing.T, w *httptest.ResponseRecorder, field string) {
	t.Helper()
	expectStatus(t, w, http.StatusBadRequest, model.ErrCodeInvalidAuthorProfile)
	var e model.ErrorResponse
	_ = json.Unmarshal(w.Body.Bytes(), &e)
	if e.Field != field {
		t.Fatalf("expected field %q, got %s", field, w.Body.String())
	}
}

func TestAuthorProfileRequiresAuthor(t *testing.T) {
	b := newTestBackend(t)
	reader := register(t, b, "reader", "password")

	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)
	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, reader.Token, nil), http.StatusForbidden, model.ErrCodeNotAuthor)
	expectStatus(t, putProfile(t, b, reader.Token, validProfileInput()), http.StatusForbidden, model.ErrCodeNotAuthor)

	// turning the author area on takes effect for the same token at once
	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/author", reader.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, reader.Token, nil), http.StatusNotFound, model.ErrCodeAuthorProfileNotFound)
}

func TestAuthorProfileSave(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")

	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, author.Token, nil), http.StatusNotFound, model.ErrCodeAuthorProfileNotFound)

	// minimal profile: empty arrays come back as [], not null
	w := putProfile(t, b, author.Token, validProfileInput())
	expectStatus(t, w, http.StatusOK, "")
	for _, want := range []string{`"genres":[]`, `"links":[]`} {
		if !strings.Contains(w.Body.String(), want) {
			t.Fatalf("expected %s in %s", want, w.Body.String())
		}
	}
	var first model.AuthorProfile
	_ = json.Unmarshal(w.Body.Bytes(), &first)
	if first.CreatedAt.IsZero() || !first.UpdatedAt.Equal(first.CreatedAt) || first.UserID != author.User.ID {
		t.Fatalf("unexpected first save: %s", w.Body.String())
	}

	// missing arrays (null) are treated as empty
	w = putProfile(t, b, author.Token, map[string]any{"penName": "Moon Writer", "genres": nil})
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"genres":[]`) || !strings.Contains(w.Body.String(), `"links":[]`) {
		t.Fatalf("null arrays not normalized: %s", w.Body.String())
	}

	// full profile, values trimmed
	w = putProfile(t, b, author.Token, map[string]any{
		"penName":      "  月下獨酌  ",
		"bio":          "  hello\nworld  ",
		"genres":       []string{"wuxia", "xianxia"},
		"announcement": " on break ",
		"contactEmail": " me@example.com ",
		"links":        []map[string]string{{"label": " Blog ", "url": " https://example.com/blog "}},
	})
	expectStatus(t, w, http.StatusOK, "")
	var saved model.AuthorProfile
	_ = json.Unmarshal(w.Body.Bytes(), &saved)
	if saved.PenName != "月下獨酌" || saved.Bio != "hello\nworld" || saved.Announcement != "on break" ||
		saved.ContactEmail != "me@example.com" || len(saved.Genres) != 2 || saved.Genres[1] != "xianxia" ||
		len(saved.Links) != 1 || saved.Links[0] != (model.AuthorLink{Label: "Blog", URL: "https://example.com/blog"}) {
		t.Fatalf("values not stored trimmed: %s", w.Body.String())
	}
	if !saved.CreatedAt.Equal(first.CreatedAt) || saved.UpdatedAt.Before(first.UpdatedAt) {
		t.Fatalf("timestamps: first %+v, saved %+v", first, saved)
	}

	w = doRequest(t, b, http.MethodGet, authorProfilePath, author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	var got model.AuthorProfile
	_ = json.Unmarshal(w.Body.Bytes(), &got)
	if got.PenName != saved.PenName || !got.UpdatedAt.Equal(saved.UpdatedAt) {
		t.Fatalf("GET differs from PUT: %s", w.Body.String())
	}

	// malformed body
	expectStatus(t, putProfile(t, b, author.Token, map[string]any{"penName": 5}), http.StatusBadRequest, model.ErrCodeInvalidRequest)
}

func TestAuthorProfileValidation(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")

	link := func(label, url string) []map[string]string {
		return []map[string]string{{"label": label, "url": url}}
	}
	sixLinks := make([]map[string]string, 6)
	for i := range sixLinks {
		sixLinks[i] = map[string]string{"label": "x", "url": "https://x.example"}
	}

	ok := []struct {
		name string
		body map[string]any
	}{
		{"30-rune Chinese pen name", withField("penName", strings.Repeat("書", 30))},
		{"bio of 1000 runes", withField("bio", strings.Repeat("字", 1000))},
		{"announcement of 200 runes", withField("announcement", strings.Repeat("告", 200))},
		{"five genres", withField("genres", []string{"fantasy", "scifi", "wuxia", "romance", "other"})},
		{"plain email", withField("contactEmail", "a.b+c@example.co")},
		{"five links", withField("links", sixLinks[:5])},
		{"30-rune label", withField("links", link(strings.Repeat("標", 30), "http://example.com"))},
		{"300-char url", withField("links", link("x", "https://example.com/"+strings.Repeat("a", 300-len("https://example.com/"))))},
		{"uppercase scheme", withField("links", link("x", "HTTPS://example.com"))},
	}
	for i, tc := range ok {
		t.Run("ok "+tc.name, func(t *testing.T) {
			// distinct pen names so the cases do not depend on each other
			if tc.body["penName"] == "Moon Writer" {
				tc.body["penName"] = "Pen " + string(rune('A'+i))
			}
			expectStatus(t, putProfile(t, b, author.Token, tc.body), http.StatusOK, "")
		})
	}

	bad := []struct {
		name  string
		body  map[string]any
		field string
	}{
		{"empty pen name", withField("penName", ""), "penName"},
		{"blank pen name", withField("penName", "   "), "penName"},
		{"31-rune Chinese pen name", withField("penName", strings.Repeat("書", 31)), "penName"},
		{"bio too long", withField("bio", strings.Repeat("字", 1001)), "bio"},
		{"announcement too long", withField("announcement", strings.Repeat("告", 201)), "announcement"},
		{"six genres", withField("genres", []string{"fantasy", "scifi", "wuxia", "romance", "other", "horror"}), "genres"},
		{"unknown genre", withField("genres", []string{"poetry"}), "genres"},
		{"duplicate genre", withField("genres", []string{"urban", "urban"}), "genres"},
		{"email without at", withField("contactEmail", "not-an-email"), "contactEmail"},
		{"email with display name", withField("contactEmail", "Me <me@example.com>"), "contactEmail"},
		{"email in angle brackets", withField("contactEmail", "<me@example.com>"), "contactEmail"},
		{"six links", withField("links", sixLinks), "links"},
		{"empty label", withField("links", link(" ", "https://example.com")), "links"},
		{"31-rune label", withField("links", link(strings.Repeat("標", 31), "https://example.com")), "links"},
		{"relative url", withField("links", link("x", "/foo")), "links"},
		{"ftp url", withField("links", link("x", "ftp://example.com")), "links"},
		{"javascript url", withField("links", link("x", "javascript:alert(1)")), "links"},
		{"url without host", withField("links", link("x", "https://")), "links"},
		{"301-char url", withField("links", link("x", "https://example.com/"+strings.Repeat("a", 301-len("https://example.com/")))), "links"},
		{"null link", withField("links", []any{nil}), "links"},
	}
	for _, tc := range bad {
		t.Run("bad "+tc.name, func(t *testing.T) {
			expectField(t, putProfile(t, b, author.Token, tc.body), tc.field)
		})
	}

	// several invalid fields: the first in the documented order is named
	multi := map[string]any{
		"penName":      "",
		"bio":          strings.Repeat("x", 1001),
		"genres":       []string{"nope"},
		"announcement": strings.Repeat("x", 201),
		"contactEmail": "bad",
		"links":        sixLinks,
	}
	expectField(t, putProfile(t, b, author.Token, multi), "penName")
	multi["penName"] = "Fine"
	expectField(t, putProfile(t, b, author.Token, multi), "bio")
	multi["bio"] = ""
	expectField(t, putProfile(t, b, author.Token, multi), "announcement")
	multi["announcement"] = ""
	expectField(t, putProfile(t, b, author.Token, multi), "genres")
	multi["genres"] = []string{}
	expectField(t, putProfile(t, b, author.Token, multi), "contactEmail")
	multi["contactEmail"] = ""
	expectField(t, putProfile(t, b, author.Token, multi), "links")
}

func TestAuthorProfilePenNameTaken(t *testing.T) {
	b := newTestBackend(t)
	alice := newAuthorUser(t, b, "alice")
	bob := newAuthorUser(t, b, "bob")

	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Moon Writer")), http.StatusOK, "")
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "moon writer")), http.StatusConflict, model.ErrCodePenNameTaken)
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "  MOON WRITER ")), http.StatusConflict, model.ErrCodePenNameTaken)
	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, bob.Token, nil), http.StatusNotFound, model.ErrCodeAuthorProfileNotFound)

	// re-saving and changing the casing of one's own pen name is fine
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Moon Writer")), http.StatusOK, "")
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "MOON writer")), http.StatusOK, "")

	// renaming frees the old pen name
	expectStatus(t, putProfile(t, b, alice.Token, withField("penName", "Sun Writer")), http.StatusOK, "")
	expectStatus(t, putProfile(t, b, bob.Token, withField("penName", "moon writer")), http.StatusOK, "")
}

func TestAuthorProfileSurvivesDisablingAuthor(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "writer")
	expectStatus(t, putProfile(t, b, author.Token, withField("penName", "Kept")), http.StatusOK, "")

	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, authorProfilePath, author.Token, nil), http.StatusForbidden, model.ErrCodeNotAuthor)
	expectStatus(t, doRequest(t, b, http.MethodGet, "/api/authors/"+author.User.ID, author.Token, nil), http.StatusNotFound, model.ErrCodeAuthorNotFound)

	// the pen name stays reserved while the author area is off
	other := newAuthorUser(t, b, "other")
	expectStatus(t, putProfile(t, b, other.Token, withField("penName", "kept")), http.StatusConflict, model.ErrCodePenNameTaken)

	expectStatus(t, doRequest(t, b, http.MethodPost, "/api/me/author", author.Token, nil), http.StatusOK, "")
	w := doRequest(t, b, http.MethodGet, authorProfilePath, author.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	var p model.AuthorProfile
	_ = json.Unmarshal(w.Body.Bytes(), &p)
	if p.PenName != "Kept" {
		t.Fatalf("profile lost: %s", w.Body.String())
	}
}

func TestPublicAuthorProfile(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "writer")
	reader := register(t, b, "reader", "password")
	noProfile := newAuthorUser(t, b, "noprofile")

	body := withField("penName", "月下獨酌")
	body["genres"] = []string{"wuxia"}
	body["links"] = []map[string]string{{"label": "Blog", "url": "https://example.com"}}
	expectStatus(t, putProfile(t, b, author.Token, body), http.StatusOK, "")

	path := "/api/authors/" + author.User.ID
	expectStatus(t, doRequest(t, b, http.MethodGet, path, "", nil), http.StatusUnauthorized, model.ErrCodeUnauthorized)

	// any signed-in user, author or not
	w := doRequest(t, b, http.MethodGet, path, reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	var pub model.PublicAuthorProfile
	_ = json.Unmarshal(w.Body.Bytes(), &pub)
	if pub.UserID != author.User.ID || pub.PenName != "月下獨酌" || len(pub.Genres) != 1 || len(pub.Links) != 1 ||
		!pub.MemberSince.Equal(author.User.CreatedAt) {
		t.Fatalf("unexpected public profile: %s (user %+v)", w.Body.String(), author.User)
	}
	for _, leaked := range []string{"updatedAt", "createdAt"} {
		if strings.Contains(w.Body.String(), leaked) {
			t.Fatalf("%s in public profile: %s", leaked, w.Body.String())
		}
	}

	// empty arrays are [] here too
	expectStatus(t, putProfile(t, b, author.Token, withField("penName", "月下獨酌")), http.StatusOK, "")
	w = doRequest(t, b, http.MethodGet, path, reader.Token, nil)
	expectStatus(t, w, http.StatusOK, "")
	if !strings.Contains(w.Body.String(), `"genres":[]`) || !strings.Contains(w.Body.String(), `"links":[]`) {
		t.Fatalf("null arrays in public profile: %s", w.Body.String())
	}

	notFound := func(id string) {
		t.Helper()
		expectStatus(t, doRequest(t, b, http.MethodGet, "/api/authors/"+id, reader.Token, nil), http.StatusNotFound, model.ErrCodeAuthorNotFound)
	}
	notFound(reader.User.ID)    // not an author
	notFound(noProfile.User.ID) // author without a profile
	notFound("no-such-user")

	// disabled account
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+author.User.ID+"/status", admin.Token, map[string]bool{"disabled": true}), http.StatusOK, "")
	notFound(author.User.ID)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+author.User.ID+"/status", admin.Token, map[string]bool{"disabled": false}), http.StatusOK, "")
	expectStatus(t, doRequest(t, b, http.MethodGet, path, reader.Token, nil), http.StatusOK, "")

	// author area turned off (disabling revoked the old token: sign in again)
	author = login(t, b, "writer", "password")
	expectStatus(t, doRequest(t, b, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	notFound(author.User.ID)
}
