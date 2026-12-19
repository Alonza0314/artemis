import { useEffect, useRef } from 'react'
import { useLocation } from 'react-router-dom'
import type { AnalyticsBeacon, AnalyticsBeaconPageEnum } from '../api'
import { api } from '../apiClient'

// how often an open, visible page reports that it is still there
const pingIntervalMs = 60_000

// pageOf maps a route to the page kind the platform analytics count, with
// the novel and chapter of reader pages
export function pageOf(pathname: string): Pick<AnalyticsBeacon, 'page' | 'novelId' | 'chapterId'> {
  const parts = pathname.split('/').filter(Boolean)
  const first = parts[0] ?? ''
  const kinds: Record<string, AnalyticsBeaconPageEnum> = {
    '': 'home',
    explore: 'explore',
    shelf: 'shelf',
    rankings: 'rankings',
    me: 'profile',
    authors: 'author',
    works: 'write',
    author: 'write',
    settings: 'settings',
    admin: 'admin',
  }
  if (first === 'read' && parts[1]) {
    return parts[2]
      ? { page: 'read', novelId: parts[1], chapterId: parts[2] }
      : { page: 'novel', novelId: parts[1] }
  }
  return { page: kinds[first] ?? 'other' }
}

function send(beacon: AnalyticsBeacon) {
  // statistics never get in the way: failures are ignored
  api.recordAnalyticsBeacon(beacon).catch(() => {})
}

// useAnalyticsBeacon reports every page view of a signed-in member and, while
// the page is visible, a ping every minute (time on the site). Nothing is
// sent while the platform is locked.
export function useAnalyticsBeacon(paused: boolean) {
  const { pathname } = useLocation()
  const current = useRef(pathname)

  useEffect(() => {
    current.current = pathname
    if (paused) return
    send({ kind: 'view', ...pageOf(pathname) })
  }, [pathname, paused])

  useEffect(() => {
    if (paused) return
    const timer = window.setInterval(() => {
      if (document.visibilityState === 'visible') {
        send({ kind: 'ping', ...pageOf(current.current) })
      }
    }, pingIntervalMs)
    return () => window.clearInterval(timer)
  }, [paused])
}
