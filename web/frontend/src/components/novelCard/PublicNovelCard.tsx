import { Link } from 'react-router-dom'
import { BookMarked, BookOpen, Clock, Star, Type, Users } from 'lucide-react'
import type { PublicNovel } from '../../api'
import { genreKey } from '../../author/genres'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import { statusKey, statusTone } from '../../novel/novelInfo'
import Badge from '../badge/Badge'
import NovelCover from '../cover/NovelCover'
import Icon from '../icon/Icon'
import LevelBadge from '../moonLevel/LevelBadge'
import { formatAverage } from '../rating/formatAverage'
import styles from './public-novel-card.module.css'

interface PublicNovelCardProps {
  novel: PublicNovel
  // leave the author out (on the author's own page)
  hideAuthor?: boolean
}

// PublicNovelCard is a listed novel in Explore and on an author's page:
// cover, title, author, genres, a synopsis excerpt and the published
// chapter count; it opens the novel's reader page.
export default function PublicNovelCard({ novel, hideAuthor }: PublicNovelCardProps) {
  const { t, locale } = useI18n()
  const updated = novel.lastPublishedAt ?? novel.listedAt
  return (
    <Link to={`/read/${encodeURIComponent(novel.id)}`} className={styles.card}>
      <NovelCover novel={novel} size="sm" className={styles.cover} source="public" />
      <div className={styles.body}>
        <div className={styles.top}>
          <h3 className={styles.title}>{novel.title}</h3>
          <Badge tone={statusTone(novel.status)}>{t(statusKey(novel.status))}</Badge>
        </div>
        {!hideAuthor && (
          <p className={styles.author}>
            <span className={styles.authorName}>{t('explore.card.author', { name: novel.authorName || t('common.unnamedMember') })}</span>
            <LevelBadge level={novel.authorLevel} track="author" />
          </p>
        )}
        {novel.genres.length > 0 && (
          <ul className={styles.genres} aria-label={t('explore.card.genres')}>
            {novel.genres.map((genre) => (
              <li key={genre}><Badge tone="neutral">{t(genreKey(genre))}</Badge></li>
            ))}
          </ul>
        )}
        <p className={novel.synopsis ? styles.synopsis : `${styles.synopsis} ${styles.synopsisEmpty}`}>
          {novel.synopsis || t('explore.card.noSynopsis')}
        </p>
        <div className={styles.meta}>
          <span className={styles.metaItem}>
            <Icon icon={BookOpen} size={14} />
            {t('explore.card.chapters', { count: formatNumber(novel.publishedChapterCount, locale) })}
          </span>
          <span className={styles.metaItem}>
            <Icon icon={Type} size={14} />
            {t('explore.card.words', { count: formatNumber(novel.publishedWordCount, locale) })}
          </span>
          <span className={styles.metaItem}>
            <Icon icon={Users} size={14} />
            {t('explore.card.readers', { count: formatNumber(novel.readerCount, locale) })}
          </span>
          <span className={styles.metaItem}>
            <Icon icon={BookMarked} size={14} />
            {t('explore.card.shelves', { count: formatNumber(novel.shelfCount, locale) })}
          </span>
          {novel.ratingCount > 0 && (
            <span
              className={`${styles.metaItem} ${styles.rating}`}
              aria-label={t('explore.card.ratingLabel', { average: formatAverage(novel.ratingAverage, locale), count: formatNumber(novel.ratingCount, locale) })}
            >
              <Icon icon={Star} size={14} />
              <span aria-hidden="true">{t('explore.card.rating', { average: formatAverage(novel.ratingAverage, locale), count: formatNumber(novel.ratingCount, locale) })}</span>
            </span>
          )}
          <span className={`${styles.metaItem} ${styles.updated}`}>
            <Icon icon={Clock} size={14} />
            {t('explore.card.updated', { date: formatDate(updated, locale) })}
          </span>
        </div>
      </div>
    </Link>
  )
}
