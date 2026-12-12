import type { CSSProperties, ReactNode } from 'react'
import type { Character, OutlineEdge, OutlineEdgeKind, OutlineNode, WorldCategory } from '../../../api'
import { useI18n } from '../../../i18n/useI18n'
import type { TranslationKey } from '../../../i18n/types'
import { characterColor } from '../outlineContext'
import {
  edgeKindKey,
  edgeKinds,
  limits,
  nodeKindColor,
  nodeKindKey,
  runeLength,
  worldCategories,
  worldCategoryKey,
  type FlowEdge,
  type FlowNode,
} from '../model'
import KindIcon from '../nodes/KindIcon'
import LineSwatch from './LineSwatch'
import styles from './outline-panels.module.css'

interface InspectorProps {
  node?: FlowNode
  edge?: FlowEdge
  selectionCount: number
  characters: Character[]
  charactersById: Map<string, Character>
  nodeTitle: (id: string) => string
  // character for a line switched to 角色線 (its character-node end, else the first character)
  edgeDefaultCharacter: (edge: FlowEdge) => string | undefined
  disabled: boolean
  onNodeChange: (id: string, patch: Partial<OutlineNode>) => void
  onEdgeChange: (id: string, patch: Partial<OutlineEdge>) => void
  onDelete: () => void
  onClose: () => void
  // shown above the selected node's fields (its AI mark)
  nodeNotice?: ReactNode
}

// what the summary field is called for each kind
const summaryKey: Record<OutlineNode['kind'], TranslationKey> = {
  event: 'outline.inspector.eventSummary',
  world: 'outline.inspector.worldDescription',
  character: 'outline.inspector.characterNotes',
  note: 'outline.inspector.noteText',
}

function Field({
  label,
  count,
  max,
  children,
}: {
  label: string
  count?: number
  max?: number
  children: ReactNode
}) {
  const { t } = useI18n()
  return (
    <label className={styles.field}>
      <span className={styles.fieldHead}>
        <span className={styles.fieldLabel}>{label}</span>
        {max !== undefined && count !== undefined && (
          <span className={`${styles.counter} ${count > max ? styles.counterOver : ''}`}>
            {t('outline.inspector.counter', { count, max })}
          </span>
        )}
      </span>
      {children}
    </label>
  )
}

function Hints({ selectionCount }: { selectionCount: number }) {
  const { t } = useI18n()
  return (
    <div className={styles.hints}>
      {selectionCount > 1 && (
        <p className={styles.multi}>{t('outline.inspector.multiSelected', { count: selectionCount })}</p>
      )}
      <h3 className={styles.inspectorTitle}>{t('outline.hints.title')}</h3>
      <ul className={styles.hintList}>
        <li>{t('outline.hints.add')}</li>
        <li>{t('outline.hints.connect')}</li>
        <li>{t('outline.hints.lineKind')}</li>
        <li>{t('outline.hints.select')}</li>
        <li>{t('outline.hints.delete')}</li>
        <li>{t('outline.hints.zoom')}</li>
        <li>{t('outline.hints.pan')}</li>
      </ul>
    </div>
  )
}

function NodeFields({
  node,
  characters,
  charactersById,
  disabled,
  onChange,
}: {
  node: OutlineNode
  characters: Character[]
  charactersById: Map<string, Character>
  disabled: boolean
  onChange: (patch: Partial<OutlineNode>) => void
}) {
  const { t } = useI18n()
  const involved = node.characterIds ?? []
  const missingInvolved = involved.filter((id) => !charactersById.has(id))

  function toggleInvolved(id: string) {
    onChange({
      characterIds: involved.includes(id) ? involved.filter((x) => x !== id) : [...involved, id],
    })
  }

  return (
    <>
      {node.kind === 'character' && (
        <Field label={t('outline.inspector.character')}>
          <select
            className={styles.input}
            value={node.characterId ?? ''}
            disabled={disabled}
            onChange={(e) => onChange({ characterId: e.target.value })}
          >
            {node.characterId && !charactersById.has(node.characterId) && (
              <option value={node.characterId}>{t('outline.node.deletedCharacter')}</option>
            )}
            {characters.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
      )}

      {(node.kind === 'event' || node.kind === 'world') && (
        <Field label={t('outline.inspector.title')} count={runeLength(node.title)} max={limits.title}>
          <input
            className={styles.input}
            value={node.title}
            maxLength={limits.title}
            disabled={disabled}
            placeholder={t('outline.node.untitled')}
            onChange={(e) => onChange({ title: e.target.value })}
          />
        </Field>
      )}

      {node.kind === 'world' && (
        <Field label={t('outline.inspector.category')}>
          <select
            className={styles.input}
            value={node.category ?? 'other'}
            disabled={disabled}
            onChange={(e) => onChange({ category: e.target.value as WorldCategory })}
          >
            {worldCategories.map((c) => (
              <option key={c} value={c}>
                {t(worldCategoryKey[c])}
              </option>
            ))}
          </select>
        </Field>
      )}

      {node.kind === 'event' && (
        <Field
          label={t('outline.inspector.timeLabel')}
          count={runeLength(node.timeLabel ?? '')}
          max={limits.timeLabel}
        >
          <input
            className={styles.input}
            value={node.timeLabel ?? ''}
            maxLength={limits.timeLabel}
            disabled={disabled}
            placeholder={t('outline.inspector.timeLabelPlaceholder')}
            onChange={(e) => onChange({ timeLabel: e.target.value })}
          />
        </Field>
      )}

      <Field label={t(summaryKey[node.kind])} count={runeLength(node.summary)} max={limits.summary}>
        <textarea
          className={`${styles.input} ${styles.textarea}`}
          value={node.summary}
          maxLength={limits.summary}
          rows={node.kind === 'character' ? 3 : 6}
          disabled={disabled}
          onChange={(e) => onChange({ summary: e.target.value })}
        />
      </Field>

      {node.kind === 'event' && (
        <fieldset className={styles.fieldset}>
          <legend className={styles.fieldLabel}>{t('outline.inspector.characters')}</legend>
          {characters.length === 0 && missingInvolved.length === 0 ? (
            <p className={styles.muted}>{t('outline.inspector.noCharacters')}</p>
          ) : (
            <div className={styles.chipPicker}>
              {characters.map((c) => {
                const on = involved.includes(c.id)
                return (
                  <button
                    key={c.id}
                    type="button"
                    aria-pressed={on}
                    disabled={disabled}
                    className={`${styles.pickChip} ${on ? styles.pickChipOn : ''}`}
                    style={{ '--chip-color': characterColor(c) } as CSSProperties}
                    onClick={() => toggleInvolved(c.id)}
                  >
                    <span className={styles.chipDot} aria-hidden="true" />
                    {c.name}
                  </button>
                )
              })}
              {missingInvolved.map((id) => (
                <button
                  key={id}
                  type="button"
                  aria-pressed
                  disabled={disabled}
                  className={`${styles.pickChip} ${styles.pickChipOn}`}
                  style={{ '--chip-color': characterColor(undefined) } as CSSProperties}
                  onClick={() => toggleInvolved(id)}
                  title={t('outline.inspector.removeDeleted')}
                >
                  <span className={styles.chipDot} aria-hidden="true" />
                  {t('outline.node.deletedCharacter')}
                </button>
              ))}
            </div>
          )}
        </fieldset>
      )}
    </>
  )
}

function EdgeFields({
  edge,
  characters,
  charactersById,
  disabled,
  defaultCharacter,
  onChange,
}: {
  edge: OutlineEdge
  characters: Character[]
  charactersById: Map<string, Character>
  disabled: boolean
  defaultCharacter: () => string | undefined
  onChange: (patch: Partial<OutlineEdge>) => void
}) {
  const { t } = useI18n()

  function changeKind(kind: OutlineEdgeKind) {
    if (kind === 'character') {
      const characterId = edge.characterId ?? defaultCharacter()
      if (!characterId) return
      onChange({ kind, characterId })
    } else {
      onChange({ kind, characterId: undefined })
    }
  }

  return (
    <>
      <Field label={t('outline.inspector.lineKind')}>
        <select
          className={styles.input}
          value={edge.kind}
          disabled={disabled}
          onChange={(e) => changeKind(e.target.value as OutlineEdgeKind)}
        >
          {edgeKinds.map((k) => (
            <option key={k} value={k} disabled={k === 'character' && characters.length === 0}>
              {t(edgeKindKey[k])}
            </option>
          ))}
        </select>
      </Field>

      {edge.kind === 'character' && (
        <Field label={t('outline.inspector.character')}>
          <select
            className={styles.input}
            value={edge.characterId ?? ''}
            disabled={disabled}
            onChange={(e) => onChange({ characterId: e.target.value })}
          >
            {edge.characterId && !charactersById.has(edge.characterId) && (
              <option value={edge.characterId}>{t('outline.node.deletedCharacter')}</option>
            )}
            {characters.map((c) => (
              <option key={c.id} value={c.id}>
                {c.name}
              </option>
            ))}
          </select>
        </Field>
      )}

      <Field label={t('outline.inspector.label')} count={runeLength(edge.label)} max={limits.label}>
        <input
          className={styles.input}
          value={edge.label}
          maxLength={limits.label}
          disabled={disabled}
          placeholder={t('outline.inspector.labelPlaceholder')}
          onChange={(e) => onChange({ label: e.target.value })}
        />
      </Field>
    </>
  )
}

// right-hand panel (a bottom sheet on small screens) editing the selected
// node or line, or usage hints when nothing is selected
export default function Inspector({
  node,
  edge,
  selectionCount,
  characters,
  charactersById,
  nodeTitle,
  edgeDefaultCharacter,
  disabled,
  onNodeChange,
  onEdgeChange,
  onDelete,
  onClose,
  nodeNotice,
}: InspectorProps) {
  const { t } = useI18n()
  const single = selectionCount === 1
  const hasSelection = single && (node || edge)

  let head: ReactNode = null
  let body: ReactNode = null
  if (single && node) {
    const data = node.data.node
    const accent =
      data.kind === 'character'
        ? characterColor(data.characterId ? charactersById.get(data.characterId) : undefined)
        : nodeKindColor[data.kind]
    head = (
      <div className={styles.inspectorHead} style={{ '--kind-color': accent } as CSSProperties}>
        <span className={styles.inspectorIcon}>
          <KindIcon kind={data.kind} size={16} />
        </span>
        <h3 className={styles.inspectorTitle}>{t(nodeKindKey[data.kind])}</h3>
      </div>
    )
    body = (
      <>
        {nodeNotice && <div className={styles.nodeNotice}>{nodeNotice}</div>}
        <NodeFields
          key={data.id}
          node={data}
          characters={characters}
          charactersById={charactersById}
          disabled={disabled}
          onChange={(patch) => onNodeChange(data.id, patch)}
        />
      </>
    )
  } else if (single && edge?.data) {
    const data = edge.data.edge
    head = (
      <div className={styles.inspectorHead}>
        <LineSwatch
          kind={data.kind}
          color={data.kind === 'character' ? characterColor(data.characterId ? charactersById.get(data.characterId) : undefined) : undefined}
        />
        <h3 className={styles.inspectorTitle}>{t(edgeKindKey[data.kind])}</h3>
      </div>
    )
    body = (
      <>
        <p className={styles.edgeEnds}>
          {t('outline.inspector.edgeEnds', { from: nodeTitle(edge.source), to: nodeTitle(edge.target) })}
        </p>
        <EdgeFields
          key={data.id}
          edge={data}
          characters={characters}
          charactersById={charactersById}
          disabled={disabled}
          defaultCharacter={() => edgeDefaultCharacter(edge)}
          onChange={(patch) => onEdgeChange(data.id, patch)}
        />
      </>
    )
  }

  return (
    <aside
      className={`${styles.inspector} ${hasSelection ? styles.inspectorActive : ''}`}
      aria-label={t('outline.inspector.panel')}
    >
      {hasSelection ? (
        <>
          <div className={styles.inspectorTop}>
            {head}
            <button
              type="button"
              className={styles.closeButton}
              onClick={onClose}
              aria-label={t('outline.inspector.close')}
            >
              ×
            </button>
          </div>
          <div className={styles.inspectorBody}>{body}</div>
          <div className={styles.inspectorFoot}>
            <button type="button" className={styles.deleteButton} onClick={onDelete} disabled={disabled}>
              {node ? t('outline.inspector.deleteNode') : t('outline.inspector.deleteEdge')}
            </button>
          </div>
        </>
      ) : (
        <Hints selectionCount={selectionCount} />
      )}
    </aside>
  )
}
