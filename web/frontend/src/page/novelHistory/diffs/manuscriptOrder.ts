import { list, str, strList, type Snapshot } from './snapshot'

// The snapshot of a manuscript revision (the order of volumes and
// chapters). It is read defensively: each volume has an id, maybe a title,
// and its chapters either as `chapterIds` or as `chapters` objects with an
// id and maybe a title.
export interface TocVolume {
  id: string
  title: string
  chapters: { id: string, title: string }[]
}

export function readToc(snapshot: Snapshot | undefined): TocVolume[] {
  return list(snapshot, 'volumes').map((volume) => {
    const objects = list(volume, 'chapters')
    const chapters = objects.length > 0
      ? objects.map((c) => ({ id: str(c, 'id'), title: str(c, 'title') }))
      : strList(volume, 'chapterIds').map((id) => ({ id, title: '' }))
    return { id: str(volume, 'id'), title: str(volume, 'title'), chapters: chapters.filter((c) => c.id !== '') }
  }).filter((v) => v.id !== '')
}

export interface ChapterMove {
  id: string
  title: string
  fromVolume: string
  toVolume: string
}

export interface TocChanges {
  volumeOrderChanged: boolean
  beforeVolumes: TocVolume[]
  afterVolumes: TocVolume[]
  moves: ChapterMove[]
}

// longest increasing subsequence (indexes into `values`): the chapters that
// kept their relative order; everything else moved
function lisIndexes(values: number[]): Set<number> {
  const tails: number[] = []
  const prev: number[] = new Array<number>(values.length).fill(-1)
  for (let i = 0; i < values.length; i++) {
    let lo = 0
    let hi = tails.length
    while (lo < hi) {
      const mid = (lo + hi) >> 1
      if (values[tails[mid]] < values[i]) lo = mid + 1
      else hi = mid
    }
    if (lo > 0) prev[i] = tails[lo - 1]
    tails[lo] = i
  }
  const keep = new Set<number>()
  let k = tails.length > 0 ? tails[tails.length - 1] : -1
  while (k >= 0) {
    keep.add(k)
    k = prev[k]
  }
  return keep
}

// tocChanges compares two orders: did the volume order change, and which
// chapters moved (to another volume, or out of their place in the order)
export function tocChanges(before: TocVolume[], after: TocVolume[]): TocChanges {
  const beforeIds = before.map((v) => v.id).filter((id) => after.some((v) => v.id === id))
  const afterIds = after.map((v) => v.id).filter((id) => before.some((v) => v.id === id))
  const volumeOrderChanged = beforeIds.join('\n') !== afterIds.join('\n')

  const beforePos = new Map<string, { index: number, volume: string }>()
  let n = 0
  for (const v of before) for (const c of v.chapters) beforePos.set(c.id, { index: n++, volume: v.id })

  // per volume: chapters that came from another volume moved; of those that
  // stayed, the ones out of their old relative order moved within it
  const moves: ChapterMove[] = []
  for (const v of after) {
    const stayed: { id: string, title: string, from: number }[] = []
    for (const c of v.chapters) {
      const old = beforePos.get(c.id)
      if (!old) continue
      if (old.volume !== v.id) moves.push({ id: c.id, title: c.title, fromVolume: old.volume, toVolume: v.id })
      else stayed.push({ id: c.id, title: c.title, from: old.index })
    }
    const kept = lisIndexes(stayed.map((s) => s.from))
    stayed.forEach((s, i) => {
      if (!kept.has(i)) moves.push({ id: s.id, title: s.title, fromVolume: v.id, toVolume: v.id })
    })
  }

  return { volumeOrderChanged, beforeVolumes: before, afterVolumes: after, moves }
}
