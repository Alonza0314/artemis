import type { Note, NoteSummary } from '../../api'

// server-side limits of a note (see createNote in openapi.yaml); lengths
// count characters (runes), not UTF-16 code units
export const noteLimits = {
  title: 100,
  content: 50000,
  notes: 1000,
  excerpt: 160,
} as const

// runeLength counts characters the way the backend does (code points), so
// an emoji counts as one
export function runeLength(text: string): number {
  return [...text].length
}

// excerptOf mirrors the backend's NoteSummary.excerpt: the content with
// whitespace collapsed, cut to the first 160 characters
export function excerptOf(content: string): string {
  const collapsed = content.split(/\s+/).filter(Boolean).join(' ')
  return [...collapsed].slice(0, noteLimits.excerpt).join('')
}

// summaryOf turns a saved note into its list item
export function summaryOf(note: Note): NoteSummary {
  return {
    id: note.id,
    novelId: note.novelId,
    title: note.title,
    excerpt: excerptOf(note.content),
    pinned: note.pinned,
    aiPending: note.aiPending,
    version: note.version,
    createdAt: note.createdAt,
    updatedAt: note.updatedAt,
  }
}

// sortNotes orders the list like the backend: pinned first, then the most
// recently updated
export function sortNotes(notes: NoteSummary[]): NoteSummary[] {
  return [...notes].sort((a, b) => {
    if (a.pinned !== b.pinned) return a.pinned ? -1 : 1
    const byDate = Date.parse(b.updatedAt) - Date.parse(a.updatedAt)
    if (byDate !== 0 && !Number.isNaN(byDate)) return byDate
    return a.id < b.id ? -1 : a.id > b.id ? 1 : 0
  })
}

// fallbackTitle is what an untitled note is listed as: the start of its
// text without leading Markdown markers (#, >, -, 1., [ ]), or '' when
// there is no text either
export function fallbackTitle(excerpt: string): string {
  const text = excerpt
    .replace(/^(?:\s*(?:#{1,6}|>|[-*+]|\d+[.)]|\[[ xX]\])\s+)+/, '')
    .replace(/[*_`~]/g, '')
    .trim()
  const chars = [...text]
  return chars.length > 40 ? `${chars.slice(0, 40).join('')}…` : text
}
