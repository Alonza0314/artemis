// Markdown toolbar edits on a textarea. Each command looks at the text and
// the current selection and returns one replacement (a range and its new
// text) plus the selection to show afterwards, so the caller can apply it as
// a single, undoable edit.

export interface TextState {
  value: string
  start: number
  end: number
}

export interface TextEdit {
  // replace value[from, to) with insert
  from: number
  to: number
  insert: string
  // the selection after the edit, in the new text
  selStart: number
  selEnd: number
}

export type LinePrefix = 'heading' | 'bullet' | 'numbered' | 'task' | 'quote'

// wrap puts `before`/`after` around the selection (or a placeholder when
// nothing is selected, selected afterwards so typing replaces it). When the
// selection is already wrapped, the markers are removed instead.
export function wrap(state: TextState, before: string, after: string, placeholder: string): TextEdit {
  const { value, start, end } = state
  const selected = value.slice(start, end)
  // markers just outside the selection: **|text|**
  if (
    start >= before.length &&
    value.slice(start - before.length, start) === before &&
    value.slice(end, end + after.length) === after
  ) {
    return {
      from: start - before.length,
      to: end + after.length,
      insert: selected,
      selStart: start - before.length,
      selEnd: end - before.length,
    }
  }
  // markers inside the selection: |**text**|
  if (selected.length >= before.length + after.length && selected.startsWith(before) && selected.endsWith(after)) {
    const inner = selected.slice(before.length, selected.length - after.length)
    return { from: start, to: end, insert: inner, selStart: start, selEnd: start + inner.length }
  }
  const text = selected || placeholder
  return {
    from: start,
    to: end,
    insert: before + text + after,
    selStart: start + before.length,
    selEnd: start + before.length + text.length,
  }
}

const prefixPatterns: Record<LinePrefix, RegExp> = {
  heading: /^#{1,6} /,
  bullet: /^(\s*)[-*+] (?!\[[ xX]\] )/,
  numbered: /^(\s*)\d+[.)] /,
  task: /^(\s*)[-*+] \[[ xX]\] /,
  quote: /^> ?/,
}

// any list or quote marker, replaced when switching a line to another kind
const anyMarker = /^(\s*)(?:[-*+] \[[ xX]\] |[-*+] |\d+[.)] |> ?|#{1,6} )/

// prefixLines toggles a line marker on every line the selection touches:
// when all of them already have it, it is removed, else it is added
// (replacing another list/quote/heading marker).
export function prefixLines(state: TextState, kind: LinePrefix): TextEdit {
  const { value, start, end } = state
  const lineStart = value.lastIndexOf('\n', start - 1) + 1
  // a selection ending right after a newline does not include the next line
  const endAt = end > start && value[end - 1] === '\n' ? end - 1 : end
  const nextBreak = value.indexOf('\n', endAt)
  const lineEnd = nextBreak === -1 ? value.length : nextBreak
  const lines = value.slice(lineStart, lineEnd).split('\n')
  const pattern = prefixPatterns[kind]
  const contentLines = lines.filter((line) => line.trim() !== '')
  const remove = contentLines.length > 0 && contentLines.every((line) => pattern.test(line))

  let number = 0
  const next = lines.map((line) => {
    if (remove) return line.replace(pattern, (_match, indent?: string) => (typeof indent === 'string' ? indent : ''))
    if (line.trim() === '' && lines.length > 1) return line
    const indentMatch = /^(\s*)/.exec(line)
    const indent = kind === 'heading' || kind === 'quote' ? '' : (indentMatch?.[1] ?? '')
    const rest = line.replace(anyMarker, '').replace(/^\s*/, '')
    number += 1
    const marker =
      kind === 'heading' ? '## '
        : kind === 'bullet' ? '- '
          : kind === 'numbered' ? `${number}. `
            : kind === 'task' ? '- [ ] '
              : '> '
    return indent + marker + rest
  })
  const insert = next.join('\n')
  // a single empty or collapsed selection: put the cursor at the end of the
  // marker / line; otherwise select the edited lines
  if (start === end && lines.length === 1) {
    const delta = insert.length - (lineEnd - lineStart)
    const cursor = Math.max(lineStart, Math.min(start + delta, lineStart + insert.length))
    return { from: lineStart, to: lineEnd, insert, selStart: cursor, selEnd: cursor }
  }
  return { from: lineStart, to: lineEnd, insert, selStart: lineStart, selEnd: lineStart + insert.length }
}

// code makes the selection inline code, or a fenced block when it spans
// lines (or is a whole empty line)
export function code(state: TextState, placeholder: string): TextEdit {
  const { value, start, end } = state
  const selected = value.slice(start, end)
  if (!selected.includes('\n')) return wrap(state, '`', '`', placeholder)
  const needsBreakBefore = start > 0 && value[start - 1] !== '\n'
  const needsBreakAfter = end < value.length && value[end] !== '\n'
  const body = selected.replace(/\n$/, '')
  const openFence = (needsBreakBefore ? '\n' : '') + '```\n'
  const insert = openFence + body + '\n```' + (needsBreakAfter ? '\n' : '')
  return {
    from: start,
    to: end,
    insert,
    selStart: start + openFence.length,
    selEnd: start + openFence.length + body.length,
  }
}

// link turns the selection into [text](https://) with the URL part
// selected, ready to be typed or pasted over
export function link(state: TextState, placeholder: string): TextEdit {
  const { value, start, end } = state
  const selected = value.slice(start, end)
  const isUrl = /^(https?:\/\/|mailto:)\S+$/.test(selected)
  if (isUrl) {
    const insert = `[${placeholder}](${selected})`
    return { from: start, to: end, insert, selStart: start + 1, selEnd: start + 1 + placeholder.length }
  }
  const text = selected.replace(/\n+/g, ' ') || placeholder
  const url = 'https://'
  const insert = `[${text}](${url})`
  const urlStart = start + text.length + 3
  return { from: start, to: end, insert, selStart: urlStart, selEnd: urlStart + url.length }
}

// divider inserts a horizontal rule on its own line at the cursor
export function divider(state: TextState): TextEdit {
  const { value, start, end } = state
  const before = value.slice(0, start)
  const after = value.slice(end)
  const lead = before === '' ? '' : before.endsWith('\n\n') ? '' : before.endsWith('\n') ? '\n' : '\n\n'
  const trail = after.startsWith('\n\n') ? '' : after.startsWith('\n') ? '\n' : '\n\n'
  const insert = `${lead}---${trail}`
  const cursor = start + insert.length
  return { from: start, to: end, insert, selStart: cursor, selEnd: cursor }
}

const listLine = /^(\s*)(?:[-*+] \[[ xX]\] |[-*+] |\d+[.)] )/

// indentList handles Tab / Shift+Tab inside a list item: two spaces more
// (or fewer) in front of every list line the selection touches. It returns
// null outside lists, so Tab keeps moving the focus there.
export function indentList(state: TextState, outdent: boolean): TextEdit | null {
  const { value, start, end } = state
  const lineStart = value.lastIndexOf('\n', start - 1) + 1
  const nextBreak = value.indexOf('\n', end)
  const lineEnd = nextBreak === -1 ? value.length : nextBreak
  const lines = value.slice(lineStart, lineEnd).split('\n')
  if (!lines.every((line) => line.trim() === '' || listLine.test(line)) || !listLine.test(lines[0])) return null
  let firstDelta = 0
  let total = 0
  const next = lines.map((line, index) => {
    if (line.trim() === '') return line
    let changed = line
    if (outdent) changed = line.replace(/^ {1,2}/, '')
    else changed = `  ${line}`
    const delta = changed.length - line.length
    if (index === 0) firstDelta = delta
    total += delta
    return changed
  })
  if (total === 0) return null
  const insert = next.join('\n')
  return {
    from: lineStart,
    to: lineEnd,
    insert,
    selStart: Math.max(lineStart, start + firstDelta),
    selEnd: Math.max(lineStart, end + total),
  }
}
