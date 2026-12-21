import { apiBaseUrl } from '../apiClient'
import { csrfToken, hasSession } from '../auth/session'

// Where a reader left off in a novel: the chapter they had open and how far
// down its text they were, as a 0..1 fraction (0 = the top, 1 = the end in
// view). A fraction of the text survives another font size or page width.

// the query parameter that carries the fraction into a chapter page (繼續閱讀)
export const progressParam = 'p'

// chapterPath is the reader page of chapterId, opened progress down its text
// (the top when progress is missing or 0)
export function chapterPath(novelId: string, chapterId: string, progress?: number): string {
  const path = `/read/${encodeURIComponent(novelId)}/${encodeURIComponent(chapterId)}`
  return progress && progress > 0 ? `${path}?${progressParam}=${progress}` : path
}

// parseProgress reads a fraction from the query, or null when it is missing
// or not a number in 0..1
export function parseProgress(value: string | null): number | null {
  if (value === null || value.trim() === '') return null
  const p = Number(value)
  return Number.isFinite(p) && p >= 0 && p <= 1 ? p : null
}

// the height the sticky top bar (phones) covers at the top of the window
function topOffset(): number {
  const value = parseFloat(getComputedStyle(document.documentElement).getPropertyValue('--app-topbar-offset'))
  return Number.isFinite(value) ? value : 0
}

// progressOf is how far down text the window is: the fraction of the text
// above the top of the view, or 1 once its end is in view
export function progressOf(text: HTMLElement): number {
  const rect = text.getBoundingClientRect()
  if (rect.height <= 0) return 0
  if (rect.bottom <= window.innerHeight) return 1
  const p = (topOffset() - rect.top) / rect.height
  return Math.min(1, Math.max(0, p))
}

// TextAnchor is the line at the top of the view: the paragraph (index among
// the children of the text) and how far down it the top of the view is.
export interface TextAnchor {
  index: number
  fraction: number
}

// textAnchor finds the line at the top of the view, for keeping it there
// when the text is set in another size; null while the start of the text is
// still in view (nothing to keep: what is above the text does not change).
// Unlike progressOf it has no "end in view" rule, which would jump to the end.
export function textAnchor(text: HTMLElement): TextAnchor | null {
  const offset = topOffset()
  if (text.getBoundingClientRect().top >= offset) return null
  const blocks = text.querySelectorAll<HTMLElement>(':scope > * > *')
  for (let index = 0; index < blocks.length; index++) {
    const rect = blocks[index].getBoundingClientRect()
    if (rect.bottom > offset) {
      return { index, fraction: rect.height > 0 ? Math.max(0, (offset - rect.top) / rect.height) : 0 }
    }
  }
  return null
}

// scrollToAnchor scrolls the window back to anchor (from textAnchor)
export function scrollToAnchor(text: HTMLElement, anchor: TextAnchor): void {
  const block = text.querySelectorAll<HTMLElement>(':scope > * > *')[anchor.index]
  if (!block) return
  const rect = block.getBoundingClientRect()
  window.scrollTo({ top: Math.max(0, Math.round(rect.top + window.scrollY + anchor.fraction * rect.height - topOffset())) })
}

// scrollToProgress scrolls the window so that text is progress down (the
// inverse of progressOf) and returns the scroll position it set
export function scrollToProgress(text: HTMLElement, progress: number): number {
  const rect = text.getBoundingClientRect()
  const top = rect.top + window.scrollY
  const y = progress >= 1
    ? top + rect.height - window.innerHeight * 0.75
    : top + progress * rect.height - topOffset()
  const target = Math.max(0, Math.round(y))
  window.scrollTo({ top: target })
  return target
}

// the last save, settled either way (resolved when none is in flight)
let lastSave: Promise<void> = Promise.resolve()

// saveReadingPosition saves where the member is in novelId. It is sent with
// fetch keepalive so it also goes out while the page is being closed; it is
// best effort, every failure (maintenance, network, ...) is ignored, and a
// rejected session is left to the next regular API call to handle. The
// session cookie goes along by itself (same origin).
export function saveReadingPosition(novelId: string, chapterId: string, progress: number): void {
  if (!hasSession()) return
  try {
    const request = fetch(`${apiBaseUrl}/api/novels/${encodeURIComponent(novelId)}/position`, {
      method: 'PUT',
      keepalive: true,
      headers: { 'Content-Type': 'application/json', 'X-CSRF-Token': csrfToken() },
      body: JSON.stringify({ chapterId, progress: Math.round(progress * 1000) / 1000 }),
    }).then(() => {}, () => {})
    const previous = lastSave
    lastSave = Promise.all([previous, request]).then(() => {})
  } catch {
    // fetch itself refused (e.g. too much keepalive data in flight)
  }
}

// how long a page that shows where to continue waits for a save of the page
// just left
const settleTimeoutMs = 1500

// positionSettled resolves once the saves sent so far are done (at most
// settleTimeoutMs): leaving a chapter saves where the reader was, and the
// page opened next (the novel page, home, the shelf) should show that place,
// not the one before.
export function positionSettled(): Promise<void> {
  return Promise.race([lastSave, new Promise<void>((resolve) => window.setTimeout(resolve, settleTimeoutMs))])
}
