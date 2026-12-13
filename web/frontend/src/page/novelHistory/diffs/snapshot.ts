// Revision snapshots (Revision.before / after) arrive as plain objects; these
// helpers read them defensively, since an old snapshot may lack a field.

export type Snapshot = Record<string, unknown>

export function asSnapshot(value: unknown): Snapshot | undefined {
  return typeof value === 'object' && value !== null && !Array.isArray(value) ? (value as Snapshot) : undefined
}

export function str(snapshot: Snapshot | undefined, key: string): string {
  const value = snapshot?.[key]
  if (typeof value === 'string') return value
  if (typeof value === 'number' || typeof value === 'boolean') return String(value)
  return ''
}

export function strList(snapshot: Snapshot | undefined, key: string): string[] {
  const value = snapshot?.[key]
  return Array.isArray(value) ? value.filter((v): v is string => typeof v === 'string') : []
}

export function bool(snapshot: Snapshot | undefined, key: string): boolean {
  return snapshot?.[key] === true
}

export function list(snapshot: Snapshot | undefined, key: string): Snapshot[] {
  const value = snapshot?.[key]
  return Array.isArray(value) ? value.map(asSnapshot).filter((v): v is Snapshot => v !== undefined) : []
}
