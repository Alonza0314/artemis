import { useEffect, useLayoutEffect, useRef } from 'react'
import { useOutletContext } from 'react-router-dom'
import type { Dispatch, SetStateAction } from 'react'
import type { Novel, RevisionSummary } from '../api'

// Something the workspace tells the open tab about:
//  - ai: the AI changed the novel (new AI revisions, newest first); the tab
//    refreshes what it shows (see useAiPolling in page/novel)
//  - allSeen: every AI mark of the novel was cleared ("mark all as seen");
//    the tab drops the AI marks it shows
export type NovelEvent =
  | { kind: 'ai', revisions: RevisionSummary[] }
  | { kind: 'allSeen' }

export type NovelEventListener = (event: NovelEvent) => void

// What the novel workspace layout (page/novel/NovelLayout.tsx) shares with
// its tab pages (/works/:novelId/info, /outline, /characters, ...) through the
// router's outlet context. The layout loads the novel once and only renders
// the tabs after it loaded, so `novel` is never null here.
export interface NovelContextValue {
  novel: Novel
  // replace or patch the shared novel after a change (e.g. a saved info
  // form, or characterCount after adding a character)
  setNovel: Dispatch<SetStateAction<Novel>>
  // fetch the novel again in the background (the tabs stay mounted)
  reload: () => Promise<void>
  // listen to workspace events; returns the unsubscribe function
  subscribe: (listener: NovelEventListener) => () => void
}

// useNovel is for pages rendered directly under the workspace layout (and
// their children).
export function useNovel(): NovelContextValue {
  return useOutletContext<NovelContextValue>()
}

// useNovelEvents calls `handler` for every workspace event. The handler may
// change between renders; the latest one is called.
export function useNovelEvents(handler: NovelEventListener): void {
  const { subscribe } = useNovel()
  const handlerRef = useRef(handler)
  useLayoutEffect(() => {
    handlerRef.current = handler
  })
  useEffect(() => subscribe((event) => handlerRef.current(event)), [subscribe])
}

// aiTouched tells whether an AI event changed the given target (and item)
export function aiTouched(event: NovelEvent, target: RevisionSummary['target'], targetId?: string): boolean {
  if (event.kind !== 'ai') return false
  return event.revisions.some((r) => r.target === target && (targetId === undefined || r.targetId === targetId))
}
