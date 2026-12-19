// Bookshelf tests (我的書架): adding before and after reading, groups, moving,
// privacy, cascades, inShelf / shelfCount / shelvedBy and backups.
package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type shelfGroup struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	Position int    `json:"position"`
}

type shelfItem struct {
	NovelID               string       `json:"novelId"`
	GroupID               string       `json:"groupId"`
	AddedAt               string       `json:"addedAt"`
	Available             bool         `json:"available"`
	Title                 string       `json:"title"`
	AuthorID              string       `json:"authorId"`
	AuthorName            string       `json:"authorName"`
	AuthorLevel           levelSummary `json:"authorLevel"`
	PublishedChapterCount int          `json:"publishedChapterCount"`
	ChaptersRead          int          `json:"chaptersRead"`
	UnreadCount           int          `json:"unreadCount"`
	LastChapterID         string       `json:"lastChapterId"`
	LastChapterTitle      string       `json:"lastChapterTitle"`
	LastReadAt            string       `json:"lastReadAt"`
	NextChapterID         string       `json:"nextChapterId"`
	ResumeChapterID       string       `json:"resumeChapterId"`
	ResumeProgress        float64      `json:"resumeProgress"`
	LastActivityAt        string       `json:"lastActivityAt"`
}

type shelf struct {
	Groups  []shelfGroup `json:"groups"`
	Entries []shelfItem  `json:"entries"`
}

type shelfDetail struct {
	ShelfCount   int    `json:"shelfCount"`
	InShelf      bool   `json:"inShelf"`
	ShelfGroupID string `json:"shelfGroupId"`
}

func shelfNovelPath(novelID string) string { return "/api/me/shelf/novels/" + novelID }
func shelfGroupPath(groupID string) string { return "/api/me/shelf/groups/" + groupID }

func getShelf(t *testing.T, token string) shelf {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/shelf", token, nil)
	Expect(t, r, http.StatusOK, "")
	var s shelf
	r.JSON(t, &s)
	if s.Groups == nil || s.Entries == nil {
		t.Fatalf("shelf without groups or entries: %s", r.Body)
	}
	return s
}

// shelve puts novelID on the shelf in groupID ("" = no body, ungrouped) and
// expects status.
func shelve(t *testing.T, token, novelID, groupID string, status int) shelfItem {
	t.Helper()
	var body any
	if groupID != "" {
		body = map[string]string{"groupId": groupID}
	}
	r := Do(t, http.MethodPut, shelfNovelPath(novelID), token, body)
	Expect(t, r, status, "")
	var item shelfItem
	r.JSON(t, &item)
	return item
}

func createShelfGroup(t *testing.T, token, name string) shelfGroup {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/me/shelf/groups", token, map[string]string{"name": name})
	Expect(t, r, http.StatusCreated, "")
	var g shelfGroup
	r.JSON(t, &g)
	return g
}

func shelfDetailOf(t *testing.T, token, novelID string) shelfDetail {
	t.Helper()
	r := Do(t, http.MethodGet, publicNovelPath(novelID, ""), token, nil)
	Expect(t, r, http.StatusOK, "")
	var d shelfDetail
	r.JSON(t, &d)
	return d
}

func entryOf(t *testing.T, s shelf, novelID string) shelfItem {
	t.Helper()
	for _, e := range s.Entries {
		if e.NovelID == novelID {
			return e
		}
	}
	t.Fatalf("novel %s not on the shelf: %+v", novelID, s.Entries)
	return shelfItem{}
}

func TestShelfAddBeforeAndAfterReading(t *testing.T) {
	author, first, firstChapters := listedStatsNovel(t, "shelfbefore", 12)
	penName := UniqueName("書架筆名")
	Expect(t, putProfile(t, author.Token, profileInput(penName)), http.StatusOK, "")
	_, second, secondChapters := listedStatsNovel(t, "shelfafter", 10)
	reader := Register(t, UniqueName("shelfreader"), "password")

	if s := getShelf(t, reader.Token); len(s.Groups) != 0 || len(s.Entries) != 0 {
		t.Fatalf("a new member's shelf is not empty: %+v", s)
	}

	// before reading: nothing read, the next chapter is the first one
	item := shelve(t, reader.Token, first.ID, "", http.StatusCreated)
	if !item.Available || item.Title != first.Title || item.AuthorID != author.User.ID || item.AuthorName != penName ||
		item.GroupID != "" || item.PublishedChapterCount != 10 || item.ChaptersRead != 0 || item.UnreadCount != 10 ||
		item.NextChapterID != firstChapters[0].ID || item.LastChapterID != "" || item.LastReadAt != "" || item.AddedAt == "" {
		t.Fatalf("added before reading: %+v", item)
	}
	// idempotent: the same again is 200 and changes nothing
	again := shelve(t, reader.Token, first.ID, "", http.StatusOK)
	if again.AddedAt != item.AddedAt || again.GroupID != "" {
		t.Fatalf("added twice: %+v", again)
	}

	// after reading: the progress is there
	Expect(t, readChapter(t, reader.Token, second.ID, secondChapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, second.ID, secondChapters[1].ID), http.StatusNoContent, "")
	item = shelve(t, reader.Token, second.ID, "", http.StatusCreated)
	if item.ChaptersRead != 2 || item.UnreadCount != 8 || item.LastChapterID != secondChapters[1].ID ||
		item.LastChapterTitle == "" || item.LastReadAt == "" || item.NextChapterID != secondChapters[2].ID {
		t.Fatalf("added after reading: %+v", item)
	}

	// most recently active first: the novel just read, then the other
	s := getShelf(t, reader.Token)
	if len(s.Entries) != 2 || s.Entries[0].NovelID != second.ID || s.Entries[1].NovelID != first.ID {
		t.Fatalf("order %+v", s.Entries)
	}
	// reading the other one moves it to the top, and the shelf follows the progress
	Expect(t, readChapter(t, reader.Token, first.ID, firstChapters[0].ID), http.StatusNoContent, "")
	s = getShelf(t, reader.Token)
	if s.Entries[0].NovelID != first.ID || s.Entries[0].ChaptersRead != 1 || s.Entries[0].UnreadCount != 9 ||
		s.Entries[0].NextChapterID != firstChapters[1].ID {
		t.Fatalf("after reading the first novel: %+v", s.Entries)
	}
	// newly published chapters are unread
	publishChaptersOf(t, author.Token, first.ID, firstChapters[10:12])
	if e := entryOf(t, getShelf(t, reader.Token), first.ID); e.PublishedChapterCount != 12 || e.UnreadCount != 11 {
		t.Fatalf("after publishing two more: %+v", e)
	}

	// everything read: no next chapter
	for _, c := range secondChapters {
		Expect(t, readChapter(t, reader.Token, second.ID, c.ID), http.StatusNoContent, "")
	}
	if e := entryOf(t, getShelf(t, reader.Token), second.ID); e.UnreadCount != 0 || e.NextChapterID != "" || e.ChaptersRead != 10 {
		t.Fatalf("all read: %+v", e)
	}

	// remove
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(first.ID), reader.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(first.ID), reader.Token, nil), http.StatusNotFound, "SHELF_ENTRY_NOT_FOUND")
	if s := getShelf(t, reader.Token); len(s.Entries) != 1 || s.Entries[0].NovelID != second.ID {
		t.Fatalf("after remove: %+v", s.Entries)
	}
}

// publishChaptersOf submits, approves and publishes chapters (after the
// first 10).
func publishChaptersOf(t *testing.T, authorToken, novelID string, chapters []chapter) {
	t.Helper()
	reviewer := newReviewer(t)
	sub := mustSubmit(t, authorToken, novelID, chapterIDs(chapters))
	Expect(t, decide(t, reviewer.Token, sub.ID, approvals(chapterIDs(chapters))...), http.StatusOK, "")
	Expect(t, publishChapters(t, authorToken, novelID, chapterIDs(chapters)), http.StatusOK, "")
}

func TestShelfGroupCRUD(t *testing.T) {
	reader := Register(t, UniqueName("shelfgroups"), "password")
	fantasy := createShelfGroup(t, reader.Token, "  奇幻  ")
	later := createShelfGroup(t, reader.Token, "Later")
	if fantasy.Name != "奇幻" || fantasy.Position != 0 || later.Position != 1 || fantasy.ID == "" {
		t.Fatalf("groups %+v %+v", fantasy, later)
	}

	// names: 1 to 30 characters after trimming, unique case-insensitively
	for _, bad := range []string{"", "   ", strings.Repeat("字", 31), "a\nb"} {
		r := Do(t, http.MethodPost, "/api/me/shelf/groups", reader.Token, map[string]string{"name": bad})
		Expect(t, r, http.StatusBadRequest, "INVALID_SHELF")
		checkField(t, r, "name")
	}
	createShelfGroup(t, reader.Token, strings.Repeat("字", 30))
	Expect(t, Do(t, http.MethodPost, "/api/me/shelf/groups", reader.Token, map[string]string{"name": "later"}), http.StatusConflict, "SHELF_GROUP_EXISTS")
	Expect(t, Do(t, http.MethodPost, "/api/me/shelf/groups", reader.Token, map[string]string{}), http.StatusBadRequest, "INVALID_SHELF")

	// rename
	r := Do(t, http.MethodPut, shelfGroupPath(later.ID), reader.Token, map[string]string{"name": "待讀"})
	Expect(t, r, http.StatusOK, "")
	var renamed shelfGroup
	r.JSON(t, &renamed)
	if renamed.Name != "待讀" || renamed.ID != later.ID || renamed.Position != 1 {
		t.Fatalf("renamed %+v", renamed)
	}
	Expect(t, Do(t, http.MethodPut, shelfGroupPath(later.ID), reader.Token, map[string]string{"name": "待讀"}), http.StatusOK, "")
	Expect(t, Do(t, http.MethodPut, shelfGroupPath(later.ID), reader.Token, map[string]string{"name": "奇幻"}), http.StatusConflict, "SHELF_GROUP_EXISTS")
	Expect(t, Do(t, http.MethodPut, shelfGroupPath(later.ID), reader.Token, map[string]string{"name": " "}), http.StatusBadRequest, "INVALID_SHELF")
	Expect(t, Do(t, http.MethodPut, shelfGroupPath("nope"), reader.Token, map[string]string{"name": "x"}), http.StatusNotFound, "SHELF_GROUP_NOT_FOUND")

	// reorder: every group once
	s := getShelf(t, reader.Token)
	if len(s.Groups) != 3 || s.Groups[0].ID != fantasy.ID || s.Groups[1].ID != later.ID {
		t.Fatalf("groups %+v", s.Groups)
	}
	third := s.Groups[2].ID
	r = Do(t, http.MethodPut, "/api/me/shelf/groups/order", reader.Token, map[string]any{"groupIds": []string{third, fantasy.ID, later.ID}})
	Expect(t, r, http.StatusOK, "")
	var ordered []shelfGroup
	r.JSON(t, &ordered)
	if len(ordered) != 3 || ordered[0].ID != third || ordered[0].Position != 0 || ordered[2].ID != later.ID {
		t.Fatalf("reordered %+v", ordered)
	}
	for _, ids := range [][]string{{third, fantasy.ID}, {third, fantasy.ID, fantasy.ID}, {third, fantasy.ID, "nope"}, {}} {
		Expect(t, Do(t, http.MethodPut, "/api/me/shelf/groups/order", reader.Token, map[string]any{"groupIds": ids}), http.StatusConflict, "SHELF_ORDER_MISMATCH")
	}
	Expect(t, Do(t, http.MethodPut, "/api/me/shelf/groups/order", reader.Token, map[string]any{}), http.StatusBadRequest, "INVALID_REQUEST")
	if s := getShelf(t, reader.Token); s.Groups[0].ID != third || s.Groups[1].ID != fantasy.ID || s.Groups[2].ID != later.ID {
		t.Fatalf("stored order %+v", s.Groups)
	}

	// delete
	Expect(t, Do(t, http.MethodDelete, shelfGroupPath(fantasy.ID), reader.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, shelfGroupPath(fantasy.ID), reader.Token, nil), http.StatusNotFound, "SHELF_GROUP_NOT_FOUND")
	if s := getShelf(t, reader.Token); len(s.Groups) != 2 || s.Groups[0].ID != third || s.Groups[1].ID != later.ID || s.Groups[1].Position != 1 {
		t.Fatalf("after delete %+v", s.Groups)
	}
	// the name is free again
	createShelfGroup(t, reader.Token, "奇幻")
}

func TestShelfGroupLimit(t *testing.T) {
	reader := Register(t, UniqueName("shelflimit"), "password")
	for i := range 50 {
		createShelfGroup(t, reader.Token, fmt.Sprintf("分組 %d", i+1))
	}
	Expect(t, Do(t, http.MethodPost, "/api/me/shelf/groups", reader.Token, map[string]string{"name": "one more"}), http.StatusConflict, "SHELF_LIMIT")
	// the limit is per member
	createShelfGroup(t, Register(t, UniqueName("shelflimit2"), "password").Token, "one more")
}

func TestShelfMoveBetweenGroupsAndDeleteGroup(t *testing.T) {
	_, nv, _ := listedStatsNovel(t, "shelfmove", 10)
	_, other, _ := listedStatsNovel(t, "shelfmove2", 10)
	reader := Register(t, UniqueName("shelfmover"), "password")
	stranger := Register(t, UniqueName("shelfstranger"), "password")
	a := createShelfGroup(t, reader.Token, "A")
	b := createShelfGroup(t, reader.Token, "B")
	foreign := createShelfGroup(t, stranger.Token, "Foreign")

	// add straight into a group
	item := shelve(t, reader.Token, nv.ID, a.ID, http.StatusCreated)
	if item.GroupID != a.ID {
		t.Fatalf("added into A: %+v", item)
	}
	// move: 200, AddedAt kept
	moved := shelve(t, reader.Token, nv.ID, b.ID, http.StatusOK)
	if moved.GroupID != b.ID || moved.AddedAt != item.AddedAt {
		t.Fatalf("moved to B: %+v", moved)
	}
	// an empty groupId (or no body) means ungrouped
	r := Do(t, http.MethodPut, shelfNovelPath(nv.ID), reader.Token, map[string]string{"groupId": ""})
	Expect(t, r, http.StatusOK, "")
	var ungrouped shelfItem
	r.JSON(t, &ungrouped)
	if ungrouped.GroupID != "" {
		t.Fatalf("ungrouped %+v", ungrouped)
	}
	shelve(t, reader.Token, nv.ID, a.ID, http.StatusOK)
	shelve(t, reader.Token, nv.ID, "", http.StatusOK)
	if e := entryOf(t, getShelf(t, reader.Token), nv.ID); e.GroupID != "" {
		t.Fatalf("no body did not ungroup: %+v", e)
	}

	// unknown groups and other members' groups are refused, also when adding
	for _, g := range []string{"nope", foreign.ID} {
		r := Do(t, http.MethodPut, shelfNovelPath(nv.ID), reader.Token, map[string]string{"groupId": g})
		Expect(t, r, http.StatusBadRequest, "INVALID_SHELF")
		checkField(t, r, "groupId")
		r = Do(t, http.MethodPut, shelfNovelPath(other.ID), reader.Token, map[string]string{"groupId": g})
		Expect(t, r, http.StatusBadRequest, "INVALID_SHELF")
	}
	if s := getShelf(t, reader.Token); len(s.Entries) != 1 {
		t.Fatalf("a refused add added: %+v", s.Entries)
	}

	// deleting a group ungroups its novels, the others stay
	shelve(t, reader.Token, nv.ID, a.ID, http.StatusOK)
	shelve(t, reader.Token, other.ID, b.ID, http.StatusCreated)
	Expect(t, Do(t, http.MethodDelete, shelfGroupPath(a.ID), reader.Token, nil), http.StatusNoContent, "")
	s := getShelf(t, reader.Token)
	if len(s.Entries) != 2 || entryOf(t, s, nv.ID).GroupID != "" || entryOf(t, s, other.ID).GroupID != b.ID {
		t.Fatalf("after deleting A: %+v", s.Entries)
	}
	if d := shelfDetailOf(t, reader.Token, other.ID); !d.InShelf || d.ShelfGroupID != b.ID {
		t.Fatalf("detail %+v", d)
	}
}

func TestShelfOnlyListedNovels(t *testing.T) {
	author := newAuthor(t, "shelfunlisted")
	draft, _ := novelWithChapters(t, author.Token, "未上架", 3)
	reader := Register(t, UniqueName("shelfunlistedreader"), "password")
	Expect(t, Do(t, http.MethodPut, shelfNovelPath(draft.ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	// not even its author can shelve it before it is listed
	Expect(t, Do(t, http.MethodPut, shelfNovelPath(draft.ID), author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodPut, shelfNovelPath("no-such-novel"), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(draft.ID), reader.Token, nil), http.StatusNotFound, "SHELF_ENTRY_NOT_FOUND")
	if s := getShelf(t, reader.Token); len(s.Entries) != 0 {
		t.Fatalf("shelf %+v", s.Entries)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me/shelf", "", nil), http.StatusUnauthorized, "")
}

func TestShelfIsPrivate(t *testing.T) {
	_, nv, _ := listedStatsNovel(t, "shelfprivate", 10)
	owner := Register(t, UniqueName("shelfowner"), "password")
	other := Register(t, UniqueName("shelfother"), "password")
	g := createShelfGroup(t, owner.Token, "私人")
	shelve(t, owner.Token, nv.ID, g.ID, http.StatusCreated)

	if s := getShelf(t, other.Token); len(s.Groups) != 0 || len(s.Entries) != 0 {
		t.Fatalf("another member sees %+v", s)
	}
	if d := shelfDetailOf(t, other.Token, nv.ID); d.InShelf || d.ShelfGroupID != "" || d.ShelfCount != 1 {
		t.Fatalf("detail for another member %+v", d)
	}
	Expect(t, Do(t, http.MethodPut, shelfGroupPath(g.ID), other.Token, map[string]string{"name": "mine"}), http.StatusNotFound, "SHELF_GROUP_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, shelfGroupPath(g.ID), other.Token, nil), http.StatusNotFound, "SHELF_GROUP_NOT_FOUND")
	Expect(t, Do(t, http.MethodPut, "/api/me/shelf/groups/order", other.Token, map[string]any{"groupIds": []string{g.ID}}), http.StatusConflict, "SHELF_ORDER_MISMATCH")
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), other.Token, nil), http.StatusNotFound, "SHELF_ENTRY_NOT_FOUND")
	// the owner's shelf is untouched
	if s := getShelf(t, owner.Token); len(s.Groups) != 1 || len(s.Entries) != 1 || s.Groups[0].Name != "私人" {
		t.Fatalf("owner's shelf %+v", s)
	}
}

func TestShelfInShelfOnNovelDetail(t *testing.T) {
	_, nv, _ := listedStatsNovel(t, "shelfdetail", 10)
	reader := Register(t, UniqueName("shelfdetailreader"), "password")
	if d := shelfDetailOf(t, reader.Token, nv.ID); d.InShelf || d.ShelfGroupID != "" || d.ShelfCount != 0 {
		t.Fatalf("before %+v", d)
	}
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)
	if d := shelfDetailOf(t, reader.Token, nv.ID); !d.InShelf || d.ShelfGroupID != "" || d.ShelfCount != 1 {
		t.Fatalf("ungrouped %+v", d)
	}
	g := createShelfGroup(t, reader.Token, "連載中")
	shelve(t, reader.Token, nv.ID, g.ID, http.StatusOK)
	if d := shelfDetailOf(t, reader.Token, nv.ID); !d.InShelf || d.ShelfGroupID != g.ID {
		t.Fatalf("grouped %+v", d)
	}
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), reader.Token, nil), http.StatusNoContent, "")
	if d := shelfDetailOf(t, reader.Token, nv.ID); d.InShelf || d.ShelfCount != 0 {
		t.Fatalf("after remove %+v", d)
	}
}

func TestShelfCountsAndShelvedBy(t *testing.T) {
	author, nv, _ := listedStatsNovel(t, "shelfcounts", 10)
	_, other, _ := listedStatsNovel(t, "shelfcountsother", 10)
	r1 := Register(t, UniqueName("shelfcount1"), "password")
	r2 := Register(t, UniqueName("shelfcount2"), "password")
	shelve(t, r1.Token, nv.ID, "", http.StatusCreated)
	shelve(t, r2.Token, nv.ID, "", http.StatusCreated)
	shelve(t, r2.Token, other.ID, "", http.StatusCreated)
	// one's own novel can be shelved too
	own := shelve(t, author.Token, nv.ID, "", http.StatusCreated)
	if !own.Available || own.ChaptersRead != 0 {
		t.Fatalf("own novel %+v", own)
	}

	// the public count is every member with it on their shelf
	if d := shelfDetailOf(t, r1.Token, nv.ID); d.ShelfCount != 3 {
		t.Fatalf("detail shelfCount %d", d.ShelfCount)
	}
	page := explore(t, r1.Token, "?q="+url.QueryEscape(nv.Title))
	var raw struct {
		Items []struct {
			ID         string `json:"id"`
			ShelfCount int    `json:"shelfCount"`
		} `json:"items"`
	}
	r := Do(t, http.MethodGet, "/api/novels?q="+url.QueryEscape(nv.Title), r1.Token, nil)
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &raw)
	if len(page.Items) != 1 || len(raw.Items) != 1 || raw.Items[0].ID != nv.ID || raw.Items[0].ShelfCount != 3 {
		t.Fatalf("explore shelfCount %s", r.Body)
	}

	// the author's stats count other members only
	var stats struct {
		Author struct {
			ShelvedBy int `json:"shelvedBy"`
			TopNovels []struct {
				NovelID    string `json:"novelId"`
				Readers    int    `json:"readers"`
				ShelfCount int    `json:"shelfCount"`
			} `json:"topNovels"`
		} `json:"author"`
	}
	r = Do(t, http.MethodGet, "/api/me/stats", author.Token, nil)
	Expect(t, r, http.StatusOK, "")
	r.JSON(t, &stats)
	if stats.Author.ShelvedBy != 2 {
		t.Fatalf("shelvedBy %d: %s", stats.Author.ShelvedBy, r.Body)
	}
	// a novel without readers but on shelves is among the top novels
	if len(stats.Author.TopNovels) != 1 || stats.Author.TopNovels[0].NovelID != nv.ID ||
		stats.Author.TopNovels[0].ShelfCount != 2 || stats.Author.TopNovels[0].Readers != 0 {
		t.Fatalf("topNovels %s", r.Body)
	}

	// removing lowers the counts
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), r1.Token, nil), http.StatusNoContent, "")
	if d := shelfDetailOf(t, r2.Token, nv.ID); d.ShelfCount != 2 {
		t.Fatalf("after remove shelfCount %d", d.ShelfCount)
	}
}

func TestShelfNovelDeleteCascades(t *testing.T) {
	author, nv, _ := listedStatsNovel(t, "shelfcascade", 10)
	_, keep, _ := listedStatsNovel(t, "shelfcascadekeep", 10)
	reader := Register(t, UniqueName("shelfcascadereader"), "password")
	g := createShelfGroup(t, reader.Token, "會被刪")
	shelve(t, reader.Token, nv.ID, g.ID, http.StatusCreated)
	shelve(t, reader.Token, keep.ID, "", http.StatusCreated)
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, author.Token, nil), http.StatusNoContent, "")
	s := getShelf(t, reader.Token)
	if len(s.Entries) != 1 || s.Entries[0].NovelID != keep.ID || len(s.Groups) != 1 {
		t.Fatalf("after the novel was deleted: %+v", s)
	}
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), reader.Token, nil), http.StatusNotFound, "SHELF_ENTRY_NOT_FOUND")
}

func TestShelfDisabledAuthorStaysUnavailable(t *testing.T) {
	admin := AdminToken(t)
	author, nv, _ := listedStatsNovel(t, "shelfdisabled", 10)
	reader := Register(t, UniqueName("shelfdisabledreader"), "password")
	g := createShelfGroup(t, reader.Token, "停權")
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)
	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	t.Cleanup(func() { SetDisabled(t, admin, author.User.ID, false) })

	e := entryOf(t, getShelf(t, reader.Token), nv.ID)
	if e.Available || e.Title != nv.Title || e.AuthorName != "" || e.NextChapterID != "" {
		t.Fatalf("unavailable entry %+v", e)
	}
	// it can still be moved and removed
	if moved := shelve(t, reader.Token, nv.ID, g.ID, http.StatusOK); moved.GroupID != g.ID || moved.Available {
		t.Fatalf("moved %+v", moved)
	}
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), reader.Token, nil), http.StatusNoContent, "")
	// but not added again
	Expect(t, Do(t, http.MethodPut, shelfNovelPath(nv.ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestShelfBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	_, nv, _ := listedStatsNovel(t, "shelfbackup", 10)
	readerName := UniqueName("shelfbackupreader")
	reader := Register(t, readerName, "password")
	g := createShelfGroup(t, reader.Token, "備份")
	shelve(t, reader.Token, nv.ID, g.ID, http.StatusCreated)
	want := getShelf(t, reader.Token)

	backup := download(t, admin)
	files := readZip(t, backup)
	raw, ok := files["data/shelf.json"]
	if !ok {
		t.Fatal("backup without data/shelf.json")
	}
	var data struct {
		Groups []struct {
			ID     string `json:"id"`
			UserID string `json:"userId"`
			Name   string `json:"name"`
		} `json:"groups"`
		Entries []struct {
			UserID  string `json:"userId"`
			NovelID string `json:"novelId"`
			GroupID string `json:"groupId"`
		} `json:"entries"`
	}
	if err := json.Unmarshal(raw, &data); err != nil {
		t.Fatalf("shelf.json: %v", err)
	}
	foundGroup, foundEntry := false, false
	for _, sg := range data.Groups {
		foundGroup = foundGroup || (sg.ID == g.ID && sg.UserID == reader.User.ID && sg.Name == "備份")
	}
	for _, e := range data.Entries {
		foundEntry = foundEntry || (e.UserID == reader.User.ID && e.NovelID == nv.ID && e.GroupID == g.ID)
	}
	if !foundGroup || !foundEntry {
		t.Fatalf("shelf.json lacks the reader's shelf: %s", raw)
	}
	var manifest struct {
		Counts struct {
			ShelfGroups  *int `json:"shelfGroups"`
			ShelfEntries *int `json:"shelfEntries"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.ShelfGroups == nil ||
		*manifest.Counts.ShelfGroups != len(data.Groups) || manifest.Counts.ShelfEntries == nil || *manifest.Counts.ShelfEntries != len(data.Entries) {
		t.Fatalf("manifest counts %s", files["manifest.json"])
	}

	// changes after the backup are undone by the restore
	Expect(t, Do(t, http.MethodDelete, shelfGroupPath(g.ID), reader.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, shelfNovelPath(nv.ID), reader.Token, nil), http.StatusNoContent, "")
	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			ShelfGroups  *int `json:"shelfGroups"`
			ShelfEntries *int `json:"shelfEntries"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.ShelfGroups == nil || *resp.Counts.ShelfGroups != len(data.Groups) || resp.Counts.ShelfEntries == nil || *resp.Counts.ShelfEntries != len(data.Entries) {
		t.Fatalf("restored counts %s", r.Body)
	}
	reader = Login(t, readerName, "password")
	got := getShelf(t, reader.Token)
	if len(got.Groups) != len(want.Groups) || len(got.Entries) != len(want.Entries) ||
		got.Groups[0].ID != g.ID || got.Entries[0].GroupID != g.ID || got.Entries[0].AddedAt != want.Entries[0].AddedAt {
		t.Fatalf("restored shelf %+v, want %+v", got, want)
	}
	if d := shelfDetailOf(t, reader.Token, nv.ID); !d.InShelf || d.ShelfGroupID != g.ID {
		t.Fatalf("restored detail %+v", d)
	}

	// an entry in a group of another member is refused, nothing changes
	entries := map[string]string{}
	for name, data := range files {
		entries[name] = string(data)
	}
	var doc map[string][]map[string]any
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}
	for _, e := range doc["entries"] {
		if e["userId"] == reader.User.ID {
			e["groupId"] = "ghost-group"
		}
	}
	bad, _ := json.Marshal(doc)
	entries["data/shelf.json"] = string(bad)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", buildZip(t, entries)), http.StatusBadRequest, "INVALID_BACKUP")
	// a count that does not match is refused too
	entries["data/shelf.json"] = string(raw)
	entries["manifest.json"] = strings.Replace(string(files["manifest.json"]), `"shelfGroups": `, `"shelfGroups": 9`, 1)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", buildZip(t, entries)), http.StatusBadRequest, "INVALID_BACKUP")
	if again := getShelf(t, reader.Token); len(again.Entries) != len(want.Entries) || again.Entries[0].GroupID != g.ID {
		t.Fatalf("a refused restore changed the shelf: %+v", again)
	}
}
