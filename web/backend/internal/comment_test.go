package internal

import (
	"backend/model"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func novelCommentsPath(novelID string) string { return publicNovelPath(novelID) + "/comments" }
func chapterCommentsPath(novelID, chapterID string) string {
	return publicChapterPath(novelID, chapterID) + "/comments"
}
func commentPath(id string) string { return "/api/comments/" + id }

func postComment(t *testing.T, b *backend, token, path, content, parentID string) model.Comment {
	t.Helper()
	w := doRequest(t, b, http.MethodPost, path, token, model.RequestComment{Content: content, ParentID: parentID})
	expectStatus(t, w, http.StatusCreated, "")
	return decode[model.Comment](t, w)
}

func listComments(t *testing.T, b *backend, token, path string) model.CommentPage {
	t.Helper()
	w := doRequest(t, b, http.MethodGet, path, token, nil)
	expectStatus(t, w, http.StatusOK, "")
	return decode[model.CommentPage](t, w)
}

func TestComments(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "cwriter")
	expectStatus(t, putProfile(t, b, author.Token, map[string]any{"penName": "月筆"}), http.StatusOK, "")
	reviewer := newReviewer(t, b, "crev")
	reader := register(t, b, "creader", "password")
	expectStatus(t, doRequest(t, b, http.MethodPatch, "/api/me", reader.Token, map[string]string{"displayName": "讀者甲"}), http.StatusOK, "")
	other := register(t, b, "cother", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 11)
	ch := chapters[0]

	// an empty thread
	page := listComments(t, b, reader.Token, novelCommentsPath(novel.ID))
	if page.Total != 0 || page.CommentCount != 0 || len(page.Items) != 0 || page.Page != 1 || page.PageSize != 20 {
		t.Fatalf("empty: %+v", page)
	}

	// the novel's thread and a chapter's are separate
	top := postComment(t, b, reader.Token, novelCommentsPath(novel.ID), "  好看！\r\n期待下一章  ", "")
	if top.Content != "好看！\n期待下一章" || top.AuthorName != "讀者甲" || top.IsNovelAuthor || !top.IsMine || !top.CanDelete || top.EditedAt != nil {
		t.Fatalf("created: %+v", top)
	}
	reply := postComment(t, b, author.Token, novelCommentsPath(novel.ID), "謝謝支持", top.ID)
	if reply.ParentID != top.ID || reply.AuthorName != "月筆" || !reply.IsNovelAuthor {
		t.Fatalf("author reply: %+v", reply)
	}
	// the default display name (the username) is never shown
	anon := postComment(t, b, other.Token, novelCommentsPath(novel.ID), "路過", "")
	if anon.AuthorName != "" {
		t.Fatalf("username leaked: %+v", anon)
	}
	chTop := postComment(t, b, reader.Token, chapterCommentsPath(novel.ID, ch.ID), "這章很精彩", "")

	page = listComments(t, b, other.Token, novelCommentsPath(novel.ID))
	if page.Total != 2 || page.CommentCount != 3 || len(page.Items) != 2 {
		t.Fatalf("novel thread: %+v", page)
	}
	// newest first, replies under their comment
	if page.Items[0].ID != anon.ID || page.Items[1].ID != top.ID || len(page.Items[1].Replies) != 1 || page.Items[1].Replies[0].ID != reply.ID {
		t.Fatalf("order: %+v", page.Items)
	}
	if first := page.Items[1]; first.IsMine || first.CanDelete {
		t.Fatalf("another member's comment: %+v", first)
	}
	if body := doRequest(t, b, http.MethodGet, novelCommentsPath(novel.ID), other.Token, nil).Body.String(); strings.Contains(body, "creader") || strings.Contains(body, "cwriter") || strings.Contains(body, reader.User.ID) {
		t.Fatalf("usernames or ids in the thread: %s", body)
	}
	cpage := listComments(t, b, reader.Token, chapterCommentsPath(novel.ID, ch.ID))
	if cpage.Total != 1 || cpage.Items[0].ID != chTop.ID {
		t.Fatalf("chapter thread: %+v", cpage)
	}

	// replies: one level, same thread
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), other.Token, model.RequestComment{Content: "x", ParentID: reply.ID}), http.StatusBadRequest, model.ErrCodeInvalidComment, "parentId")
	expectInvalidCode(t, doRequest(t, b, http.MethodPost, chapterCommentsPath(novel.ID, ch.ID), other.Token, model.RequestComment{Content: "x", ParentID: top.ID}), http.StatusBadRequest, model.ErrCodeInvalidComment, "parentId")
	expectStatus(t, doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), other.Token, model.RequestComment{Content: "x", ParentID: "ghost"}), http.StatusNotFound, model.ErrCodeCommentNotFound)

	// content rules
	for _, content := range []string{"", "   ", strings.Repeat("字", 1001), "bad\x00char"} {
		expectInvalidCode(t, doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), other.Token, model.RequestComment{Content: content}), http.StatusBadRequest, model.ErrCodeInvalidComment, "content")
	}
	postComment(t, b, other.Token, novelCommentsPath(novel.ID), strings.Repeat("字", 1000), "")

	// only listed novels and published chapters
	expectStatus(t, doRequest(t, b, http.MethodGet, chapterCommentsPath(novel.ID, chapters[10].ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeChapterNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPost, chapterCommentsPath(novel.ID, chapters[10].ID), reader.Token, model.RequestComment{Content: "x"}), http.StatusNotFound, model.ErrCodeChapterNotFound)
	draft := createNovel(t, b, author.Token, "草稿")
	expectStatus(t, doRequest(t, b, http.MethodGet, novelCommentsPath(draft.ID), reader.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)
	expectStatus(t, doRequest(t, b, http.MethodPost, novelCommentsPath(draft.ID), author.Token, model.RequestComment{Content: "x"}), http.StatusNotFound, model.ErrCodeNovelNotFound)
	expectStatus(t, doRequest(t, b, http.MethodGet, novelCommentsPath("ghost"), reader.Token, nil), http.StatusNotFound, model.ErrCodeNovelNotFound)

	// signed in only
	expectStatus(t, doRequest(t, b, http.MethodGet, novelCommentsPath(novel.ID), "", nil), http.StatusUnauthorized, "")

	// paging
	expectStatus(t, doRequest(t, b, http.MethodGet, novelCommentsPath(novel.ID)+"?pageSize=51", reader.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	expectStatus(t, doRequest(t, b, http.MethodGet, novelCommentsPath(novel.ID)+"?page=0", reader.Token, nil), http.StatusBadRequest, model.ErrCodeInvalidRequest)
	p2 := listComments(t, b, reader.Token, novelCommentsPath(novel.ID)+"?pageSize=2&page=2")
	if p2.Total != 3 || len(p2.Items) != 1 || p2.Items[0].ID != top.ID {
		t.Fatalf("page 2: %+v", p2)
	}

	// editing: own comments only
	w := doRequest(t, b, http.MethodPatch, commentPath(top.ID), reader.Token, model.RequestUpdateComment{Content: "改過了"})
	expectStatus(t, w, http.StatusOK, "")
	if edited := decode[model.Comment](t, w); edited.Content != "改過了" || edited.EditedAt == nil {
		t.Fatalf("edited: %+v", edited)
	}
	expectStatus(t, doRequest(t, b, http.MethodPatch, commentPath(top.ID), author.Token, model.RequestUpdateComment{Content: "x"}), http.StatusForbidden, model.ErrCodeForbidden)
	expectInvalidCode(t, doRequest(t, b, http.MethodPatch, commentPath(top.ID), reader.Token, model.RequestUpdateComment{Content: " "}), http.StatusBadRequest, model.ErrCodeInvalidComment, "content")
	expectStatus(t, doRequest(t, b, http.MethodPatch, commentPath("ghost"), reader.Token, model.RequestUpdateComment{Content: "x"}), http.StatusNotFound, model.ErrCodeCommentNotFound)

	// deleting: the writer, the novel's author, reviewers and managers
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(top.ID), other.Token, nil), http.StatusForbidden, model.ErrCodeForbidden)
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(anon.ID), other.Token, nil), http.StatusNoContent, "")
	// the author sees delete on every comment of their novel
	if pa := listComments(t, b, author.Token, novelCommentsPath(novel.ID)); !pa.Items[0].CanDelete {
		t.Fatalf("author cannot delete: %+v", pa.Items[0])
	}
	// a top-level comment takes its replies along
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(top.ID), author.Token, nil), http.StatusNoContent, "")
	expectStatus(t, doRequest(t, b, http.MethodPatch, commentPath(reply.ID), author.Token, model.RequestUpdateComment{Content: "x"}), http.StatusNotFound, model.ErrCodeCommentNotFound)
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(chTop.ID), reviewer.Token, nil), http.StatusNoContent, "")
	admin := login(t, b, "admin", "0000")
	last := postComment(t, b, other.Token, chapterCommentsPath(novel.ID, ch.ID), "再一則", "")
	if pa := listComments(t, b, admin.Token, chapterCommentsPath(novel.ID, ch.ID)); !pa.Items[0].CanDelete {
		t.Fatalf("manager cannot delete: %+v", pa.Items[0])
	}
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(last.ID), admin.Token, nil), http.StatusNoContent, "")

	// a disabled member's comments are hidden, replies included
	hid := postComment(t, b, other.Token, novelCommentsPath(novel.ID), "會被隱藏", "")
	postComment(t, b, reader.Token, novelCommentsPath(novel.ID), "回覆", hid.ID)
	expectStatus(t, doRequest(t, b, http.MethodPut, "/api/admin/users/"+other.User.ID+"/status", admin.Token, map[string]bool{"disabled": true}), http.StatusOK, "")
	for _, c := range listComments(t, b, reader.Token, novelCommentsPath(novel.ID)).Items {
		if c.ID == hid.ID {
			t.Fatal("a disabled member's comment is shown")
		}
	}
	expectStatus(t, doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), reader.Token, model.RequestComment{Content: "x", ParentID: hid.ID}), http.StatusNotFound, model.ErrCodeCommentNotFound)
}

func TestCommentRateLimit(t *testing.T) {
	b := newTestBackend(t)
	author := newAuthorUser(t, b, "lwriter")
	reviewer := newReviewer(t, b, "lrev")
	reader := register(t, b, "lreader", "password")
	novel, _ := listedNovel(t, b, author, reviewer, 10)
	// refused comments do not count
	for range 3 {
		expectStatus(t, doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), reader.Token, model.RequestComment{Content: ""}), http.StatusBadRequest, model.ErrCodeInvalidComment)
	}
	for i := range 10 {
		postComment(t, b, reader.Token, novelCommentsPath(novel.ID), fmt.Sprintf("第 %d 則", i), "")
	}
	w := doRequest(t, b, http.MethodPost, novelCommentsPath(novel.ID), reader.Token, model.RequestComment{Content: "太多了"})
	expectStatus(t, w, http.StatusTooManyRequests, model.ErrCodeTooManyRequests)
	if w.Header().Get("Retry-After") == "" {
		t.Fatal("no Retry-After")
	}
	// per member
	postComment(t, b, author.Token, novelCommentsPath(novel.ID), "作者還能留言", "")
}

func TestBackupCommentsRoundTrip(t *testing.T) {
	b := newTestBackend(t)
	admin := login(t, b, "admin", "0000")
	author := newAuthorUser(t, b, "bwriter")
	reviewer := newReviewer(t, b, "brev")
	reader := register(t, b, "breader", "password")
	novel, chapters := listedNovel(t, b, author, reviewer, 10)
	top := postComment(t, b, reader.Token, novelCommentsPath(novel.ID), "備份前", "")
	postComment(t, b, author.Token, novelCommentsPath(novel.ID), "回覆", top.ID)
	postComment(t, b, reader.Token, chapterCommentsPath(novel.ID, chapters[0].ID), "章節", "")

	data := downloadBackup(t, b, admin.Token)
	files := unzipAll(t, data)
	var manifest struct {
		Counts struct {
			Comments *int `json:"comments"`
		} `json:"counts"`
	}
	if err := json.Unmarshal(files["manifest.json"], &manifest); err != nil || manifest.Counts.Comments == nil || *manifest.Counts.Comments != 3 {
		t.Fatalf("manifest %s", files["manifest.json"])
	}
	// changes after the backup are undone by the restore
	expectStatus(t, doRequest(t, b, http.MethodDelete, commentPath(top.ID), reader.Token, nil), http.StatusNoContent, "")
	postComment(t, b, reader.Token, novelCommentsPath(novel.ID), "備份後", "")
	expectStatus(t, restoreBackup(t, b, admin.Token, data), http.StatusOK, "")
	reader = login(t, b, "breader", "password")
	page := listComments(t, b, reader.Token, novelCommentsPath(novel.ID))
	if page.Total != 1 || page.CommentCount != 2 || page.Items[0].ID != top.ID || page.Items[0].Content != "備份前" || len(page.Items[0].Replies) != 1 {
		t.Fatalf("restored: %+v", page)
	}
	if cp := listComments(t, b, reader.Token, chapterCommentsPath(novel.ID, chapters[0].ID)); cp.Total != 1 {
		t.Fatalf("restored chapter thread: %+v", cp)
	}

	// invalid comments are refused and change nothing
	var comments []map[string]any
	if err := json.Unmarshal(files["data/comments.json"], &comments); err != nil {
		t.Fatal(err)
	}
	backup := func(mutate func(c []map[string]any) []map[string]any, count int) []byte {
		var copied []map[string]any
		raw, _ := json.Marshal(comments)
		_ = json.Unmarshal(raw, &copied)
		copied = mutate(copied)
		body, _ := json.Marshal(copied)
		m := map[string]any{}
		_ = json.Unmarshal(files["manifest.json"], &m)
		m["counts"].(map[string]any)["comments"] = count
		mb, _ := json.Marshal(m)
		var entries []zipEntry
		for n, d := range files {
			switch n {
			case "data/comments.json":
				d = body
			case "manifest.json":
				d = mb
			}
			entries = append(entries, zipEntry{n, d})
		}
		return makeZip(t, entries...)
	}
	for name, tc := range map[string]struct {
		mutate func(c []map[string]any) []map[string]any
		count  int
	}{
		"unknown user":    {func(c []map[string]any) []map[string]any { c[0]["userId"] = "ghost"; return c }, 3},
		"unknown chapter": {func(c []map[string]any) []map[string]any { c[0]["chapterId"] = "ghost"; return c }, 3},
		"empty content":   {func(c []map[string]any) []map[string]any { c[0]["content"] = " "; return c }, 3},
		"duplicate id": {func(c []map[string]any) []map[string]any {
			return append(c, c[0])
		}, 4},
		"unknown parent": {func(c []map[string]any) []map[string]any {
			for _, x := range c {
				if x["parentId"] != nil {
					x["parentId"] = "ghost"
				}
			}
			return c
		}, 3},
		"count mismatch": {func(c []map[string]any) []map[string]any { return c }, 2},
	} {
		expectStatus(t, restoreBackup(t, b, admin.Token, backup(tc.mutate, tc.count)), http.StatusBadRequest, model.ErrCodeInvalidBackup)
		_ = name
	}
	if again := listComments(t, b, reader.Token, novelCommentsPath(novel.ID)); again.CommentCount != 2 {
		t.Fatalf("refused restore changed data: %+v", again)
	}
}
