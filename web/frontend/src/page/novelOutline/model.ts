import type { Edge, Node } from '@xyflow/react'
import type {
  Character,
  OutlineEdge,
  OutlineEdgeKind,
  OutlineInput,
  OutlineNode,
  OutlineNodeKind,
  WorldCategory,
} from '../../api'
import type { TranslationKey } from '../../i18n/types'

// limits of updateOutline (openapi.yaml); lengths count runes
export const limits = {
  nodes: 500,
  edges: 2000,
  title: 100,
  summary: 2000,
  timeLabel: 50,
  label: 50,
} as const

export const nodeKinds: OutlineNodeKind[] = ['event', 'world', 'character', 'note']
export const edgeKinds: OutlineEdgeKind[] = ['timeline', 'branch', 'character', 'relation']
export const worldCategories: WorldCategory[] = ['location', 'faction', 'item', 'rule', 'other']

export const nodeKindKey: Record<OutlineNodeKind, TranslationKey> = {
  event: 'outline.kinds.event',
  world: 'outline.kinds.world',
  character: 'outline.kinds.character',
  note: 'outline.kinds.note',
}

export const worldCategoryKey: Record<WorldCategory, TranslationKey> = {
  location: 'outline.categories.location',
  faction: 'outline.categories.faction',
  item: 'outline.categories.item',
  rule: 'outline.categories.rule',
  other: 'outline.categories.other',
}

export const edgeKindKey: Record<OutlineEdgeKind, TranslationKey> = {
  timeline: 'outline.edgeKinds.timeline',
  branch: 'outline.edgeKinds.branch',
  character: 'outline.edgeKinds.character',
  relation: 'outline.edgeKinds.relation',
}

// accent color of each node kind (header strip, icon, minimap); a character
// node uses its character's color instead
export const nodeKindColor: Record<OutlineNodeKind, string> = {
  event: 'var(--outline-timeline)',
  world: 'var(--character-sky)',
  character: 'var(--character-violet)',
  note: 'var(--character-amber)',
}

// line color of the kinds that have a fixed one (character lines use the
// character's color)
export const edgeKindColor: Record<OutlineEdgeKind, string> = {
  timeline: 'var(--outline-timeline)',
  branch: 'var(--outline-branch)',
  character: 'var(--character-slate)',
  relation: 'var(--outline-relation)',
}

export type OutlineNodeData = { node: OutlineNode }
export type OutlineEdgeData = { edge: OutlineEdge }
export type FlowNode = Node<OutlineNodeData, OutlineNodeKind>
export type FlowEdge = Edge<OutlineEdgeData, 'outline'>

// a card is about this big; used to center new nodes on a point
export const nodeSize = { width: 220, height: 110 }

// newId makes a random (v4) UUID. crypto.randomUUID exists only in secure
// contexts (HTTPS or localhost); the app is also opened over plain HTTP (a
// LAN address), so fall back to crypto.getRandomValues, which works there.
export function newId(): string {
  if (typeof crypto.randomUUID === 'function') return crypto.randomUUID()
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  bytes[6] = (bytes[6] & 0x0f) | 0x40
  bytes[8] = (bytes[8] & 0x3f) | 0x80
  const hex = Array.from(bytes, (b) => b.toString(16).padStart(2, '0')).join('')
  return `${hex.slice(0, 8)}-${hex.slice(8, 12)}-${hex.slice(12, 16)}-${hex.slice(16, 20)}-${hex.slice(20)}`
}

// runeLength counts characters the way the backend does (code points)
export function runeLength(value: string): number {
  return Array.from(value).length
}

function clip(value: string | undefined, max: number): string {
  const text = value ?? ''
  const runes = Array.from(text)
  return runes.length > max ? runes.slice(0, max).join('') : text
}

function finite(value: number): number {
  return Number.isFinite(value) ? Math.round(value * 10) / 10 : 0
}

export function toFlowNode(node: OutlineNode): FlowNode {
  return {
    id: node.id,
    type: node.kind,
    position: { x: finite(node.x), y: finite(node.y) },
    data: { node },
  }
}

export function toFlowEdge(edge: OutlineEdge): FlowEdge {
  return {
    id: edge.id,
    type: 'outline',
    source: edge.source,
    target: edge.target,
    data: { edge },
  }
}

// newNode builds a valid node of a kind at a position
export function newNode(kind: OutlineNodeKind, x: number, y: number, characterId?: string): OutlineNode {
  const base: OutlineNode = { id: newId(), kind, x, y, title: '', summary: '' }
  switch (kind) {
    case 'event':
      return { ...base, timeLabel: '', characterIds: [] }
    case 'world':
      return { ...base, category: 'location' }
    case 'character':
      return { ...base, characterId }
    case 'note':
      return base
  }
}

// cleanNode keeps only the fields the node's kind may carry, within limits,
// so a save never fails validation because of the editor
function cleanNode(flow: FlowNode, known: Set<string>): OutlineNode | null {
  const node = flow.data.node
  const base: OutlineNode = {
    id: node.id,
    kind: node.kind,
    x: finite(flow.position.x),
    y: finite(flow.position.y),
    title: clip(node.title, limits.title),
    summary: clip(node.summary, limits.summary),
  }
  switch (node.kind) {
    case 'event': {
      const ids = Array.from(new Set(node.characterIds ?? [])).filter((id) => known.has(id))
      return { ...base, timeLabel: clip(node.timeLabel, limits.timeLabel), characterIds: ids }
    }
    case 'world':
      return { ...base, category: node.category ?? 'other' }
    case 'character':
      // a character node can't exist without its character
      return node.characterId ? { ...base, title: '', characterId: node.characterId } : null
    case 'note':
      return base
  }
}

// toInput turns the editor state into the body of updateOutline
export function toInput(
  version: number,
  nodes: FlowNode[],
  edges: FlowEdge[],
  characters: Character[],
): OutlineInput {
  const known = new Set(characters.map((c) => c.id))
  const outNodes: OutlineNode[] = []
  for (const flow of nodes) {
    const node = cleanNode(flow, known)
    if (node) outNodes.push(node)
  }
  const nodeIds = new Set(outNodes.map((n) => n.id))
  const outEdges: OutlineEdge[] = []
  for (const flow of edges) {
    const edge = flow.data?.edge
    if (!edge) continue
    if (!nodeIds.has(flow.source) || !nodeIds.has(flow.target) || flow.source === flow.target) continue
    const clean: OutlineEdge = {
      id: edge.id,
      source: flow.source,
      target: flow.target,
      kind: edge.kind,
      label: clip(edge.label, limits.label),
    }
    if (edge.kind === 'character') {
      if (!edge.characterId) continue
      clean.characterId = edge.characterId
    }
    outEdges.push(clean)
  }
  return { version, nodes: outNodes, edges: outEdges }
}

// characterOfNode is the character a node stands for, if it is a character node
export function characterOfNode(node: FlowNode | undefined): string | undefined {
  const data = node?.data.node
  return data?.kind === 'character' ? data.characterId : undefined
}
