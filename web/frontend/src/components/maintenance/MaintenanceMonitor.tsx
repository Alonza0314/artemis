import { useCallback, useEffect, useRef } from 'react'
import { api } from '../../apiClient'
import { applyMaintenanceStatus, setMaintenanceRefresh } from '../../maintenance/maintenanceStore'
import { useMaintenance } from '../../maintenance/useMaintenance'

// how often the status is read: every 15 s while a lock is scheduled or on
// (the overlay disappears by itself after the unlock), else every minute
const activeInterval = 15_000
const idleInterval = 60_000

// MaintenanceMonitor keeps the maintenance status fresh for the whole app
// (rendered once, by App, also on the sign-in page). It renders nothing.
export default function MaintenanceMonitor() {
  const { status, locked, clockOffset } = useMaintenance()
  const inFlightRef = useRef(false)

  const refresh = useCallback(async () => {
    if (inFlightRef.current) return
    inFlightRef.current = true
    try {
      const response = await api.getMaintenance()
      applyMaintenanceStatus(response.data)
    } catch {
      // the server is down (being redeployed) or unreachable: keep what we
      // know, the next poll tries again
    } finally {
      inFlightRef.current = false
    }
  }, [])

  useEffect(() => {
    setMaintenanceRefresh(() => void refresh())
    return () => setMaintenanceRefresh(null)
  }, [refresh])

  const state = status?.state ?? 'none'
  const interval = locked || state !== 'none' ? activeInterval : idleInterval
  useEffect(() => {
    // the first read on mount is what this effect is for
    void refresh()
    const timer = window.setInterval(() => void refresh(), interval)
    return () => window.clearInterval(timer)
  }, [refresh, interval])

  // read again right when a scheduled lock starts
  const startsAt = state === 'scheduled' && status?.startsAt ? Date.parse(status.startsAt) : NaN
  useEffect(() => {
    if (Number.isNaN(startsAt)) return
    const delay = startsAt - (Date.now() + clockOffset) + 500
    if (delay > 2_147_000_000) return
    const timer = window.setTimeout(() => void refresh(), Math.max(0, delay))
    return () => window.clearTimeout(timer)
  }, [startsAt, clockOffset, refresh])

  // and when the tab comes back to the front
  useEffect(() => {
    function onVisible() {
      if (document.visibilityState === 'visible') void refresh()
    }
    document.addEventListener('visibilitychange', onVisible)
    return () => document.removeEventListener('visibilitychange', onVisible)
  }, [refresh])

  return null
}
