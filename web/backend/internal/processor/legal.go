package processor

import (
	"backend/internal/context"
	"backend/model"
	"net/http"
	"time"
)

// TermsVersion is the effective date of the current terms of service and
// privacy policy (web/frontend/src/legal). Change it whenever their text
// changes in a way members must agree to again: every member whose
// accepted version differs is asked to accept the new one (see
// docs/legal.md).
const TermsVersion = "2027-01-02"

// LegalInfo returns the current terms version and who runs the site.
func (p *Processor) LegalInfo() model.LegalInfo {
	return model.LegalInfo{
		Version:      TermsVersion,
		Operator:     p.legal.Operator,
		ContactEmail: p.legal.ContactEmail,
	}
}

func errTermsNotAccepted() *model.ErrorDetail {
	return newError(http.StatusBadRequest, model.ErrCodeTermsNotAccepted, "The terms of service and privacy policy must be accepted")
}

// acceptTerms records that u accepted the current terms at now.
func acceptTerms(u *context.UserRecord, now time.Time) {
	u.TermsVersion = TermsVersion
	at := now.UTC()
	u.TermsAcceptedAt = &at
}

// AcceptTerms records that the member accepted the terms of version, which
// must be the current one: a page showing older terms gets TERMS_OUTDATED
// and reloads them.
func (p *Processor) AcceptTerms(userID string, req *model.RequestAcceptTerms, now time.Time) (*model.User, *model.ErrorDetail) {
	if req.Version != TermsVersion {
		return nil, newError(http.StatusConflict, model.ErrCodeTermsOutdated, "The terms have changed; read the current version")
	}
	return p.updateUser(userID, func(u *context.UserRecord) error {
		acceptTerms(u, now)
		return nil
	})
}
