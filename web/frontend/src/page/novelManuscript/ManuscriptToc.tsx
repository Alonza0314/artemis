import { useMemo, useState, type MouseEvent, type ReactNode } from 'react'
import {
  closestCenter,
  DndContext,
  DragOverlay,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type Announcements,
  type DragEndEvent,
  type DragOverEvent,
  type DragStartEvent,
  type UniqueIdentifier,
} from '@dnd-kit/core'
import { SortableContext, sortableKeyboardCoordinates, verticalListSortingStrategy } from '@dnd-kit/sortable'
import type { ManuscriptVolume } from '../../api'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { chapterLabel, findChapter, manuscriptLimits, moveChapter, moveVolume, sameOrder, volumeLabel } from '../../novel/manuscript'
import { chapterDragId, dragKind, idOf, volumeDragId, volumeDropId, type DragKind } from './dnd'
import Icon from './icons'
import TocVolume from './TocVolume'
import styles from './manuscript-toc.module.css'

export interface TocActions {
  chapterHref: (chapterId: string) => string
  onOpenChapter: (chapterId: string) => (event: MouseEvent<HTMLAnchorElement>) => void
  onAddVolume: () => void
  onAddChapter: (volumeId: string) => void
  onRenameVolume: (volumeId: string, title: string) => Promise<boolean>
  onDeleteVolume: (volume: ManuscriptVolume, index: number) => void
  onMarkVolumeSeen: (volume: ManuscriptVolume) => void
  onReorder: (next: ManuscriptVolume[]) => void
}

interface ManuscriptTocProps extends TocActions {
  volumes: ManuscriptVolume[]
  activeChapterId?: string
  adding: boolean
  // the volume whose title is being edited inline
  renamingId: string | null
  onRenamingChange: (volumeId: string | null) => void
  // drag handles (wide screens); the menus work everywhere
  canDrag: boolean
  // shown under the totals (the review / publishing panel)
  panel?: ReactNode
}

// ManuscriptToc is the table of contents of the 正文 tab: the totals, the
// volumes (collapsible) with their chapters, and drag and drop to reorder
// volumes and move chapters within and across volumes (pointer or
// keyboard). While dragging, the order is a local preview; dropping sends
// the complete new order once.
export default function ManuscriptToc({ volumes, activeChapterId, adding, renamingId, onRenamingChange, canDrag, panel, ...actions }: ManuscriptTocProps) {
  const { t, locale } = useI18n()
  const [collapsed, setCollapsed] = useState<ReadonlySet<string>>(() => new Set())
  // the order while dragging (null when not dragging)
  const [preview, setPreview] = useState<ManuscriptVolume[] | null>(null)
  const [active, setActive] = useState<{ kind: DragKind, id: string } | null>(null)
  const shown = preview ?? volumes

  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )

  const totals = useMemo(() => ({
    chapters: volumes.reduce((sum, v) => sum + v.chapters.length, 0),
    words: volumes.reduce((sum, v) => sum + v.wordCount, 0),
  }), [volumes])

  // names for the drag overlay and the screen reader announcements
  const labels = useMemo(() => {
    const map = new Map<string, string>()
    shown.forEach((volume, volumeIndex) => {
      map.set(volumeDragId(volume.id), volumeLabel(volume.title, volumeIndex, t))
      map.set(volumeDropId(volume.id), volumeLabel(volume.title, volumeIndex, t))
      volume.chapters.forEach((chapter, index) => map.set(chapterDragId(chapter.id), chapterLabel(chapter.title, index, t)))
    })
    return map
  }, [shown, t])
  const labelOf = (id: UniqueIdentifier | undefined) => (id === undefined ? '' : labels.get(String(id)) ?? '')

  const toggle = (volumeId: string) => {
    setCollapsed((prev) => {
      const next = new Set(prev)
      if (next.has(volumeId)) next.delete(volumeId)
      else next.add(volumeId)
      return next
    })
  }

  // ---- drag and drop ----

  const onDragStart = ({ active: started }: DragStartEvent) => {
    const kind = dragKind(started.id)
    if (!kind || kind === 'volumeDrop') return
    setActive({ kind, id: idOf(started.id) })
    setPreview(volumes)
  }

  // a chapter dragged over another volume moves into it right away, so the
  // list makes room where it will land
  const onDragOver = ({ active: dragged, over }: DragOverEvent) => {
    if (!over || !preview || dragKind(dragged.id) !== 'chapter') return
    const chapterId = idOf(dragged.id)
    const place = findChapter(preview, chapterId)
    if (!place) return
    let toVolume: string
    let toIndex: number
    if (dragKind(over.id) === 'volumeDrop') {
      toVolume = idOf(over.id)
      toIndex = preview.find((v) => v.id === toVolume)?.chapters.length ?? 0
    } else if (dragKind(over.id) === 'chapter') {
      const target = findChapter(preview, idOf(over.id))
      if (!target) return
      toVolume = target.volume.id
      const translated = dragged.rect.current.translated
      const below = translated ? translated.top > over.rect.top + over.rect.height / 2 : false
      toIndex = target.index + (below ? 1 : 0)
    } else {
      return
    }
    if (toVolume === place.volume.id) return
    setPreview(moveChapter(preview, chapterId, toVolume, toIndex))
  }

  const finish = (next: ManuscriptVolume[] | null) => {
    setPreview(null)
    setActive(null)
    if (next && !sameOrder(next, volumes)) actions.onReorder(next)
  }

  const onDragEnd = ({ active: dragged, over }: DragEndEvent) => {
    if (!preview) return finish(null)
    let next = preview
    if (over && dragKind(dragged.id) === 'chapter' && dragKind(over.id) === 'chapter') {
      const from = findChapter(next, idOf(dragged.id))
      const to = findChapter(next, idOf(over.id))
      if (from && to && from.volume.id === to.volume.id && from.index !== to.index) {
        next = moveChapter(next, from.chapter.id, to.volume.id, to.index)
      }
    } else if (over && dragKind(dragged.id) === 'volume' && dragKind(over.id) === 'volume') {
      const to = next.findIndex((v) => v.id === idOf(over.id))
      if (to >= 0) next = moveVolume(next, idOf(dragged.id), to)
    }
    finish(next)
  }

  const announcements: Announcements = {
    onDragStart: ({ active: a }) => t('manuscript.dnd.picked', { item: labelOf(a.id) }),
    onDragOver: ({ active: a, over }) => (over
      ? t('manuscript.dnd.over', { item: labelOf(a.id), target: labelOf(over.id) })
      : t('manuscript.dnd.outside', { item: labelOf(a.id) })),
    onDragEnd: ({ active: a, over }) => (over
      ? t('manuscript.dnd.dropped', { item: labelOf(a.id), target: labelOf(over.id) })
      : t('manuscript.dnd.cancelled', { item: labelOf(a.id) })),
    onDragCancel: ({ active: a }) => t('manuscript.dnd.cancelled', { item: labelOf(a.id) }),
  }

  const activeLabel = active ? labelOf(active.kind === 'volume' ? volumeDragId(active.id) : chapterDragId(active.id)) : ''

  return (
    <aside className={styles.toc} aria-label={t('manuscript.toc.label')}>
      <div className={styles.head}>
        <p className={styles.totals}>
          <span>{t('manuscript.toc.chapters', { count: formatNumber(totals.chapters, locale) })}</span>
          <span aria-hidden="true">·</span>
          <span>{t('manuscript.toc.words', { count: formatNumber(totals.words, locale) })}</span>
        </p>
        <button
          type="button"
          className={styles.addVolume}
          onClick={actions.onAddVolume}
          disabled={adding || volumes.length >= manuscriptLimits.volumes}
        >
          <Icon name="plus" size={15} />
          {t('manuscript.toc.addVolume')}
        </button>
      </div>
      {panel}

      <DndContext
        sensors={sensors}
        collisionDetection={closestCenter}
        onDragStart={onDragStart}
        onDragOver={onDragOver}
        onDragEnd={onDragEnd}
        onDragCancel={() => finish(null)}
        accessibility={{
          announcements,
          screenReaderInstructions: { draggable: t('manuscript.dnd.instructions') },
        }}
      >
        <SortableContext items={shown.map((v) => volumeDragId(v.id))} strategy={verticalListSortingStrategy}>
          <ol className={styles.volumes}>
            {shown.map((volume, index) => (
              <TocVolume
                key={volume.id}
                volume={volume}
                index={index}
                volumes={shown}
                collapsed={collapsed.has(volume.id)}
                onToggle={() => toggle(volume.id)}
                activeChapterId={activeChapterId}
                dragging={active?.kind ?? null}
                canDrag={canDrag}
                renaming={renamingId === volume.id}
                onRenamingChange={onRenamingChange}
                adding={adding}
                actions={actions}
              />
            ))}
          </ol>
        </SortableContext>
        <DragOverlay>
          {active && <div className={styles.overlay}>{activeLabel}</div>}
        </DragOverlay>
      </DndContext>
    </aside>
  )
}
