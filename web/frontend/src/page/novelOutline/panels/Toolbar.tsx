import { useEffect, useRef, useState, type CSSProperties, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import type { Character, OutlineEdgeKind, OutlineNodeKind } from '../../../api'
import { useI18n } from '../../../i18n/useI18n'
import { characterColor } from '../outlineContext'
import { edgeKindKey, edgeKinds, nodeKindColor, nodeKindKey, nodeKinds } from '../model'
import KindIcon from '../nodes/KindIcon'
import LineSwatch from './LineSwatch'
import styles from './outline-panels.module.css'

interface ToolbarProps {
  characters: Character[]
  disabled: boolean
  lineKind: OutlineEdgeKind
  lineCharacterId: string
  onLineKind: (kind: OutlineEdgeKind) => void
  onLineCharacter: (id: string) => void
  onAdd: (kind: OutlineNodeKind, characterId?: string) => void
  onFitView: () => void
  status: ReactNode
}

// CharacterPicker asks which character a new character node stands for
function CharacterPicker({
  characters,
  onPick,
  onClose,
}: {
  characters: Character[]
  onPick: (id: string) => void
  onClose: () => void
}) {
  const { t } = useI18n()
  const ref = useRef<HTMLDivElement>(null)

  useEffect(() => {
    function onPointer(event: PointerEvent) {
      if (ref.current && !ref.current.parentElement?.contains(event.target as Node)) onClose()
    }
    function onKey(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose()
    }
    document.addEventListener('pointerdown', onPointer)
    document.addEventListener('keydown', onKey)
    return () => {
      document.removeEventListener('pointerdown', onPointer)
      document.removeEventListener('keydown', onKey)
    }
  }, [onClose])

  return (
    <div ref={ref} className={styles.popover} role="dialog" aria-label={t('outline.picker.title')}>
      <p className={styles.popoverTitle}>{t('outline.picker.title')}</p>
      {characters.length === 0 ? (
        <div className={styles.popoverEmpty}>
          <p>{t('outline.picker.empty')}</p>
          <Link to="../characters" relative="path" className={styles.link}>
            {t('outline.picker.goToCharacters')}
          </Link>
        </div>
      ) : (
        <ul className={styles.pickList}>
          {characters.map((c) => (
            <li key={c.id}>
              <button
                type="button"
                className={styles.pickItem}
                onClick={() => onPick(c.id)}
                style={{ '--chip-color': characterColor(c) } as CSSProperties}
              >
                <span className={styles.pickAvatar} aria-hidden="true">
                  {Array.from(c.name.trim())[0] ?? '?'}
                </span>
                <span className={styles.pickName}>{c.name}</span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </div>
  )
}

export default function Toolbar({
  characters,
  disabled,
  lineKind,
  lineCharacterId,
  onLineKind,
  onLineCharacter,
  onAdd,
  onFitView,
  status,
}: ToolbarProps) {
  const { t } = useI18n()
  const [pickerOpen, setPickerOpen] = useState(false)
  const noCharacters = characters.length === 0

  return (
    <div className={styles.toolbar} role="toolbar" aria-label={t('outline.toolbar.label')}>
      <div className={styles.group}>
        <span className={styles.groupLabel}>{t('outline.toolbar.add')}</span>
        {nodeKinds.map((kind) => {
          const button = (
            <button
              key={kind}
              type="button"
              className={`${styles.addButton} ${kind === 'character' && noCharacters ? styles.softDisabled : ''}`}
              style={{ '--kind-color': nodeKindColor[kind] } as CSSProperties}
              disabled={disabled}
              aria-haspopup={kind === 'character' ? 'dialog' : undefined}
              aria-expanded={kind === 'character' ? pickerOpen : undefined}
              title={kind === 'character' && noCharacters ? t('outline.picker.empty') : undefined}
              onClick={() => (kind === 'character' ? setPickerOpen((open) => !open) : onAdd(kind))}
            >
              <KindIcon kind={kind} size={15} />
              {t(nodeKindKey[kind])}
            </button>
          )
          if (kind !== 'character') return button
          return (
            <span key={kind} className={styles.pickerAnchor}>
              {button}
              {pickerOpen && (
                <CharacterPicker
                  characters={characters}
                  onClose={() => setPickerOpen(false)}
                  onPick={(id) => {
                    setPickerOpen(false)
                    onAdd('character', id)
                  }}
                />
              )}
            </span>
          )
        })}
      </div>

      <div className={styles.group}>
        <span className={styles.groupLabel} id="outline-line-kind">
          {t('outline.toolbar.lineKind')}
        </span>
        <div className={styles.segmented} role="radiogroup" aria-labelledby="outline-line-kind">
          {edgeKinds.map((kind) => {
            const unavailable = kind === 'character' && noCharacters
            return (
              <button
                key={kind}
                type="button"
                role="radio"
                aria-checked={lineKind === kind}
                className={`${styles.segment} ${lineKind === kind ? styles.segmentActive : ''}`}
                disabled={disabled || unavailable}
                title={unavailable ? t('outline.picker.empty') : undefined}
                onClick={() => onLineKind(kind)}
              >
                <LineSwatch kind={kind} />
                {t(edgeKindKey[kind])}
              </button>
            )
          })}
        </div>
        {lineKind === 'character' && !noCharacters && (
          <label className={styles.inlineSelect}>
            <span className={styles.visuallyHidden}>{t('outline.toolbar.lineCharacter')}</span>
            <select
              className={styles.select}
              value={lineCharacterId}
              disabled={disabled}
              onChange={(e) => onLineCharacter(e.target.value)}
              title={t('outline.toolbar.lineCharacterHint')}
            >
              {characters.map((c) => (
                <option key={c.id} value={c.id}>
                  {c.name}
                </option>
              ))}
            </select>
          </label>
        )}
      </div>

      <div className={`${styles.group} ${styles.groupEnd}`}>
        <button type="button" className={styles.toolButton} onClick={onFitView}>
          <svg width="15" height="15" viewBox="0 0 24 24" fill="none" stroke="currentColor" strokeWidth="2" strokeLinecap="round" aria-hidden="true">
            <path d="M4 9V4h5M20 9V4h-5M4 15v5h5M20 15v5h-5" />
          </svg>
          {t('outline.toolbar.fitView')}
        </button>
        {status}
      </div>
    </div>
  )
}
