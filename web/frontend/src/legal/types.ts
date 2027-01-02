// The legal documents: the terms of service, the privacy policy and the
// copyright notice, one LegalContent per locale (./zh-TW.ts, ./en.ts).
// They are long prose, so they live here instead of the UI dictionaries.
//
// Text may use these placeholders, filled in by fillLegal:
//   {site}     the site name (t('brand.name'))
//   {operator} who runs the site (backend.legal.operator, else the site name)
//   {contact}  how to reach the operator (the contact email, or the
//              locale's `noContact` text when none is configured)
//
// Changing the terms or the privacy policy in a way members must agree to
// again: also bump TermsVersion in web/backend/internal/processor/legal.go
// (see docs/legal.md).

export type LegalDocumentKey = 'terms' | 'privacy' | 'copyright'

// a paragraph, or a bulleted list
export type LegalBlock = string | { list: string[] }

export interface LegalSection {
  heading: string
  body: LegalBlock[]
}

export interface LegalDocument {
  title: string
  // one paragraph under the title
  summary: string
  sections: LegalSection[]
}

export interface LegalContent {
  // {contact} when no contact email is configured
  noContact: string
  // {contact} with an email: {email} is replaced by the address
  contactEmail: string
  documents: Record<LegalDocumentKey, LegalDocument>
}
