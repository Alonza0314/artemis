import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { BookMarked, BookOpen, BookOpenText, BookX, Bookmark, Check, ChevronLeft, Clock, Star, Type, Users } from 'lucide-react'
import { ErrorCode, type PublicNovelDetail } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { genreKey } from '../../author/genres'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import Card from '../../components/card/Card'
import CommentSection from '../../components/comments/CommentSection'
import NovelCover from '../../components/cover/NovelCover'
import ShelfButton from '../../components/shelfButton/ShelfButton'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import LevelBadge from '../../components/moonLevel/LevelBadge'
import RatingPanel from '../../components/rating/RatingPanel'
import { formatAverage } from '../../components/rating/formatAverage'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { chapterLabel, volumeLabel } from '../../novel/manuscript'
import { statusKey, statusTone } from '../../novel/novelInfo'
import { chapterPath as resumePath, positionSettled } from '../../reader/position'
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
  const { user } = useAuth()
  const [result, setResult] = useState<Result | null>(null)

  useEffect(() => {
    let cancelled = false
    // after the save of a chapter just left, so 繼續閱讀 points there
    positionSettled()
      .then(() => api.getPublicNovel(novelId))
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
  // 繼續閱讀: where the member left off, labelled like the contents
  const resume = novel.resume
  let resumeLabel = ''
  if (resume) {
    for (const volume of novel.volumes) {
      const index = volume.chapters.findIndex((chapter) => chapter.id === resume.chapterId)
      if (index >= 0) resumeLabel = chapterLabel(volume.chapters[index].title, index, t)
    }
    resumeLabel ||= resume.chapterTitle.trim() || t('manuscript.untitled')
  }
  const resumePercent = resume ? Math.min(99, Math.floor(resume.progress * 100)) : 0

  return (
    <div className={styles.page}>
      {back}
      <header className={styles.hero}>
        <NovelCover novel={novel} size="lg" className={styles.cover} source="public" alt={t('cover.alt', { title: novel.title })} />
        <div className={styles.info}>
          <h1 className={styles.title}>{novel.title}</h1>
          <p className={styles.author}>
            <Link to={`/authors/${encodeURIComponent(novel.authorId)}`}>{t('explore.card.author', { name: novel.authorName || t('common.unnamedMember') })}</Link>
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
            {novel.rating.count > 0 && (
              <li aria-label={t('explore.card.ratingLabel', { average: formatAverage(novel.rating.average, locale), count: formatNumber(novel.rating.count, locale) })}>
                <Icon icon={Star} size={14} className={styles.ratingStar} />
                <span aria-hidden="true">{t('explore.card.rating', { average: formatAverage(novel.rating.average, locale), count: formatNumber(novel.rating.count, locale) })}</span>
              </li>
            )}
            <li><Icon icon={Clock} size={14} />{t('explore.card.updated', { date: formatDate(updated, locale) })}</li>
          </ul>
          <div className={styles.actions}>
            {resume && (
              <Link
                to={resumePath(novel.id, resume.chapterId, resume.progress)}
                className={buttonClassName()}
                aria-describedby="read-resume-at"
              >
                <Icon icon={BookOpenText} />
                {t('reader.continue')}
              </Link>
            )}
            {first && (
              <Link to={chapterPath(first.id)} className={buttonClassName({ variant: resume ? 'secondary' : 'primary' })}>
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
          {resume && (
            <p id="read-resume-at" className={styles.resumeAt}>
              {resumePercent > 0
                ? t('reader.resumeAt', { title: resumeLabel, percent: formatNumber(resumePercent, locale) })
                : t('reader.resumeNext', { title: resumeLabel })}
            </p>
          )}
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

      <RatingPanel
        key={novel.id}
        novelId={novel.id}
        rating={novel.rating}
        isAuthor={user?.id === novel.authorId}
        onChange={(rating) => setResult({
          novelId,
          status: 'ready',
          novel: { ...novel, rating, ratingAverage: rating.average, ratingCount: rating.count },
        })}
      />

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
              {volume.chapters.map((chapter, index) => {
                // read chapters fade; the one 繼續閱讀 opens is marked
                const current = resume?.chapterId === chapter.id
                const state = current ? styles.current : chapter.read ? styles.read : ''
                return (
                  <li key={chapter.id}>
                    <Link to={chapterPath(chapter.id)} className={`${styles.chapter} ${state}`}>
                      <span className={styles.chapterTitle}>{chapterLabel(chapter.title, index, t)}</span>
                      {current && (
                        <span className={styles.chapterState}>
                          <Icon icon={Bookmark} size={14} />
                          {t('reader.chapterCurrent')}
                        </span>
                      )}
                      {!current && chapter.read && (
                        <span className={styles.chapterState}>
                          <Icon icon={Check} size={14} />
                          {t('reader.chapterRead')}
                        </span>
                      )}
                      <span className={styles.chapterMeta}>{formatDate(chapter.publishedAt, locale)}</span>
                    </Link>
                  </li>
                )
              })}
            </ol>
          </div>
        ))}
      </Card>

      {/* the novel's own comments; each chapter has its own on its page */}
      <CommentSection novelId={novelId} />
    </div>
  )
}
