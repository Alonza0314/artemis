import type { MaintenanceStatus } from '../api'

// The maintenance lock as this browser knows it, shared by the whole app
// outside React (apiClient reports 503 MAINTENANCE answers here). Components
// read it with useMaintenance(); MaintenanceMonitor keeps it fresh.

export interface MaintenanceSnapshot {
  // the last status from GET /api/maintenance, if any
  status: MaintenanceStatus | null
  // new requests are refused: the status says locking / locked, or an API
  // call answered 503 MAINTENANCE since the last status
  locked: boolean
  // server clock minus this browser's clock (ms), for countdowns
  clockOffset: number
  // when the last status arrived (this browser's clock, ms)
  checkedAt: number | null
  // the platform came back while this tab was open (until dismissed)
  resumed: boolean
}

let snapshot: MaintenanceSnapshot = { status: null, locked: false, clockOffset: 0, checkedAt: null, resumed: false }
const listeners = new Set<() => void>()
const endListeners = new Set<() => void>()
// asks the monitor for a fresh status (set while it is mounted)
let refreshRequest: (() => void) | null = null

function update(next: MaintenanceSnapshot) {
  const ended = snapshot.locked && !next.locked
  snapshot = next
  listeners.forEach((listener) => listener())
  if (ended) endListeners.forEach((listener) => listener())
}

export function isActiveState(state: MaintenanceStatus['state'] | undefined): boolean {
  return state === 'locking' || state === 'locked'
}

export function subscribeMaintenance(listener: () => void): () => void {
  listeners.add(listener)
  return () => listeners.delete(listener)
}

export function getMaintenanceSnapshot(): MaintenanceSnapshot {
  return snapshot
}

// applyMaintenanceStatus stores a status fresh from the server
export function applyMaintenanceStatus(status: MaintenanceStatus) {
  const locked = isActiveState(status.state)
  const serverTime = Date.parse(status.serverTime)
  update({
    status,
    locked,
    clockOffset: Number.isNaN(serverTime) ? snapshot.clockOffset : serverTime - Date.now(),
    checkedAt: Date.now(),
    resumed: snapshot.resumed || (snapshot.locked && !locked),
  })
}

// reportMaintenance is called for an API answer 503 MAINTENANCE: show the
// lock at once and ask for the full status
export function reportMaintenance() {
  if (!snapshot.locked) update({ ...snapshot, locked: true, resumed: false })
  refreshRequest?.()
}

export function dismissResumed() {
  if (snapshot.resumed) update({ ...snapshot, resumed: false })
}

export function setMaintenanceRefresh(request: (() => void) | null) {
  refreshRequest = request
}

export function requestMaintenanceRefresh() {
  refreshRequest?.()
}

// onMaintenanceEnd calls listener whenever the lock is lifted (locked ->
// unlocked): autosaving editors retry their pending edits then
export function onMaintenanceEnd(listener: () => void): () => void {
  endListeners.add(listener)
  return () => endListeners.delete(listener)
}
