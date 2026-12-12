import type { TranslationKey } from '../../i18n/types'

// Client-side mirror of the server's rules for createAiToken (openapi.yaml);
// the server stays the authority (400 INVALID_AI_TOKEN with `field`,
// AI_TOKEN_LIMIT).
export const tokenLimits = {
  name: 50,
  novels: 50,
  tokens: 20,
} as const

// days until a new token expires; 0 = never
export const expiryOptions = [7, 30, 90, 365, 0] as const
export const defaultExpiry = 90

export type TokenField = 'name' | 'novelIds' | 'expiresInDays'

export interface TokenDraft {
  name: string
  allNovels: boolean
  novelIds: string[]
  expiresInDays: number
}

export type TokenErrors = Partial<Record<TokenField, TranslationKey>>

export function isTokenField(value: unknown): value is TokenField {
  return value === 'name' || value === 'novelIds' || value === 'expiresInDays'
}

export function validateToken(draft: TokenDraft): TokenErrors {
  const errors: TokenErrors = {}
  const name = [...draft.name.trim()].length
  if (name === 0) errors.name = 'mcp.create.errors.nameRequired'
  else if (name > tokenLimits.name) errors.name = 'mcp.create.errors.nameTooLong'
  if (!draft.allNovels) {
    if (draft.novelIds.length === 0) errors.novelIds = 'mcp.create.errors.novelsRequired'
    else if (draft.novelIds.length > tokenLimits.novels) errors.novelIds = 'mcp.create.errors.novelsTooMany'
  }
  if (!Number.isInteger(draft.expiresInDays) || draft.expiresInDays < 0 || draft.expiresInDays > 365) {
    errors.expiresInDays = 'mcp.create.errors.expiry'
  }
  return errors
}

// formatDateTime: a date with the time, e.g. "Dec 12, 2026, 14:05"
export function formatDateTime(iso: string, locale: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return new Intl.DateTimeFormat(locale, {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }).format(date)
}
