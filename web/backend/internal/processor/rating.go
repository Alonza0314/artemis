package processor

// Star ratings of novels (1 to 5 stars, one per member and novel); see
// docs/ratings.md. Ratings are the readers' own, not novel data: no
// revisions, no MCP tools, no level points.

import (
	"backend/internal/context"
	"backend/model"
	"errors"
	"fmt"
	"math"
	"net/http"
	"time"
)

// MinRatingsForRanking is how many ratings a novel needs to be on the
// 評分最高 board.
const MinRatingsForRanking = 3

func errInvalidRating(detail string) *model.ErrorDetail {
	e := newError(http.StatusBadRequest, model.ErrCodeInvalidRating, "Invalid rating: "+detail)
	e.Field = "stars"
	return e
}

// ratingAverage is the average of s rounded to two decimals; 0 without
// ratings.
func ratingAverage(s context.RatingSummary) float64 {
	if s.Count == 0 {
		return 0
	}
	return math.Round(float64(s.Sum())*100/float64(s.Count)) / 100
}

// novelRating builds what userID sees of the rating of novel n: the
// summary, their own rating and whether they may rate it.
func (p *Processor) novelRating(userID string, n *context.NovelRecord) (model.NovelRating, *model.ErrorDetail) {
	out := model.NovelRating{Stars: make([]int, context.MaxRatingStars)}
	sums, err := p.SummarizeRatings([]string{n.ID})
	if err != nil {
		p.ProcLog.Errorf("Failed to summarize the ratings of %s: %v", n.ID, err)
		return out, errInternal("Failed to load the rating")
	}
	s := sums[n.ID]
	out.Average, out.Count = ratingAverage(s), s.Count
	copy(out.Stars, s.Stars[:])
	switch r, err := p.GetRating(n.ID, userID); {
	case err == nil:
		out.MyRating = r.Stars
	case !errors.Is(err, context.ErrRatingNotFound):
		p.ProcLog.Errorf("Failed to load the rating of %s for %s: %v", userID, n.ID, err)
		return out, errInternal("Failed to load the rating")
	}
	if n.AuthorID != userID {
		out.CanRate = p.hasRead(userID, n.ID)
	}
	return out, nil
}

// hasRead reports whether userID has read at least one chapter of novelID
// (a saved position alone does not count).
func (p *Processor) hasRead(userID, novelID string) bool {
	r, err := p.GetReadingProgress(userID, novelID)
	if err != nil {
		if !errors.Is(err, context.ErrReadingProgressNotFound) {
			p.ProcLog.Warnf("Failed to load the reading progress of %s in %s: %v", userID, novelID, err)
		}
		return false
	}
	return r.HasReads()
}

// RateNovel sets the rating of userID for the listed novel novelID (1 to 5
// stars), replacing their earlier one. The author cannot rate their own
// novel (403 CANNOT_RATE_OWN_NOVEL), and a member rates only what they have
// read at least one chapter of (403 RATING_NEEDS_READING).
func (p *Processor) RateNovel(userID, novelID string, stars int, now time.Time) (*model.NovelRating, *model.ErrorDetail) {
	if stars < context.MinRatingStars || stars > context.MaxRatingStars {
		return nil, errInvalidRating(fmt.Sprintf("stars must be %d to %d", context.MinRatingStars, context.MaxRatingStars))
	}
	n, errDetail := p.listedNovel(novelID, p.newNameCache())
	if errDetail != nil {
		return nil, errDetail
	}
	if n.AuthorID == userID {
		return nil, newError(http.StatusForbidden, model.ErrCodeCannotRateOwnNovel, "Authors cannot rate their own novels")
	}
	if !p.hasRead(userID, novelID) {
		return nil, newError(http.StatusForbidden, model.ErrCodeRatingNeedsReading, "Read at least one chapter before rating")
	}
	if _, _, err := p.PutRating(&context.RatingRecord{NovelID: novelID, UserID: userID, Stars: stars, UpdatedAt: now.UTC()}); err != nil {
		switch {
		case errors.Is(err, context.ErrNovelNotFound):
			return nil, errNovelNotFound()
		case errors.Is(err, context.ErrInvalidRating):
			return nil, errInvalidRating(err.Error())
		}
		p.ProcLog.Errorf("Failed to save the rating of %s for %s: %v", userID, novelID, err)
		return nil, errInternal("Failed to save the rating")
	}
	out, errDetail := p.novelRating(userID, n)
	if errDetail != nil {
		return nil, errDetail
	}
	return &out, nil
}

// UnrateNovel removes the rating of userID for the listed novel novelID;
// nothing to remove is fine.
func (p *Processor) UnrateNovel(userID, novelID string) (*model.NovelRating, *model.ErrorDetail) {
	n, errDetail := p.listedNovel(novelID, p.newNameCache())
	if errDetail != nil {
		return nil, errDetail
	}
	if err := p.DeleteRating(novelID, userID); err != nil && !errors.Is(err, context.ErrRatingNotFound) {
		p.ProcLog.Errorf("Failed to delete the rating of %s for %s: %v", userID, novelID, err)
		return nil, errInternal("Failed to delete the rating")
	}
	out, errDetail := p.novelRating(userID, n)
	if errDetail != nil {
		return nil, errDetail
	}
	return &out, nil
}
