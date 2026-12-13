import { useId, useRef, useState, type CSSProperties } from 'react'
import { useDroppable } from '@dnd-kit/core'
import { SortableContext, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import type { ManuscriptVolume } from '../../api'
import AiBadge from '../../components/aiBadge/AiBadge'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { manuscriptLimits, moveVolume, runeLength, volumeLabel } from '../../novel/manuscript'
import { chapterDragId, volumeDragId, volumeDropId, type DragKind } from './dnd'
import Icon from './icons'
import ItemMenu, { type MenuItem } from './ItemMenu'
import type { TocActions } from './ManuscriptToc'
import TocChapter from './TocChapter'
import styles from './manuscript-toc.module.css'

interface TocVolumeProps {
  volume: ManuscriptVolume
  index: number
  volumes: ManuscriptVolume[]
  collapsed: boolean
  onToggle: () => void
  activeChapterId?: string
  dragging: DragKind | null
  canDrag: boolean
  renaming: boolean
  onRenamingChange: (volumeId: string | null) => void
  adding: boolean
  actions: TocActions
}

// TocVolume is one volume of the table of contents: a header (drag handle,
// collapse toggle with the title, word count, AI mark, add chapter, menu)
// and its chapters. The title can be edited inline.
export default function TocVolume({
  volume,
  index,
  volumes,
  collapsed,
  onToggle,
  activeChapterId,
  dragging,
  canDrag,
  renaming,
  onRenamingChange,
  adding,
  actions,
}: TocVolumeProps) {
  const { t, locale } = useI18n()
  const listId = useId()
  const label = volumeLabel(volume.title, index, t)
  const empty = volume.chapters.length === 0

  const sortable = useSortable({
    id: volumeDragId(volume.id),
    attributes: { roleDescription: t('manuscript.dnd.roleDescription') },
    disabled: { draggable: !canDrag, droppable: dragging === 'chapter' },
  })
  // a chapter can be dropped onto an empty or collapsed volume
  const drop = useDroppable({
    id: volumeDropId(volume.id),
    disabled: dragging !== 'chapter' || !(collapsed || empty),
  })
  const style: CSSProperties = {
    transform: CSS.Translate.toString(sortable.transform),
    transition: sortable.transition,
  }

  const chapterTotal = volumes.reduce((sum, v) => sum + v.chapters.length, 0)

  const items: MenuItem[] = [
    { key: 'rename', label: t('manuscript.volume.rename'), onSelect: () => onRenamingChange(volume.id) },
    {
      key: 'add',
      label: t('manuscript.volume.addChapter'),
      onSelect: () => actions.onAddChapter(volume.id),
      disabled: adding || chapterTotal >= manuscriptLimits.chapters,
    },
    {
      key: 'up',
      label: t('manuscript.move.up'),
      onSelect: () => actions.onReorder(moveVolume(volumes, volume.id, index - 1)),
      disabled: index === 0,
    },
    {
      key: 'down',
      label: t('manuscript.move.down'),
      onSelect: () => actions.onReorder(moveVolume(volumes, volume.id, index + 1)),
      disabled: index === volumes.length - 1,
    },
    ...(volume.aiPending
      ? [{ key: 'seen', label: t('ai.review.markSeen'), onSelect: () => actions.onMarkVolumeSeen(volume) }]
      : []),
    { key: 'delete', label: t('manuscript.volume.delete'), onSelect: () => actions.onDeleteVolume(volume, index), danger: true },
  ]

  return (
    <li
      ref={(node) => {
        sortable.setNodeRef(node)
        drop.setNodeRef(node)
      }}
      style={style}
      className={`${styles.volume} ${sortable.isDragging ? styles.dragging : ''} ${drop.isOver ? styles.dropTarget : ''}`}
    >
      <div className={styles.volumeHead}>
        {canDrag && (
          <button
            type="button"
            className={styles.handle}
            aria-label={t('manuscript.dnd.volumeHandle', { title: label })}
            {...sortable.attributes}
            {...sortable.listeners}
          >
            <Icon name="grip" size={14} />
          </button>
        )}
        {renaming ? (
          <RenameInput
            initial={volume.title}
            placeholder={label}
            onSubmit={async (title) => {
              const ok = await actions.onRenameVolume(volume.id, title)
              if (ok) onRenamingChange(null)
              return ok
            }}
            onCancel={() => onRenamingChange(null)}
          />
        ) : (
          <button
            type="button"
            className={styles.volumeToggle}
            onClick={onToggle}
            onDoubleClick={() => onRenamingChange(volume.id)}
            aria-expanded={!collapsed}
            aria-controls={listId}
          >
            <span className={`${styles.chevron} ${collapsed ? '' : styles.chevronOpen}`}>
              <Icon name="chevron" size={14} />
            </span>
            <span className={`${styles.volumeTitle} ${volume.title.trim() ? '' : styles.untitled}`}>{label}</span>
            <span className={styles.volumeWords}>
              {t('manuscript.toc.words', { count: formatNumber(volume.wordCount, locale) })}
            </span>
          </button>
        )}
        {volume.aiPending && <AiBadge size="sm" />}
        <button
          type="button"
          className={styles.iconButton}
          onClick={() => actions.onAddChapter(volume.id)}
          disabled={adding || chapterTotal >= manuscriptLimits.chapters}
          aria-label={t('manuscript.volume.addChapterTo', { title: label })}
          title={t('manuscript.volume.addChapter')}
        >
          <Icon name="plus" size={15} />
        </button>
        <ItemMenu label={t('manuscript.volume.menu', { title: label })} items={items} />
      </div>

      {!collapsed && (
        <SortableContext items={volume.chapters.map((c) => chapterDragId(c.id))} strategy={verticalListSortingStrategy}>
          <ol id={listId} className={styles.chapters}>
            {volume.chapters.map((chapter, chapterIndex) => (
              <TocChapter
                key={chapter.id}
                chapter={chapter}
                index={chapterIndex}
                volumeIndex={index}
                volumes={volumes}
                active={chapter.id === activeChapterId}
                dragging={dragging}
                canDrag={canDrag}
                actions={actions}
              />
            ))}
            {empty && <li className={styles.emptyVolume}>{t('manuscript.volume.empty')}</li>}
          </ol>
        </SortableContext>
      )}
    </li>
  )
}

interface RenameInputProps {
  initial: string
  placeholder: string
  // answers whether it was saved
  onSubmit: (title: string) => Promise<boolean>
  onCancel: () => void
}

// RenameInput edits a volume title in place: Enter or leaving the field
// saves, Escape cancels
function RenameInput({ initial, placeholder, onSubmit, onCancel }: RenameInputProps) {
  const { t } = useI18n()
  const [value, setValue] = useState(initial)
  const [busy, setBusy] = useState(false)
  // done: saved or cancelled (a blur afterwards does nothing); busy: saving
  const doneRef = useRef(false)
  const busyRef = useRef(false)
  const tooLong = runeLength(value.trim()) > manuscriptLimits.title

  const submit = async () => {
    if (doneRef.current || busyRef.current || tooLong) return
    if (value.trim() === initial.trim()) {
      doneRef.current = true
      onCancel()
      return
    }
    busyRef.current = true
    setBusy(true)
    const ok = await onSubmit(value.trim())
    busyRef.current = false
    if (ok) doneRef.current = true
    else setBusy(false)
  }

  return (
    <span className={styles.renameBox}>
      <input
        className={styles.renameInput}
        value={value}
        onChange={(event) => setValue(event.target.value)}
        placeholder={placeholder}
        aria-label={t('manuscript.volume.titleLabel')}
        aria-invalid={tooLong}
        autoFocus
        readOnly={busy}
        onFocus={(event) => event.target.select()}
        onKeyDown={(event) => {
          if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
            event.preventDefault()
            void submit()
          } else if (event.key === 'Escape') {
            event.preventDefault()
            doneRef.current = true
            onCancel()
          }
        }}
        onBlur={() => void submit()}
      />
      {tooLong && (
        <span className={styles.renameError} role="alert">
          {t('manuscript.errors.titleTooLong', { max: manuscriptLimits.title })}
        </span>
      )}
    </span>
  )
}
