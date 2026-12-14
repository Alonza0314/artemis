import { useEffect, useRef, useState, useSyncExternalStore } from 'react'
import { getMaintenanceSnapshot, onMaintenanceEnd, subscribeMaintenance, type MaintenanceSnapshot } from './maintenanceStore'

// useMaintenance is the maintenance lock as this browser knows it
export function useMaintenance(): MaintenanceSnapshot {
  return useSyncExternalStore(subscribeMaintenance, getMaintenanceSnapshot)
}

// useMaintenanceEnd calls callback (the latest one) when the lock is lifted
export function useMaintenanceEnd(callback: () => void) {
  const ref = useRef(callback)
  useEffect(() => {
    ref.current = callback
  }, [callback])
  useEffect(() => onMaintenanceEnd(() => ref.current()), [])
}

// useNow is the current time in ms, ticking every `interval` ms while
// enabled (for countdowns)
export function useNow(interval: number, enabled = true): number {
  const [now, setNow] = useState(() => Date.now())
  useEffect(() => {
    if (!enabled) return
    const timer = window.setInterval(() => setNow(Date.now()), interval)
    return () => window.clearInterval(timer)
  }, [interval, enabled])
  return now
}
