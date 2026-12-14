import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { BookMarked, BookOpen, BookX, ChevronLeft, Clock, Type, Users } from 'lucide-react'
import { ErrorCode, type PublicNovelDetail } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { genreKey } from '../../author/genres'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import Card from '../../components/card/Card'
import NovelCover from '../../components/cover/NovelCover'
import ShelfButton from '../../components/shelfButton/ShelfButton'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import LevelBadge from '../../components/moonLevel/LevelBadge'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { chapterLabel, volumeLabel } from '../../novel/manuscript'
import { statusKey, statusTone } from '../../novel/novelInfo'
import styles from './read-novel-page.module.css'

type Result =
  | { novelId: string, status: 'ready', novel: PublicNovelDetail }
  | { novelId: string, status: 'notFound' }
  | { novelId: string, status: 'failed', error: TranslationKey }

// reader area: one listed novel (/read/:novelId): cover, info and the
// table of contents of its published chapters
export default function ReadNovelPage() {
  const { t, locale } = useI18n()
  const { novelId = '' } = useParams()
  const [result, setResult] = useState<Result | null>(null)

  useEffect(() => {
    let cancelled = false
    api.getPublicNovel(novelId)
      .then((response) => {
        if (!cancelled) setResult({ novelId, status: 'ready', novel: response.data })
      })
      .catch((error: unknown) => {
        if (cancelled) return
        if (errorCode(error) === ErrorCode.NovelNotFound) setResult({ novelId, status: 'notFound' })
        else setResult({ novelId, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [novelId])

  const current = result?.novelId === novelId ? result : null
  const back = (
    <Link to="/explore" className={styles.back}>
      <Icon icon={ChevronLeft} />
      {t('reader.backToExplore')}
    </Link>
  )

  if (!current) {
    return <div className={styles.page}>{back}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (current.status === 'notFound') {
    return (
      <div className={styles.page}>
        {back}
        <EmptyState icon={BookX} title={t('reader.notFound.title')} description={t('reader.notFound.body')} />
      </div>
    )
  }
  if (current.status === 'failed') {
    return <div className={styles.page}>{back}<p className={styles.error} role="alert">{t(current.error)}</p></div>
  }

  const { novel } = current
  const first = novel.volumes[0]?.chapters[0]
  const chapterPath = (id: string) => `/read/${encodeURIComponent(novel.id)}/${encodeURIComponent(id)}`
  const updated = novel.lastPublishedAt ?? novel.listedAt

  return (
    <div className={styles.page}>
      {back}
      <header className={styles.hero}>
        <NovelCover novel={novel} size="lg" className={styles.cover} source="public" alt={t('cover.alt', { title: novel.title })} />
        <div className={styles.info}>
          <h1 className={styles.title}>{novel.title}</h1>
          <p className={styles.author}>
            <Link to={`/authors/${encodeURIComponent(novel.authorId)}`}>{t('explore.card.author', { name: novel.authorName })}</Link>
            <LevelBadge level={novel.authorLevel} track="author" />
          </p>
          <div className={styles.badges}>
            <Badge tone={statusTone(novel.status)}>{t(statusKey(novel.status))}</Badge>
            {novel.genres.map((genre) => (
              <Badge key={genre} tone="neutral">{t(genreKey(genre))}</Badge>
            ))}
          </div>
          <ul className={styles.counts}>
            <li><Icon icon={BookOpen} size={14} />{t('explore.card.chapters', { count: formatNumber(novel.publishedChapterCount, locale) })}</li>
            <li><Icon icon={Type} size={14} />{t('explore.card.words', { count: formatNumber(novel.publishedWordCount, locale) })}</li>
            <li><Icon icon={Users} size={14} />{t('explore.card.readers', { count: formatNumber(novel.readerCount, locale) })}</li>
            <li><Icon icon={BookMarked} size={14} />{t('explore.card.shelves', { count: formatNumber(novel.shelfCount, locale) })}</li>
            <li><Icon icon={Clock} size={14} />{t('explore.card.updated', { date: formatDate(updated, locale) })}</li>
          </ul>
          <div className={styles.actions}>
            {first && (
              <Link to={chapterPath(first.id)} className={buttonClassName()}>
                <Icon icon={BookOpen} />
                {t('reader.start')}
              </Link>
            )}
            <ShelfButton
              key={novel.id}
              novelId={novel.id}
              initial={{ inShelf: novel.inShelf, groupId: novel.shelfGroupId ?? '' }}
              onChange={(shelf) => {
                // keep the count next to the readers in step
                const delta = Number(shelf.inShelf) - Number(novel.inShelf)
                setResult({
                  novelId,
                  status: 'ready',
                  novel: { ...novel, inShelf: shelf.inShelf, shelfGroupId: shelf.groupId || undefined, shelfCount: Math.max(0, novel.shelfCount + delta) },
                })
              }}
            />
          </div>
        </div>
      </header>

      {(novel.synopsis || novel.tags.length > 0) && (
        <Card title={t('reader.synopsis')} titleId="read-synopsis">
          {novel.synopsis && <p className={styles.synopsis}>{novel.synopsis}</p>}
          {novel.tags.length > 0 && (
            <ul className={styles.tags} aria-label={t('reader.tags')}>
              {novel.tags.map((tag) => <li key={tag} className={styles.tag}>#{tag}</li>)}
            </ul>
          )}
        </Card>
      )}

      <Card
        title={t('reader.toc')}
        titleId="read-toc"
        actions={<span className={styles.tocCount}>{t('explore.card.chapters', { count: formatNumber(novel.publishedChapterCount, locale) })}</span>}
        flush
      >
        {novel.volumes.map((volume, volumeIndex) => (
          <div key={volume.id} className={styles.volume}>
            <h3 className={styles.volumeTitle}>{volumeLabel(volume.title, volumeIndex, t)}</h3>
            <ol className={styles.chapters}>
              {volume.chapters.map((chapter, index) => (
                <li key={chapter.id}>
                  <Link to={chapterPath(chapter.id)} className={styles.chapter}>
                    <span className={styles.chapterTitle}>{chapterLabel(chapter.title, index, t)}</span>
                    <span className={styles.chapterMeta}>{formatDate(chapter.publishedAt, locale)}</span>
                  </Link>
                </li>
              ))}
            </ol>
          </div>
        ))}
      </Card>
    </div>
  )
}
