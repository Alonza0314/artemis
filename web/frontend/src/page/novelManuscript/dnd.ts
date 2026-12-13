import type { UniqueIdentifier } from '@dnd-kit/core'

// Drag and drop ids of the table of contents: volumes and chapters share
// one DndContext, so their ids carry a prefix. A volume also has a drop
// zone on its header, so a chapter can be dropped into an empty or
// collapsed volume.
export type DragKind = 'volume' | 'chapter' | 'volumeDrop'

const prefixes: Record<DragKind, string> = { volume: 'v:', chapter: 'c:', volumeDrop: 'vd:' }

export const volumeDragId = (id: string) => prefixes.volume + id
export const chapterDragId = (id: string) => prefixes.chapter + id
export const volumeDropId = (id: string) => prefixes.volumeDrop + id

export function dragKind(id: UniqueIdentifier): DragKind | null {
  const s = String(id)
  if (s.startsWith(prefixes.volumeDrop)) return 'volumeDrop'
  if (s.startsWith(prefixes.volume)) return 'volume'
  if (s.startsWith(prefixes.chapter)) return 'chapter'
  return null
}

export function idOf(id: UniqueIdentifier): string {
  const s = String(id)
  return s.slice(s.indexOf(':') + 1)
}
