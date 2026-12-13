import { api } from '../apiClient'

// A small in-memory cache of cover images as object URLs. The cover
// endpoints need the bearer token, so an <img> cannot load them directly:
// the image is fetched as a blob once per cover and version
// (coverUpdatedAt) and shared by every place that shows it. An entry
// nobody shows any more is revoked after a while; a newer version of the
// same cover replaces the older one right away.
//
// A cover comes from one of three endpoints (CoverSource): the author's own
// novel, a listed novel for readers, or a review submission for reviewers.

export type CoverState =
  | { status: 'loading' }
  | { status: 'ready', url: string }
  | { status: 'error' }

// where a cover is fetched from; `id` is the novel id, or for 'review' the
// submission id
export type CoverSource = 'own' | 'public' | 'review'

export interface CoverRef {
  source: CoverSource
  id: string
}

interface Entry {
  // the cover this is a version of (source + id)
  group: string
  state: CoverState
  refs: number
  listeners: Set<() => void>
  evictTimer?: number
}

const keepUnused = 60_000
const entries = new Map<string, Entry>()

export const loadingState: CoverState = { status: 'loading' }

function groupOf(ref: CoverRef): string {
  return `${ref.source}:${ref.id}`
}

export function coverKey(ref: CoverRef, stamp: string | undefined): string {
  return `${groupOf(ref)}|${stamp ?? ''}`
}

function setState(key: string, state: CoverState) {
  const entry = entries.get(key)
  if (!entry) {
    if (state.status === 'ready') URL.revokeObjectURL(state.url)
    return
  }
  entry.state = state
  for (const listener of [...entry.listeners]) listener()
}

function evict(key: string) {
  const entry = entries.get(key)
  if (!entry) return
  window.clearTimeout(entry.evictTimer)
  entries.delete(key)
  if (entry.state.status === 'ready') URL.revokeObjectURL(entry.state.url)
}

// older versions of a cover that nobody shows are dropped at once
function dropOlder(group: string, keep: string) {
  for (const [key, entry] of entries) {
    if (key !== keep && entry.group === group && entry.refs === 0) evict(key)
  }
}

function request(ref: CoverRef) {
  const options = { responseType: 'blob' as const }
  switch (ref.source) {
    case 'public':
      return api.getPublicCover(ref.id, options)
    case 'review':
      return api.getReviewCover(ref.id, options)
    default:
      return api.getCover(ref.id, options)
  }
}

function fetchCover(key: string, ref: CoverRef) {
  request(ref)
    .then((response) => {
      const data: unknown = response.data
      if (!(data instanceof Blob)) throw new Error('not an image')
      setState(key, { status: 'ready', url: URL.createObjectURL(data) })
    })
    .catch(() => setState(key, { status: 'error' }))
}

// subscribeCover starts showing a cover: fetches it when needed and calls
// `listener` whenever its state changes; returns the unsubscribe function
export function subscribeCover(ref: CoverRef, stamp: string | undefined, listener: () => void): () => void {
  const key = coverKey(ref, stamp)
  const group = groupOf(ref)
  let entry = entries.get(key)
  if (!entry) {
    entry = { group, state: loadingState, refs: 0, listeners: new Set() }
    entries.set(key, entry)
    fetchCover(key, ref)
  }
  window.clearTimeout(entry.evictTimer)
  entry.refs += 1
  entry.listeners.add(listener)
  dropOlder(group, key)
  const current = entry
  return () => {
    current.listeners.delete(listener)
    current.refs -= 1
    if (current.refs <= 0) {
      current.refs = 0
      current.evictTimer = window.setTimeout(() => evict(key), keepUnused)
    }
  }
}

export function coverSnapshot(ref: CoverRef, stamp: string | undefined): CoverState {
  return entries.get(coverKey(ref, stamp))?.state ?? loadingState
}

// primeCover puts a just-uploaded image into the cache, so it shows without
// being downloaded again (the author's own cover)
export function primeCover(novelId: string, stamp: string | undefined, image: Blob) {
  const ref: CoverRef = { source: 'own', id: novelId }
  const key = coverKey(ref, stamp)
  if (entries.has(key)) return
  entries.set(key, {
    group: groupOf(ref),
    state: { status: 'ready', url: URL.createObjectURL(image) },
    refs: 0,
    listeners: new Set(),
    evictTimer: window.setTimeout(() => evict(key), keepUnused),
  })
}
