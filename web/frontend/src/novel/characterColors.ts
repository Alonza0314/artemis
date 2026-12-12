import type { CharacterColor } from '../api'

// CSS variable for each CharacterColor (defined in index.css). Used for the
// character's avatar/badge and for its character lines in the outline.
export const characterColorVar: Record<CharacterColor, string> = {
  teal: 'var(--character-teal)',
  sky: 'var(--character-sky)',
  violet: 'var(--character-violet)',
  rose: 'var(--character-rose)',
  coral: 'var(--character-coral)',
  amber: 'var(--character-amber)',
  lime: 'var(--character-lime)',
  slate: 'var(--character-slate)',
}

export const characterColors = Object.keys(characterColorVar) as CharacterColor[]
