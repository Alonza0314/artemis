// A small line-based diff (longest common subsequence) for the history tab.

export type DiffOp = { type: 'same' | 'add' | 'del', text: string }

// a display row: a line, or a run of hidden unchanged lines
export type DiffRow = DiffOp | { type: 'gap', count: number }

// above this many cells (lines × lines) the LCS table is skipped and the
// changed middle is shown as removed + added
const maxCells = 4_000_000

function linesOf(text: string): string[] {
  return text === '' ? [] : text.split('\n')
}

// lineDiff compares two texts line by line
export function lineDiff(before: string, after: string): DiffOp[] {
  const a = linesOf(before)
  const b = linesOf(after)

  // common head and tail are cheap and usually most of a note
  let start = 0
  while (start < a.length && start < b.length && a[start] === b[start]) start++
  let endA = a.length
  let endB = b.length
  while (endA > start && endB > start && a[endA - 1] === b[endB - 1]) {
    endA--
    endB--
  }

  const head: DiffOp[] = a.slice(0, start).map((text) => ({ type: 'same', text }))
  const tail: DiffOp[] = a.slice(endA).map((text) => ({ type: 'same', text }))
  const midA = a.slice(start, endA)
  const midB = b.slice(start, endB)

  let middle: DiffOp[]
  if (midA.length === 0 || midB.length === 0 || midA.length * midB.length > maxCells) {
    middle = [
      ...midA.map((text): DiffOp => ({ type: 'del', text })),
      ...midB.map((text): DiffOp => ({ type: 'add', text })),
    ]
  } else {
    middle = lcsDiff(midA, midB)
  }
  return [...head, ...middle, ...tail]
}

function lcsDiff(a: string[], b: string[]): DiffOp[] {
  const n = a.length
  const m = b.length
  const width = m + 1
  // table[i][j]: LCS length of a[i:] and b[j:]
  const table = new Uint32Array((n + 1) * width)
  for (let i = n - 1; i >= 0; i--) {
    for (let j = m - 1; j >= 0; j--) {
      table[i * width + j] = a[i] === b[j]
        ? table[(i + 1) * width + j + 1] + 1
        : Math.max(table[(i + 1) * width + j], table[i * width + j + 1])
    }
  }
  const ops: DiffOp[] = []
  let i = 0
  let j = 0
  while (i < n && j < m) {
    if (a[i] === b[j]) {
      ops.push({ type: 'same', text: a[i] })
      i++
      j++
    } else if (table[(i + 1) * width + j] >= table[i * width + j + 1]) {
      ops.push({ type: 'del', text: a[i] })
      i++
    } else {
      ops.push({ type: 'add', text: b[j] })
      j++
    }
  }
  while (i < n) ops.push({ type: 'del', text: a[i++] })
  while (j < m) ops.push({ type: 'add', text: b[j++] })
  return ops
}

// collapse hides long runs of unchanged lines, keeping `context` lines
// around every change
export function collapse(ops: DiffOp[], context = 3): DiffRow[] {
  const rows: DiffRow[] = []
  let i = 0
  while (i < ops.length) {
    if (ops[i].type !== 'same') {
      rows.push(ops[i])
      i++
      continue
    }
    let end = i
    while (end < ops.length && ops[end].type === 'same') end++
    const run = ops.slice(i, end)
    const keepHead = i === 0 ? 0 : context
    const keepTail = end === ops.length ? 0 : context
    if (run.length > keepHead + keepTail + 1) {
      rows.push(...run.slice(0, keepHead))
      rows.push({ type: 'gap', count: run.length - keepHead - keepTail })
      rows.push(...run.slice(run.length - keepTail))
    } else {
      rows.push(...run)
    }
    i = end
  }
  return rows
}
