import { useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ErrorCode, type PublicChapter } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import ChapterText from '../../components/chapterText/ChapterText'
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
  const back = <Link to={tocPath} className={styles.back}>{t('reader.backToToc')}</Link>

  if (!current) {
    return <div className={styles.page}>{back}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (current.status === 'notFound') {
    return (
      <div className={styles.page}>
        {back}
        <section className={styles.empty}>
          <h2 className={styles.emptyTitle}>{t('reader.chapterNotFound.title')}</h2>
          <p className={styles.emptyBody}>{t('reader.chapterNotFound.body')}</p>
        </section>
      </div>
    )
  }
  if (current.status === 'failed') {
    return <div className={styles.page}>{back}<p className={styles.error} role="alert">{t(current.error)}</p></div>
  }

  const { chapter } = current
  const title = chapter.title.trim() || t('manuscript.untitled')
  const nav = (where: 'top' | 'bottom') => (
    <nav className={styles.nav} aria-label={t(where === 'top' ? 'reader.navTop' : 'reader.navBottom')}>
      {chapter.prevChapterId ? (
        <Link to={chapterPath(chapter.prevChapterId)} className={styles.navLink} rel="prev">{t('reader.prev')}</Link>
      ) : <span className={`${styles.navLink} ${styles.navDisabled}`} aria-disabled="true">{t('reader.prev')}</span>}
      <Link to={tocPath} className={styles.navLink}>{t('reader.toc')}</Link>
      {chapter.nextChapterId ? (
        <Link to={chapterPath(chapter.nextChapterId)} className={styles.navLink} rel="next">{t('reader.next')}</Link>
      ) : <span className={`${styles.navLink} ${styles.navDisabled}`} aria-disabled="true">{t('reader.next')}</span>}
    </nav>
  )

  return (
    <div className={styles.page}>
      {back}
      {nav('top')}
      <article className={styles.sheet} aria-labelledby="read-chapter-title">
        <header className={styles.header}>
          {chapter.volumeTitle && <p className={styles.volume}>{chapter.volumeTitle}</p>}
          <h2 id="read-chapter-title" className={styles.title}>{title}</h2>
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
      {nav('bottom')}
    </div>
  )
}
