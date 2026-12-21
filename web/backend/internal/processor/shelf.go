package processor

// The bookshelf (我的書架): every member's own groups and shelved novels.
// Shelf data is the reader's own: no revisions, no MCP tools, no levels.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"net/http"
	"sort"
	"strings"
	"time"
	"unicode"
)

const maxShelfGroupNameLen = 30

func errInvalidShelf(field, detail string) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidShelf, "Invalid shelf: "+detail)
	e.Field = field
	return e
}

func errShelfGroupNotFound() *model.ErrorDetail {
	return newError(http.StatusNotFound, model.ErrCodeShelfGroupNotFound, "Shelf group not found")
}

// shelfStoreError maps a storage error of a shelf operation.
func (p *Processor) shelfStoreError(err error, what string) *model.ErrorDetail {
	switch {
	case errors.Is(err, context.ErrNovelNotFound):
		return errNovelNotFound()
	case errors.Is(err, context.ErrShelfGroupNotFound):
		return errShelfGroupNotFound()
	case errors.Is(err, context.ErrShelfEntryNotFound):
		return newError(http.StatusNotFound, model.ErrCodeShelfEntryNotFound, "The novel is not on the shelf")
	case errors.Is(err, context.ErrShelfGroupExists):
		return newError(http.StatusConflict, model.ErrCodeShelfGroupExists, "A shelf group with that name exists already")
	case errors.Is(err, context.ErrTooManyShelfGroups):
		return newError(http.StatusConflict, model.ErrCodeShelfLimit, "At most 50 shelf groups")
	case errors.Is(err, context.ErrTooManyShelfEntries):
		return newError(http.StatusConflict, model.ErrCodeShelfLimit, "At most 2000 novels on the shelf")
	case errors.Is(err, context.ErrShelfOrderMismatch):
		return newError(http.StatusConflict, model.ErrCodeShelfOrderMismatch, "The groups changed meanwhile; reload and try again")
	}
	p.ProcLog.Errorf("Failed to %s: %v", what, err)
	return errInternal("Failed to " + what)
}

// normalizeShelfGroupName trims name and checks it: 1 to 30 characters, no
// control characters.
func normalizeShelfGroupName(name string) (string, *model.ErrorDetail) {
	n := strings.TrimSpace(name)
	if l := runeLen(n); l == 0 || l > maxShelfGroupNameLen {
		return "", errInvalidShelf("name", "name must be 1 to 30 characters")
	}
	if strings.IndexFunc(n, unicode.IsControl) >= 0 {
		return "", errInvalidShelf("name", "name must not contain control characters")
	}
	return n, nil
}

func shelfGroupModel(g *context.ShelfGroupRecord) model.ShelfGroup {
	return model.ShelfGroup{ID: g.ID, Name: g.Name, Position: g.Position, CreatedAt: g.CreatedAt, UpdatedAt: g.UpdatedAt}
}

func shelfGroupModels(groups []*context.ShelfGroupRecord) []model.ShelfGroup {
	out := make([]model.ShelfGroup, len(groups))
	for i, g := range groups {
		out[i] = shelfGroupModel(g)
	}
	return out
}

// shelfItem builds the shelf view of e for its owner: the novel's public
// info and the owner's reading progress. A novel readers cannot see now
// (its author disabled) is marked unavailable with only its title.
func (p *Processor) shelfItem(e *context.ShelfEntryRecord, progress *context.ReadingProgressRecord, names *nameCache) (model.ShelfItem, *model.ErrorDetail) {
	item := model.ShelfItem{
		NovelID: e.NovelID, GroupID: e.GroupID, AddedAt: e.AddedAt, UpdatedAt: e.UpdatedAt,
		Genres: []string{}, LastActivityAt: e.AddedAt,
	}
	n, err := p.GetNovel(e.NovelID)
	if err != nil {
		return item, p.shelfStoreError(err, "load novel")
	}
	item.Title = n.Title
	if !visibleToReaders(n, names) {
		return item, nil
	}
	pub := publicNovelModel(n, names)
	item.Available = true
	item.AuthorID, item.AuthorName, item.AuthorLevel = pub.AuthorID, pub.AuthorName, pub.AuthorLevel
	item.HasCover, item.CoverUpdatedAt = pub.HasCover, pub.CoverUpdatedAt
	item.Status, item.Genres = pub.Status, pub.Genres
	item.LastPublishedAt = pub.LastPublishedAt

	chapters, err := p.ListChapters(e.NovelID)
	if err != nil {
		return item, p.shelfStoreError(err, "load chapters")
	}
	pos := readingPositionOf(chapters, progress)
	item.PublishedChapterCount = pos.published
	item.ChaptersRead, item.LastChapterTitle, item.NextChapterID = pos.read, pos.lastTitle, pos.nextID
	item.UnreadCount = max(pos.published-pos.read, 0)
	if resume := pos.resume(progress); resume != nil {
		item.ResumeChapterID, item.ResumeProgress = resume.ChapterID, resume.Progress
	}
	if progress != nil {
		item.LastChapterID = progress.LastChapterID
		item.LastReadAt = timePtr(progress.LastReadAt)
		if progress.LastReadAt.After(item.LastActivityAt) {
			item.LastActivityAt = progress.LastReadAt
		}
	}
	if n.LastPublishedAt.After(item.LastActivityAt) {
		item.LastActivityAt = n.LastPublishedAt
	}
	return item, nil
}

// readingProgressByNovel loads userID's reading progress by novel id.
func (p *Processor) readingProgressByNovel(userID string) (map[string]*context.ReadingProgressRecord, *model.ErrorDetail) {
	list, err := p.ListReadingProgressByUser(userID)
	if err != nil {
		return nil, p.shelfStoreError(err, "load reading progress")
	}
	out := make(map[string]*context.ReadingProgressRecord, len(list))
	for _, r := range list {
		out[r.NovelID] = r
	}
	return out, nil
}

// GetMyShelf returns the groups and shelved novels of userID, the novels
// most recently active first (max of last read, last published, added).
func (p *Processor) GetMyShelf(userID string) (*model.Shelf, *model.ErrorDetail) {
	groups, err := p.ListShelfGroups(userID)
	if err != nil {
		return nil, p.shelfStoreError(err, "load shelf groups")
	}
	entries, err := p.ListShelfEntries(userID)
	if err != nil {
		return nil, p.shelfStoreError(err, "load shelf")
	}
	progress, errDetail := p.readingProgressByNovel(userID)
	if errDetail != nil {
		return nil, errDetail
	}
	out := &model.Shelf{Groups: shelfGroupModels(groups), Entries: make([]model.ShelfItem, 0, len(entries))}
	names := p.newNameCache()
	for _, e := range entries {
		item, errDetail := p.shelfItem(e, progress[e.NovelID], names)
		if errDetail != nil {
			if errDetail.Code == model.ErrCodeNovelNotFound {
				// deleted meanwhile
				continue
			}
			return nil, errDetail
		}
		out.Entries = append(out.Entries, item)
	}
	sort.SliceStable(out.Entries, func(i, j int) bool {
		a, b := out.Entries[i], out.Entries[j]
		if !a.LastActivityAt.Equal(b.LastActivityAt) {
			return a.LastActivityAt.After(b.LastActivityAt)
		}
		return a.NovelID < b.NovelID
	})
	return out, nil
}

// PutMyShelfNovel puts novelID on userID's shelf in group req.GroupID
// (empty = ungrouped), or moves it there; added tells which. Only listed
// novels can be added (404 NOVEL_NOT_FOUND otherwise); a novel already on
// the shelf can be moved even when readers cannot see it now.
func (p *Processor) PutMyShelfNovel(userID, novelID string, req *model.RequestShelfEntry) (*model.ShelfItem, bool, *model.ErrorDetail) {
	groupID := strings.TrimSpace(req.GroupID)
	names := p.newNameCache()
	if _, err := p.GetShelfEntry(userID, novelID); err != nil {
		if !errors.Is(err, context.ErrShelfEntryNotFound) {
			return nil, false, p.shelfStoreError(err, "load shelf entry")
		}
		if _, errDetail := p.listedNovel(novelID, names); errDetail != nil {
			return nil, false, errDetail
		}
	}
	e, added, err := p.PutShelfEntry(&context.ShelfEntryRecord{UserID: userID, NovelID: novelID, GroupID: groupID, UpdatedAt: time.Now().UTC()})
	if err != nil {
		if errors.Is(err, context.ErrShelfGroupNotFound) {
			return nil, false, errInvalidShelf("groupId", "unknown shelf group")
		}
		return nil, false, p.shelfStoreError(err, "save shelf entry")
	}
	if added {
		p.analyticsShelved(userID)
	}
	progress, errDetail := p.readingProgressByNovel(userID)
	if errDetail != nil {
		return nil, false, errDetail
	}
	item, errDetail := p.shelfItem(e, progress[novelID], names)
	if errDetail != nil {
		return nil, false, errDetail
	}
	return &item, added, nil
}

// RemoveMyShelfNovel takes novelID off userID's shelf.
func (p *Processor) RemoveMyShelfNovel(userID, novelID string) *model.ErrorDetail {
	if err := p.DeleteShelfEntry(userID, novelID); err != nil {
		return p.shelfStoreError(err, "remove shelf entry")
	}
	return nil
}

// CreateMyShelfGroup adds a group at the end of userID's groups.
func (p *Processor) CreateMyShelfGroup(userID string, req *model.RequestShelfGroup) (*model.ShelfGroup, *model.ErrorDetail) {
	name, errDetail := normalizeShelfGroupName(req.Name)
	if errDetail != nil {
		return nil, errDetail
	}
	id, err := newID()
	if err != nil {
		return nil, p.shelfStoreError(err, "create shelf group")
	}
	now := time.Now().UTC()
	g := &context.ShelfGroupRecord{ID: id, UserID: userID, Name: name, CreatedAt: now, UpdatedAt: now}
	if err := p.CreateShelfGroup(g); err != nil {
		return nil, p.shelfStoreError(err, "create shelf group")
	}
	m := shelfGroupModel(g)
	return &m, nil
}

// RenameMyShelfGroup renames group groupID of userID.
func (p *Processor) RenameMyShelfGroup(userID, groupID string, req *model.RequestShelfGroup) (*model.ShelfGroup, *model.ErrorDetail) {
	name, errDetail := normalizeShelfGroupName(req.Name)
	if errDetail != nil {
		return nil, errDetail
	}
	g, err := p.RenameShelfGroup(userID, groupID, name, time.Now().UTC())
	if err != nil {
		return nil, p.shelfStoreError(err, "rename shelf group")
	}
	m := shelfGroupModel(g)
	return &m, nil
}

// DeleteMyShelfGroup removes group groupID of userID; its novels become
// ungrouped.
func (p *Processor) DeleteMyShelfGroup(userID, groupID string) *model.ErrorDetail {
	if err := p.DeleteShelfGroup(userID, groupID, time.Now().UTC()); err != nil {
		return p.shelfStoreError(err, "delete shelf group")
	}
	return nil
}

// ReorderMyShelfGroups puts userID's groups in the order of req.GroupIDs,
// which must hold every group exactly once (409 SHELF_ORDER_MISMATCH).
func (p *Processor) ReorderMyShelfGroups(userID string, req *model.RequestShelfGroupOrder) ([]model.ShelfGroup, *model.ErrorDetail) {
	if req.GroupIDs == nil {
		return nil, errInvalidRequest("groupIds is required")
	}
	groups, err := p.ReorderShelfGroups(userID, req.GroupIDs)
	if err != nil {
		return nil, p.shelfStoreError(err, "reorder shelf groups")
	}
	return shelfGroupModels(groups), nil
}
