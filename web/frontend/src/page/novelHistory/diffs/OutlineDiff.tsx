import type { OutlineEdgeKind, OutlineNodeKind } from '../../../api'
import { useI18n } from '../../../i18n/useI18n'
import type { TranslationKey } from '../../../i18n/types'
import { edgeKindKey, nodeKindKey } from '../../novelOutline/model'
import styles from '../revision-diff.module.css'
import { list, str, strList, type Snapshot } from './snapshot'

interface OutlineDiffProps {
  before?: Snapshot
  after?: Snapshot
  // character names by id, for character cards
  characterNames: Map<string, string>
}

// the fields of a node besides its position, with what to call them
const nodeFields: { key: string, label: TranslationKey }[] = [
  { key: 'kind', label: 'history.outline.fields.kind' },
  { key: 'title', label: 'history.outline.fields.title' },
  { key: 'summary', label: 'history.outline.fields.summary' },
  { key: 'timeLabel', label: 'history.outline.fields.timeLabel' },
  { key: 'category', label: 'history.outline.fields.category' },
  { key: 'characterId', label: 'history.outline.fields.character' },
  { key: 'characterIds', label: 'history.outline.fields.characters' },
]

function fieldValue(node: Snapshot, key: string): string {
  return key === 'characterIds' ? strList(node, key).join(',') : str(node, key)
}

function isKnownNodeKind(kind: string): kind is OutlineNodeKind {
  return Object.hasOwn(nodeKindKey, kind)
}

function isKnownEdgeKind(kind: string): kind is OutlineEdgeKind {
  return Object.hasOwn(edgeKindKey, kind)
}

// OutlineDiff summarizes an outline change: cards added / removed /
// changed, lines added / removed / changed, and cards that only moved
export default function OutlineDiff({ before, after, characterNames }: OutlineDiffProps) {
  const { t } = useI18n()
  const beforeNodes = list(before, 'nodes')
  const afterNodes = list(after, 'nodes')
  const beforeEdges = list(before, 'edges')
  const afterEdges = list(after, 'edges')

  const beforeById = new Map(beforeNodes.map((n) => [str(n, 'id'), n]))
  const afterById = new Map(afterNodes.map((n) => [str(n, 'id'), n]))
  const anyNode = (id: string) => afterById.get(id) ?? beforeById.get(id)

  const kindLabel = (node: Snapshot) => {
    const kind = str(node, 'kind')
    return isKnownNodeKind(kind) ? t(nodeKindKey[kind]) : kind
  }
  const nodeName = (node: Snapshot | undefined) => {
    if (!node) return t('history.outline.unknownCard')
    if (str(node, 'kind') === 'character') {
      return characterNames.get(str(node, 'characterId')) ?? t('outline.node.deletedCharacter')
    }
    return str(node, 'title').trim() || t('outline.node.untitled')
  }

  const addedNodes = afterNodes.filter((n) => !beforeById.has(str(n, 'id')))
  const removedNodes = beforeNodes.filter((n) => !afterById.has(str(n, 'id')))
  const changedNodes: { node: Snapshot, fields: string[] }[] = []
  let moved = 0
  for (const node of afterNodes) {
    const old = beforeById.get(str(node, 'id'))
    if (!old) continue
    const fields = nodeFields.filter((f) => fieldValue(old, f.key) !== fieldValue(node, f.key)).map((f) => t(f.label))
    if (fields.length > 0) changedNodes.push({ node, fields })
    else if (str(old, 'x') !== str(node, 'x') || str(old, 'y') !== str(node, 'y')) moved += 1
  }

  const beforeEdgeById = new Map(beforeEdges.map((e) => [str(e, 'id'), e]))
  const afterEdgeById = new Map(afterEdges.map((e) => [str(e, 'id'), e]))
  const addedEdges = afterEdges.filter((e) => !beforeEdgeById.has(str(e, 'id')))
  const removedEdges = beforeEdges.filter((e) => !afterEdgeById.has(str(e, 'id')))
  const changedEdges = afterEdges.filter((e) => {
    const old = beforeEdgeById.get(str(e, 'id'))
    return old !== undefined && ['kind', 'label', 'characterId', 'source', 'target'].some((k) => str(old, k) !== str(e, k))
  })

  const edgeText = (edge: Snapshot) => {
    const kind = str(edge, 'kind')
    const label = str(edge, 'label').trim()
    const text = t('history.outline.edge', {
      kind: isKnownEdgeKind(kind) ? t(edgeKindKey[kind]) : kind,
      from: nodeName(anyNode(str(edge, 'source'))),
      to: nodeName(anyNode(str(edge, 'target'))),
    })
    return label ? t('history.outline.edgeLabel', { text, label }) : text
  }

  const nothing = addedNodes.length + removedNodes.length + changedNodes.length + moved
    + addedEdges.length + removedEdges.length + changedEdges.length === 0
  if (nothing) return <p className={styles.muted}>{t('history.diff.noChanges')}</p>

  const section = (title: string, tone: 'add' | 'del' | 'change', items: { key: string, text: string, kind?: string }[]) =>
    items.length > 0 && (
      <div className={styles.outlineGroup}>
        <h4 className={`${styles.outlineTitle} ${tone === 'add' ? styles.toneAdd : tone === 'del' ? styles.toneDel : ''}`}>
          {title}
        </h4>
        <ul className={styles.outlineList}>
          {items.map((item) => (
            <li key={item.key} className={styles.outlineItem}>
              {item.kind && <span className={styles.kindTag}>{item.kind}</span>}
              <span>{item.text}</span>
            </li>
          ))}
        </ul>
      </div>
    )

  return (
    <div className={styles.outline}>
      {section(t('history.outline.addedCards', { count: addedNodes.length }), 'add',
        addedNodes.map((n) => ({ key: str(n, 'id'), kind: kindLabel(n), text: nodeName(n) })))}
      {section(t('history.outline.removedCards', { count: removedNodes.length }), 'del',
        removedNodes.map((n) => ({ key: str(n, 'id'), kind: kindLabel(n), text: nodeName(n) })))}
      {section(t('history.outline.changedCards', { count: changedNodes.length }), 'change',
        changedNodes.map(({ node, fields }) => ({
          key: str(node, 'id'),
          kind: kindLabel(node),
          text: t('history.outline.changedFields', { name: nodeName(node), fields: fields.join(t('history.listSeparator')) }),
        })))}
      {section(t('history.outline.addedLines', { count: addedEdges.length }), 'add',
        addedEdges.map((e) => ({ key: str(e, 'id'), text: edgeText(e) })))}
      {section(t('history.outline.removedLines', { count: removedEdges.length }), 'del',
        removedEdges.map((e) => ({ key: str(e, 'id'), text: edgeText(e) })))}
      {section(t('history.outline.changedLines', { count: changedEdges.length }), 'change',
        changedEdges.map((e) => ({ key: str(e, 'id'), text: edgeText(e) })))}
      {moved > 0 && <p className={styles.muted}>{t('history.outline.moved', { count: moved })}</p>}
    </div>
  )
}
