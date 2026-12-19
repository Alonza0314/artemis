// Level tests: reader and author levels (月光 points, 新月 → 月冠). Every
// source of points counts once; the reader and author tracks are separate;
// author levels are public; reader levels show to others only on the reader
// ranking (rankings_test.go), never on author pages or novels.
package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"testing"
)

type levelTiers struct {
	NewMoon      int   `json:"newMoon"`
	LastQuarter  int   `json:"lastQuarter"`
	FirstQuarter int   `json:"firstQuarter"`
	FullMoon     int   `json:"fullMoon"`
	Crown        int64 `json:"crown"`
}

type levelHeadline struct {
	Tier  string `json:"tier"`
	Count int64  `json:"count"`
}

type levelSummary struct {
	Points   int64         `json:"points"`
	Moons    int64         `json:"moons"`
	Tiers    levelTiers    `json:"tiers"`
	Headline levelHeadline `json:"headline"`
}

type levelGain struct {
	Kind   string `json:"kind"`
	Points int64  `json:"points"`
	At     string `json:"at"`
	Ref    *struct {
		NovelID      string `json:"novelId"`
		NovelTitle   string `json:"novelTitle"`
		ChapterID    string `json:"chapterId"`
		ChapterTitle string `json:"chapterTitle"`
		Date         string `json:"date"`
	} `json:"ref"`
}

type level struct {
	levelSummary
	Track    string `json:"track"`
	Progress struct {
		Points  int `json:"points"`
		PerMoon int `json:"perMoon"`
	} `json:"progress"`
	Recent []levelGain `json:"recent"`
}

type userLevels struct {
	Reader level  `json:"reader"`
	Author *level `json:"author"`
}

func getLevels(t *testing.T, token string) userLevels {
	t.Helper()
	r := Do(t, http.MethodGet, "/api/me/levels", token, nil)
	Expect(t, r, http.StatusOK, "")
	var l userLevels
	r.JSON(t, &l)
	return l
}

func authorPoints(t *testing.T, token string) int64 {
	t.Helper()
	l := getLevels(t, token)
	if l.Author == nil {
		t.Fatal("no author level")
	}
	return l.Author.Points
}

// levelChapterText is a chapter of words characters (whitespace is not counted).
func levelChapterText(words int) string { return strings.Repeat("月", words) }

// levelNovel is a novel of a new author with n chapters of 200 words each;
// the first 10 are approved, published and listed when list is true.
func levelNovel(t *testing.T, prefix string, n int, list bool) (AuthResponse, AuthResponse, novel, []chapter) {
	t.Helper()
	author := newAuthor(t, prefix)
	reviewer := newReviewer(t)
	nv := createNovel(t, author.Token, prefix+" 的小說")
	v := createVolume(t, author.Token, nv.ID, "第一卷")
	chapters := make([]chapter, n)
	for i := range n {
		chapters[i] = createChapter(t, author.Token, nv.ID, v.ID, fmt.Sprintf("第%d章", i+1), levelChapterText(200))
	}
	if list {
		listNovel(t, author.Token, reviewer.Token, nv.ID, chapterIDs(chapters[:10]))
	}
	return author, reviewer, nv, chapters
}

func TestLevelsNewMemberStartsAtNewMoonZero(t *testing.T) {
	reader := Register(t, UniqueName("lvnew"), "password")
	r := Do(t, http.MethodGet, "/api/me/levels", reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var raw map[string]json.RawMessage
	r.JSON(t, &raw)
	if _, ok := raw["author"]; ok {
		t.Fatalf("a reader got an author level: %s", r.Body)
	}
	l := getLevels(t, reader.Token)
	if l.Reader.Track != "reader" || l.Reader.Points != 0 || l.Reader.Headline != (levelHeadline{Tier: "newMoon"}) ||
		l.Reader.Progress.PerMoon != 100 || l.Reader.Recent == nil || len(l.Reader.Recent) != 0 {
		t.Fatalf("new reader %+v", l.Reader)
	}
	// turning the author area on shows an (empty) author level
	Expect(t, Do(t, http.MethodPost, "/api/me/author", reader.Token, nil), http.StatusOK, "")
	if l := getLevels(t, reader.Token); l.Author == nil || l.Author.Track != "author" || l.Author.Points != 0 {
		t.Fatalf("new author %+v", l.Author)
	}
	Expect(t, Do(t, http.MethodGet, "/api/me/levels", "", nil), http.StatusUnauthorized, "")
}

func TestLevelsReadingEarnsReaderPointsOnce(t *testing.T) {
	author, _, nv, chapters := levelNovel(t, "lvread", 10, true)
	reader := Register(t, UniqueName("lvreader"), "password")
	before := authorPoints(t, author.Token)

	// first read: 200 / 20 = 10, plus a reading day of 20
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	l := getLevels(t, reader.Token)
	if l.Reader.Points != 30 || l.Reader.Progress.Points != 30 || l.Author != nil {
		t.Fatalf("after the first read %+v", l)
	}
	kinds := map[string]levelGain{}
	for _, g := range l.Reader.Recent {
		kinds[g.Kind] = g
	}
	if g := kinds["read"]; g.Points != 10 || g.Ref == nil || g.Ref.NovelID != nv.ID || g.Ref.ChapterID != chapters[0].ID || g.Ref.ChapterTitle != "第1章" || g.Ref.NovelTitle == "" {
		t.Fatalf("read gain %+v", kinds["read"])
	}
	if g := kinds["rday"]; g.Points != 20 || g.Ref == nil || g.Ref.Date == "" {
		t.Fatalf("reading day gain %+v", kinds["rday"])
	}
	// re-reading and reading again the same day add nothing for the day
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	if l := getLevels(t, reader.Token); l.Reader.Points != 40 {
		t.Fatalf("after a re-read and a second chapter %d, want 40", l.Reader.Points)
	}
	// a distinct reader of the novel: +30 for the author, once
	if got := authorPoints(t, author.Token); got != before+30 {
		t.Fatalf("author points %d, want %d", got, before+30)
	}

	// reading one's own novel earns nothing
	ownBefore := getLevels(t, author.Token)
	Expect(t, readChapter(t, author.Token, nv.ID, chapters[2].ID), http.StatusNoContent, "")
	if l := getLevels(t, author.Token); l.Reader.Points != ownBefore.Reader.Points || l.Author.Points != ownBefore.Author.Points {
		t.Fatalf("own novel earned points: %+v -> %+v", ownBefore, l)
	}
}

func TestLevelsAuthorPointsFromReviewAndPublishing(t *testing.T) {
	author, reviewer, nv, chapters := levelNovel(t, "lvpub", 11, false)
	// writing today: one writing day
	if got := authorPoints(t, author.Token); got != 20 {
		t.Fatalf("after writing %d, want 20", got)
	}

	first := chapterIDs(chapters[:10])
	s := mustSubmit(t, author.Token, nv.ID, first)
	Expect(t, decide(t, reviewer.Token, s.ID, approvals(first)...), http.StatusOK, "")
	if got := authorPoints(t, author.Token); got != 20+10*50 {
		t.Fatalf("after approval %d, want %d", got, 20+10*50)
	}
	// publishing: 200 / 10 per chapter, and 500 for the listing
	Expect(t, publishChapters(t, author.Token, nv.ID, first), http.StatusOK, "")
	l := getLevels(t, author.Token)
	want := int64(20 + 500 + 10*20 + 500)
	if l.Author.Points != want || l.Author.Moons != 12 || l.Author.Tiers != (levelTiers{NewMoon: 2, LastQuarter: 1}) ||
		l.Author.Headline != (levelHeadline{Tier: "lastQuarter", Count: 1}) || l.Author.Progress.Points != 20 {
		t.Fatalf("after publishing %+v, want %d points", l.Author.levelSummary, want)
	}
	seen := map[string]bool{}
	for _, g := range l.Author.Recent {
		seen[g.Kind] = true
	}
	// the 20 newest: the writing day (credited first) is older than these
	for _, k := range []string{"pub", "listed", "approve"} {
		if !seen[k] {
			t.Fatalf("no %s among the recent gains %+v", k, l.Author.Recent)
		}
	}
	if len(l.Author.Recent) > 20 {
		t.Fatalf("%d recent gains, at most 20", len(l.Author.Recent))
	}
	// the reviewer earns nothing for reviewing
	if l := getLevels(t, reviewer.Token); l.Reader.Points != 0 || l.Author != nil {
		t.Fatalf("reviewer levels %+v", l)
	}

	// republishing the same text adds nothing; a longer one only the growth
	c := getChapter(t, author.Token, nv.ID, chapters[0].ID)
	Expect(t, saveChapter(t, author.Token, c, c.Title+" 改", c.Content), http.StatusOK, "")
	republish := func(id string) {
		t.Helper()
		s := mustSubmit(t, author.Token, nv.ID, []string{id})
		Expect(t, decide(t, reviewer.Token, s.ID, approvals([]string{id})...), http.StatusOK, "")
		Expect(t, publishChapters(t, author.Token, nv.ID, []string{id}), http.StatusOK, "")
	}
	republish(c.ID)
	if got := authorPoints(t, author.Token); got != want {
		t.Fatalf("same-length republish %d, want %d", got, want)
	}
	c = getChapter(t, author.Token, nv.ID, chapters[0].ID)
	Expect(t, saveChapter(t, author.Token, c, c.Title, levelChapterText(350)), http.StatusOK, "")
	republish(c.ID)
	if got := authorPoints(t, author.Token); got != want+15 {
		t.Fatalf("longer republish %d, want %d (growth 150 words = 15)", got, want+15)
	}
	// a shorter republish never takes points away
	c = getChapter(t, author.Token, nv.ID, chapters[0].ID)
	Expect(t, saveChapter(t, author.Token, c, c.Title, levelChapterText(50)), http.StatusOK, "")
	republish(c.ID)
	if got := authorPoints(t, author.Token); got != want+15 {
		t.Fatalf("shorter republish %d, want %d", got, want+15)
	}

	// a later chapter: approve 50 + publish 20
	republish(chapters[10].ID)
	want += 15 + 50 + 20
	if got := authorPoints(t, author.Token); got != want {
		t.Fatalf("eleventh chapter %d, want %d", got, want)
	}
	// deleting a published chapter keeps its points
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+chapters[10].ID), author.Token, nil), http.StatusNoContent, "")
	if got := authorPoints(t, author.Token); got != want {
		t.Fatalf("after deleting a published chapter %d, want %d", got, want)
	}
	// turning the author area off keeps the author level visible to them
	Expect(t, Do(t, http.MethodDelete, "/api/me/author", author.Token, nil), http.StatusOK, "")
	if got := authorPoints(t, author.Token); got != want {
		t.Fatalf("after turning the author area off %d, want %d", got, want)
	}
}

func TestLevelsReaderAndAuthorTracksAreSeparate(t *testing.T) {
	// an author who also reads someone else's novel
	_, _, nv, chapters := levelNovel(t, "lvsep", 10, true)
	member := newAuthor(t, "lvsepmember")
	Expect(t, readChapter(t, member.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	l := getLevels(t, member.Token)
	if l.Reader.Points != 30 || l.Author == nil || l.Author.Points != 0 {
		t.Fatalf("reading went to the wrong track: %+v / %+v", l.Reader.levelSummary, l.Author)
	}
	for _, g := range l.Author.Recent {
		t.Fatalf("author gain from reading: %+v", g)
	}
}

func TestLevelsAuthorLevelIsPublicReaderLevelIsNot(t *testing.T) {
	author, _, nv, chapters := levelNovel(t, "lvpublic", 10, true)
	Expect(t, putProfile(t, author.Token, profileInput(UniqueName("月下筆名"))), http.StatusOK, "")
	reader := Register(t, UniqueName("lvpublicreader"), "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	want := authorPoints(t, author.Token)

	// the public author page
	r := Do(t, http.MethodGet, "/api/authors/"+author.User.ID, reader.Token, nil)
	Expect(t, r, http.StatusOK, "")
	var profile struct {
		AuthorLevel *levelSummary `json:"authorLevel"`
	}
	r.JSON(t, &profile)
	if profile.AuthorLevel == nil || profile.AuthorLevel.Points != want || profile.AuthorLevel.Moons != want/100 {
		t.Fatalf("public author level %s, want %d points", r.Body, want)
	}
	// explore and the novel page
	page := Do(t, http.MethodGet, "/api/novels?q="+url.QueryEscape(nv.Title), reader.Token, nil)
	Expect(t, page, http.StatusOK, "")
	var list struct {
		Items []struct {
			ID          string        `json:"id"`
			AuthorLevel *levelSummary `json:"authorLevel"`
		} `json:"items"`
	}
	page.JSON(t, &list)
	if len(list.Items) != 1 || list.Items[0].AuthorLevel == nil || list.Items[0].AuthorLevel.Points != want {
		t.Fatalf("explore author level %s", page.Body)
	}
	detail := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	Expect(t, detail, http.StatusOK, "")
	var d struct {
		AuthorLevel *levelSummary `json:"authorLevel"`
	}
	detail.JSON(t, &d)
	if d.AuthorLevel == nil || d.AuthorLevel.Points != want || d.AuthorLevel.Headline.Tier == "" {
		t.Fatalf("novel author level %s", detail.Body)
	}
	// no reader level anywhere public: not on the author page, not on novels
	for _, body := range []string{string(r.Body), string(page.Body), string(detail.Body)} {
		if strings.Contains(body, "readerLevel") || strings.Contains(body, `"recent"`) {
			t.Fatalf("a public answer exposes more than the author level: %s", body)
		}
	}
}

func TestLevelsBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	author, _, nv, chapters := levelNovel(t, "lvbackup", 10, true)
	readerName := UniqueName("lvbackupreader")
	reader := Register(t, readerName, "password")
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[0].ID), http.StatusNoContent, "")
	wantReader := getLevels(t, reader.Token).Reader
	wantAuthor := authorPoints(t, author.Token)

	backup := download(t, admin)
	files := readZip(t, backup)
	raw, ok := files["data/levels.json"]
	if !ok {
		t.Fatal("backup without data/levels.json")
	}
	var credits []struct {
		UserID string `json:"userId"`
		Track  string `json:"track"`
		Key    string `json:"key"`
		Points int64  `json:"points"`
	}
	if err := json.Unmarshal(raw, &credits); err != nil {
		t.Fatalf("levels.json: %v", err)
	}
	found := false
	for _, c := range credits {
		if c.UserID == reader.User.ID && c.Track == "reader" && c.Key == "read:"+chapters[0].ID && c.Points == 10 {
			found = true
		}
	}
	if !found {
		t.Fatalf("levels.json lacks the reader's read credit: %s", raw)
	}
	var manifest struct {
		Counts struct {
			LevelCredits *int `json:"levelCredits"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.LevelCredits == nil || *manifest.Counts.LevelCredits != len(credits) {
		t.Fatalf("manifest counts %s", files["manifest.json"])
	}

	// points earned after the backup are undone by the restore
	Expect(t, readChapter(t, reader.Token, nv.ID, chapters[1].ID), http.StatusNoContent, "")
	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			LevelCredits *int `json:"levelCredits"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.LevelCredits == nil || *resp.Counts.LevelCredits != len(credits) {
		t.Fatalf("restored counts %s", r.Body)
	}
	reader = Login(t, readerName, "password")
	got := getLevels(t, reader.Token).Reader
	if got.Points != wantReader.Points || got.Moons != wantReader.Moons || len(got.Recent) != len(wantReader.Recent) {
		t.Fatalf("restored reader level %+v, want %+v", got.levelSummary, wantReader.levelSummary)
	}
	var detail struct {
		AuthorLevel levelSummary `json:"authorLevel"`
	}
	d := Do(t, http.MethodGet, publicNovelPath(nv.ID, ""), reader.Token, nil)
	Expect(t, d, http.StatusOK, "")
	d.JSON(t, &detail)
	if detail.AuthorLevel.Points != wantAuthor {
		t.Fatalf("restored author level %d, want %d", detail.AuthorLevel.Points, wantAuthor)
	}

	// a credit of an unknown user is refused, nothing changes
	entries := map[string]string{}
	for name, data := range files {
		entries[name] = string(data)
	}
	owner := `"userId": "` + reader.User.ID + `"`
	if !strings.Contains(string(raw), owner) {
		t.Fatalf("levels.json has no credit owned by the reader: %s", raw)
	}
	entries["data/levels.json"] = strings.Replace(string(raw), owner, `"userId": "ghost-user"`, 1)
	bad := buildZip(t, entries)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", bad), http.StatusBadRequest, "INVALID_BACKUP")
	if again := getLevels(t, reader.Token).Reader; again.Points != wantReader.Points {
		t.Fatalf("a refused restore changed levels: %d", again.Points)
	}
}
