import { useCallback, useEffect, useRef, useState } from 'react'
import { ErrorCode, type ManuscriptVolume } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import type { TranslationKey } from '../../i18n/types'
import { orderOf, sameOrder, withWordCounts } from '../../novel/manuscript'

export type TocLoad = { kind: 'loading' } | { kind: 'error', key: TranslationKey } | { kind: 'ready' }

export interface ManuscriptState {
  load: TocLoad
  volumes: ManuscriptVolume[]
  // replace the table of contents locally (after a create, save, delete...)
  update: (change: (volumes: ManuscriptVolume[]) => ManuscriptVolume[]) => void
  // fetch it with the loading state (first load, retry)
  loadToc: () => Promise<void>
  // fetch it again in the background (the AI changed it, a reorder failed)
  refresh: () => Promise<void>
  // apply a new order now and send it; on failure the server's order is
  // loaded again and `onReorderError` is told what went wrong
  reorder: (next: ManuscriptVolume[]) => void
}

// useManuscript holds the table of contents of the 正文 tab: the volumes
// with their chapter summaries. Reorders are optimistic and sent one after
// the other, each with the complete order as it is by then.
export function useManuscript(novelId: string, onReorderError: (key: TranslationKey) => void): ManuscriptState {
  const [load, setLoad] = useState<TocLoad>({ kind: 'loading' })
  const [volumes, setVolumes] = useState<ManuscriptVolume[]>([])
  const volumesRef = useRef(volumes)
  const queueRef = useRef<Promise<void>>(Promise.resolve())
  const onErrorRef = useRef(onReorderError)
  useEffect(() => {
    onErrorRef.current = onReorderError
  }, [onReorderError])

  const apply = useCallback((next: ManuscriptVolume[]) => {
    volumesRef.current = next
    setVolumes(next)
  }, [])

  const update = useCallback((change: (volumes: ManuscriptVolume[]) => ManuscriptVolume[]) => {
    apply(withWordCounts(change(volumesRef.current)))
  }, [apply])

  const loadToc = useCallback(async () => {
    setLoad({ kind: 'loading' })
    try {
      const response = await api.getManuscript(novelId)
      apply(response.data.volumes)
      setLoad({ kind: 'ready' })
    } catch (err) {
      setLoad({ kind: 'error', key: errorKey(err) })
    }
  }, [apply, novelId])

  const refresh = useCallback(async () => {
    try {
      const response = await api.getManuscript(novelId)
      apply(response.data.volumes)
    } catch {
      // the next update or a reload tries again
    }
  }, [apply, novelId])

  useEffect(() => {
    // fetching on mount / novel change is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadToc()
  }, [loadToc])

  const reorder = useCallback((next: ManuscriptVolume[]) => {
    const previous = volumesRef.current
    if (sameOrder(previous, next)) return
    apply(withWordCounts(next))
    queueRef.current = queueRef.current.then(async () => {
      const sent = volumesRef.current
      try {
        const response = await api.reorderManuscript(novelId, orderOf(sent))
        // newer local moves are queued already; they send their own order
        if (sameOrder(volumesRef.current, response.data.volumes)) apply(response.data.volumes)
      } catch (err) {
        onErrorRef.current(
          errorCode(err) === ErrorCode.ManuscriptOrderMismatch ? 'manuscript.errors.orderChanged' : errorKey(err),
        )
        apply(previous)
        await refresh()
      }
    })
  }, [apply, novelId, refresh])

  return { load, volumes, update, loadToc, refresh, reorder }
}
