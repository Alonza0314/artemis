import { NovelStatus, type Genre, type Novel, type NovelInput } from '../api'
import type { TranslationKey, TranslationParams } from '../i18n/types'

// Client-side mirror of the backend's novel rules (PUT /api/me/novels/{id}).
// It only gives instant feedback; the server stays the authority and answers
// 400 INVALID_NOVEL with `field`.
export const novelLimits = {
  title: 100,
  synopsis: 2000,
  genres: 5,
  tags: 10,
  tag: 20,
} as const

// charCount counts characters (code points) like the backend's runes.
export function charCount(value: string): number {
  return [...value].length
}

// dictionary key of each status. Typed as Record<NovelStatus, ...>, so a
// status added to openapi.yaml fails the build until it is translated here.
const statusKeys: Record<NovelStatus, TranslationKey> = {
  draft: 'novel.status.draft',
  serializing: 'novel.status.serializing',
  completed: 'novel.status.completed',
  hiatus: 'novel.status.hiatus',
}

export const allStatuses: NovelStatus[] = Object.values(NovelStatus)

export function statusKey(status: NovelStatus): TranslationKey {
  return statusKeys[status]
}

// the Badge tone of each status
export function statusTone(status: NovelStatus): 'neutral' | 'accent' | 'strong' | 'muted' {
  switch (status) {
    case 'serializing':
      return 'accent'
    case 'completed':
      return 'strong'
    case 'hiatus':
      return 'muted'
    default:
      return 'neutral'
  }
}

// the fields the server may name in ErrorResponse.field
export type NovelField = 'title' | 'synopsis' | 'genres' | 'tags' | 'status'

const novelFields: NovelField[] = ['title', 'synopsis', 'genres', 'tags', 'status']

export function isNovelField(value: unknown): value is NovelField {
  return typeof value === 'string' && (novelFields as string[]).includes(value)
}

export interface FieldError {
  key: TranslationKey
  params?: TranslationParams
}

export type NovelErrors = Partial<Record<NovelField, FieldError>>

export interface NovelDraft {
  title: string
  synopsis: string
  genres: Genre[]
  tags: string[]
  status: NovelStatus
}

export function draftOf(novel: Novel): NovelDraft {
  return {
    title: novel.title,
    synopsis: novel.synopsis,
    genres: [...novel.genres],
    tags: [...novel.tags],
    status: novel.status,
  }
}

// toInput is what gets sent: values trimmed like the server stores them
export function toInput(draft: NovelDraft): NovelInput {
  return {
    title: draft.title.trim(),
    synopsis: draft.synopsis.trim(),
    genres: draft.genres,
    tags: draft.tags.map((tag) => tag.trim()),
    status: draft.status,
  }
}

export function sameInput(a: NovelInput, b: NovelInput): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

export function tooLong(max: number): FieldError {
  return { key: 'novel.errors.tooLong', params: { max } }
}

// validateTitle is shared by the create dialog and the info form
export function validateTitle(title: string): FieldError | undefined {
  const value = title.trim()
  if (value === '') return { key: 'novel.errors.titleRequired' }
  if (charCount(value) > novelLimits.title) return tooLong(novelLimits.title)
  return undefined
}

export function validateNovel(draft: NovelDraft): NovelErrors {
  const errors: NovelErrors = {}
  const title = validateTitle(draft.title)
  if (title) errors.title = title
  if (charCount(draft.synopsis.trim()) > novelLimits.synopsis) errors.synopsis = tooLong(novelLimits.synopsis)
  if (draft.genres.length > novelLimits.genres || new Set(draft.genres).size !== draft.genres.length) {
    errors.genres = { key: 'novelInfo.genres.tooMany', params: { max: novelLimits.genres } }
  }
  const lowered = draft.tags.map((tag) => tag.trim().toLowerCase())
  if (
    draft.tags.length > novelLimits.tags
    || new Set(lowered).size !== lowered.length
    || draft.tags.some((tag) => tag.trim() === '' || charCount(tag.trim()) > novelLimits.tag)
  ) {
    errors.tags = { key: 'novelInfo.tags.invalid', params: { max: novelLimits.tags, length: novelLimits.tag } }
  }
  return errors
}

export function hasErrors(errors: NovelErrors): boolean {
  return Object.values(errors).some((error) => error !== undefined)
}
