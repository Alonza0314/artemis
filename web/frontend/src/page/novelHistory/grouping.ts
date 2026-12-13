import type { RevisionSummary } from '../../api'

// one line of the history list: a single revision, or a run of AI revisions
// of one session (shown together, with "undo this session")
export type HistoryEntry =
  | { kind: 'single', revision: RevisionSummary }
  | { kind: 'session', sessionId: string, tokenName: string, revisions: RevisionSummary[] }

export interface HistoryDay {
  // local date, yyyy-mm-dd
  key: string
  // an ISO time of that day, for the heading
  iso: string
  entries: HistoryEntry[]
}

function dayKey(iso: string): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso.slice(0, 10)
  const pad = (n: number) => String(n).padStart(2, '0')
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

// groupHistory turns revisions (newest first) into days of entries.
// Consecutive AI revisions with the same session become one entry; an entry
// belongs to the day of its newest revision.
export function groupHistory(revisions: RevisionSummary[]): HistoryDay[] {
  const entries: HistoryEntry[] = []
  for (const revision of revisions) {
    const sessionId = revision.actor.kind === 'ai' ? revision.sessionId : undefined
    const last = entries[entries.length - 1]
    if (sessionId && last?.kind === 'session' && last.sessionId === sessionId) {
      last.revisions.push(revision)
    } else if (sessionId) {
      entries.push({ kind: 'session', sessionId, tokenName: revision.actor.tokenName ?? '', revisions: [revision] })
    } else {
      entries.push({ kind: 'single', revision })
    }
  }

  const days: HistoryDay[] = []
  for (const entry of entries) {
    const iso = entry.kind === 'single' ? entry.revision.updatedAt : entry.revisions[0].updatedAt
    const key = dayKey(iso)
    const day = days[days.length - 1]
    if (day?.key === key) day.entries.push(entry)
    else days.push({ key, iso, entries: [entry] })
  }
  return days
}

// mergeRevisions puts newer revisions in front of a list (by seq, newest
// first), replacing ones with the same id
export function mergeRevisions(current: RevisionSummary[], incoming: RevisionSummary[]): RevisionSummary[] {
  const byId = new Map(current.map((r) => [r.id, r]))
  for (const r of incoming) byId.set(r.id, r)
  return [...byId.values()].sort((x, y) => y.seq - x.seq)
}
