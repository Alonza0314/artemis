import { CharacterRole, type Character, type CharacterColor, type CharacterInput } from '../api'
import type { TranslationKey } from '../i18n/types'
import { characterColors } from './characterColors'
import { charCount, tooLong, type FieldError } from './novelInfo'

// Client-side mirror of the backend's character rules
// (POST/PUT /api/me/novels/{id}/characters). The server stays the authority
// and answers 400 INVALID_CHARACTER with `field`.
export const characterLimits = {
  name: 50,
  aliases: 10,
  alias: 50,
  gender: 20,
  age: 20,
  text: 2000,
} as const

// Typed as Record<..., TranslationKey>, so a role or color added to
// openapi.yaml fails the build until it is translated here.
const roleKeys: Record<CharacterRole, TranslationKey> = {
  protagonist: 'characters.role.protagonist',
  antagonist: 'characters.role.antagonist',
  supporting: 'characters.role.supporting',
  minor: 'characters.role.minor',
  other: 'characters.role.other',
}

const colorKeys: Record<CharacterColor, TranslationKey> = {
  teal: 'characters.color.teal',
  sky: 'characters.color.sky',
  violet: 'characters.color.violet',
  rose: 'characters.color.rose',
  coral: 'characters.color.coral',
  amber: 'characters.color.amber',
  lime: 'characters.color.lime',
  slate: 'characters.color.slate',
}

export const allRoles: CharacterRole[] = Object.values(CharacterRole)

export function roleKey(role: CharacterRole): TranslationKey {
  return roleKeys[role]
}

export function colorKey(color: CharacterColor): TranslationKey {
  return colorKeys[color]
}

// the long free-text fields, all limited to characterLimits.text
export type CharacterTextField = 'appearance' | 'personality' | 'background' | 'notes'
export const textFields: CharacterTextField[] = ['appearance', 'personality', 'background', 'notes']

// the fields the server may name in ErrorResponse.field (`novel`: the
// novel already has the maximum number of characters)
export type CharacterField = 'name' | 'aliases' | 'role' | 'gender' | 'age' | CharacterTextField | 'color'

const characterFields: CharacterField[] = ['name', 'aliases', 'role', 'gender', 'age', ...textFields, 'color']

export function isCharacterField(value: unknown): value is CharacterField {
  return typeof value === 'string' && (characterFields as string[]).includes(value)
}

export type CharacterErrors = Partial<Record<CharacterField, FieldError>>

export type CharacterDraft = CharacterInput

// newDraft is an empty character; the color rotates through the palette so
// new characters are easy to tell apart.
export function newDraft(existing: number): CharacterDraft {
  return {
    name: '',
    aliases: [],
    role: 'supporting',
    gender: '',
    age: '',
    appearance: '',
    personality: '',
    background: '',
    notes: '',
    color: characterColors[existing % characterColors.length],
  }
}

export function draftOf(character: Character): CharacterDraft {
  return {
    name: character.name,
    aliases: [...character.aliases],
    role: character.role,
    gender: character.gender,
    age: character.age,
    appearance: character.appearance,
    personality: character.personality,
    background: character.background,
    notes: character.notes,
    color: character.color,
  }
}

export function toInput(draft: CharacterDraft): CharacterInput {
  return {
    name: draft.name.trim(),
    aliases: draft.aliases.map((alias) => alias.trim()),
    role: draft.role,
    gender: draft.gender.trim(),
    age: draft.age.trim(),
    appearance: draft.appearance.trim(),
    personality: draft.personality.trim(),
    background: draft.background.trim(),
    notes: draft.notes.trim(),
    color: draft.color,
  }
}

export function sameInput(a: CharacterInput, b: CharacterInput): boolean {
  return JSON.stringify(a) === JSON.stringify(b)
}

export function validateCharacter(draft: CharacterDraft): CharacterErrors {
  const errors: CharacterErrors = {}
  const name = draft.name.trim()
  if (name === '') errors.name = { key: 'characters.errors.nameRequired' }
  else if (charCount(name) > characterLimits.name) errors.name = tooLong(characterLimits.name)

  const aliases = draft.aliases.map((alias) => alias.trim())
  if (
    aliases.length > characterLimits.aliases
    || new Set(aliases).size !== aliases.length
    || aliases.some((alias) => alias === '' || charCount(alias) > characterLimits.alias)
  ) {
    errors.aliases = { key: 'characters.errors.aliasesInvalid', params: { max: characterLimits.aliases, length: characterLimits.alias } }
  }

  if (charCount(draft.gender.trim()) > characterLimits.gender) errors.gender = tooLong(characterLimits.gender)
  if (charCount(draft.age.trim()) > characterLimits.age) errors.age = tooLong(characterLimits.age)
  for (const field of textFields) {
    if (charCount(draft[field].trim()) > characterLimits.text) errors[field] = tooLong(characterLimits.text)
  }
  return errors
}

export function hasErrors(errors: CharacterErrors): boolean {
  return Object.values(errors).some((error) => error !== undefined)
}

// matchesSearch: the name or an alias contains the query, ignoring case
export function matchesSearch(character: Character, query: string): boolean {
  const needle = query.trim().toLocaleLowerCase()
  if (needle === '') return true
  return [character.name, ...character.aliases].some((value) => value.toLocaleLowerCase().includes(needle))
}

// initialOf is the first character (code point) of a name, for the avatar
export function initialOf(name: string): string {
  return ([...name.trim()][0] ?? '?').toLocaleUpperCase()
}
