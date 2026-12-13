import type { RevisionSummary, RevisionTarget } from '../../api'
import type { TFunction } from '../../i18n/types'

// describeAiUpdate lists what a batch of AI revisions touched, e.g.
// "Outline, 2 notes" / 「大綱、2 篇隨筆」
export function describeAiUpdate(revisions: RevisionSummary[], t: TFunction): string {
  const ids: Record<RevisionTarget, Set<string>> = {
    novel: new Set(),
    outline: new Set(),
    note: new Set(),
    character: new Set(),
    volume: new Set(),
    chapter: new Set(),
    manuscript: new Set(),
  }
  for (const r of revisions) ids[r.target].add(r.targetId)
  const parts: string[] = []
  if (ids.novel.size > 0) parts.push(t('ai.live.items.novel'))
  if (ids.outline.size > 0) parts.push(t('ai.live.items.outline'))
  if (ids.chapter.size === 1) parts.push(t('ai.live.items.chapterOne'))
  else if (ids.chapter.size > 1) parts.push(t('ai.live.items.chapters', { count: ids.chapter.size }))
  // volumes and the order: the table of contents of the manuscript
  if (ids.volume.size > 0 || ids.manuscript.size > 0) parts.push(t('ai.live.items.manuscript'))
  if (ids.note.size === 1) parts.push(t('ai.live.items.noteOne'))
  else if (ids.note.size > 1) parts.push(t('ai.live.items.notes', { count: ids.note.size }))
  if (ids.character.size === 1) parts.push(t('ai.live.items.characterOne'))
  else if (ids.character.size > 1) parts.push(t('ai.live.items.characters', { count: ids.character.size }))
  return parts.join(t('ai.live.separator'))
}
