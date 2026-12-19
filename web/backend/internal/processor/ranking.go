package processor

// Rankings (排行區): the author and reader rankings by level points. They are
// computed on every request from the per-member level totals (one scan of
// the totals and the users, plus the author profiles of the members with
// author points), so they are always current; see docs/rankings.md.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"
)

const (
	// maxRankingEntries is how many members a ranking lists
	maxRankingEntries      = 100
	defaultRankingPageSize = 50
	maxRankingPageSize     = 50
)

// RankingQuery pages GET /api/rankings/{authors,readers}.
type RankingQuery struct {
	Page, PageSize int
}

// NormalizeRankingQuery fills in the paging defaults and checks the limits
// (400 INVALID_REQUEST).
func NormalizeRankingQuery(q *RankingQuery) *model.ErrorDetail {
	if q.Page == 0 {
		q.Page = 1
	}
	if q.PageSize == 0 {
		q.PageSize = defaultRankingPageSize
	}
	if q.Page < 1 {
		return errInvalidRequest("page must be at least 1")
	}
	if q.PageSize < 1 || q.PageSize > maxRankingPageSize {
		return errInvalidRequest(fmt.Sprintf("pageSize must be between 1 and %d", maxRankingPageSize))
	}
	return nil
}

// rankedMember is one member on a ranking board.
type rankedMember struct {
	userID    string
	name      string
	points    int64
	reachedAt time.Time
	rank      int
}

// rankingBoard returns the members ranked on track, best first, at most
// maxRankingEntries: enabled accounts with points on the track; for authors
// only those with the author area on and an author profile (named by their
// pen name), for readers named by their public display name. Ordered by
// points descending, then who reached them first, then name and id; equal
// points share a rank (1, 2, 2, 4).
func (p *Processor) rankingBoard(track model.LevelTrack) ([]rankedMember, error) {
	totals, err := p.ListLevelTotals(track)
	if err != nil {
		return nil, err
	}
	users, err := p.ListUsers()
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*context.UserRecord, len(users))
	for _, u := range users {
		byID[u.ID] = u
	}
	board := make([]rankedMember, 0, len(totals))
	for _, t := range totals {
		u := byID[t.UserID]
		if u == nil || u.Disabled || t.Points <= 0 {
			continue
		}
		m := rankedMember{userID: u.ID, points: t.Points, reachedAt: t.ReachedAt}
		if track == model.LevelTrackAuthor {
			if !u.IsAuthor {
				continue
			}
			prof, err := p.GetAuthorProfile(u.ID)
			if err != nil {
				if errors.Is(err, context.ErrAuthorProfileNotFound) {
					continue
				}
				return nil, err
			}
			if m.name = strings.TrimSpace(prof.PenName); m.name == "" {
				continue
			}
		} else {
			m.name = publicDisplayName(u)
		}
		board = append(board, m)
	}
	sort.Slice(board, func(i, j int) bool {
		a, b := board[i], board[j]
		if a.points != b.points {
			return a.points > b.points
		}
		if !a.reachedAt.Equal(b.reachedAt) {
			return a.reachedAt.Before(b.reachedAt)
		}
		if a.name != b.name {
			return a.name < b.name
		}
		return a.userID < b.userID
	})
	if len(board) > maxRankingEntries {
		board = board[:maxRankingEntries]
	}
	for i := range board {
		if i > 0 && board[i].points == board[i-1].points {
			board[i].rank = board[i-1].rank
		} else {
			board[i].rank = i + 1
		}
	}
	return board, nil
}

// GetRanking returns a page of the ranking of track as the member viewerID
// sees it: their own row marked, and where they stand.
func (p *Processor) GetRanking(viewerID string, track model.LevelTrack, q RankingQuery) (*model.RankingPage, *model.ErrorDetail) {
	board, err := p.rankingBoard(track)
	if err != nil {
		p.ProcLog.Errorf("Failed to build the %s ranking: %v", track, err)
		return nil, errInternal("Failed to load the ranking")
	}
	page := &model.RankingPage{Track: track, Items: []model.RankingEntry{}, Total: len(board), Page: q.Page, PageSize: q.PageSize}
	for _, m := range board {
		if m.userID == viewerID {
			rank := m.rank
			page.Me.Rank = &rank
			break
		}
	}
	totals, err := p.GetLevelTotals(viewerID)
	if err != nil {
		p.ProcLog.Errorf("Failed to load the levels of %s: %v", viewerID, err)
		return nil, errInternal("Failed to load the ranking")
	}
	page.Me.Level = levelSummary(totals[track])
	start := (q.Page - 1) * q.PageSize
	for i := start; i < len(board) && i < start+q.PageSize; i++ {
		m := board[i]
		e := model.RankingEntry{Rank: m.rank, Name: m.name, Level: levelSummary(m.points), IsMe: m.userID == viewerID}
		if track == model.LevelTrackAuthor {
			e.AuthorID = m.userID
		}
		page.Items = append(page.Items, e)
	}
	return page, nil
}
