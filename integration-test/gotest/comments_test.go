package integrationtest

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// comment mirrors the API's Comment schema.
type comment struct {
	ID            string    `json:"id"`
	ParentID      string    `json:"parentId"`
	AuthorName    string    `json:"authorName"`
	IsNovelAuthor bool      `json:"isNovelAuthor"`
	IsMine        bool      `json:"isMine"`
	CanDelete     bool      `json:"canDelete"`
	Content       string    `json:"content"`
	CreatedAt     string    `json:"createdAt"`
	EditedAt      string    `json:"editedAt"`
	Replies       []comment `json:"replies"`
}

type commentPage struct {
	Items        []comment `json:"items"`
	Total        int       `json:"total"`
	CommentCount int       `json:"commentCount"`
	Page         int       `json:"page"`
	PageSize     int       `json:"pageSize"`
}

func novelCommentsPath(novelID string) string { return "/api/novels/" + novelID + "/comments" }
func chapterCommentsPath(novelID, chapterID string) string {
	return "/api/novels/" + novelID + "/chapters/" + chapterID + "/comments"
}
func commentPath(id string) string { return "/api/comments/" + id }

func postComment(t *testing.T, token, path, content, parentID string) comment {
	t.Helper()
	body := map[string]string{"content": content}
	if parentID != "" {
		body["parentId"] = parentID
	}
	r := Do(t, http.MethodPost, path, token, body)
	Expect(t, r, http.StatusCreated, "")
	var c comment
	r.JSON(t, &c)
	return c
}

func commentsOf(t *testing.T, token, path string) commentPage {
	t.Helper()
	r := Do(t, http.MethodGet, path, token, nil)
	Expect(t, r, http.StatusOK, "")
	var p commentPage
	r.JSON(t, &p)
	return p
}

func TestCommentsThreadsAndReplies(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "cmthread", 11)
	penName := UniqueName("評論筆名")
	Expect(t, putProfile(t, author.Token, profileInput(penName)), http.StatusOK, "")
	readerName := UniqueName("cmreader")
	reader := Register(t, readerName, "password")
	Expect(t, Do(t, http.MethodPatch, "/api/me", reader.Token, map[string]string{"displayName": "留言讀者"}), http.StatusOK, "")
	quietName := UniqueName("cmquiet")
	quiet := Register(t, quietName, "password")

	if p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); p.Total != 0 || p.CommentCount != 0 || len(p.Items) != 0 || p.Page != 1 || p.PageSize != 20 {
		t.Fatalf("empty thread %+v", p)
	}

	top := postComment(t, reader.Token, novelCommentsPath(nv.ID), "  很喜歡這部作品\r\n期待更新  ", "")
	if top.Content != "很喜歡這部作品\n期待更新" || top.AuthorName != "留言讀者" || top.IsNovelAuthor || !top.IsMine || !top.CanDelete || top.EditedAt != "" || top.ParentID != "" {
		t.Fatalf("created %+v", top)
	}
	reply := postComment(t, author.Token, novelCommentsPath(nv.ID), "謝謝你", top.ID)
	if reply.ParentID != top.ID || reply.AuthorName != penName || !reply.IsNovelAuthor {
		t.Fatalf("author reply %+v", reply)
	}
	// a display name equal to the username is not shown
	plain := postComment(t, quiet.Token, novelCommentsPath(nv.ID), "路過留言", "")
	if plain.AuthorName != "" {
		t.Fatalf("a username shown as name: %+v", plain)
	}
	chTop := postComment(t, reader.Token, chapterCommentsPath(nv.ID, chapters[0].ID), "這一章寫得真好", "")

	p := commentsOf(t, quiet.Token, novelCommentsPath(nv.ID))
	if p.Total != 2 || p.CommentCount != 3 || len(p.Items) != 2 || p.Items[0].ID != plain.ID || p.Items[1].ID != top.ID ||
		len(p.Items[1].Replies) != 1 || p.Items[1].Replies[0].ID != reply.ID || len(p.Items[0].Replies) != 0 {
		t.Fatalf("novel thread (newest first, replies under) %+v", p)
	}
	if other := p.Items[1]; other.IsMine || other.CanDelete {
		t.Fatalf("another member's comment offered as own %+v", other)
	}
	// no usernames or user ids in a thread
	raw := Do(t, http.MethodGet, novelCommentsPath(nv.ID), quiet.Token, nil).Body
	for _, secret := range []string{readerName, quietName, author.User.Username, reader.User.ID, author.User.ID, `"username"`, `"userId"`} {
		if strings.Contains(string(raw), secret) {
			t.Fatalf("thread leaks %q: %s", secret, raw)
		}
	}
	if cp := commentsOf(t, quiet.Token, chapterCommentsPath(nv.ID, chapters[0].ID)); cp.Total != 1 || cp.Items[0].ID != chTop.ID {
		t.Fatalf("chapter thread %+v", cp)
	}
	if cp := commentsOf(t, quiet.Token, chapterCommentsPath(nv.ID, chapters[1].ID)); cp.Total != 0 {
		t.Fatalf("another chapter's thread %+v", cp)
	}

	// replies go one level deep and stay in their thread
	Expect(t, Do(t, http.MethodPost, novelCommentsPath(nv.ID), quiet.Token, map[string]string{"content": "x", "parentId": reply.ID}), http.StatusBadRequest, "INVALID_COMMENT")
	Expect(t, Do(t, http.MethodPost, chapterCommentsPath(nv.ID, chapters[0].ID), quiet.Token, map[string]string{"content": "x", "parentId": top.ID}), http.StatusBadRequest, "INVALID_COMMENT")
	Expect(t, Do(t, http.MethodPost, novelCommentsPath(nv.ID), quiet.Token, map[string]string{"content": "x", "parentId": "ghost"}), http.StatusNotFound, "COMMENT_NOT_FOUND")

	// content: 1 to 1000 characters after trimming, no control characters
	for _, content := range []string{"", "   ", strings.Repeat("長", 1001), "壞\u0007字"} {
		r := Do(t, http.MethodPost, novelCommentsPath(nv.ID), quiet.Token, map[string]string{"content": content})
		Expect(t, r, http.StatusBadRequest, "INVALID_COMMENT")
		if !strings.Contains(string(r.Body), `"field":"content"`) {
			t.Fatalf("no field: %s", r.Body)
		}
	}
	postComment(t, quiet.Token, chapterCommentsPath(nv.ID, chapters[1].ID), strings.Repeat("長", 1000), "")

	// paging
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID)+"?pageSize=51", reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID)+"?page=0", reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID)+"?page=x", reader.Token, nil), http.StatusBadRequest, "INVALID_REQUEST")
	if p2 := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)+"?pageSize=1&page=2"); p2.Total != 2 || len(p2.Items) != 1 || p2.Items[0].ID != top.ID || len(p2.Items[0].Replies) != 1 {
		t.Fatalf("page 2 %+v", p2)
	}
	if p3 := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)+"?pageSize=1&page=3"); len(p3.Items) != 0 || p3.Total != 2 {
		t.Fatalf("past the end %+v", p3)
	}
}

func TestCommentsOnlyWhereReadersCanSee(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "cmvisible", 11)
	reader := Register(t, UniqueName("cmvisreader"), "password")
	// signed in only
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID), "", nil), http.StatusUnauthorized, "")
	Expect(t, Do(t, http.MethodPost, novelCommentsPath(nv.ID), "", map[string]string{"content": "x"}), http.StatusUnauthorized, "")
	// an unpublished chapter
	Expect(t, Do(t, http.MethodGet, chapterCommentsPath(nv.ID, chapters[10].ID), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, Do(t, http.MethodPost, chapterCommentsPath(nv.ID, chapters[10].ID), author.Token, map[string]string{"content": "x"}), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, chapterCommentsPath(nv.ID, "ghost"), reader.Token, nil), http.StatusNotFound, "CHAPTER_NOT_FOUND")
	// an unlisted novel, even for its author, and an unknown one
	draft := createNovel(t, author.Token, "未上架")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(draft.ID), author.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodPost, novelCommentsPath(draft.ID), author.Token, map[string]string{"content": "x"}), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath("ghost"), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	// a disabled author's novel disappears with its comments
	c := postComment(t, reader.Token, novelCommentsPath(nv.ID), "作者停用前", "")
	admin := AdminToken(t)
	Expect(t, SetDisabled(t, admin, author.User.ID, true), http.StatusOK, "")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
	Expect(t, Do(t, http.MethodPatch, commentPath(c.ID), reader.Token, map[string]string{"content": "x"}), http.StatusNotFound, "COMMENT_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, author.User.ID, false), http.StatusOK, "")
	if p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); p.Total != 1 || p.Items[0].ID != c.ID {
		t.Fatalf("comments after re-enabling %+v", p)
	}
}

func TestCommentsEditAndDeletePermissions(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "cmperm", 10)
	reviewer := newReviewer(t)
	admin := AdminToken(t)
	writer := Register(t, UniqueName("cmwriter"), "password")
	stranger := Register(t, UniqueName("cmstranger"), "password")
	thread := chapterCommentsPath(nv.ID, chapters[0].ID)
	top := postComment(t, writer.Token, thread, "原本的內容", "")
	reply := postComment(t, stranger.Token, thread, "回一下", top.ID)

	// edit: only the writer
	r := Do(t, http.MethodPatch, commentPath(top.ID), writer.Token, map[string]string{"content": "  改過的內容 "})
	Expect(t, r, http.StatusOK, "")
	var edited comment
	r.JSON(t, &edited)
	if edited.Content != "改過的內容" || edited.EditedAt == "" || edited.CreatedAt != top.CreatedAt {
		t.Fatalf("edited %+v", edited)
	}
	for _, token := range []string{stranger.Token, author.Token, reviewer.Token, admin} {
		Expect(t, Do(t, http.MethodPatch, commentPath(top.ID), token, map[string]string{"content": "x"}), http.StatusForbidden, "FORBIDDEN")
	}
	Expect(t, Do(t, http.MethodPatch, commentPath(top.ID), writer.Token, map[string]string{"content": ""}), http.StatusBadRequest, "INVALID_COMMENT")
	Expect(t, Do(t, http.MethodPatch, commentPath("ghost"), writer.Token, map[string]string{"content": "x"}), http.StatusNotFound, "COMMENT_NOT_FOUND")

	// delete: a stranger cannot; canDelete says who can
	Expect(t, Do(t, http.MethodDelete, commentPath(top.ID), stranger.Token, nil), http.StatusForbidden, "FORBIDDEN")
	for name, token := range map[string]string{"author": author.Token, "reviewer": reviewer.Token, "manager": admin} {
		if p := commentsOf(t, token, thread); !p.Items[0].CanDelete || !p.Items[0].Replies[0].CanDelete {
			t.Fatalf("%s may not delete: %+v", name, p.Items[0])
		}
	}
	if p := commentsOf(t, stranger.Token, thread); p.Items[0].CanDelete || !p.Items[0].Replies[0].CanDelete || !p.Items[0].Replies[0].IsMine {
		t.Fatalf("stranger's view %+v", p.Items[0])
	}
	// its writer deletes a reply; the author a top-level comment with its replies
	Expect(t, Do(t, http.MethodDelete, commentPath(reply.ID), stranger.Token, nil), http.StatusNoContent, "")
	again := postComment(t, stranger.Token, thread, "再回一次", top.ID)
	Expect(t, Do(t, http.MethodDelete, commentPath(top.ID), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, commentPath(again.ID), stranger.Token, nil), http.StatusNotFound, "COMMENT_NOT_FOUND")
	Expect(t, Do(t, http.MethodDelete, commentPath(top.ID), writer.Token, nil), http.StatusNotFound, "COMMENT_NOT_FOUND")
	// reviewers and managers delete anyone's
	a := postComment(t, writer.Token, thread, "給審核員刪", "")
	b := postComment(t, writer.Token, thread, "給管理員刪", "")
	Expect(t, Do(t, http.MethodDelete, commentPath(a.ID), reviewer.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodDelete, commentPath(b.ID), admin, nil), http.StatusNoContent, "")
	if p := commentsOf(t, writer.Token, thread); p.Total != 0 || p.CommentCount != 0 {
		t.Fatalf("thread after deletes %+v", p)
	}
}

func TestCommentsDisabledMemberHidden(t *testing.T) {
	_, nv, _ := listedStatsNovel(t, "cmdisabled", 10)
	admin := AdminToken(t)
	loud := Register(t, UniqueName("cmloud"), "password")
	reader := Register(t, UniqueName("cmhidereader"), "password")
	hidden := postComment(t, loud.Token, novelCommentsPath(nv.ID), "會被隱藏", "")
	postComment(t, reader.Token, novelCommentsPath(nv.ID), "回覆會一起隱藏", hidden.ID)
	kept := postComment(t, reader.Token, novelCommentsPath(nv.ID), "留下來", "")
	Expect(t, SetDisabled(t, admin, loud.User.ID, true), http.StatusOK, "")
	if p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); p.Total != 1 || p.CommentCount != 1 || p.Items[0].ID != kept.ID {
		t.Fatalf("a disabled member's comment shown %+v", p)
	}
	Expect(t, Do(t, http.MethodPost, novelCommentsPath(nv.ID), reader.Token, map[string]string{"content": "x", "parentId": hidden.ID}), http.StatusNotFound, "COMMENT_NOT_FOUND")
	Expect(t, SetDisabled(t, admin, loud.User.ID, false), http.StatusOK, "")
	if p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); p.Total != 2 || p.CommentCount != 3 {
		t.Fatalf("comments back after re-enabling %+v", p)
	}
}

func TestCommentsRateLimit(t *testing.T) {
	_, nv, _ := listedStatsNovel(t, "cmlimit", 10)
	reader := Register(t, UniqueName("cmlimitreader"), "password")
	other := Register(t, UniqueName("cmlimitother"), "password")
	// refused comments do not count (integration-test/config.yaml: 8 a minute)
	for range 3 {
		Expect(t, Do(t, http.MethodPost, novelCommentsPath(nv.ID), reader.Token, map[string]string{"content": " "}), http.StatusBadRequest, "INVALID_COMMENT")
	}
	for i := range 8 {
		postComment(t, reader.Token, novelCommentsPath(nv.ID), fmt.Sprintf("第 %d 則", i+1), "")
	}
	r := Do(t, http.MethodPost, novelCommentsPath(nv.ID), reader.Token, map[string]string{"content": "第 9 則"})
	Expect(t, r, http.StatusTooManyRequests, "TOO_MANY_REQUESTS")
	if r.Header.Get("Retry-After") == "" {
		t.Fatal("429 without Retry-After")
	}
	// a 429 never signs out, reading still works, and the limit is per member
	commentsOf(t, reader.Token, novelCommentsPath(nv.ID))
	postComment(t, other.Token, novelCommentsPath(nv.ID), "別人不受影響", "")
}

func TestCommentsDeletedWithChapterAndNovel(t *testing.T) {
	author, nv, chapters := listedStatsNovel(t, "cmcascade", 11)
	reader := Register(t, UniqueName("cmcascadereader"), "password")
	onChapter := postComment(t, reader.Token, chapterCommentsPath(nv.ID, chapters[9].ID), "在要刪的章節", "")
	onNovel := postComment(t, reader.Token, novelCommentsPath(nv.ID), "在作品上", "")
	Expect(t, Do(t, http.MethodDelete, novelPath(nv.ID, "/chapters/"+chapters[9].ID), author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPatch, commentPath(onChapter.ID), reader.Token, map[string]string{"content": "x"}), http.StatusNotFound, "COMMENT_NOT_FOUND")
	if p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); p.Total != 1 || p.Items[0].ID != onNovel.ID {
		t.Fatalf("the novel's thread after a chapter delete %+v", p)
	}
	Expect(t, Do(t, http.MethodDelete, "/api/me/novels/"+nv.ID, author.Token, nil), http.StatusNoContent, "")
	Expect(t, Do(t, http.MethodPatch, commentPath(onNovel.ID), reader.Token, map[string]string{"content": "x"}), http.StatusNotFound, "COMMENT_NOT_FOUND")
	Expect(t, Do(t, http.MethodGet, novelCommentsPath(nv.ID), reader.Token, nil), http.StatusNotFound, "NOVEL_NOT_FOUND")
}

func TestCommentsBackupRoundTrip(t *testing.T) {
	admin := AdminToken(t)
	_, nv, chapters := listedStatsNovel(t, "cmbackup", 10)
	readerName := UniqueName("cmbackupreader")
	reader := Register(t, readerName, "password")
	top := postComment(t, reader.Token, novelCommentsPath(nv.ID), "備份前的評論", "")
	reply := postComment(t, reader.Token, novelCommentsPath(nv.ID), "自己回自己", top.ID)
	onChapter := postComment(t, reader.Token, chapterCommentsPath(nv.ID, chapters[0].ID), "章節評論", "")

	backup := download(t, admin)
	files := readZip(t, backup)
	raw, ok := files["data/comments.json"]
	if !ok {
		t.Fatal("backup without data/comments.json")
	}
	var stored []map[string]any
	if err := json.Unmarshal(raw, &stored); err != nil {
		t.Fatalf("comments.json: %v", err)
	}
	found := map[string]bool{}
	for _, c := range stored {
		if id, _ := c["id"].(string); id == top.ID || id == reply.ID || id == onChapter.ID {
			found[id] = c["userId"] == reader.User.ID && c["novelId"] == nv.ID
		}
	}
	if len(found) != 3 || !found[top.ID] || !found[reply.ID] || !found[onChapter.ID] {
		t.Fatalf("comments.json lacks the comments: %s", raw)
	}
	var manifest struct {
		Counts struct {
			Comments *int `json:"comments"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.Comments == nil || *manifest.Counts.Comments != len(stored) {
		t.Fatalf("manifest counts %s", files["manifest.json"])
	}

	// changes after the backup are undone by the restore
	Expect(t, Do(t, http.MethodDelete, commentPath(top.ID), reader.Token, nil), http.StatusNoContent, "")
	postComment(t, reader.Token, novelCommentsPath(nv.ID), "備份後的評論", "")
	r := Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", backup)
	Expect(t, r, http.StatusOK, "")
	var resp struct {
		Counts struct {
			Comments *int `json:"comments"`
		} `json:"counts"`
	}
	r.JSON(t, &resp)
	if resp.Counts.Comments == nil || *resp.Counts.Comments != len(stored) {
		t.Fatalf("restored counts %s", r.Body)
	}
	reader = Login(t, readerName, "password")
	p := commentsOf(t, reader.Token, novelCommentsPath(nv.ID))
	if p.Total != 1 || p.CommentCount != 2 || p.Items[0].ID != top.ID || p.Items[0].Content != "備份前的評論" || p.Items[0].Replies[0].ID != reply.ID {
		t.Fatalf("restored thread %+v", p)
	}
	if cp := commentsOf(t, reader.Token, chapterCommentsPath(nv.ID, chapters[0].ID)); cp.Total != 1 || cp.Items[0].ID != onChapter.ID {
		t.Fatalf("restored chapter thread %+v", cp)
	}

	// a reply to an unknown comment is refused, nothing changes
	entries := map[string]string{}
	for name, data := range files {
		entries[name] = string(data)
	}
	for _, c := range stored {
		if c["id"] == reply.ID {
			c["parentId"] = "ghost-comment"
		}
	}
	bad, _ := json.Marshal(stored)
	entries["data/comments.json"] = string(bad)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", buildZip(t, entries)), http.StatusBadRequest, "INVALID_BACKUP")
	// a count that does not match is refused too
	entries["data/comments.json"] = string(raw)
	entries["manifest.json"] = strings.Replace(string(files["manifest.json"]), `"comments": `, `"comments": 9`, 1)
	Expect(t, Upload(t, "/api/admin/backup/restore", admin, "file", "backup.zip", buildZip(t, entries)), http.StatusBadRequest, "INVALID_BACKUP")
	if again := commentsOf(t, reader.Token, novelCommentsPath(nv.ID)); again.CommentCount != 2 {
		t.Fatalf("a refused restore changed the comments %+v", again)
	}
}
