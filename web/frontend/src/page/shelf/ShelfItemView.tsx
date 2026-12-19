import { Link } from 'react-router-dom'
import { FolderInput, Trash2 } from 'lucide-react'
import type { ShelfGroup, ShelfItem } from '../../api'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import NovelCover from '../../components/cover/NovelCover'
import Menu, { type MenuItem } from '../../components/menu/Menu'
import LevelBadge from '../../components/moonLevel/LevelBadge'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { chapterPath } from '../../reader/position'
import styles from './shelf-page.module.css'

interface ShelfItemViewProps {
  item: ShelfItem
  groups: ShelfGroup[]
  view: 'grid' | 'list'
  onMove: (item: ShelfItem, groupId: string) => void
  onRemove: (item: ShelfItem) => void
}

// ShelfItemView is one novel on the shelf: cover, title, author, reading
// progress, unread chapters and the way back into the story, as a card
// (grid) or a row (list), with a ⋯ menu to move or remove it.
export default function ShelfItemView({ item, groups, view, onMove, onRemove }: ShelfItemViewProps) {
  const { t, locale } = useI18n()
  const n = (v: number) => formatNumber(v, locale)
  const novelPath = `/read/${encodeURIComponent(item.novelId)}`
  const cover = { id: item.novelId, title: item.title, hasCover: item.hasCover, coverUpdatedAt: item.coverUpdatedAt }

  const ungroupedName = t('shelf.ungrouped')
  const current = item.groupId ?? ''
  const destinations = [{ id: '', name: ungroupedName }, ...groups]
  const menuItems: MenuItem[] = [
    ...destinations.map((g, index) => ({
      key: `move-${g.id || 'ungrouped'}`,
      label: g.name,
      group: index === 0 ? t('shelf.item.moveTo') : undefined,
      icon: index === 0 ? FolderInput : undefined,
      checked: g.id === current,
      disabled: g.id === current,
      onSelect: () => onMove(item, g.id),
    })),
    { key: 'remove', label: t('shelf.item.remove'), icon: Trash2, danger: true, divider: true, onSelect: () => onRemove(item) },
  ]
  const menu = <Menu label={t('shelf.item.menu', { title: item.title })} items={menuItems} className={styles.itemMenu} />
  // a card has the menu by its title; a row at its end
  const inTop = view === 'grid' ? menu : null
  const atEnd = view === 'list' ? menu : null

  if (!item.available) {
    return (
      <li className={`${styles.item} ${view === 'grid' ? styles.itemGrid : styles.itemList} ${styles.unavailable}`}>
        <NovelCover novel={cover} size={view === 'grid' ? 'sm' : 'xs'} className={styles.cover} source="public" />
        <div className={styles.itemBody}>
          <div className={styles.itemTop}>
            <h3 className={styles.itemTitle}>{item.title}</h3>
            {inTop}
          </div>
          <p className={styles.itemMeta}>
            <Badge tone="muted">{t('shelf.item.unavailable')}</Badge>
          </p>
          <p className={styles.itemMeta}>{t('shelf.item.unavailableBody')}</p>
        </div>
        {atEnd}
      </li>
    )
  }

  const total = item.publishedChapterCount
  const read = Math.min(item.chaptersRead, total)
  const percent = total > 0 ? Math.round((read / total) * 100) : 0
  const started = item.chaptersRead > 0
  // where the action opens: where the reader left off (繼續閱讀), else the
  // first chapter of a novel not started yet, else the last read chapter
  const resumeId = item.resumeChapterId
  const targetId = resumeId ?? item.nextChapterId ?? item.lastChapterId
  const target = targetId && chapterPath(item.novelId, targetId, resumeId ? item.resumeProgress : undefined)
  const goesOn = Boolean(resumeId ?? item.nextChapterId)
  const actionLabel = resumeId ? t('shelf.item.continue') : item.nextChapterId ? t('shelf.item.start') : t('shelf.item.again')
  const lastRead = item.lastReadAt ? t('shelf.item.lastRead', { date: formatDate(item.lastReadAt, locale) }) : t('shelf.item.notStarted')

  return (
    <li className={`${styles.item} ${view === 'grid' ? styles.itemGrid : styles.itemList}`}>
      <Link to={novelPath} className={styles.coverLink} tabIndex={-1} aria-hidden="true">
        <NovelCover novel={cover} size={view === 'grid' ? 'sm' : 'xs'} className={styles.cover} source="public" />
      </Link>
      <div className={styles.itemBody}>
        <div className={styles.itemTop}>
          <div className={styles.itemHeading}>
            <h3 className={styles.itemTitle}><Link to={novelPath}>{item.title}</Link></h3>
            <p className={styles.itemAuthor}>
              <span className={styles.itemAuthorName}>{t('shelf.item.author', { name: item.authorName || t('common.unnamedMember') })}</span>
              <LevelBadge level={item.authorLevel} track="author" />
            </p>
          </div>
          {inTop}
        </div>
        <div className={styles.progressRow}>
          <div
            className={styles.progress}
            role="progressbar"
            aria-label={t('shelf.item.progressLabel', { title: item.title })}
            aria-valuemin={0}
            aria-valuemax={total}
            aria-valuenow={read}
          >
            <span className={styles.progressFill} style={{ width: `${percent}%` }} />
          </div>
          <span className={styles.progressText}>{t('shelf.item.progress', { read: n(read), total: n(total) })}</span>
        </div>
        <div className={styles.itemFooter}>
          <p className={styles.itemMeta}>
            {item.unreadCount > 0 && started && <Badge tone="accent">{t('shelf.item.unread', { count: n(item.unreadCount) })}</Badge>}
            {!item.nextChapterId && started && <Badge tone="neutral">{t('shelf.item.finished')}</Badge>}
            <span>{lastRead}</span>
          </p>
          {target && (
            <Link to={target} className={`${buttonClassName({ variant: goesOn ? 'primary' : 'secondary', size: 'sm' })} ${styles.itemAction}`}>
              {actionLabel}
            </Link>
          )}
        </div>
      </div>
      {atEnd}
    </li>
  )
}
