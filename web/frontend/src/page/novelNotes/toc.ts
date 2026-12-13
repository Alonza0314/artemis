// Table of contents for note previews: a paragraph that is only `[TOC]` (or
// `[[toc]]`, any case) becomes a nested list of links to the note's
// headings. Every heading gets an id (a GitHub-style slug, Chinese kept),
// prefixed so it cannot clash with ids of the app; links point at the bare
// slug (`#世界觀`), like on GitHub, and MarkdownPreview scrolls to them.

// the small part of the mdast tree this plugin reads and writes
interface MdNode {
  type: string
  value?: string
  alt?: string
  depth?: number
  url?: string
  ordered?: boolean
  spread?: boolean
  children?: MdNode[]
  data?: { hProperties?: Record<string, unknown> }
}

export const headingIdPrefix = 'note-h-'
export const tocClassName = 'note-toc'
export const tocEmptyClassName = 'note-toc-empty'

const tocMarker = /^\s*(?:\[toc\]|\[\[toc\]\])\s*$/i

// slug turns heading text into a fragment, as GitHub does: lower case,
// punctuation dropped, each space a dash. Letters of any script are kept.
export function slug(text: string): string {
  return text
    .trim()
    .toLowerCase()
    .replace(/[^\p{L}\p{N}\p{M}\s_-]/gu, '')
    .replace(/\s/g, '-')
}

function plainText(node: MdNode): string {
  if (node.type === 'text' || node.type === 'inlineCode') return node.value ?? ''
  if (node.type === 'image') return node.alt ?? ''
  return (node.children ?? []).map(plainText).join('')
}

interface Heading {
  depth: number
  text: string
  slug: string
}

function newList(): MdNode {
  return { type: 'list', ordered: false, spread: false, children: [] }
}

function entry(heading: Heading): MdNode {
  return {
    type: 'listItem',
    spread: false,
    children: [
      {
        type: 'paragraph',
        children: [{ type: 'link', url: `#${heading.slug}`, children: [{ type: 'text', value: heading.text }] }],
      },
    ],
  }
}

// buildToc nests the headings by depth: a deeper heading goes under the one
// before it, however many levels it skips
export function buildToc(headings: Heading[]): MdNode {
  const root = newList()
  root.data = { hProperties: { className: [tocClassName] } }
  if (headings.length === 0) return root
  const stack: { depth: number; list: MdNode }[] = [{ depth: Math.min(...headings.map((h) => h.depth)), list: root }]
  for (const heading of headings) {
    while (stack.length > 1 && heading.depth < stack[stack.length - 1].depth) stack.pop()
    let top = stack[stack.length - 1]
    const items = top.list.children ?? []
    if (heading.depth > top.depth && items.length > 0) {
      const parent = items[items.length - 1]
      const children = parent.children ?? []
      let sub = children[children.length - 1]
      if (sub?.type !== 'list') {
        sub = newList()
        children.push(sub)
      }
      top = { depth: heading.depth, list: sub }
      stack.push(top)
    }
    top.list.children?.push(entry(heading))
  }
  return root
}

function walk(node: MdNode, visit: (node: MdNode, parent: MdNode, index: number) => void) {
  const children = node.children ?? []
  for (let i = 0; i < children.length; i++) {
    visit(children[i], node, i)
    walk(children[i], visit)
  }
}

function isMarker(node: MdNode): boolean {
  if (node.type !== 'paragraph' || node.children?.length !== 1) return false
  const only = node.children[0]
  return only.type === 'text' && tocMarker.test(only.value ?? '')
}

// remarkToc is the remark plugin: heading ids always, the list wherever a
// marker is
export default function remarkToc() {
  return (tree: MdNode) => {
    const headings: Heading[] = []
    const used = new Map<string, number>()
    walk(tree, (node) => {
      if (node.type !== 'heading') return
      const text = plainText(node).trim()
      const base = slug(text) || 'section'
      const seen = used.get(base) ?? 0
      used.set(base, seen + 1)
      const unique = seen === 0 ? base : `${base}-${seen}`
      headings.push({ depth: node.depth ?? 1, text, slug: unique })
      node.data = { ...node.data, hProperties: { ...node.data?.hProperties, id: headingIdPrefix + unique } }
    })

    walk(tree, (node, parent, index) => {
      if (!isMarker(node)) return
      const toc = buildToc(headings)
      if (headings.length === 0) {
        toc.type = 'paragraph'
        toc.children = []
        toc.data = { hProperties: { className: [tocEmptyClassName] } }
      }
      parent.children?.splice(index, 1, toc)
    })
  }
}
