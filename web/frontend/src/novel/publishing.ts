import type { ChapterStatus, ChapterSummary, ManuscriptVolume, Submission, SubmissionItemDecision } from '../api'
import type { TranslationKey, TranslationParams } from '../i18n/types'
import { flatChapters, type ChapterPlace } from './manuscript'

// The review and publishing rules of the backend (see createSubmission and
// publishChapters in openapi.yaml), mirrored so the manuscript page can say
// up front what can be sent. The server stays the authority.

// before a novel is listed, its first chapters are reviewed and published
// together
export const firstBatchSize = 10
// at most this many chapters per submission
export const maxSubmission = 50

export interface Problem {
  key: TranslationKey
  params?: TranslationParams
}

// isSubmittable: a draft or rejected chapter with some text
export function isSubmittable(chapter: ChapterSummary): boolean {
  return (chapter.status === 'draft' || chapter.status === 'rejected') && chapter.wordCount > 0
}

function isCleared(status: ChapterStatus): boolean {
  return status === 'approved' || status === 'published'
}

export type SubmitPlan =
  // not listed yet: the first chapters go together (`send` are those not
  // approved or published yet); `problem` says why it cannot be sent now
  | { kind: 'first', first: ChapterPlace[], send: ChapterPlace[], problem?: Problem }
  // listed: any submittable chapters
  | { kind: 'free', candidates: ChapterPlace[] }

export function submitPlan(volumes: ManuscriptVolume[], listed: boolean): SubmitPlan {
  const flat = flatChapters(volumes)
  if (listed) {
    return { kind: 'free', candidates: flat.filter((p) => p.chapter.status === 'draft' || p.chapter.status === 'rejected') }
  }
  const first = flat.slice(0, firstBatchSize)
  const send = first.filter((p) => !isCleared(p.chapter.status))
  let problem: Problem | undefined
  if (flat.length < firstBatchSize) {
    problem = { key: 'manuscript.submit.needTen', params: { count: flat.length, total: firstBatchSize } }
  } else if (send.length === 0) {
    problem = { key: 'manuscript.submit.firstDone' }
  } else if (send.some((p) => p.chapter.status === 'pending')) {
    problem = { key: 'manuscript.submit.firstPending' }
  } else if (send.some((p) => p.chapter.wordCount === 0)) {
    problem = { key: 'manuscript.submit.firstEmpty' }
  }
  return { kind: 'first', first, send, problem }
}

export type PublishPlan =
  // not listed yet: the first chapters are published together
  | { kind: 'first', first: ChapterPlace[], send: ChapterPlace[], problem?: Problem }
  // listed: any approved chapters
  | { kind: 'free', candidates: ChapterPlace[] }

export function publishPlan(volumes: ManuscriptVolume[], listed: boolean): PublishPlan {
  const flat = flatChapters(volumes)
  if (listed) return { kind: 'free', candidates: flat.filter((p) => p.chapter.status === 'approved') }
  const first = flat.slice(0, firstBatchSize)
  const send = first.filter((p) => p.chapter.status === 'approved')
  const cleared = first.filter((p) => isCleared(p.chapter.status)).length
  let problem: Problem | undefined
  if (first.length < firstBatchSize || cleared < firstBatchSize) {
    problem = { key: 'manuscript.publish.firstNotApproved', params: { count: cleared, total: firstBatchSize } }
  }
  return { kind: 'first', first, send, problem }
}

// statusCounts counts the chapters of each status
export function statusCounts(volumes: ManuscriptVolume[]): Record<ChapterStatus, number> {
  const counts: Record<ChapterStatus, number> = { draft: 0, pending: 0, rejected: 0, approved: 0, published: 0 }
  for (const p of flatChapters(volumes)) counts[p.chapter.status] += 1
  return counts
}

// pendingSubmissionOf finds the open submission a chapter waits in
export function pendingSubmissionOf(submissions: Submission[], chapterId: string): Submission | undefined {
  return submissions.find((s) => s.status === 'pending'
    && s.items.some((item) => item.chapterId === chapterId && item.decision === 'pending'))
}

const decisionKeys: Record<SubmissionItemDecision, TranslationKey> = {
  pending: 'manuscript.submissions.decision.pending',
  approved: 'manuscript.submissions.decision.approved',
  rejected: 'manuscript.submissions.decision.rejected',
  withdrawn: 'manuscript.submissions.decision.withdrawn',
}

export function decisionKey(decision: SubmissionItemDecision): TranslationKey {
  return decisionKeys[decision]
}
