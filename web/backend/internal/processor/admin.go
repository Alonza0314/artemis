package processor

import (
	"backend/internal/context"
	"backend/model"
	"net/http"
)

func errCannotModifySelf() *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeCannotModifySelf, "You cannot change your own role or status")
}

// GetReviewQueue returns the items waiting for review. Nothing is reviewable
// yet, so it is always empty.
func (p *Processor) GetReviewQueue() *model.ReviewQueue {
	return &model.ReviewQueue{Items: []model.ReviewItem{}}
}

func (p *Processor) AdminListUsers() ([]model.User, *model.ErrorDetail) {
	records, err := p.ListUsers()
	if err != nil {
		p.ProcLog.Errorf("Failed to list users: %v", err)
		return nil, errInternal("Failed to list users")
	}
	users := make([]model.User, 0, len(records))
	for _, u := range records {
		users = append(users, u.ToModel())
	}
	return users, nil
}

func (p *Processor) AdminSetUserRole(actorID, targetID string, role model.AdminRole) (*model.User, *model.ErrorDetail) {
	if !role.Valid() {
		return nil, errInvalidRequest("adminRole must be one of none, reviewer, manager")
	}
	if actorID == targetID {
		return nil, errCannotModifySelf()
	}
	return p.updateUser(targetID, func(u *context.UserRecord) error {
		u.AdminRole = role
		return nil
	})
}

func (p *Processor) AdminSetUserStatus(actorID, targetID string, disabled bool) (*model.User, *model.ErrorDetail) {
	if actorID == targetID {
		return nil, errCannotModifySelf()
	}
	return p.updateUser(targetID, func(u *context.UserRecord) error {
		u.Disabled = disabled
		return nil
	})
}
