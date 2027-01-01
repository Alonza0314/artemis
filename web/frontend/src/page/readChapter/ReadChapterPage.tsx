import { useEffect, useId, useLayoutEffect, useRef, useState, type CSSProperties } from 'react'
import { Link, useParams, useSearchParams } from 'react-router-dom'
import { AArrowDown, AArrowUp, ALargeSmall, ChevronLeft, ChevronRight, FileX, List } from 'lucide-react'
import { ErrorCode, type PublicChapter } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { buttonClassName } from '../../components/button/buttonClass'
import CommentSection from '../../components/comments/CommentSection'
import ChapterText from '../../components/chapterText/ChapterText'
import EmptyState from '../../components/emptyState/EmptyState'
import ShelfButton, { type ShelfState } from '../../components/shelfButton/ShelfButton'
import Icon from '../../components/icon/Icon'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { defaultReadingFontSize, useReadingFontSize } from '../../reader/fontSize'
import { readingThemes, useReadingTheme } from '../../reader/theme'
import { parseProgress, progressOf, progressParam, saveReadingPosition, scrollToAnchor, scrollToProgress, textAnchor, type TextAnchor } from '../../reader/position'
import styles from './read-chapter-page.module.css'

// how long a chapter must be open before it counts as read
const readDelayMs = 3000
// how long scrolling must pause before the position is saved
const positionDelayMs = 2000

type Result =
  // resume: how far down to open it (繼續閱讀's ?p), null = the top
  | { key: string, status: 'ready', chapter: PublicChapter, resume: number | null }
  | { key: string, status: 'notFound' }
  | { key: string, status: 'failed', error: TranslationKey }

// reader area: one published chapter (/read/:novelId/:chapterId) at reading
// width, with previous / next and the way back to the contents
export default function ReadChapterPage() {
  const { t, locale } = useI18n()
  const { novelId = '', chapterId = '' } = useParams()
  const [, setSearchParams] = useSearchParams()
  const [result, setResult] = useState<Result | null>(null)
  const key = `${novelId}/${chapterId}`
  // the chapter text, to measure how far down it the reader is
  const textRef = useRef<HTMLDivElement>(null)
  const fontSize = useReadingFontSize()
  const { theme, choose: chooseTheme } = useReadingTheme()
  // 閱讀設定: font size and background, opened from the top bar
  const [settingsOpen, setSettingsOpen] = useState(false)
  const settingsId = useId()
  // where the reader was when they changed the font size: kept in view once
  // the text is set in the new size
  const keepRef = useRef<TextAnchor | null>(null)
  const changeFontSize = (direction: -1 | 1) => {
    keepRef.current = textRef.current ? textAnchor(textRef.current) : null
    fontSize.step(direction)
  }
  useLayoutEffect(() => {
    const keep = keepRef.current
    keepRef.current = null
    if (keep !== null && textRef.current) scrollToAnchor(textRef.current, keep)
  }, [fontSize.size])

  useEffect(() => {
    let cancelled = false
    api.getPublicChapter(novelId, chapterId)
      .then((response) => {
        if (cancelled) return
        // 繼續閱讀 opens a chapter part way down (?p=0.42)
        const resume = parseProgress(new URLSearchParams(window.location.search).get(progressParam))
        setResult({ key, status: 'ready', chapter: response.data, resume })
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

  // open the chapter where 繼續閱讀 left it, once its text is laid out (and
  // again when the reading font arrives, unless the reader moved meanwhile);
  // then drop ?p so a reload or the back button does not jump again
  const resume = result?.status === 'ready' && result.key === key ? result.resume : null
  // the chapter whose ?p was applied, so it is applied once
  const resumedRef = useRef<string | null>(null)
  useLayoutEffect(() => {
    const text = textRef.current
    if (readyKey !== key || resume === null || !text || resumedRef.current === key) return
    resumedRef.current = key
    const target = scrollToProgress(text, resume)
    document.fonts?.ready.then(() => {
      if (textRef.current === text && Math.abs(window.scrollY - target) <= 2) scrollToProgress(text, resume)
    }).catch(() => {})
    setSearchParams((params) => {
      params.delete(progressParam)
      return params
    }, { replace: true })
  }, [readyKey, key, resume, setSearchParams])

  // keep where the reader is: saved once scrolling pauses, when the page is
  // hidden or closed and when leaving the chapter, so 繼續閱讀 returns here
  // (own novels are ignored by the backend; failures only mean it is not
  // saved)
  useEffect(() => {
    if (readyKey !== key || !textRef.current) return
    let latest = progressOf(textRef.current)
    let saved: number | null = null
    let timer: number | undefined
    const measure = () => {
      // the text is gone while the next chapter loads: keep the last value
      if (textRef.current) latest = progressOf(textRef.current)
    }
    const save = () => {
      window.clearTimeout(timer)
      timer = undefined
      measure()
      if (saved !== null && Math.abs(saved - latest) < 0.001) return
      saved = latest
      saveReadingPosition(novelId, chapterId, latest)
    }
    const onScroll = () => {
      measure()
      window.clearTimeout(timer)
      timer = window.setTimeout(save, positionDelayMs)
    }
    const onVisibility = () => {
      if (document.visibilityState === 'hidden') save()
    }
    window.addEventListener('scroll', onScroll, { passive: true })
    window.addEventListener('pagehide', save)
    document.addEventListener('visibilitychange', onVisibility)
    return () => {
      window.removeEventListener('scroll', onScroll)
      window.removeEventListener('pagehide', save)
      document.removeEventListener('visibilitychange', onVisibility)
      save()
    }
  }, [readyKey, key, novelId, chapterId])

  const current = result?.key === key ? result : null
  const tocPath = `/read/${encodeURIComponent(novelId)}`
  const chapterPath = (id: string) => `${tocPath}/${encodeURIComponent(id)}`
  const themeAttr = theme === 'default' ? undefined : theme
  const back = (
    <Link to={tocPath} className={styles.back}>
      <Icon icon={ChevronLeft} />
      {t('reader.backToToc')}
    </Link>
  )

  if (!current) {
    return <div className={styles.page} data-reading-theme={themeAttr}>{back}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (current.status === 'notFound') {
    return (
      <div className={styles.page} data-reading-theme={themeAttr}>
        {back}
        <EmptyState icon={FileX} title={t('reader.chapterNotFound.title')} description={t('reader.chapterNotFound.body')} />
      </div>
    )
  }
  if (current.status === 'failed') {
    return <div className={styles.page} data-reading-theme={themeAttr}>{back}<p className={styles.error} role="alert">{t(current.error)}</p></div>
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
    <div className={styles.page} data-reading-theme={themeAttr}>
      {/* a slim bar: back to the contents, previous / next */}
      <nav className={styles.toolbar} aria-label={t('reader.navTop')}>
        {back}
        <div className={styles.toolbarStep}>
          <button
            type="button"
            className={`${iconOnly} ${styles.settingsToggle}`}
            onClick={() => setSettingsOpen((open) => !open)}
            aria-expanded={settingsOpen}
            aria-controls={settingsId}
            title={t('reader.settings.title')}
          >
            <Icon icon={ALargeSmall} />
            <span className={styles.srOnly}>{t('reader.settings.title')}</span>
          </button>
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

      {settingsOpen && (
        <section
          id={settingsId}
          className={styles.settings}
          aria-label={t('reader.settings.title')}
          onKeyDown={(event) => {
            if (event.key === 'Escape') setSettingsOpen(false)
          }}
        >
          <div className={styles.settingsRow}>
            <span className={styles.settingsLabel}>{t('reader.fontSize.label')}</span>
            <div className={styles.fontSize}>
              <button
                type="button"
                className={iconOnly}
                onClick={() => changeFontSize(-1)}
                disabled={!fontSize.canShrink}
                title={t('reader.fontSize.smaller')}
              >
                <Icon icon={AArrowDown} />
                <span className={styles.srOnly}>{t('reader.fontSize.smaller')}</span>
              </button>
              <span className={styles.fontSizeValue} role="status">
                <span className={styles.srOnly}>{t('reader.fontSize.label')} </span>
                {t('reader.fontSize.current', { percent: formatNumber(Math.round((fontSize.size / defaultReadingFontSize) * 100), locale) })}
              </span>
              <button
                type="button"
                className={iconOnly}
                onClick={() => changeFontSize(1)}
                disabled={!fontSize.canGrow}
                title={t('reader.fontSize.larger')}
              >
                <Icon icon={AArrowUp} />
                <span className={styles.srOnly}>{t('reader.fontSize.larger')}</span>
              </button>
            </div>
          </div>
          <fieldset className={styles.settingsRow}>
            <legend className={styles.settingsLabel}>{t('reader.theme.label')}</legend>
            <div className={styles.swatches}>
              {readingThemes.map((name) => (
                <label key={name} className={styles.swatch}>
                  <input
                    type="radio"
                    name={`${settingsId}-theme`}
                    className={styles.srOnly}
                    checked={theme === name}
                    onChange={() => chooseTheme(name)}
                  />
                  <span className={styles.swatchChip} data-reading-swatch={name} aria-hidden="true">文</span>
                  <span className={styles.swatchName}>{t(`reader.theme.${name}`)}</span>
                </label>
              ))}
            </div>
          </fieldset>
        </section>
      )}

      <article
        className={styles.sheet}
        aria-labelledby="read-chapter-title"
        style={{ '--reading-font-size': `${fontSize.size / 16}rem` } as CSSProperties}
      >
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
        <div ref={textRef}>
          <ChapterText content={chapter.content} />
        </div>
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

      <CommentSection key={chapter.id} novelId={novelId} chapterId={chapter.id} />
    </div>
  )
}
