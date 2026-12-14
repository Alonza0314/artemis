import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ChevronLeft, ChevronRight, FileX, List } from 'lucide-react'
import { ErrorCode, type PublicChapter } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { buttonClassName } from '../../components/button/buttonClass'
import ChapterText from '../../components/chapterText/ChapterText'
import EmptyState from '../../components/emptyState/EmptyState'
import ShelfButton, { type ShelfState } from '../../components/shelfButton/ShelfButton'
import Icon from '../../components/icon/Icon'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './read-chapter-page.module.css'

// how long a chapter must be open before it counts as read
const readDelayMs = 3000

type Result =
  | { key: string, status: 'ready', chapter: PublicChapter }
  | { key: string, status: 'notFound' }
  | { key: string, status: 'failed', error: TranslationKey }

// reader area: one published chapter (/read/:novelId/:chapterId) at reading
// width, with previous / next and the way back to the contents
export default function ReadChapterPage() {
  const { t, locale } = useI18n()
  const { novelId = '', chapterId = '' } = useParams()
  const [result, setResult] = useState<Result | null>(null)
  const key = `${novelId}/${chapterId}`

  useEffect(() => {
    let cancelled = false
    api.getPublicChapter(novelId, chapterId)
      .then((response) => {
        if (cancelled) return
        setResult({ key, status: 'ready', chapter: response.data })
        window.scrollTo({ top: 0 })
      })
      .catch((error: unknown) => {
        if (cancelled) return
        const code = errorCode(error)
        if (code === ErrorCode.ChapterNotFound || code === ErrorCode.NovelNotFound) setResult({ key, status: 'notFound' })
        else setResult({ key, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [key, novelId, chapterId])

  // whether the novel is on the member's shelf, for the bookmark button
  const [shelf, setShelf] = useState<{ novelId: string, state: ShelfState } | null>(null)
  useEffect(() => {
    let cancelled = false
    api.getPublicNovel(novelId)
      .then((response) => {
        if (!cancelled) setShelf({ novelId, state: { inShelf: response.data.inShelf, groupId: response.data.shelfGroupId ?? '' } })
      })
      .catch(() => {
        // the chapter itself reports a missing novel; without this the
        // button is just left out
      })
    return () => {
      cancelled = true
    }
  }, [novelId])

  // count the chapter as read once it has been open for a moment, so
  // skipping through chapters does not count (own novels are ignored by the
  // backend); a failure only means it is not counted
  const readyKey = result?.status === 'ready' ? result.key : null
  useEffect(() => {
    if (readyKey !== key) return
    const timer = window.setTimeout(() => {
      api.recordChapterRead(novelId, chapterId).catch(() => {})
    }, readDelayMs)
    return () => window.clearTimeout(timer)
  }, [readyKey, key, novelId, chapterId])

  const current = result?.key === key ? result : null
  const tocPath = `/read/${encodeURIComponent(novelId)}`
  const chapterPath = (id: string) => `${tocPath}/${encodeURIComponent(id)}`
  const back = (
    <Link to={tocPath} className={styles.back}>
      <Icon icon={ChevronLeft} />
      {t('reader.backToToc')}
    </Link>
  )

  if (!current) {
    return <div className={styles.page}>{back}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (current.status === 'notFound') {
    return (
      <div className={styles.page}>
        {back}
        <EmptyState icon={FileX} title={t('reader.chapterNotFound.title')} description={t('reader.chapterNotFound.body')} />
      </div>
    )
  }
  if (current.status === 'failed') {
    return <div className={styles.page}>{back}<p className={styles.error} role="alert">{t(current.error)}</p></div>
  }

  const { chapter } = current
  const title = chapter.title.trim() || t('manuscript.untitled')
  const secondary = buttonClassName({ variant: 'secondary', size: 'sm' })
  const iconOnly = buttonClassName({ variant: 'secondary', size: 'sm', iconOnly: true })
  const disabled = (className: string, label: string, icon: typeof ChevronLeft) => (
    <span className={`${className} ${styles.disabled}`} aria-disabled="true" title={label}>
      <Icon icon={icon} />
      {className === iconOnly ? <span className={styles.srOnly}>{label}</span> : label}
    </span>
  )

  return (
    <div className={styles.page}>
      {/* a slim bar: back to the contents, previous / next */}
      <nav className={styles.toolbar} aria-label={t('reader.navTop')}>
        {back}
        <div className={styles.toolbarStep}>
          {shelf?.novelId === novelId && (
            <ShelfButton
              key={novelId}
              novelId={novelId}
              variant="icon"
              initial={shelf.state}
              onChange={(state) => setShelf({ novelId, state })}
            />
          )}
          {chapter.prevChapterId ? (
            <Link to={chapterPath(chapter.prevChapterId)} className={iconOnly} rel="prev" title={t('reader.prev')}>
              <Icon icon={ChevronLeft} />
              <span className={styles.srOnly}>{t('reader.prev')}</span>
            </Link>
          ) : disabled(iconOnly, t('reader.prev'), ChevronLeft)}
          {chapter.nextChapterId ? (
            <Link to={chapterPath(chapter.nextChapterId)} className={iconOnly} rel="next" title={t('reader.next')}>
              <Icon icon={ChevronRight} />
              <span className={styles.srOnly}>{t('reader.next')}</span>
            </Link>
          ) : disabled(iconOnly, t('reader.next'), ChevronRight)}
        </div>
      </nav>

      <article className={styles.sheet} aria-labelledby="read-chapter-title">
        <header className={styles.header}>
          {chapter.volumeTitle && <p className={styles.volume}>{chapter.volumeTitle}</p>}
          <h1 id="read-chapter-title" className={styles.title}>{title}</h1>
          <p className={styles.meta}>
            {t('reader.chapterMeta', {
              date: formatDate(chapter.publishedAt, locale),
              count: formatNumber(chapter.wordCount, locale),
            })}
          </p>
        </header>
        <ChapterText content={chapter.content} />
        {!chapter.nextChapterId && <p className={styles.end}>{t('reader.end')}</p>}
      </article>

      <nav className={styles.footer} aria-label={t('reader.navBottom')}>
        {chapter.prevChapterId ? (
          <Link to={chapterPath(chapter.prevChapterId)} className={secondary} rel="prev">
            <Icon icon={ChevronLeft} size={14} />
            {t('reader.prev')}
          </Link>
        ) : disabled(secondary, t('reader.prev'), ChevronLeft)}
        <Link to={tocPath} className={`${buttonClassName({ variant: 'ghost', size: 'sm' })} ${styles.toc}`}>
          <Icon icon={List} size={14} />
          {t('reader.toc')}
        </Link>
        {chapter.nextChapterId ? (
          <Link to={chapterPath(chapter.nextChapterId)} className={`${buttonClassName({ size: 'sm' })} ${styles.next}`} rel="next">
            {t('reader.next')}
            <Icon icon={ChevronRight} size={14} />
          </Link>
        ) : (
          <span className={`${secondary} ${styles.disabled} ${styles.next}`} aria-disabled="true">
            {t('reader.next')}
            <Icon icon={ChevronRight} size={14} />
          </span>
        )}
      </nav>
    </div>
  )
}
