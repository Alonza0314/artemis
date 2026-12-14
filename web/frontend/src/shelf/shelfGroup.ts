import type { TranslationKey } from '../i18n/types'

// the backend's rule for shelf group names (processor/shelf.go)
export const maxGroupNameLength = 30

// validateGroupName returns the message key of what is wrong with name, or
// undefined when it is fine: 1 to 30 characters after trimming.
export function validateGroupName(name: string): TranslationKey | undefined {
  const length = [...name.trim()].length
  if (length === 0) return 'shelf.groupDialog.required'
  if (length > maxGroupNameLength) return 'shelf.groupDialog.tooLong'
  return undefined
}
