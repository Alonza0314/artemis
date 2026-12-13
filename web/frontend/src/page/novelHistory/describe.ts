import type { RevisionAction, RevisionSummary, RevisionTarget } from '../../api'
import type { Locale } from '../../i18n/locales'
import type { TFunction, TranslationKey } from '../../i18n/types'

// Typed as Record<target, Record<action, ...>>, so a target or action added to
// openapi.yaml fails the build until it is described here.
const sentenceKeys: Record<RevisionTarget, Record<RevisionAction, TranslationKey>> = {
  novel: {
    create: 'history.sentence.novel.create',
    update: 'history.sentence.novel.update',
    delete: 'history.sentence.novel.delete',
    restore: 'history.sentence.novel.restore',
  },
  note: {
    create: 'history.sentence.note.create',
    update: 'history.sentence.note.update',
    delete: 'history.sentence.note.delete',
    restore: 'history.sentence.note.restore',
  },
  character: {
    create: 'history.sentence.character.create',
    update: 'history.sentence.character.update',
    delete: 'history.sentence.character.delete',
    restore: 'history.sentence.character.restore',
  },
  outline: {
    create: 'history.sentence.outline.create',
    update: 'history.sentence.outline.update',
    delete: 'history.sentence.outline.delete',
    restore: 'history.sentence.outline.restore',
  },
  volume: {
    create: 'history.sentence.volume.create',
    update: 'history.sentence.volume.update',
    delete: 'history.sentence.volume.delete',
    restore: 'history.sentence.volume.restore',
  },
  chapter: {
    create: 'history.sentence.chapter.create',
    update: 'history.sentence.chapter.update',
    delete: 'history.sentence.chapter.delete',
    restore: 'history.sentence.chapter.restore',
  },
  manuscript: {
    create: 'history.sentence.manuscript.create',
    update: 'history.sentence.manuscript.update',
    delete: 'history.sentence.manuscript.delete',
    restore: 'history.sentence.manuscript.restore',
  },
}

// describeRevision is what happened, as a sentence, e.g. 新增了隨筆「…」
export function describeRevision(revision: RevisionSummary, t: TFunction): string {
  const title = revision.summary.trim() || t('history.untitled')
  return t(sentenceKeys[revision.target][revision.action], { title })
}

// canRestore: undoing the creation of a novel is refused by the server
export function canRestore(revision: RevisionSummary): boolean {
  return !(revision.target === 'novel' && revision.action === 'create')
}

export function formatTime(iso: string, locale: Locale): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit' }).format(date)
}

// timeLabel is the time of a revision, or a range when author saves were
// merged into it (updatedAt later than createdAt)
export function timeLabel(revision: Pick<RevisionSummary, 'createdAt' | 'updatedAt'>, locale: Locale, t: TFunction): string {
  const from = formatTime(revision.createdAt, locale)
  const to = formatTime(revision.updatedAt, locale)
  if (from === to) return to
  return t('history.timeRange', { from, to })
}

// dayLabel: "Today", "Yesterday", else a date with the weekday
export function dayLabel(iso: string, locale: Locale, t: TFunction): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  const today = new Date()
  const yesterday = new Date(today.getFullYear(), today.getMonth(), today.getDate() - 1)
  if (date.toDateString() === today.toDateString()) return t('history.today')
  if (date.toDateString() === yesterday.toDateString()) return t('history.yesterday')
  return new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric', weekday: 'short' }).format(date)
}
