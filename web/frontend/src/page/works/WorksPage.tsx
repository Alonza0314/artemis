import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { ErrorCode, type Novel } from '../../api'
import Badge from '../../components/badge/Badge'
import NovelCover from '../../components/cover/NovelCover'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import PageHeader from '../../components/pageHeader/PageHeader'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import { formatDate, formatNumber } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import { genreKey } from '../../author/genres'
import { charCount, novelLimits, statusKey, statusTone, validateTitle, type FieldError } from '../../novel/novelInfo'
import form from '../../components/form/form.module.css'
import styles from './works-page.module.css'

// what another page can hand over in the router state when it sends the
// author back here (e.g. after deleting a novel)
export interface WorksLocationState {
  deletedTitle?: string
}

type LoadState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', novels: Novel[] }

// author area: the member's own novels
export default function WorksPage() {
  const { t, locale } = useI18n()
  const navigate = useNavigate()
  const location = useLocation()
  const { errors: toastErrors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ status: 'loading' })
  // true only once the server said there's no profile yet; any other
  // failure just leaves the hint out
  const [needsProfile, setNeedsProfile] = useState(false)

  const [creating, setCreating] = useState(false)
  const [title, setTitle] = useState('')
  const [titleTouched, setTitleTouched] = useState(false)
  const [serverTitleError, setServerTitleError] = useState<FieldError | null>(null)
  const [submitting, setSubmitting] = useState(false)

  useEffect(() => {
    let cancelled = false
    api.listMyNovels()
      .then((response) => {
        if (!cancelled) setLoad({ status: 'ready', novels: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoad({ status: 'failed', error: errorKey(error) })
      })
    api.getMyAuthorProfile().catch((error: unknown) => {
      if (!cancelled && errorCode(error) === ErrorCode.AuthorProfileNotFound) setNeedsProfile(true)
    })
    return () => {
      cancelled = true
    }
  }, [])

  // a toast handed over by the page that sent us here; shown once, then
  // dropped from the history entry so a reload doesn't repeat it
  const handledState = useRef(false)
  useEffect(() => {
    if (handledState.current) return
    handledState.current = true
    const deletedTitle = (location.state as WorksLocationState | null)?.deletedTitle
    if (deletedTitle) {
      addSuccess(t('works.deleted', { title: deletedTitle }))
      navigate(location.pathname, { replace: true, state: null })
    }
  }, [location, navigate, addSuccess, t])

  function openCreate() {
    setTitle('')
    setTitleTouched(false)
    setServerTitleError(null)
    setCreating(true)
  }

  function closeCreate() {
    if (submitting) return
    setCreating(false)
  }

  const clientTitleError = validateTitle(title)
  const titleError = serverTitleError ?? (titleTouched ? clientTitleError : undefined)

  async function handleCreate(event?: FormEvent) {
    event?.preventDefault()
    if (submitting) return
    setTitleTouched(true)
    if (clientTitleError) {
      document.getElementById('new-novel-title')?.focus()
      return
    }
    setSubmitting(true)
    try {
      const response = await api.createNovel({ title: title.trim() })
      setCreating(false)
      navigate(`/works/${encodeURIComponent(response.data.id)}/info`)
    } catch (error: unknown) {
      if (errorCode(error) === ErrorCode.InvalidNovel && errorField(error) === 'title') {
        setServerTitleError(clientTitleError ?? { key: 'novel.errors.invalidField' })
      } else {
        addError(t(errorKey(error)))
      }
    } finally {
      setSubmitting(false)
    }
  }

  const count = charCount(title)
  const hasNovels = load.status === 'ready' && load.novels.length > 0

  return (
    <div className={styles.page}>
      <NotificationContainer errors={toastErrors} successes={successes} onClose={removeNotification} />

      <div className={styles.headerRow}>
        <PageHeader kicker={t('sidebar.groups.author')} title={t('works.title')} subtitle={t('works.subtitle')} />
        {hasNovels && <Button onClick={openCreate}>{t('works.create')}</Button>}
      </div>

      {needsProfile && (
        <Link to="/author/profile" className={styles.hint}>
          <span className={styles.hintTitle}>{t('works.profileHint.title')}</span>
          <span className={styles.hintBody}>{t('works.profileHint.body')}</span>
          <span className={styles.hintAction}>{t('works.profileHint.action')}</span>
        </Link>
      )}

      {load.status === 'loading' && <p className={styles.message} role="status">{t('common.loading')}</p>}

      {load.status === 'failed' && <p className={styles.error} role="alert">{t(load.error)}</p>}

      {load.status === 'ready' && load.novels.length === 0 && (
        <section className={styles.empty} aria-labelledby="works-empty-title">
          <h3 id="works-empty-title" className={styles.emptyTitle}>{t('works.empty.title')}</h3>
          <p className={styles.emptyBody}>{t('works.empty.body')}</p>
          <Button onClick={openCreate}>{t('works.empty.action')}</Button>
        </section>
      )}

      {hasNovels && (
        <ul className={styles.grid}>
          {load.novels.map((novel) => (
            <li key={novel.id} className={styles.item}>
              <Link to={`/works/${encodeURIComponent(novel.id)}/info`} className={styles.card}>
                <NovelCover novel={novel} size="sm" className={styles.cover} />
                <div className={styles.cardBody}>
                  <div className={styles.cardTop}>
                    <h3 className={styles.cardTitle}>{novel.title}</h3>
                    <span className={styles.badges}>
                      {novel.listedAt && <Badge tone="strong">{t('works.card.listed')}</Badge>}
                      <Badge tone={statusTone(novel.status)}>{t(statusKey(novel.status))}</Badge>
                    </span>
                  </div>
                  {novel.genres.length > 0 && (
                    <ul className={styles.genres} aria-label={t('works.card.genres')}>
                      {novel.genres.map((genre) => (
                        <li key={genre} className={styles.genre}>{t(genreKey(genre))}</li>
                      ))}
                    </ul>
                  )}
                  <p className={novel.synopsis ? styles.synopsis : `${styles.synopsis} ${styles.synopsisEmpty}`}>
                    {novel.synopsis || t('works.card.noSynopsis')}
                  </p>
                  <div className={styles.meta}>
                    <span className={styles.counts}>
                      <span>{t('works.card.chapters', { count: formatNumber(novel.chapterCount, locale) })}</span>
                      <span>{t('works.card.words', { count: formatNumber(novel.wordCount, locale) })}</span>
                      <span>{t('works.card.characters', { count: novel.characterCount })}</span>
                      {novel.publishedChapterCount > 0 && (
                        <span>{t('works.card.published', { count: formatNumber(novel.publishedChapterCount, locale) })}</span>
                      )}
                    </span>
                    <span>{t('works.card.updated', { date: formatDate(novel.updatedAt, locale) })}</span>
                  </div>
                </div>
              </Link>
            </li>
          ))}
        </ul>
      )}

      <Modal
        isOpen={creating}
        onClose={closeCreate}
        title={t('works.createDialog.title')}
        onSubmit={() => void handleCreate()}
        submitLabel={submitting ? t('works.createDialog.creating') : t('works.createDialog.submit')}
        submitDisabled={submitting}
      >
        <form className={form.field} onSubmit={handleCreate} noValidate>
          <div className={styles.labelRow}>
            <label className={form.label} htmlFor="new-novel-title">{t('works.createDialog.label')}</label>
            <span
              id="new-novel-title-count"
              className={`${styles.counter} ${count > novelLimits.title ? styles.counterOver : ''}`}
            >
              {t('novel.counter', { count, max: novelLimits.title })}
            </span>
          </div>
          <input
            id="new-novel-title"
            className={form.input}
            value={title}
            onChange={(event) => {
              setTitle(event.target.value)
              setServerTitleError(null)
            }}
            onBlur={() => setTitleTouched(true)}
            placeholder={t('works.createDialog.placeholder')}
            autoComplete="off"
            autoFocus
            required
            aria-invalid={!!titleError}
            aria-describedby={['new-novel-title-hint', 'new-novel-title-count', titleError && 'new-novel-title-error'].filter(Boolean).join(' ')}
          />
          <p id="new-novel-title-hint" className={form.hint}>{t('works.createDialog.hint')}</p>
          {titleError && (
            <p id="new-novel-title-error" className={form.fieldError}>{t(titleError.key, titleError.params)}</p>
          )}
        </form>
      </Modal>
    </div>
  )
}
