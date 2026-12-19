// Plural forms inside a dictionary string, in the ICU message syntax:
//
//   '{count, plural, one {# reader} other {# readers}}'
//
// `count` names the param that picks the form; `#` in the picked form is
// that param as given (already formatted, e.g. "1,234"). Forms are the
// Intl.PluralRules categories of the language (English: one, other;
// Chinese has only other, so its strings never need this) plus exact
// matches like `=0 {no readers}`, which win. `other` is required and is the
// fallback. Other {placeholders} may appear inside a form.

const blockStart = /\{(\w+),\s*plural,/g

// countOf reads a param as a number for the plural choice: "1,234" is 1234;
// a compact form such as "1.2K" or "1.2萬" is not a plain number, so it
// picks `other` (never `one`).
function countOf(value: string | number | undefined): number {
  if (typeof value === 'number') return value
  if (value === undefined) return Number.NaN
  const plain = value.replace(/[,\s]/g, '')
  return /^-?\d+(\.\d+)?$/.test(plain) ? Number(plain) : Number.NaN
}

// readBlock reads a brace-balanced {...} starting at text[start] === '{' and
// returns its inside and the index after its closing brace.
function readBlock(text: string, start: number): [string, number] | undefined {
  let depth = 0
  for (let i = start; i < text.length; i++) {
    if (text[i] === '{') depth++
    else if (text[i] === '}') {
      depth--
      if (depth === 0) return [text.slice(start + 1, i), i + 1]
    }
  }
  return undefined
}

// parseForms reads "one {...} other {...}" up to the block's closing brace
// and returns the forms and the index after that brace.
function parseForms(text: string, start: number): [Map<string, string>, number] | undefined {
  const forms = new Map<string, string>()
  let i = start
  for (;;) {
    while (i < text.length && /\s/.test(text[i])) i++
    if (text[i] === '}') return [forms, i + 1]
    const selector = /^(=\d+|\w+)\s*/.exec(text.slice(i))
    if (!selector) return undefined
    i += selector[0].length
    if (text[i] !== '{') return undefined
    const block = readBlock(text, i)
    if (!block) return undefined
    forms.set(selector[1], block[0])
    i = block[1]
  }
}

// selectPlurals replaces every plural block of template with its form for
// params, in language locale. A malformed block is left as it is.
export function selectPlurals(template: string, locale: string, params: Record<string, string | number>): string {
  if (!/,\s*plural,/.test(template)) return template
  const rules = new Intl.PluralRules(locale)
  let out = ''
  let last = 0
  blockStart.lastIndex = 0
  for (let match = blockStart.exec(template); match; match = blockStart.exec(template)) {
    const parsed = parseForms(template, match.index + match[0].length)
    if (!parsed) continue
    const [forms, end] = parsed
    const raw = params[match[1]]
    const n = countOf(raw)
    const form = forms.get(`=${n}`) ?? (Number.isNaN(n) ? undefined : forms.get(rules.select(n))) ?? forms.get('other')
    if (form === undefined) continue
    out += template.slice(last, match.index) + form.replace(/#/g, raw === undefined ? '#' : String(raw))
    last = end
    blockStart.lastIndex = end
  }
  return out + template.slice(last)
}
