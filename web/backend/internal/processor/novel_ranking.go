package processor

// 書月榜 (the novel ranking): boards of the listed novels, computed on every
// request like the member rankings; see docs/rankings.md. The boards are
// 最多人讀 (readers): novels by distinct readers; 評分最高 (rating): novels by
// average star rating.

import (
	"backend/internal/context"
	"backend/model"
	"fmt"
	"sort"
)

// ParseNovelRankingBoard checks board ("" is the readers board); 400
// INVALID_REQUEST for an unknown one.
func ParseNovelRankingBoard(board string) (model.NovelRankingBoard, *model.ErrorDetail) {
	switch b := model.NovelRankingBoard(board); b {
	case "":
		return model.NovelRankingBoardReaders, nil
	case model.NovelRankingBoardReaders, model.NovelRankingBoardRating:
		return b, nil
	}
	return "", errInvalidRequest(fmt.Sprintf("unknown board %q", board))
}

// rankedNovel is one novel on a board.
type rankedNovel struct {
	novel   *context.NovelRecord
	readers int
	rating  context.RatingSummary
	rank    int
}

// compareReaders orders the readers board: most readers first.
func compareReaders(a, b *rankedNovel) int {
	return b.readers - a.readers
}

// compareRating orders the rating board: highest average first (compared
// exactly, without rounding), then more ratings.
func compareRating(a, b *rankedNovel) int {
	// a.sum / a.count against b.sum / b.count
	if x, y := b.rating.Sum()*a.rating.Count, a.rating.Sum()*b.rating.Count; x != y {
		return x - y
	}
	return b.rating.Count - a.rating.Count
}

// novelBoard returns the novels readers can see (listed, author enabled)
// that are on board, in its order, at most maxRankingEntries:
//   - readers (最多人讀): at least one reader, most readers first;
//   - rating (評分最高): at least MinRatingsForRanking ratings, highest
//     average first, then more ratings.
//
// Novels equal on the board's values are ordered by who was listed first,
// then title and id, and share a rank (1, 2, 2, 4). A member's reads of
// their own novels are never recorded, and authors cannot rate their own.
func (p *Processor) novelBoard(board model.NovelRankingBoard, names *nameCache) ([]rankedNovel, error) {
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
	sums, err := p.SummarizeRatings(ids)
	if err != nil {
		return nil, err
	}
	compare := compareReaders
	if board == model.NovelRankingBoardRating {
		compare = compareRating
	}
	out := make([]rankedNovel, 0, len(visible))
	for _, n := range visible {
		r := rankedNovel{novel: n, readers: counts[n.ID], rating: sums[n.ID]}
		switch board {
		case model.NovelRankingBoardRating:
			if r.rating.Count < MinRatingsForRanking {
				continue
			}
		default:
			if r.readers == 0 {
				continue
			}
		}
		out = append(out, r)
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := &out[i], &out[j]
		if c := compare(a, b); c != 0 {
			return c < 0
		}
		if !a.novel.ListedAt.Equal(b.novel.ListedAt) {
			return a.novel.ListedAt.Before(b.novel.ListedAt)
		}
		if a.novel.Title != b.novel.Title {
			return a.novel.Title < b.novel.Title
		}
		return a.novel.ID < b.novel.ID
	})
	if len(out) > maxRankingEntries {
		out = out[:maxRankingEntries]
	}
	for i := range out {
		if i > 0 && compare(&out[i], &out[i-1]) == 0 {
			out[i].rank = out[i-1].rank
		} else {
			out[i].rank = i + 1
		}
	}
	return out, nil
}

// GetNovelRanking returns a page of the 書月榜 board.
func (p *Processor) GetNovelRanking(board model.NovelRankingBoard, q RankingQuery) (*model.NovelRankingPage, *model.ErrorDetail) {
	names := p.newNameCache()
	novels, err := p.novelBoard(board, names)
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
			RatingAverage: ratingAverage(r.rating), RatingCount: r.rating.Count,
		}
		if r.novel.HasCover {
			e.CoverUpdatedAt = timePtr(r.novel.CoverUpdatedAt)
		}
		page.Items = append(page.Items, e)
	}
	return page, nil
}
