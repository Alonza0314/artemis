import type { CSSProperties } from 'react'
import { Link } from 'react-router-dom'
import { useSortable } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import type { ChapterSummary, ManuscriptVolume } from '../../api'
import AiBadge from '../../components/aiBadge/AiBadge'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { chapterLabel, chapterStatusKey, moveChapter, volumeLabel } from '../../novel/manuscript'
import { chapterDragId, type DragKind } from './dnd'
import Icon from './icons'
import ItemMenu, { type MenuItem } from './ItemMenu'
import type { TocActions } from './ManuscriptToc'
import styles from './manuscript-toc.module.css'

interface TocChapterProps {
  chapter: ChapterSummary
  index: number
  volumeIndex: number
  volumes: ManuscriptVolume[]
  active: boolean
  dragging: DragKind | null
  canDrag: boolean
  actions: TocActions
}

// TocChapter is one chapter of the table of contents: a link to its editor
// (title or "Chapter N", review status, a dot for changes readers do not
// see yet, word count, AI mark), a drag handle and a menu to move it
// without dragging.
export default function TocChapter({ chapter, index, volumeIndex, volumes, active, dragging, canDrag, actions }: TocChapterProps) {
  const { t, locale } = useI18n()
  const label = chapterLabel(chapter.title, index, t)
  const volume = volumes[volumeIndex]

  const { setNodeRef, attributes, listeners, transform, transition, isDragging } = useSortable({
    id: chapterDragId(chapter.id),
    attributes: { roleDescription: t('manuscript.dnd.roleDescription') },
    disabled: { draggable: !canDrag, droppable: dragging === 'volume' },
  })
  const style: CSSProperties = {
    transform: CSS.Translate.toString(transform),
    transition,
  }

  const move = (toVolumeIndex: number, toIndex: number) => {
    const target = volumes[toVolumeIndex]
    if (target) actions.onReorder(moveChapter(volumes, chapter.id, target.id, toIndex))
  }
  const previousVolume = volumes[volumeIndex - 1]
  const nextVolume = volumes[volumeIndex + 1]

  const items: MenuItem[] = [
    {
      key: 'up',
      label: t('manuscript.move.up'),
      // at the top of a volume: to the end of the previous one
      onSelect: () => (index > 0 ? move(volumeIndex, index - 1) : move(volumeIndex - 1, previousVolume?.chapters.length ?? 0)),
      disabled: index === 0 && !previousVolume,
    },
    {
      key: 'down',
      label: t('manuscript.move.down'),
      // at the bottom of a volume: to the start of the next one
      onSelect: () => (index < volume.chapters.length - 1 ? move(volumeIndex, index + 1) : move(volumeIndex + 1, 0)),
      disabled: index === volume.chapters.length - 1 && !nextVolume,
    },
    ...volumes
      .map((v, i) => ({ v, i }))
      .filter(({ i }) => i !== volumeIndex)
      .map(({ v, i }, n) => ({
        key: `to-${v.id}`,
        label: volumeLabel(v.title, i, t),
        onSelect: () => move(i, v.chapters.length),
        group: n === 0 ? t('manuscript.move.toVolume') : undefined,
      })),
  ]

  const status = t(chapterStatusKey(chapter.status))

  return (
    <li
      ref={setNodeRef}
      style={style}
      className={`${styles.chapter} ${isDragging ? styles.dragging : ''}`}
    >
      {canDrag && (
        <button
          type="button"
          className={styles.handle}
          aria-label={t('manuscript.dnd.chapterHandle', { title: label })}
          {...attributes}
          {...listeners}
        >
          <Icon name="grip" size={14} />
        </button>
      )}
      <Link
        to={actions.chapterHref(chapter.id)}
        className={`${styles.chapterLink} ${active ? styles.chapterActive : ''}`}
        aria-current={active ? 'page' : undefined}
        onClick={actions.onOpenChapter(chapter.id)}
      >
        <span className={`${styles.chapterTitle} ${chapter.title.trim() ? '' : styles.untitled}`}>{label}</span>
        {chapter.aiPending && <AiBadge size="sm" />}
        {chapter.status === 'draft' ? (
          <span className={styles.srOnly}>{status}</span>
        ) : (
          <span className={`${styles.statusPill} ${styles[`status_${chapter.status}`] ?? ''}`}>{status}</span>
        )}
        {chapter.hasUnpublishedChanges && (
          <>
            <span className={styles.changedDot} title={t('manuscript.toc.unpublishedChanges')} aria-hidden="true" />
            <span className={styles.srOnly}>{t('manuscript.toc.unpublishedChanges')}</span>
          </>
        )}
        <span className={styles.chapterWords} aria-hidden="true">{formatNumber(chapter.wordCount, locale)}</span>
        <span className={styles.srOnly}>{t('manuscript.toc.words', { count: formatNumber(chapter.wordCount, locale) })}</span>
      </Link>
      <ItemMenu label={t('manuscript.chapter.menu', { title: label })} items={items} />
    </li>
  )
}
