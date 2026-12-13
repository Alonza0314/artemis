import type { Chapter, ChapterStatus, ChapterSummary, ManuscriptOrder, ManuscriptVolume } from '../api'
import type { TFunction, TranslationKey } from '../i18n/types'

// server-side limits of the manuscript (see createVolume / createChapter in
// openapi.yaml); lengths count characters (code points)
export const manuscriptLimits = {
  title: 100,
  content: 100000,
  volumes: 100,
  chapters: 2000,
} as const

// Go's unicode.IsSpace, which the backend uses for word counts: ASCII
// whitespace, U+0085, U+00A0 and the Unicode space separators (including
// the full-width space U+3000 of a Chinese paragraph indent)
const space = /[\t\n\v\f\r \u0085\u00a0\u1680\u2000-\u200a\u2028\u2029\u202f\u205f\u3000]/

// countWords is the word count of a text the way the backend counts it:
// characters (code points) that are not whitespace
export function countWords(text: string): number {
  let count = 0
  for (const ch of text) {
    if (!space.test(ch)) count++
  }
  return count
}

// runeLength counts characters like the backend (code points)
export function runeLength(text: string): number {
  return [...text].length
}

// volumeLabel is what a volume is shown as: its title, else "Volume N" by
// its position (0-based index)
export function volumeLabel(title: string, index: number, t: TFunction): string {
  return title.trim() || t('manuscript.fallback.volume', { n: index + 1 })
}

// chapterLabel is what a chapter is shown as: its title, else "Chapter N"
// by its position in its volume (0-based index)
export function chapterLabel(title: string, index: number, t: TFunction): string {
  return title.trim() || t('manuscript.fallback.chapter', { n: index + 1 })
}

// orderOf is the complete order reorderManuscript expects
export function orderOf(volumes: ManuscriptVolume[]): ManuscriptOrder {
  return { volumes: volumes.map((v) => ({ id: v.id, chapterIds: v.chapters.map((c) => c.id) })) }
}

export function sameOrder(a: ManuscriptVolume[], b: ManuscriptVolume[]): boolean {
  return JSON.stringify(orderOf(a)) === JSON.stringify(orderOf(b))
}

// withWordCounts recomputes each volume's word count from its chapters
export function withWordCounts(volumes: ManuscriptVolume[]): ManuscriptVolume[] {
  return volumes.map((v) => {
    const wordCount = v.chapters.reduce((sum, c) => sum + c.wordCount, 0)
    return wordCount === v.wordCount ? v : { ...v, wordCount }
  })
}

export interface ChapterPlace {
  chapter: ChapterSummary
  volume: ManuscriptVolume
  volumeIndex: number
  // position in its volume
  index: number
}

// flatChapters lists every chapter in reading order (across volumes)
export function flatChapters(volumes: ManuscriptVolume[]): ChapterPlace[] {
  const out: ChapterPlace[] = []
  volumes.forEach((volume, volumeIndex) => {
    volume.chapters.forEach((chapter, index) => out.push({ chapter, volume, volumeIndex, index }))
  })
  return out
}

export function findChapter(volumes: ManuscriptVolume[], chapterId: string): ChapterPlace | undefined {
  return flatChapters(volumes).find((p) => p.chapter.id === chapterId)
}

// summaryOfChapter turns a saved chapter into its table-of-contents entry
export function summaryOfChapter(chapter: Chapter): ChapterSummary {
  return {
    id: chapter.id,
    novelId: chapter.novelId,
    volumeId: chapter.volumeId,
    title: chapter.title,
    status: chapter.status,
    wordCount: chapter.wordCount,
    version: chapter.version,
    aiPending: chapter.aiPending,
    createdAt: chapter.createdAt,
    updatedAt: chapter.updatedAt,
    review: chapter.review,
    publishedAt: chapter.publishedAt,
    hasUnpublishedChanges: chapter.hasUnpublishedChanges,
  }
}

// moveChapter puts a chapter into a volume at an index (clamped); the
// volumes are copied, not changed
export function moveChapter(
  volumes: ManuscriptVolume[],
  chapterId: string,
  toVolumeId: string,
  toIndex: number,
): ManuscriptVolume[] {
  const place = findChapter(volumes, chapterId)
  if (!place) return volumes
  const moved = { ...place.chapter, volumeId: toVolumeId }
  const without = volumes.map((v) =>
    v.id === place.volume.id ? { ...v, chapters: v.chapters.filter((c) => c.id !== chapterId) } : v,
  )
  return withWordCounts(
    without.map((v) => {
      if (v.id !== toVolumeId) return v
      const chapters = [...v.chapters]
      chapters.splice(Math.max(0, Math.min(toIndex, chapters.length)), 0, moved)
      return { ...v, chapters }
    }),
  )
}

// moveVolume moves a volume to an index (clamped)
export function moveVolume(volumes: ManuscriptVolume[], volumeId: string, toIndex: number): ManuscriptVolume[] {
  const from = volumes.findIndex((v) => v.id === volumeId)
  if (from < 0) return volumes
  const next = [...volumes]
  const [item] = next.splice(from, 1)
  next.splice(Math.max(0, Math.min(toIndex, next.length)), 0, item)
  return next
}

export const chapterStatuses: ChapterStatus[] = ['draft', 'pending', 'rejected', 'approved', 'published']

const chapterStatusKeys: Record<ChapterStatus, TranslationKey> = {
  draft: 'manuscript.chapterStatus.draft',
  pending: 'manuscript.chapterStatus.pending',
  rejected: 'manuscript.chapterStatus.rejected',
  approved: 'manuscript.chapterStatus.approved',
  published: 'manuscript.chapterStatus.published',
}

export function isChapterStatus(value: string): value is ChapterStatus {
  return (chapterStatuses as string[]).includes(value)
}

// chapterStatusKey is the dictionary key of a status; anything unknown (such
// as the legacy "done" in old history entries) reads as draft
export function chapterStatusKey(status: string): TranslationKey {
  return isChapterStatus(status) ? chapterStatusKeys[status] : chapterStatusKeys.draft
}
