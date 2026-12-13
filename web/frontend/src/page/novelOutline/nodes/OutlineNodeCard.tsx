import { memo, type CSSProperties } from 'react'
import { Handle, Position, type NodeProps } from '@xyflow/react'
import AiBadge from '../../../components/aiBadge/AiBadge'
import { useI18n } from '../../../i18n/useI18n'
import { characterColor, useOutlineContext } from '../outlineContext'
import { nodeKindColor, nodeKindKey, worldCategoryKey, type FlowNode } from '../model'
import KindIcon from './KindIcon'
import styles from './outline-node.module.css'

const handles: { id: string; position: Position }[] = [
  { id: 't', position: Position.Top },
  { id: 'r', position: Position.Right },
  { id: 'b', position: Position.Bottom },
  { id: 'l', position: Position.Left },
]

// first letter of a name, for the avatar
function initial(name: string): string {
  return Array.from(name.trim())[0] ?? '?'
}

// one card for every node kind; the canvas runs in loose connection mode, so
// each side has a single handle that can start or end a line
function OutlineNodeCard({ id, data, selected }: NodeProps<FlowNode>) {
  const { t } = useI18n()
  const { charactersById, aiPendingIds } = useOutlineContext()
  const aiPending = aiPendingIds.has(id)
  const node = data.node
  const kindLabel = t(nodeKindKey[node.kind])

  const character = node.kind === 'character' && node.characterId ? charactersById.get(node.characterId) : undefined
  const accent = node.kind === 'character' ? characterColor(character) : nodeKindColor[node.kind]
  const style = { '--kind-color': accent } as CSSProperties

  let title: string
  if (node.kind === 'character') {
    title = character ? character.name : t('outline.node.deletedCharacter')
  } else {
    title = node.title.trim()
  }

  const involved = node.kind === 'event' ? node.characterIds ?? [] : []
  const className = [
    styles.card,
    styles[node.kind],
    selected ? styles.selected : '',
    node.kind === 'character' && !character ? styles.missing : '',
  ].join(' ')

  return (
    <div className={className} style={style} aria-label={`${kindLabel}: ${title || t('outline.node.untitled')}`}>
      {handles.map((h) => (
        <Handle key={h.id} id={h.id} type="source" position={h.position} className={styles.handle} />
      ))}

      <div className={styles.header}>
        <span className={styles.icon}>
          <KindIcon kind={node.kind} size={14} />
        </span>
        <span className={styles.kind}>{kindLabel}</span>
        {node.kind === 'world' && node.category && (
          <span className={styles.badge}>{t(worldCategoryKey[node.category])}</span>
        )}
        {node.kind === 'event' && node.timeLabel && <span className={styles.pill}>{node.timeLabel}</span>}
        {aiPending && (
          <span className={styles.aiMark}>
            <AiBadge size="sm" />
          </span>
        )}
      </div>

      {node.kind === 'character' ? (
        <div className={styles.characterBody}>
          <span className={styles.avatar} aria-hidden="true">
            {character ? initial(character.name) : '?'}
          </span>
          <div className={styles.characterText}>
            <span className={styles.title}>{title}</span>
            {character && character.aliases.length > 0 && (
              <span className={styles.aliases}>{character.aliases.join('、')}</span>
            )}
          </div>
        </div>
      ) : (
        node.kind !== 'note' && (
          <div className={`${styles.title} ${title ? '' : styles.placeholder}`}>
            {title || t('outline.node.untitled')}
          </div>
        )
      )}

      {node.summary.trim() !== '' ? (
        <p className={styles.summary}>{node.summary}</p>
      ) : (
        node.kind === 'note' && <p className={`${styles.summary} ${styles.placeholder}`}>{t('outline.node.emptyNote')}</p>
      )}

      {involved.length > 0 && (
        <div className={styles.chips}>
          {involved.slice(0, 4).map((id) => {
            const c = charactersById.get(id)
            return (
              <span
                key={id}
                className={styles.chip}
                style={{ '--chip-color': characterColor(c) } as CSSProperties}
              >
                <span className={styles.dot} aria-hidden="true" />
                {c ? c.name : t('outline.node.deletedCharacter')}
              </span>
            )
          })}
          {involved.length > 4 && (
            <span className={styles.more}>{t('outline.node.more', { count: involved.length - 4 })}</span>
          )}
        </div>
      )}
    </div>
  )
}

export default memo(OutlineNodeCard)
