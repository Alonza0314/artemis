import type { TextEdit, TextState } from '../novelNotes/markdownEdit'

// the paragraph indent of Chinese prose: two full-width spaces
export const paragraphIndent = '\u3000\u3000'

// indentParagraphs handles Tab / Shift+Tab in the chapter editor.
// - Tab with a selection spanning lines: the indent in front of every line
//   the selection touches (empty lines stay empty).
// - Tab otherwise: the indent at the cursor, replacing a selection.
// - Shift+Tab: removes up to one indent (full-width spaces) at the start of
//   every line the selection touches.
// It returns null when nothing changes.
export function indentParagraphs(state: TextState, outdent: boolean): TextEdit | null {
  const { value, start, end } = state
  const multiLine = value.slice(start, end).includes('\n')

  if (!outdent && !multiLine) {
    const cursor = start + paragraphIndent.length
    return { from: start, to: end, insert: paragraphIndent, selStart: cursor, selEnd: cursor }
  }

  const lineStart = value.lastIndexOf('\n', start - 1) + 1
  // a selection ending right at the start of a line does not touch that line
  const lastChar = end > start && value[end - 1] === '\n' ? end - 1 : end
  const nextBreak = value.indexOf('\n', lastChar)
  const lineEnd = nextBreak === -1 ? value.length : nextBreak
  const lines = value.slice(lineStart, lineEnd).split('\n')

  let firstDelta = 0
  const next = lines.map((line, i) => {
    if (!outdent) {
      if (line.trim() === '') return line
      if (i === 0) firstDelta = paragraphIndent.length
      return paragraphIndent + line
    }
    const match = /^\u3000{1,2}/.exec(line)
    if (!match) return line
    if (i === 0) firstDelta = -match[0].length
    return line.slice(match[0].length)
  })
  const insert = next.join('\n')
  if (insert === lines.join('\n')) return null

  if (start === end) {
    const cursor = Math.max(lineStart, start + firstDelta)
    return { from: lineStart, to: lineEnd, insert, selStart: cursor, selEnd: cursor }
  }
  return { from: lineStart, to: lineEnd, insert, selStart: lineStart, selEnd: lineStart + insert.length }
}
