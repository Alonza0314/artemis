package processor

// Comments (評論): every listed novel has its own thread and every published
// chapter one more. Signed-in members write top-level comments and replies
// (one level: a reply answers a top-level comment), edit their own, and
// delete their own; the novel's author deletes any on their novel, and
// reviewers and managers any at all. Comments are the readers' own, not
// novel data: no revisions, no MCP tools, no levels. See docs/comments.md.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"
)

const (
	// MaxCommentLen is the most characters a comment may have.
	MaxCommentLen          = 1000
	defaultCommentPageSize = 20
	maxCommentPageSize     = 50
)

// CommentQuery is the paging of a thread.
type CommentQuery struct {
	Page, PageSize int
}

// NormalizeCommentQuery fills in the paging defaults and checks the limits
// (400 INVALID_REQUEST).
func NormalizeCommentQuery(q *CommentQuery) *model.ErrorDetail {
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = defaultCommentPageSize
	}
	if q.Page < 1 {
		return errInvalidRequest("page must be at least 1")
	}
	if q.PageSize < 1 || q.PageSize > maxCommentPageSize {
		return errInvalidRequest(fmt.Sprintf("pageSize must be between 1 and %d", maxCommentPageSize))
	}
	return nil
}

func errInvalidComment(field, detail string) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidComment, "Invalid comment: "+detail)
	e.Field = field
	return e
}

func errCommentNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeCommentNotFound, "Comment not found")
}

// normalizeCommentContent trims content (line breaks as \n) and checks it:
// 1 to MaxCommentLen characters, no control characters but line breaks and
// tabs.
func normalizeCommentContent(content string) (string, *model.ErrorDetail) {
	c := strings.TrimSpace(strings.ReplaceAll(strings.ReplaceAll(content, "\r\n", "\n"), "\r", "\n"))
	if l := runeLen(c); l == 0 || l > MaxCommentLen {
		return "", errInvalidComment("content", fmt.Sprintf("content must be 1 to %d characters", MaxCommentLen))
	}
	if strings.IndexFunc(c, func(r rune) bool { return unicode.IsControl(r) && r != '\n' && r != '\t' }) >= 0 {
		return "", errInvalidComment("content", "content must not contain control characters")
	}
	return c, nil
}

// isModerator reports whether u may delete any comment (reviewers and
// managers).
func isModerator(u *model.User) bool {
	return u.AdminRole == model.AdminRoleReviewer || u.AdminRole == model.AdminRoleManager
}

// commentThread returns the novel of the thread (novelID, chapterID) when
// readers can see it: the novel listed and, for a chapter thread, the
// chapter published; 404 NOVEL_NOT_FOUND / CHAPTER_NOT_FOUND otherwise.
func (p *Processor) commentThread(novelID, chapterID string, names *nameCache) (*context.NovelRecord, *model.ErrorDetail) {
	n, errDetail := p.listedNovel(novelID, names)
	if errDetail != nil {
		return nil, errDetail
	}
	if chapterID != "" {
		c, err := p.GetChapter(novelID, chapterID)
		if err != nil {
			return nil, p.manuscriptStoreError(err, "load chapter")
		}
		if !c.IsPublished() {
			return nil, errChapterNotFound()
		}
	}
	return n, nil
}

// commentHidden reports whether c is not shown: its writer is gone or
// disabled.
func commentHidden(c *context.CommentRecord, names *nameCache) bool {
	u := names.user(c.UserID)
	return u == nil || u.Disabled
}

// commentModel is c as viewer sees it on novel n.
func commentModel(c *context.CommentRecord, n *context.NovelRecord, viewer *model.User, names *nameCache) model.Comment {
	out := model.Comment{
		ID: c.ID, ParentID: c.ParentID, Content: c.Content, CreatedAt: c.CreatedAt,
		IsNovelAuthor: c.UserID == n.AuthorID, IsMine: c.UserID == viewer.ID, Replies: []model.Comment{},
	}
	if out.IsNovelAuthor {
		out.AuthorName = names.name(c.UserID)
	} else if u := names.user(c.UserID); u != nil {
		out.AuthorName = publicDisplayName(u)
	}
	out.CanDelete = out.IsMine || viewer.ID == n.AuthorID || isModerator(viewer)
	if c.UpdatedAt.After(c.CreatedAt) {
		out.EditedAt = timePtr(c.UpdatedAt)
	}
	return out
}

func (p *Processor) commentStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrChapterNotFound):
		return errChapterNotFound()
	case errors.Is(err, context.ErrCommentNotFound):
		return errCommentNotFound()
	case errors.Is(err, context.ErrInvalidCommentReply):
		return errInvalidComment("parentId", "a reply must answer a top-level comment of the same thread")
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// ListThreadComments returns one page of the thread (novelID, chapterID; "" = the
// novel's own): its top-level comments newest first, each with its replies
// oldest first. Comments of disabled members are left out, with their
// replies.
func (p *Processor) ListThreadComments(viewer *model.User, novelID, chapterID string, q CommentQuery) (*model.CommentPage, *model.ErrorDetail) {
	names := p.newNameCache()
	n, errDetail := p.commentThread(novelID, chapterID, names)
	if errDetail != nil {
		return nil, errDetail
	}
	all, err := p.ListComments(novelID, chapterID)
	if err != nil {
		return nil, p.commentStoreError(err, "load comments")
	}
	var tops []*context.CommentRecord
	replies := map[string][]*context.CommentRecord{}
	for _, c := range all {
		if commentHidden(c, names) {
			continue
		}
		if c.ParentID == "" {
			tops = append(tops, c)
		} else {
			replies[c.ParentID] = append(replies[c.ParentID], c)
		}
	}
	// newest first; replies stay oldest first (the stored order)
	sort.SliceStable(tops, func(i, j int) bool {
		a, b := tops[i], tops[j]
		if !a.CreatedAt.Equal(b.CreatedAt) {
			return a.CreatedAt.After(b.CreatedAt)
		}
		return a.ID > b.ID
	})
	page := &model.CommentPage{Items: []model.Comment{}, Total: len(tops), Page: q.Page, PageSize: q.PageSize}
	for _, t := range tops {
		page.CommentCount += 1 + len(replies[t.ID])
	}
	start := (q.Page - 1) * q.PageSize
	for i := start; i < len(tops) && i < start+q.PageSize; i++ {
		item := commentModel(tops[i], n, viewer, names)
		for _, r := range replies[tops[i].ID] {
			item.Replies = append(item.Replies, commentModel(r, n, viewer, names))
		}
		page.Items = append(page.Items, item)
	}
	return page, nil
}

// PostComment adds viewer's comment to the thread (novelID, chapterID),
// a reply when req.ParentID is set.
func (p *Processor) PostComment(viewer *model.User, novelID, chapterID string, req *model.RequestComment) (*model.Comment, *model.ErrorDetail) {
	names := p.newNameCache()
	n, errDetail := p.commentThread(novelID, chapterID, names)
	if errDetail != nil {
		return nil, errDetail
	}
	content, errDetail := normalizeCommentContent(req.Content)
	if errDetail != nil {
		return nil, errDetail
	}
	parentID := strings.TrimSpace(req.ParentID)
	if parentID != "" {
		// a hidden comment cannot be answered
		parent, err := p.GetComment(parentID)
		if err != nil {
			return nil, p.commentStoreError(err, "load comment")
		}
		if commentHidden(parent, names) {
			return nil, errCommentNotFound()
		}
	}
	id, err := newID()
	if err != nil {
		p.ProcLog.Errorf("Failed to generate comment id: %v", err)
		return nil, errInternal("Failed to save comment")
	}
	now := time.Now().UTC()
	c := &context.CommentRecord{
		ID: id, NovelID: novelID, ChapterID: chapterID, ParentID: parentID, UserID: viewer.ID,
		Content: content, CreatedAt: now, UpdatedAt: now,
	}
	if err := p.CreateComment(c); err != nil {
		return nil, p.commentStoreError(err, "save comment")
	}
	m := commentModel(c, n, viewer, names)
	return &m, nil
}

// visibleComment loads commentID when its thread is one readers can see;
// 404 COMMENT_NOT_FOUND otherwise (also when its writer is disabled).
func (p *Processor) visibleComment(commentID string, names *nameCache) (*context.CommentRecord, *context.NovelRecord, *model.ErrorDetail) {
	c, err := p.GetComment(commentID)
	if err != nil {
		return nil, nil, p.commentStoreError(err, "load comment")
	}
	n, errDetail := p.commentThread(c.NovelID, c.ChapterID, names)
	if errDetail != nil || commentHidden(c, names) {
		return nil, nil, errCommentNotFound()
	}
	return c, n, nil
}

// EditComment changes the content of viewer's own comment commentID
// (403 FORBIDDEN for anyone else's).
func (p *Processor) EditComment(viewer *model.User, commentID string, req *model.RequestUpdateComment) (*model.Comment, *model.ErrorDetail) {
	names := p.newNameCache()
	c, n, errDetail := p.visibleComment(commentID, names)
	if errDetail != nil {
		return nil, errDetail
	}
	if c.UserID != viewer.ID {
		return nil, newError(http.StatusForbidden, model.ErrCodeForbidden, "Only its writer can edit a comment")
	}
	content, errDetail := normalizeCommentContent(req.Content)
	if errDetail != nil {
		return nil, errDetail
	}
	if content == c.Content {
		m := commentModel(c, n, viewer, names)
		return &m, nil
	}
	updated, err := p.UpdateCommentContent(commentID, content, time.Now().UTC())
	if err != nil {
		return nil, p.commentStoreError(err, "save comment")
	}
	m := commentModel(updated, n, viewer, names)
	return &m, nil
}

// RemoveComment removes commentID (with its replies for a top-level one):
// its writer, the novel's author and reviewers / managers may (403
// FORBIDDEN otherwise).
func (p *Processor) RemoveComment(viewer *model.User, commentID string) *model.ErrorDetail {
	names := p.newNameCache()
	c, n, errDetail := p.visibleComment(commentID, names)
	if errDetail != nil {
		return errDetail
	}
	if c.UserID != viewer.ID && n.AuthorID != viewer.ID && !isModerator(viewer) {
		return newError(http.StatusForbidden, model.ErrCodeForbidden, "You cannot delete this comment")
	}
	if _, err := p.DeleteComment(commentID); err != nil {
		return p.commentStoreError(err, "delete comment")
	}
	return nil
}
