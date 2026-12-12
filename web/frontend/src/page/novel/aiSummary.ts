import type { RevisionSummary } from '../../api'
import type { TFunction } from '../../i18n/types'

// describeAiUpdate lists what a batch of AI revisions touched, e.g.
// "Outline, 2 notes" / 「大綱、2 篇隨筆」
export function describeAiUpdate(revisions: RevisionSummary[], t: TFunction): string {
  const ids = { novel: new Set<string>(), outline: new Set<string>(), note: new Set<string>(), character: new Set<string>() }
  for (const r of revisions) ids[r.target].add(r.targetId)
  const parts: string[] = []
  if (ids.novel.size > 0) parts.push(t('ai.live.items.novel'))
  if (ids.outline.size > 0) parts.push(t('ai.live.items.outline'))
  if (ids.note.size === 1) parts.push(t('ai.live.items.noteOne'))
  else if (ids.note.size > 1) parts.push(t('ai.live.items.notes', { count: ids.note.size }))
  if (ids.character.size === 1) parts.push(t('ai.live.items.characterOne'))
  else if (ids.character.size > 1) parts.push(t('ai.live.items.characters', { count: ids.character.size }))
  return parts.join(t('ai.live.separator'))
}
