import { useEffect, useLayoutEffect, useRef } from 'react'
import type { RevisionSummary } from '../../api'
import { api } from '../../apiClient'

const pollInterval = 10_000

// useAiPolling watches a novel for changes made by the AI while its
// workspace is open: it learns the novel's latest revision seq once, then
// every 10 seconds (only while the page is visible, and right when it
// becomes visible again) asks for AI revisions after it. New ones are handed
// to `onRevisions`, newest first. Failed polls are silent and retried on
// the next tick.
export function useAiPolling(novelId: string, enabled: boolean, onRevisions: (revisions: RevisionSummary[]) => void): void {
  const handlerRef = useRef(onRevisions)
  useLayoutEffect(() => {
    handlerRef.current = onRevisions
  })

  useEffect(() => {
    if (!enabled || !novelId) return
    let cancelled = false
    let latestSeq: number | null = null
    let inFlight = false

    async function poll() {
      if (cancelled || inFlight || document.visibilityState !== 'visible') return
      inFlight = true
      try {
        if (latestSeq === null) {
          const first = await api.listRevisions(novelId, undefined, undefined, 1)
          if (!cancelled) latestSeq = first.data.latestSeq
          return
        }
        const response = await api.listRevisions(novelId, latestSeq, undefined, 100, 'ai')
        if (cancelled) return
        latestSeq = Math.max(latestSeq, response.data.latestSeq)
        if (response.data.items.length > 0) handlerRef.current(response.data.items)
      } catch {
        // offline or a server hiccup: try again on the next tick
      } finally {
        inFlight = false
      }
    }

    void poll()
    const timer = window.setInterval(() => void poll(), pollInterval)
    function onVisibility() {
      if (document.visibilityState === 'visible') void poll()
    }
    document.addEventListener('visibilitychange', onVisibility)
    return () => {
      cancelled = true
      window.clearInterval(timer)
      document.removeEventListener('visibilitychange', onVisibility)
    }
  }, [novelId, enabled])
}
