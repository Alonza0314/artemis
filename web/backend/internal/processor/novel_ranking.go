package processor

// 書月榜 (the novel ranking): boards of the listed novels, computed on every
// request like the member rankings; see docs/rankings.md. The first board is
// 最多人讀 (readers): novels by distinct readers.

import (
	"backend/internal/context"
	"backend/model"
	"fmt"
	"sort"
)

// ParseNovelRankingBoard checks board ("" is the readers board); 400
// INVALID_REQUEST for an unknown one.
func ParseNovelRankingBoard(board string) (model.NovelRankingBoard, *model.ErrorDetail) {
	switch model.NovelRankingBoard(board) {
	case "", model.NovelRankingBoardReaders:
		return model.NovelRankingBoardReaders, nil
	}
	return "", errInvalidRequest(fmt.Sprintf("unknown board %q", board))
}

// rankedNovel is one novel on a board.
type rankedNovel struct {
	novel   *context.NovelRecord
	readers int
	rank    int
}

// readersBoard returns the novels readers can see (listed, author enabled)
// with at least one reader, most readers first, at most maxRankingEntries.
// Equal counts are ordered by who was listed first, then title and id, and
// share a rank (1, 2, 2, 4). A member's reads of their own novels are never
// recorded, so they do not count.
func (p *Processor) readersBoard(names *nameCache) ([]rankedNovel, error) {
	recs, err := p.ListListedNovels()
	if err != nil {
		return nil, err
	}
	visible := make([]*context.NovelRecord, 0, len(recs))
	ids := make([]string, 0, len(recs))
	for _, n := range recs {
		if visibleToReaders(n, names) {
			visible = append(visible, n)
			ids = append(ids, n.ID)
		}
	}
	counts, err := p.CountNovelReaders(ids)
	if err != nil {
		return nil, err
	}
	board := make([]rankedNovel, 0, len(visible))
	for _, n := range visible {
		if c := counts[n.ID]; c > 0 {
			board = append(board, rankedNovel{novel: n, readers: c})
		}
	}
	sort.Slice(board, func(i, j int) bool {
		a, b := board[i], board[j]
		if a.readers != b.readers {
			return a.readers > b.readers
		}
		if !a.novel.ListedAt.Equal(b.novel.ListedAt) {
			return a.novel.ListedAt.Before(b.novel.ListedAt)
		}
		if a.novel.Title != b.novel.Title {
			return a.novel.Title < b.novel.Title
		}
		return a.novel.ID < b.novel.ID
	})
	if len(board) > maxRankingEntries {
		board = board[:maxRankingEntries]
	}
	for i := range board {
		if i > 0 && board[i].readers == board[i-1].readers {
			board[i].rank = board[i-1].rank
		} else {
			board[i].rank = i + 1
		}
	}
	return board, nil
}

// GetNovelRanking returns a page of the 書月榜 board.
func (p *Processor) GetNovelRanking(board model.NovelRankingBoard, q RankingQuery) (*model.NovelRankingPage, *model.ErrorDetail) {
	names := p.newNameCache()
	novels, err := p.readersBoard(names)
	if err != nil {
		p.ProcLog.Errorf("Failed to build the %s novel ranking: %v", board, err)
		return nil, errInternal("Failed to load the ranking")
	}
	page := &model.NovelRankingPage{Board: board, Items: []model.NovelRankingEntry{}, Total: len(novels), Page: q.Page, PageSize: q.PageSize}
	start := (q.Page - 1) * q.PageSize
	for i := start; i < len(novels) && i < start+q.PageSize; i++ {
		r := novels[i]
		e := model.NovelRankingEntry{
			Rank: r.rank, NovelID: r.novel.ID, Title: r.novel.Title, AuthorName: names.name(r.novel.AuthorID),
			HasCover: r.novel.HasCover, ReaderCount: r.readers,
		}
		if r.novel.HasCover {
			e.CoverUpdatedAt = timePtr(r.novel.CoverUpdatedAt)
		}
		page.Items = append(page.Items, e)
	}
	return page, nil
}
