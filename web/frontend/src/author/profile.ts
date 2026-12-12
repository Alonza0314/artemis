import type { AuthorLink, AuthorProfile, AuthorProfileInput, Genre } from '../api'
import type { TranslationKey, TranslationParams } from '../i18n/types'

// Client-side mirror of the backend's author profile rules
// (PUT /api/me/author/profile). It only gives instant feedback; the server
// stays the authority and answers 400 INVALID_AUTHOR_PROFILE with `field`.
export const limits = {
  penName: 30,
  bio: 1000,
  announcement: 200,
  genres: 5,
  links: 5,
  linkLabel: 30,
  linkUrl: 300,
} as const

// the fields the server may name in ErrorResponse.field
export type ProfileField = 'penName' | 'bio' | 'announcement' | 'genres' | 'contactEmail' | 'links'

export const profileFields: ProfileField[] = ['penName', 'bio', 'announcement', 'genres', 'contactEmail', 'links']

export function isProfileField(value: unknown): value is ProfileField {
  return typeof value === 'string' && (profileFields as string[]).includes(value)
}

export interface FieldError {
  key: TranslationKey
  params?: TranslationParams
}

export interface LinkErrors {
  label?: FieldError
  url?: FieldError
}

export interface ProfileErrors {
  penName?: FieldError
  bio?: FieldError
  announcement?: FieldError
  genres?: FieldError
  contactEmail?: FieldError
  // the list as a whole (too many links)
  links?: FieldError
  // per row, same index as the form's rows
  linkRows: LinkErrors[]
}

// charCount counts characters (code points) like the backend's runes, so
// an emoji or a CJK extension character counts as one.
export function charCount(value: string): number {
  return [...value].length
}

// a link row as typed in the form (may be half filled)
export interface LinkDraft {
  label: string
  url: string
}

export interface ProfileDraft {
  penName: string
  bio: string
  genres: Genre[]
  announcement: string
  contactEmail: string
  links: LinkDraft[]
}

export const emptyDraft: ProfileDraft = {
  penName: '',
  bio: '',
  genres: [],
  announcement: '',
  contactEmail: '',
  links: [],
}

export function draftOf(profile: AuthorProfile | null): ProfileDraft {
  if (!profile) return emptyDraft
  return {
    penName: profile.penName,
    bio: profile.bio,
    genres: [...profile.genres],
    announcement: profile.announcement,
    contactEmail: profile.contactEmail,
    links: profile.links.map((link) => ({ label: link.label, url: link.url })),
  }
}

function isBlankRow(link: LinkDraft): boolean {
  return link.label.trim() === '' && link.url.trim() === ''
}

// toInput is what gets sent: values trimmed (the server stores them
// trimmed) and fully empty link rows dropped.
export function toInput(draft: ProfileDraft): AuthorProfileInput {
  return {
    penName: draft.penName.trim(),
    bio: draft.bio.trim(),
    genres: draft.genres,
    announcement: draft.announcement.trim(),
    contactEmail: draft.contactEmail.trim(),
    links: draft.links.filter((link) => !isBlankRow(link)).map((link): AuthorLink => ({
      label: link.label.trim(),
      url: link.url.trim(),
    })),
  }
}

export function sameInput(a: AuthorProfileInput, b: AuthorProfileInput): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

// a pragmatic address check: something@something.tld, no spaces
const emailPattern = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export function isValidEmail(value: string): boolean {
  return emailPattern.test(value)
}

// isHttpUrl: an absolute http(s) URL with a host. Also used before
// rendering any href, so a javascript: URL can never become a link.
export function isHttpUrl(value: string): boolean {
  try {
    const url = new URL(value)
    return (url.protocol === 'http:' || url.protocol === 'https:') && url.hostname !== ''
  } catch {
    return false
  }
}

function tooLong(max: number): FieldError {
  return { key: 'authorProfile.errors.tooLong', params: { max } }
}

export function validateProfile(draft: ProfileDraft): ProfileErrors {
  const errors: ProfileErrors = { linkRows: [] }

  const penName = draft.penName.trim()
  if (penName === '') errors.penName = { key: 'authorProfile.errors.penNameRequired' }
  else if (charCount(penName) > limits.penName) errors.penName = tooLong(limits.penName)

  if (charCount(draft.bio.trim()) > limits.bio) errors.bio = tooLong(limits.bio)
  if (charCount(draft.announcement.trim()) > limits.announcement) errors.announcement = tooLong(limits.announcement)

  if (draft.genres.length > limits.genres || new Set(draft.genres).size !== draft.genres.length) {
    errors.genres = { key: 'authorProfile.errors.tooManyGenres', params: { max: limits.genres } }
  }

  const email = draft.contactEmail.trim()
  if (email !== '' && !isValidEmail(email)) errors.contactEmail = { key: 'authorProfile.errors.emailInvalid' }

  if (draft.links.filter((link) => !isBlankRow(link)).length > limits.links) {
    errors.links = { key: 'authorProfile.errors.tooManyLinks', params: { max: limits.links } }
  }
  errors.linkRows = draft.links.map((link) => {
    if (isBlankRow(link)) return {}
    const row: LinkErrors = {}
    const label = link.label.trim()
    const url = link.url.trim()
    if (label === '') row.label = { key: 'authorProfile.errors.linkLabelRequired' }
    else if (charCount(label) > limits.linkLabel) row.label = tooLong(limits.linkLabel)
    if (url === '') row.url = { key: 'authorProfile.errors.linkUrlRequired' }
    else if (charCount(url) > limits.linkUrl) row.url = tooLong(limits.linkUrl)
    else if (!isHttpUrl(url)) row.url = { key: 'authorProfile.errors.linkUrlInvalid' }
    return row
  })

  return errors
}

export function hasErrors(errors: ProfileErrors): boolean {
  return profileFields.some((field) => errors[field] !== undefined)
    || errors.linkRows.some((row) => row.label !== undefined || row.url !== undefined)
}
