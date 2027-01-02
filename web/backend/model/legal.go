package model

// LegalInfo is what the legal pages (terms of service, privacy policy,
// copyright notice) need from the server: the current version of the terms
// and who runs the site. See docs/legal.md.
type LegalInfo struct {
	// Version is the effective date (YYYY-MM-DD) of the current terms of
	// service and privacy policy
	Version string `json:"version"`
	// Operator runs the site; empty: the site name
	Operator string `json:"operator"`
	// ContactEmail receives privacy requests and copyright notices; may be
	// empty
	ContactEmail string `json:"contactEmail"`
}

// RequestAcceptTerms accepts the terms of the given version, which must be
// the current one (TERMS_OUTDATED otherwise).
type RequestAcceptTerms struct {
	Version string `json:"version"`
}
