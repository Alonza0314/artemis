import { useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { Save, Trash2 } from 'lucide-react'
import { ErrorCode, type Genre, type Novel, type NovelStatus } from '../../api'
import AiReviewChip from '../../components/aiBadge/AiReviewChip'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import PageHeader from '../../components/pageHeader/PageHeader'
import TagInput from '../../components/tagInput/TagInput'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import { allGenres, genreKey } from '../../author/genres'
import {
  allStatuses,
  charCount,
  draftOf,
  hasErrors,
  isNovelField,
  novelLimits,
  sameInput,
  statusKey,
  toInput,
  validateNovel,
  type FieldError,
  type NovelDraft,
  type NovelErrors,
  type NovelField,
} from '../../novel/novelInfo'
import { useNovel } from '../../novel/useNovel'
import type { WorksLocationState } from '../works/WorksPage'
import form from '../../components/form/form.module.css'
import novelForm from '../../novel/novel-form.module.css'
import CoverCard from './CoverCard'
import styles from './novel-info-page.module.css'

const ids: Record<NovelField, string> = {
  title: 'novel-title',
  synopsis: 'novel-synopsis',
  genres: 'novel-genres',
  tags: 'novel-tags',
  status: 'novel-status',
}

const fieldOrder: NovelField[] = ['title', 'synopsis', 'genres', 'tags', 'status']

function focusField(field: NovelField) {
  const element = document.getElementById(ids[field])
  if (field === 'genres') element?.querySelector('button')?.focus()
  else element?.focus()
}

// 資訊 tab: the novel's title, synopsis, genres, tags and status, and the
// danger zone to delete it
export default function NovelInfoPage() {
  const { t, locale } = useI18n()
  const navigate = useNavigate()
  const { novel, setNovel } = useNovel()
  const { errors: toastErrors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [draft, setDraft] = useState<NovelDraft>(() => draftOf(novel))
  const [touched, setTouched] = useState<ReadonlySet<NovelField>>(new Set())
  const [submitted, setSubmitted] = useState(false)
  const [serverErrors, setServerErrors] = useState<NovelErrors>({})
  const [saving, setSaving] = useState(false)

  const [deleting, setDeleting] = useState(false)
  const [confirmTitle, setConfirmTitle] = useState('')
  const [deleteBusy, setDeleteBusy] = useState(false)

  const clientErrors = useMemo(() => validateNovel(draft), [draft])
  const savedInput = useMemo(() => toInput(draftOf(novel)), [novel])
  const dirty = !sameInput(toInput(draft), savedInput)

  // The novel the form was filled from. When the shared novel changes
  // underneath (the AI changed the info, the workspace reloaded it), a
  // clean form follows it; a form with edits keeps them and shows a banner.
  const [base, setBase] = useState<Novel>(novel)
  const [aiChanged, setAiChanged] = useState(false)
  if (novel !== base) {
    const sameInfo = sameInput(toInput(draftOf(novel)), toInput(draftOf(base)))
    const draftIsNew = sameInput(toInput(draft), savedInput)
    const draftIsBase = sameInput(toInput(draft), toInput(draftOf(base)))
    setBase(novel)
    if (!sameInfo && !draftIsNew) {
      if (draftIsBase) setDraft(draftOf(novel))
      else setAiChanged(true)
    }
  }

  function takeLatest() {
    setDraft(draftOf(novel))
    setTouched(new Set())
    setSubmitted(false)
    setServerErrors({})
    setAiChanged(false)
  }

  function touch(field: NovelField) {
    setTouched((prev) => (prev.has(field) ? prev : new Set(prev).add(field)))
  }

  function update<K extends NovelField>(field: K, value: NovelDraft[K]) {
    setDraft((prev) => ({ ...prev, [field]: value }))
    setServerErrors((prev) => {
      if (!prev[field]) return prev
      const next = { ...prev }
      delete next[field]
      return next
    })
  }

  function shownError(field: NovelField): FieldError | undefined {
    if (serverErrors[field]) return serverErrors[field]
    if (touched.has(field) || submitted) return clientErrors[field]
    return undefined
  }

  function toggleGenre(genre: Genre) {
    const selected = draft.genres.includes(genre)
    if (!selected && draft.genres.length >= novelLimits.genres) return
    update('genres', selected ? draft.genres.filter((g) => g !== genre) : [...draft.genres, genre])
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!dirty || saving) return
    setSubmitted(true)
    if (hasErrors(clientErrors)) {
      const first = fieldOrder.find((field) => clientErrors[field])
      if (first) focusField(first)
      return
    }

    setSaving(true)
    try {
      const response = await api.updateMyNovel(novel.id, toInput(draft))
      setNovel(response.data)
      setDraft(draftOf(response.data))
      setTouched(new Set())
      setSubmitted(false)
      setServerErrors({})
      setAiChanged(false)
      addSuccess(t('novelInfo.saved'))
    } catch (error: unknown) {
      const field = errorField(error)
      if (errorCode(error) === ErrorCode.InvalidNovel && isNovelField(field)) {
        setServerErrors({ [field]: clientErrors[field] ?? { key: 'novel.errors.invalidField' } })
        focusField(field)
      } else {
        addError(t(errorKey(error)))
      }
    } finally {
      setSaving(false)
    }
  }

  function openDelete() {
    setConfirmTitle('')
    setDeleting(true)
  }

  function closeDelete() {
    if (!deleteBusy) setDeleting(false)
  }

  const confirmMatches = confirmTitle.trim() === novel.title

  async function handleDelete() {
    if (!confirmMatches || deleteBusy) return
    setDeleteBusy(true)
    try {
      await api.deleteMyNovel(novel.id)
      const state: WorksLocationState = { deletedTitle: novel.title }
      navigate('/works', { state })
    } catch (error: unknown) {
      setDeleteBusy(false)
      // already gone: nothing left to delete, so leave anyway
      if (errorCode(error) === ErrorCode.NovelNotFound) {
        navigate('/works')
        return
      }
      addError(t(errorKey(error)))
    }
  }

  function errorText(error: FieldError | undefined, id: string): ReactNode {
    if (!error) return null
    return <p id={id} className={form.fieldError}>{t(error.key, error.params)}</p>
  }

  function counter(count: number, max: number, id?: string): ReactNode {
    return (
      <span id={id} className={`${novelForm.counter} ${count > max ? novelForm.counterOver : ''}`}>
        {t('novel.counter', { count, max })}
      </span>
    )
  }

  function describedBy(...parts: (string | false | undefined)[]): string | undefined {
    return parts.filter(Boolean).join(' ') || undefined
  }

  const titleError = shownError('title')
  const synopsisError = shownError('synopsis')
  const genresError = shownError('genres')
  const tagsError = shownError('tags')
  const statusError = shownError('status')
  const genresFull = draft.genres.length >= novelLimits.genres

  return (
    <div className={styles.page}>
      <NotificationContainer errors={toastErrors} successes={successes} onClose={removeNotification} />

      <PageHeader
        breadcrumb={novel.title}
        title={t('novelInfo.formTitle')}
        actions={novel.aiPending ? (
          <AiReviewChip
            target="novel"
            onSeen={() => setNovel((prev) => ({ ...prev, aiPending: false }))}
            onError={addError}
          />
        ) : undefined}
      />

      <div className={styles.columns}>
        <form className={novelForm.card} onSubmit={handleSubmit} noValidate aria-label={t('novelInfo.formTitle')}>

          {aiChanged && dirty && (
            <div className={styles.aiChanged} role="alert">
              <p className={styles.aiChangedText}>
                <strong>{t('ai.changed.infoTitle')}</strong>
                <span>{t('ai.changed.infoBody')}</span>
              </p>
              <Button variant="secondary" onClick={takeLatest}>{t('ai.changed.reload')}</Button>
            </div>
          )}

          {/* title */}
          <div className={form.field}>
            <div className={novelForm.labelRow}>
              <label className={form.label} htmlFor={ids.title}>
                {t('novelInfo.title.label')}
                <span className={novelForm.required}>{t('novel.required')}</span>
              </label>
              {counter(charCount(draft.title), novelLimits.title, 'novel-title-count')}
            </div>
            <input
              id={ids.title}
              className={form.input}
              value={draft.title}
              onChange={(event) => update('title', event.target.value)}
              onBlur={() => touch('title')}
              placeholder={t('novelInfo.title.placeholder')}
              autoComplete="off"
              required
              aria-invalid={!!titleError}
              aria-describedby={describedBy('novel-title-count', titleError && 'novel-title-error')}
            />
            {errorText(titleError, 'novel-title-error')}
          </div>

          {/* synopsis */}
          <div className={form.field}>
            <div className={novelForm.labelRow}>
              <label className={form.label} htmlFor={ids.synopsis}>{t('novelInfo.synopsis.label')}</label>
              {counter(charCount(draft.synopsis), novelLimits.synopsis, 'novel-synopsis-count')}
            </div>
            <textarea
              id={ids.synopsis}
              className={`${form.input} ${novelForm.textarea}`}
              value={draft.synopsis}
              onChange={(event) => update('synopsis', event.target.value)}
              onBlur={() => touch('synopsis')}
              placeholder={t('novelInfo.synopsis.placeholder')}
              rows={7}
              aria-invalid={!!synopsisError}
              aria-describedby={describedBy('novel-synopsis-count', synopsisError && 'novel-synopsis-error')}
            />
            {errorText(synopsisError, 'novel-synopsis-error')}
          </div>

          {/* genres */}
          <div className={form.field}>
            <div className={novelForm.labelRow}>
              <span id="novel-genres-label" className={form.label}>{t('novelInfo.genres.label')}</span>
              {counter(draft.genres.length, novelLimits.genres)}
            </div>
            <div
              id={ids.genres}
              className={novelForm.chips}
              role="group"
              aria-labelledby="novel-genres-label"
              aria-describedby={describedBy('novel-genres-hint', genresError && 'novel-genres-error')}
            >
              {allGenres.map((genre) => {
                const selected = draft.genres.includes(genre)
                return (
                  <button
                    key={genre}
                    type="button"
                    className={`${novelForm.chip} ${selected ? novelForm.chipSelected : ''}`}
                    aria-pressed={selected}
                    disabled={!selected && genresFull}
                    onClick={() => toggleGenre(genre)}
                  >
                    {t(genreKey(genre))}
                  </button>
                )
              })}
            </div>
            <p id="novel-genres-hint" className={form.hint} aria-live="polite">
              {genresFull
                ? t('novelInfo.genres.limitReached', { max: novelLimits.genres })
                : t('novelInfo.genres.hint', { max: novelLimits.genres })}
            </p>
            {errorText(genresError, 'novel-genres-error')}
          </div>

          {/* tags */}
          <div className={form.field}>
            <div className={novelForm.labelRow}>
              <label className={form.label} htmlFor={ids.tags}>{t('novelInfo.tags.label')}</label>
              {counter(draft.tags.length, novelLimits.tags)}
            </div>
            <TagInput
              id={ids.tags}
              values={draft.tags}
              onChange={(tags) => update('tags', tags)}
              onBlur={() => touch('tags')}
              max={novelLimits.tags}
              maxLength={novelLimits.tag}
              ignoreCase
              placeholder={t('novelInfo.tags.placeholder')}
              invalid={!!tagsError}
              describedBy={describedBy('novel-tags-hint', tagsError && 'novel-tags-error')}
            />
            <p id="novel-tags-hint" className={form.hint}>
              {t('novelInfo.tags.hint', { max: novelLimits.tags, length: novelLimits.tag })}
            </p>
            {errorText(tagsError, 'novel-tags-error')}
          </div>

          {/* status */}
          <div className={form.field}>
            <label className={form.label} htmlFor={ids.status}>{t('novelInfo.status.label')}</label>
            <select
              id={ids.status}
              className={`${form.select} ${styles.select}`}
              value={draft.status}
              onChange={(event) => update('status', event.target.value as NovelStatus)}
              aria-invalid={!!statusError}
              aria-describedby={describedBy(statusError && 'novel-status-error')}
            >
              {allStatuses.map((status) => (
                <option key={status} value={status}>{t(statusKey(status))}</option>
              ))}
            </select>
            {errorText(statusError, 'novel-status-error')}
          </div>

          <div className={novelForm.actions}>
            <Button type="submit" icon={Save} disabled={!dirty || saving}>
              {saving ? t('common.saving') : t('common.save')}
            </Button>
            <p className={novelForm.saveStatus} aria-live="polite">
              {dirty ? t('novel.unsaved') : t('novel.lastSaved', { date: formatDate(novel.updatedAt, locale) })}
            </p>
          </div>
        </form>

        <div className={styles.side}>
          <CoverCard onSuccess={addSuccess} />

          <section className={styles.danger} aria-labelledby="novel-danger-title">
            <div className={styles.dangerText}>
              <h3 id="novel-danger-title" className={styles.dangerTitle}>{t('novelInfo.danger.title')}</h3>
              <p className={styles.dangerBody}>{t('novelInfo.danger.body')}</p>
            </div>
            <Button variant="danger" size="sm" icon={Trash2} onClick={openDelete}>{t('novelInfo.danger.action')}</Button>
          </section>
        </div>
      </div>

      <Modal
        isOpen={deleting}
        onClose={closeDelete}
        title={t('novelInfo.deleteDialog.title')}
        actions={(
          <Button variant="danger" onClick={() => void handleDelete()} disabled={!confirmMatches || deleteBusy}>
            {deleteBusy ? t('novelInfo.deleteDialog.deleting') : t('novelInfo.deleteDialog.submit')}
          </Button>
        )}
      >
        <form
          className={styles.deleteForm}
          onSubmit={(event) => {
            event.preventDefault()
            void handleDelete()
          }}
          noValidate
        >
          <p className={styles.deleteWarning}>{t('novelInfo.deleteDialog.body', { title: novel.title })}</p>
          <div className={form.field}>
            <label className={form.label} htmlFor="novel-delete-confirm">
              {t('novelInfo.deleteDialog.label', { title: novel.title })}
            </label>
            <input
              id="novel-delete-confirm"
              className={form.input}
              value={confirmTitle}
              onChange={(event) => setConfirmTitle(event.target.value)}
              autoComplete="off"
              autoFocus
            />
          </div>
        </form>
      </Modal>
    </div>
  )
}
