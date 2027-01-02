import { useCallback, useEffect, useState } from 'react'
import type { LegalInfo } from '../api'
import { api } from '../apiClient'

// one request per page load, shared by every caller
let cached: Promise<LegalInfo> | null = null

function load(force = false): Promise<LegalInfo> {
  if (!cached || force) {
    cached = api.getLegalInfo().then((response) => response.data)
    // a failed request is tried again next time
    cached.catch(() => {
      cached = null
    })
  }
  return cached
}

// useLegalInfo gives the current terms version and who runs the site
// (GET /api/legal, public), null until it has loaded. reload() fetches it
// again, e.g. after TERMS_OUTDATED.
export function useLegalInfo(): { info: LegalInfo | null, reload: () => void } {
  const [info, setInfo] = useState<LegalInfo | null>(null)

  useEffect(() => {
    let active = true
    load().then((value) => {
      if (active) setInfo(value)
    }, () => {})
    return () => {
      active = false
    }
  }, [])

  const reload = useCallback(() => {
    load(true).then(setInfo, () => {})
  }, [])

  return { info, reload }
}
