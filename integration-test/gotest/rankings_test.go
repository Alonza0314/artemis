// Rankings tests (排行區): GET /api/rankings/authors and /api/rankings/readers
// list members by level points with only rank, public name and level, never
// a username; GET /api/rankings/novels (書月榜) lists novels by readers. Also checks that the other answers other members see carry no
// username. scripts/rankings.sh runs them on a fresh stack.
package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type rankingEntry struct {
	Rank     int          `json:"rank"`
	Name     string       `json:"name"`
	Level    levelSummary `json:"level"`
	AuthorID string       `json:"authorId"`
	IsMe     bool         `json:"isMe"`
}

type rankingPage struct {
	Track    string         `json:"track"`
	Items    []rankingEntry `json:"items"`
	Total    int            `json:"total"`
	Page     int            `json:"page"`
	PageSize int            `json:"pageSize"`
	Me       struct {
		Rank  *int         `json:"rank"`
		Level levelSummary `json:"level"`
	} `json:"me"`
}

// getRanking answers the ranking (authors or readers) as the member behind
// token, with its raw body.
func getRanking(t *testing.T, token, which, query string) (rankingPage, string) {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/rankings/"+which+query, token, nil)
	Expect(t, r, http.StatusOK, "")
	var p rankingPage
	r.JSON(t, &p)
	return p, string(r.Body)
}

// noUsernames fails when body has a username field or any of the usernames.
func noUsernames(t *testing.T, what, body string, users ...AuthResponse) {
	t.Helper()
	if strings.Contains(body, `"username"`) {
		t.Fatalf("%s has a username field: %s", what, body)
	}
	for _, u := range users {
		if strings.Contains(body, u.User.Username) {
			t.Fatalf("%s shows the username %q: %s", what, u.User.Username, body)
		}
	}
}

// noUserIDs fails when an entry of the reader ranking carries any id.
func noReaderIDs(t *testing.T, body string, users ...AuthResponse) {
	t.Helper()
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		t.Fatal(err)
	}
	for _, it := range raw.Items {
		for k := range it {
			switch k {
			case "rank", "name", "level", "isMe":
			default:
				t.Fatalf("reader ranking row has %q: %s", k, body)
			}
		}
	}
	for _, u := range users {
		if strings.Contains(body, u.User.ID) {
			t.Fatalf("reader ranking shows the id of %s: %s", u.User.DisplayName, body)
		}
	}
}

// namedReader registers a member with a display name.
func namedReader(t *testing.T, prefix, displayName string) AuthResponse {
	t.Helper()
	r := Do(t, http.MethodPost, "/api/register", "", map[string]any{"username": UniqueName(prefix), "password": "password", "displayName": displayName, "acceptTerms": true})
	Expect(t, r, http.StatusCreated, "")
	auth := r.Auth(t)
	return auth
}

func rowOf(p rankingPage, name string) *rankingEntry {
	for i := range p.Items {
		if p.Items[i].Name == name {
			return &p.Items[i]
		}
	}
	return nil
}

func TestRankingsReaders(t *testing.T) {
	author, _, nv, chapters := levelNovel(t, "rkreadnovel", 10, true)
	tag := UniqueName("讀")
	r1 := namedReader(t, "rkr1", tag+"一號")
	r2 := namedReader(t, "rkr2", tag+"二號")
	// no display name: it defaults to the username, which is never shown
	r3 := Register(t, UniqueName("rkr3"), "password")
	idle := namedReader(t, "rkidle", tag+"零分")

	// r1: two chapters (10 + 10) and a reading day (20) = 40; r2 and r3: 30,
	// r2 first; idle: nothing
	Expect(t, readChapter(t, r1.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, r1.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, r2.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, r3.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")

	p, body := getRanking(t, r2.Token, "readers", "")
	if p.Track != "reader" || p.Page != 1 || p.PageSize != 50 || p.Total != len(p.Items) {
		t.Fatalf("reader ranking %s", body)
	}
	// the stack is fresh for this area, but other tests may have readers:
	// compare our members among themselves
	var mine []rankingEntry
	for _, it := range p.Items {
		if it.Name == r1.User.DisplayName || it.Name == r2.User.DisplayName || it.Name == "" {
			mine = append(mine, it)
		}
	}
	if len(mine) != 3 || mine[0].Name != r1.User.DisplayName || mine[1].Name != r2.User.DisplayName || mine[2].Name != "" {
		t.Fatalf("order %+v", mine)
	}
	if mine[0].Level.Points != 40 || mine[1].Level.Points != 30 || mine[2].Level.Points != 30 || mine[1].Level.Headline.Tier != "newMoon" {
		t.Fatalf("levels %+v", mine)
	}
	// equal points share a rank
	if mine[1].Rank != mine[2].Rank || mine[0].Rank >= mine[1].Rank {
		t.Fatalf("ranks %+v", mine)
	}
	if !mine[1].IsMe || mine[0].IsMe || mine[2].IsMe || p.Me.Rank == nil || *p.Me.Rank != mine[1].Rank || p.Me.Level.Points != 30 {
		t.Fatalf("me %s", body)
	}
	if rowOf(p, idle.User.DisplayName) != nil {
		t.Fatalf("a member without points is ranked: %s", body)
	}
	noUsernames(t, "reader ranking", body, author, r1, r2, r3, idle)
	noReaderIDs(t, body, author, r1, r2, r3, idle)

	// not ranked: no rank, the own level still there
	p, body = getRanking(t, idle.Token, "readers", "")
	if p.Me.Rank != nil || p.Me.Level.Points != 0 || strings.Contains(body, `"rank":null`) {
		t.Fatalf("idle me %s", body)
	}
	for _, it := range p.Items {
		if it.IsMe {
			t.Fatalf("idle has a row: %s", body)
		}
	}

	// paging: one per page
	all, _ := getRanking(t, r1.Token, "readers", "")
	p, _ = getRanking(t, r1.Token, "readers", "?page=2&pageSize=1")
	if p.Page != 2 || p.PageSize != 1 || p.Total != all.Total || len(p.Items) != 1 || p.Items[0] != withMe(all.Items[1], false) {
		t.Fatalf("page 2 %+v, all %+v", p, all.Items)
	}
	if p, _ := getRanking(t, r1.Token, "readers", fmt.Sprintf("?page=%d", all.Total+5)); len(p.Items) != 0 || p.Items == nil {
		t.Fatalf("past the end %+v", p)
	}

	// a display name of its own makes r3 public; a disabled account leaves
	name3 := tag + "三號"
	Expect(t, Do(t, http.MethodPatch, "/api/me", r3.Token, map[string]string{"displayName": name3}), http.StatusOK, "")
	Expect(t, SetDisabled(t, AdminToken(t), r1.User.ID, true), http.StatusOK, "")
	p, body = getRanking(t, r2.Token, "readers", "")
	if rowOf(p, r1.User.DisplayName) != nil || rowOf(p, name3) == nil || rowOf(p, name3).Rank != rowOf(p, r2.User.DisplayName).Rank {
		t.Fatalf("after disabling r1 / naming r3: %s", body)
	}
	Expect(t, SetDisabled(t, AdminToken(t), r1.User.ID, false), http.StatusOK, "")
}

func withMe(e rankingEntry, me bool) rankingEntry {
	e.IsMe = me
	return e
}

func TestRankingsAuthors(t *testing.T) {
	a, _, nvA, chaptersA := levelNovel(t, "rkauthora", 10, true)
	b, _, _, _ := levelNovel(t, "rkauthorb", 10, true)
	penA := UniqueName("月下甲")
	Expect(t, putProfile(t, a.Token, profileInput(penA)), http.StatusOK, "")
	// a new reader of a's novel: +30 for a, so a is ahead of b
	reader := Register(t, UniqueName("rkareader"), "password")
	Expect(t, readChapter(t, reader.Token, nvA.ID, chaptersA[0].ID), http.StatusNoContent, "")

	// b has author points but no author profile: not ranked
	p, body := getRanking(t, b.Token, "authors", "")
	rowA := rowOf(p, penA)
	if p.Track != "author" || rowA == nil || rowA.AuthorID != a.User.ID || rowA.IsMe || rowA.Level.Points != authorPoints(t, a.Token) {
		t.Fatalf("author ranking %s", body)
	}
	if p.Me.Rank != nil || p.Me.Level.Points != authorPoints(t, b.Token) || p.Me.Level.Points == 0 {
		t.Fatalf("b without a profile %s", body)
	}
	for _, it := range p.Items {
		if it.AuthorID == b.User.ID || it.AuthorID == "" {
			t.Fatalf("row %+v in %s", it, body)
		}
	}
	noUsernames(t, "author ranking", body, a, b, reader)

	// with a pen name b is ranked below a, by the pen name
	penB := UniqueName("月下乙")
	Expect(t, putProfile(t, b.Token, profileInput(penB)), http.StatusOK, "")
	p, body = getRanking(t, b.Token, "authors", "")
	rowA, rowB := rowOf(p, penA), rowOf(p, penB)
	if rowA == nil || rowB == nil || rowB.AuthorID != b.User.ID || !rowB.IsMe || rowA.Rank >= rowB.Rank || p.Me.Rank == nil || *p.Me.Rank != rowB.Rank {
		t.Fatalf("with b's pen name %s", body)
	}
	noUsernames(t, "author ranking", body, a, b, reader)
	// the row links to the public author page
	Expect(t, Do(t, http.MethodGet, "/api/authors/"+rowA.AuthorID, reader.Token, nil), http.StatusOK, "")

	// the author area off, or a disabled account: not ranked
	Expect(t, Do(t, http.MethodDelete, "/api/me/author", b.Token, nil), http.StatusOK, "")
	Expect(t, SetDisabled(t, AdminToken(t), a.User.ID, true), http.StatusOK, "")
	p, body = getRanking(t, reader.Token, "authors", "")
	if rowOf(p, penA) != nil || rowOf(p, penB) != nil || p.Me.Rank != nil {
		t.Fatalf("after b off and a disabled %s", body)
	}
	Expect(t, SetDisabled(t, AdminToken(t), a.User.ID, false), http.StatusOK, "")
	Expect(t, Do(t, http.MethodPost, "/api/me/author", b.Token, nil), http.StatusOK, "")
	if p, _ := getRanking(t, reader.Token, "authors", ""); rowOf(p, penA) == nil || rowOf(p, penB) == nil {
		t.Fatalf("back again %+v", p)
	}
}

func TestRankingsErrors(t *testing.T) {
	reader := Register(t, UniqueName("rkerr"), "password")
	for _, which := range []string{"authors", "readers"} {
		Expect(t, Do(t, http.MethodGet, "/api/rankings/"+which, "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
		for _, q := range []string{"?page=0", "?pageSize=51", "?pageSize=0", "?page=abc", "?pageSize=-1"} {
			Expect(t, Do(t, http.MethodGet, "/api/rankings/"+which+q, reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
		}
	}
}

// TestRankingsNoUsernameInPublicAnswers: an author and a reviewer who never
// set a pen name or display name (so the display name is the username) are
// never shown by their username to other members: explore, the novel page,
// a chapter, the shelf, the home statistics, the review queue and
// submission, and the review on the author's chapter.
func TestRankingsNoUsernameInPublicAnswers(t *testing.T) {
	author := newAuthor(t, "rkpriv")
	reviewer := Register(t, UniqueName("rkprivrev"), "password")
	Expect(t, SetRole(t, AdminToken(t), reviewer.User.ID, "reviewer"), http.StatusOK, "")
	reader := Register(t, UniqueName("rkprivreader"), "password")
	title := UniqueName("無名之書")
	nv, chapters := novelWithChapters(t, author.Token, title, 10)
	s := mustSubmit(t, author.Token, nv.ID, chapterIDs(chapters))

	check := func(what, token, path string) string {
		t.Helper()
		r := Do(t, http.MethodGet, path, token, nil)
		Expect(t, r, http.StatusOK, "")
		noUsernames(t, what, string(r.Body), author, reviewer, reader)
		return string(r.Body)
	}
	check("review queue", reviewer.Token, reviewPath("/queue"))
	check("review submission", reviewer.Token, reviewPath("/submissions/"+s.ID))
	r := decide(t, reviewer.Token, s.ID, approvals(chapterIDs(chapters))...)
	Expect(t, r, http.StatusOK, "")
	noUsernames(t, "review decision", string(r.Body), author, reviewer, reader)
	check("the author's chapter with its review", author.Token, novelPath(nv.ID, "/chapters/"+chapters[0].ID))
	check("submissions", author.Token, novelPath(nv.ID, "/submissions"))
	Expect(t, publishChapters(t, author.Token, nv.ID, chapterIDs(chapters)), http.StatusOK, "")

	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	shelve(t, reader.Token, nv.ID, "", http.StatusCreated)
	body := check("explore", reader.Token, "/api/novels?q="+url.QueryEscape(title))
	if !strings.Contains(body, nv.ID) {
		t.Fatalf("explore misses the novel: %s", body)
	}
	if p := explore(t, reader.Token, "?q="+url.QueryEscape(author.User.Username)); p.Total != 0 {
		t.Fatalf("explore matches a username: %+v", p)
	}
	check("novel", reader.Token, publicNovelPath(nv.ID, ""))
	check("chapter", reader.Token, publicNovelPath(nv.ID, "/chapters/"+chapters[0].ID))
	check("shelf", reader.Token, "/api/me/shelf")
	check("home statistics", reader.Token, "/api/me/stats")
	check("the author's novels", reader.Token, "/api/novels?authorId="+author.User.ID)
	check("reader ranking", author.Token, "/api/rankings/readers")
	check("author ranking", reader.Token, "/api/rankings/authors")

	// with names of their own, those are what others see
	pen, shown := UniqueName("有名筆者"), UniqueName("有名審稿員")
	Expect(t, putProfile(t, author.Token, profileInput(pen)), http.StatusOK, "")
	Expect(t, Do(t, http.MethodPatch, "/api/me", reviewer.Token, map[string]string{"displayName": shown}), http.StatusOK, "")
	if body := check("novel", reader.Token, publicNovelPath(nv.ID, "")); !strings.Contains(body, pen) {
		t.Fatalf("novel without the pen name: %s", body)
	}
	check("author page", reader.Token, "/api/authors/"+author.User.ID)
	if c := getChapter(t, author.Token, nv.ID, chapters[0].ID); c.Review == nil || c.Review.ReviewerName != shown {
		t.Fatalf("review by %+v, want %q", c.Review, shown)
	}
}

type novelRankingEntry struct {
	Rank        int    `json:"rank"`
	NovelID     string `json:"novelId"`
	Title       string `json:"title"`
	AuthorName  string `json:"authorName"`
	HasCover    bool   `json:"hasCover"`
	ReaderCount int    `json:"readerCount"`
}

type novelRankingPage struct {
	Board    string              `json:"board"`
	Items    []novelRankingEntry `json:"items"`
	Total    int                 `json:"total"`
	Page     int                 `json:"page"`
	PageSize int                 `json:"pageSize"`
}

// getNovelRanking answers 書月榜 as the member behind token, with its raw
// body.
func getNovelRanking(t *testing.T, token, query string) (novelRankingPage, string) {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/rankings/novels"+query, token, nil)
	Expect(t, r, http.StatusOK, "")
	var p novelRankingPage
	r.JSON(t, &p)
	return p, string(r.Body)
}

func novelRowOf(p novelRankingPage, novelID string) *novelRankingEntry {
	for i := range p.Items {
		if p.Items[i].NovelID == novelID {
			return &p.Items[i]
		}
	}
	return nil
}

// TestRankingsNovelsReaders: 最多人讀 lists the visible novels with readers
// by distinct readers (own reads do not count), ties share a rank and go by
// who was listed first; unlisted novels, novels of disabled authors and
// novels without readers are left out; rows carry only the rank, the novel,
// the author's public name and the reader count.
func TestRankingsNovelsReaders(t *testing.T) {
	// listed in this order: a, b, c (a first); zero has no readers; hidden
	// is never listed
	authorA, _, nvA, chA := levelNovel(t, "nrka", 10, true)
	authorB, _, nvB, chB := levelNovel(t, "nrkb", 10, true)
	authorC, _, nvC, chC := levelNovel(t, "nrkc", 10, true)
	_, _, nvZero, _ := levelNovel(t, "nrkzero", 10, true)
	authorH, _, nvHidden, chH := levelNovel(t, "nrkhidden", 10, false)
	penA := UniqueName("書月甲")
	Expect(t, putProfile(t, authorA.Token, profileInput(penA)), http.StatusOK, "")
	readers := make([]AuthResponse, 3)
	for i := range readers {
		readers[i] = Register(t, UniqueName(fmt.Sprintf("nrkr%d", i)), "password")
	}
	read := func(token, novelID, chapterID string) {
		t.Helper()
		Expect(t, readChapter(t, token, novelID, chapterID), http.StatusNoContent, "")
	}
	// c: 3 readers; a and b: 2 each (a listed first); a reader reading two
	// chapters is still one reader; the authors' own reads do not count
	for _, r := range readers {
		read(r.Token, nvC.ID, chC[0].ID)
	}
	read(readers[0].Token, nvA.ID, chA[0].ID)
	read(readers[0].Token, nvA.ID, chA[1].ID)
	read(readers[1].Token, nvA.ID, chA[0].ID)
	read(readers[1].Token, nvB.ID, chB[0].ID)
	read(readers[2].Token, nvB.ID, chB[0].ID)
	read(authorA.Token, nvA.ID, chA[2].ID)
	read(authorB.Token, nvB.ID, chB[1].ID)
	read(authorC.Token, nvC.ID, chC[1].ID)
	// the unlisted novel cannot be read at all
	Expect(t, readChapter(t, readers[0].Token, nvHidden.ID, chH[0].ID), http.StatusNotFound, "")

	p, body := getNovelRanking(t, readers[0].Token, "")
	if p.Board != "readers" || p.Page != 1 || p.PageSize != 50 || p.Total != len(p.Items) {
		t.Fatalf("novel ranking %s", body)
	}
	if q, _ := getNovelRanking(t, readers[0].Token, "?board=readers"); len(q.Items) != len(p.Items) || q.Board != "readers" {
		t.Fatalf("board=readers %+v, default %+v", q, p)
	}
	// other tests of this area may have novels with readers: compare ours
	var mine []novelRankingEntry
	for _, it := range p.Items {
		switch it.NovelID {
		case nvA.ID, nvB.ID, nvC.ID:
			mine = append(mine, it)
		case nvZero.ID, nvHidden.ID:
			t.Fatalf("listed %+v: %s", it, body)
		}
		if it.ReaderCount <= 0 {
			t.Fatalf("a row without readers %+v", it)
		}
	}
	if len(mine) != 3 || mine[0].NovelID != nvC.ID || mine[1].NovelID != nvA.ID || mine[2].NovelID != nvB.ID {
		t.Fatalf("order %+v", mine)
	}
	if mine[0].ReaderCount != 3 || mine[1].ReaderCount != 2 || mine[2].ReaderCount != 2 {
		t.Fatalf("reader counts %+v", mine)
	}
	if mine[1].Rank != mine[2].Rank || mine[0].Rank >= mine[1].Rank {
		t.Fatalf("ranks %+v", mine)
	}
	// the counts are the ones explore shows
	r := Do(t, http.MethodGet, publicNovelPath(nvA.ID, ""), readers[0].Token, nil)
	Expect(t, r, http.StatusOK, "")
	var detail struct {
		ReaderCount int `json:"readerCount"`
	}
	if r.JSON(t, &detail); detail.ReaderCount != 2 {
		t.Fatalf("novel page reader count %d", detail.ReaderCount)
	}
	// the author's public name: the pen name, else nothing (their display
	// name is their username)
	if mine[1].Title != nvA.Title || mine[1].AuthorName != penA || mine[0].AuthorName != "" || mine[0].HasCover {
		t.Fatalf("rows %+v", mine)
	}
	noUsernames(t, "novel ranking", body, authorA, authorB, authorC, authorH, readers[0], readers[1], readers[2])
	var raw struct {
		Items []map[string]json.RawMessage `json:"items"`
	}
	if err := json.Unmarshal([]byte(body), &raw); err != nil {
		t.Fatal(err)
	}
	for _, it := range raw.Items {
		for k := range it {
			switch k {
			case "rank", "novelId", "title", "authorName", "hasCover", "coverUpdatedAt", "readerCount", "ratingAverage", "ratingCount":
			default:
				t.Fatalf("novel ranking row has %q: %s", k, body)
			}
		}
	}
	for _, u := range []AuthResponse{authorA, authorB, authorC} {
		if strings.Contains(body, u.User.ID) {
			t.Fatalf("novel ranking shows an author id: %s", body)
		}
	}
	// the row opens the novel page
	Expect(t, Do(t, http.MethodGet, publicNovelPath(mine[0].NovelID, ""), readers[1].Token, nil), http.StatusOK, "")

	// paging: one per page
	all := p
	p, _ = getNovelRanking(t, readers[0].Token, "?board=readers&page=2&pageSize=1")
	if p.Page != 2 || p.PageSize != 1 || p.Total != all.Total || len(p.Items) != 1 || p.Items[0] != all.Items[1] {
		t.Fatalf("page 2 %+v, all %+v", p, all.Items)
	}
	if p, _ := getNovelRanking(t, readers[0].Token, fmt.Sprintf("?page=%d", all.Total+5)); len(p.Items) != 0 || p.Items == nil {
		t.Fatalf("past the end %+v", p)
	}

	// a disabled author's novel leaves the board, and comes back
	Expect(t, SetDisabled(t, AdminToken(t), authorC.User.ID, true), http.StatusOK, "")
	p, body = getNovelRanking(t, readers[0].Token, "")
	if novelRowOf(p, nvC.ID) != nil || novelRowOf(p, nvA.ID) == nil {
		t.Fatalf("with c's author disabled %s", body)
	}
	Expect(t, SetDisabled(t, AdminToken(t), authorC.User.ID, false), http.StatusOK, "")
	if p, _ := getNovelRanking(t, readers[0].Token, ""); novelRowOf(p, nvC.ID) == nil {
		t.Fatalf("c not back %+v", p)
	}

	// one more reader moves b above a
	extra := Register(t, UniqueName("nrkextra"), "password")
	read(extra.Token, nvB.ID, chB[0].ID)
	p, body = getNovelRanking(t, extra.Token, "")
	rowA, rowB := novelRowOf(p, nvA.ID), novelRowOf(p, nvB.ID)
	if rowA == nil || rowB == nil || rowB.ReaderCount != 3 || rowB.Rank >= rowA.Rank {
		t.Fatalf("after another reader of b %s", body)
	}
}

func TestRankingsNovelsErrors(t *testing.T) {
	reader := Register(t, UniqueName("nrkerr"), "password")
	Expect(t, Do(t, http.MethodGet, "/api/rankings/novels", "", nil), http.StatusUnauthorized, "UNAUTHORIZED")
	for _, q := range []string{"?board=words", "?board=READERS", "?page=0", "?pageSize=51", "?pageSize=0", "?page=abc", "?board=readers&pageSize=-1"} {
		Expect(t, Do(t, http.MethodGet, "/api/rankings/novels"+q, reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	}
}
