import { createContext, useContext } from 'react'
import type { Character } from '../../api'
import { characterColorVar } from '../../novel/characterColors'

export interface OutlineContextValue {
  charactersById: Map<string, Character>
  // nodes the AI created or changed that the author has not seen yet
  aiPendingIds: Set<string>
}

export const OutlineContext = createContext<OutlineContextValue>({ charactersById: new Map(), aiPendingIds: new Set() })

export function useOutlineContext(): OutlineContextValue {
  return useContext(OutlineContext)
}

// color of a character (or the neutral slate when it no longer exists)
export function characterColor(character: Character | undefined): string {
  return character ? characterColorVar[character.color] : 'var(--character-slate)'
}
