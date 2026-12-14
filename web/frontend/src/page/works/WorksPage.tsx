import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useLocation, useNavigate } from 'react-router-dom'
import { ArrowRight, BookOpenText, Clock, FileText, IdCard, Plus, Send, Type, Users } from 'lucide-react'
import { ErrorCode, type Novel } from '../../api'
import Badge from '../../components/badge/Badge'
import NovelCover from '../../components/cover/NovelCover'
import Button from '../../components/button/button'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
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
  // open the "new novel" dialog right away (the home page's New novel button)
  create?: boolean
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

  const [creating, setCreating] = useState(() => (location.state as WorksLocationState | null)?.create === true)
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
    const state = location.state as WorksLocationState | null
    if (state?.deletedTitle) addSuccess(t('works.deleted', { title: state.deletedTitle }))
    if (state?.deletedTitle || state?.create) navigate(location.pathname, { replace: true, state: null })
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

      <PageHeader
        title={t('works.title')}
        description={t('works.subtitle')}
        actions={hasNovels ? <Button icon={Plus} onClick={openCreate}>{t('works.create')}</Button> : undefined}
      />

      {needsProfile && (
        <Link to="/author/profile" className={styles.hint}>
          <span className={styles.hintIcon}><Icon icon={IdCard} /></span>
          <span className={styles.hintText}>
            <span className={styles.hintTitle}>{t('works.profileHint.title')}</span>
            <span className={styles.hintBody}>{t('works.profileHint.body')}</span>
          </span>
          <span className={styles.hintAction}>
            {t('works.profileHint.action')}
            <Icon icon={ArrowRight} size={14} />
          </span>
        </Link>
      )}

      {load.status === 'loading' && <p className={styles.message} role="status">{t('common.loading')}</p>}

      {load.status === 'failed' && <p className={styles.error} role="alert">{t(load.error)}</p>}

      {load.status === 'ready' && load.novels.length === 0 && (
        <EmptyState
          icon={BookOpenText}
          title={t('works.empty.title')}
          description={t('works.empty.body')}
          action={<Button icon={Plus} onClick={openCreate}>{t('works.empty.action')}</Button>}
        />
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
                  <ul className={styles.meta}>
                    <li><Icon icon={FileText} size={14} />{t('works.card.chapters', { count: formatNumber(novel.chapterCount, locale) })}</li>
                    <li><Icon icon={Type} size={14} />{t('works.card.words', { count: formatNumber(novel.wordCount, locale) })}</li>
                    <li><Icon icon={Users} size={14} />{t('works.card.characters', { count: novel.characterCount })}</li>
                    {novel.publishedChapterCount > 0 && (
                      <li><Icon icon={Send} size={14} />{t('works.card.published', { count: formatNumber(novel.publishedChapterCount, locale) })}</li>
                    )}
                    <li className={styles.updated}><Icon icon={Clock} size={14} />{t('works.card.updated', { date: formatDate(novel.updatedAt, locale) })}</li>
                  </ul>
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
