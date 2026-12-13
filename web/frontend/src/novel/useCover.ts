import { useCallback, useSyncExternalStore } from 'react'
import { coverSnapshot, subscribeCover, type CoverSource, type CoverState } from './coverCache'

const noCover: CoverState = { status: 'error' }

// useCover gives the object URL of a cover (see coverCache): loading, ready
// with a url, or error. Without a cover it is 'error' right away, so callers
// show the placeholder. `id` is the novel id, or the submission id for the
// 'review' source.
export function useCover(
  id: string,
  hasCover: boolean,
  stamp: string | undefined,
  source: CoverSource = 'own',
): CoverState {
  const subscribe = useCallback(
    (listener: () => void) => (hasCover ? subscribeCover({ source, id }, stamp, listener) : () => {}),
    [id, hasCover, stamp, source],
  )
  const getSnapshot = useCallback(
    () => (hasCover ? coverSnapshot({ source, id }, stamp) : noCover),
    [id, hasCover, stamp, source],
  )
  return useSyncExternalStore(subscribe, getSnapshot)
}
