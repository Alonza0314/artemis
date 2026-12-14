import { useEffect, useMemo, useState, type FormEvent, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Check, ExternalLink, Info, Plus, Trash2 } from 'lucide-react'
import { ErrorCode, type AuthorProfile, type Genre } from '../../api'
import Button from '../../components/button/button'
import { buttonClassName } from '../../components/button/buttonClass'
import Icon from '../../components/icon/Icon'
import PageHeader from '../../components/pageHeader/PageHeader'
import AuthorCard from '../../components/authorCard/AuthorCard'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import { allGenres, genreKey } from '../../author/genres'
import {
  charCount,
  draftOf,
  hasErrors,
  isProfileField,
  limits,
  sameInput,
  toInput,
  validateProfile,
  type FieldError,
  type LinkDraft,
  type ProfileDraft,
  type ProfileErrors,
  type ProfileField,
} from '../../author/profile'
import form from '../../components/form/form.module.css'
import styles from './author-profile-page.module.css'

// a link row of the form, with a stable id for keys, focus and touched state
interface LinkRow extends LinkDraft {
  id: number
}

interface FormDraft extends Omit<ProfileDraft, 'links'> {
  links: LinkRow[]
}

let lastRowId = 0
function newRowId(): number {
  lastRowId += 1
  return lastRowId
}

function formDraftOf(profile: AuthorProfile | null): FormDraft {
  const draft = draftOf(profile)
  return { ...draft, links: draft.links.map((link) => ({ ...link, id: newRowId() })) }
}

const ids = {
  penName: 'author-pen-name',
  bio: 'author-bio',
  genres: 'author-genres',
  announcement: 'author-announcement',
  contactEmail: 'author-contact-email',
  links: 'author-links',
  addLink: 'author-links-add',
  linkLabel: (rowId: number) => `author-link-${rowId}-label`,
  linkUrl: (rowId: number) => `author-link-${rowId}-url`,
}

function focusById(id: string) {
  document.getElementById(id)?.focus()
}

// focusField moves focus to the first control of a field the server or the
// client rejected, so the author lands right where the problem is.
function focusField(field: ProfileField, draft: FormDraft) {
  switch (field) {
    case 'genres':
      document.getElementById(ids.genres)?.querySelector('button')?.focus()
      return
    case 'links': {
      const first = draft.links[0]
      focusById(first ? ids.linkLabel(first.id) : ids.addLink)
      return
    }
    default:
      focusById(ids[field])
  }
}

function focusFirstError(errors: ProfileErrors, draft: FormDraft) {
  for (const field of ['penName', 'bio', 'genres', 'announcement', 'contactEmail'] as const) {
    if (errors[field]) {
      focusField(field, draft)
      return
    }
  }
  const index = errors.linkRows.findIndex((row) => row.label || row.url)
  if (index >= 0) {
    const row = draft.links[index]
    focusById(errors.linkRows[index].label ? ids.linkLabel(row.id) : ids.linkUrl(row.id))
    return
  }
  if (errors.links) focusField('links', draft)
}

type LoadState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready' }

export default function AuthorProfilePage() {
  const { t, locale } = useI18n()
  const { errors: toastErrors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ status: 'loading' })
  // the profile as the server last returned it; null = not set up yet
  const [saved, setSaved] = useState<AuthorProfile | null>(null)
  const [draft, setDraft] = useState<FormDraft>(() => formDraftOf(null))
  // fields the author has left at least once (keys: field names, link input ids)
  const [touched, setTouched] = useState<ReadonlySet<string>>(new Set())
  // after a submit attempt every client error is shown, touched or not
  const [submitted, setSubmitted] = useState(false)
  const [serverErrors, setServerErrors] = useState<Partial<Record<ProfileField, FieldError>>>({})
  const [saving, setSaving] = useState(false)

  useEffect(() => {
    let cancelled = false
    api.getMyAuthorProfile()
      .then((response) => {
        if (cancelled) return
        setSaved(response.data)
        setDraft(formDraftOf(response.data))
        setLoad({ status: 'ready' })
      })
      .catch((error: unknown) => {
        if (cancelled) return
        // not set up yet: the normal empty-form state, not an error
        if (errorCode(error) === ErrorCode.AuthorProfileNotFound) {
          setLoad({ status: 'ready' })
        } else {
          setLoad({ status: 'failed', error: errorKey(error) })
        }
      })
    return () => {
      cancelled = true
    }
  }, [])

  const clientErrors = useMemo(() => validateProfile(draft), [draft])
  const savedInput = useMemo(() => toInput(draftOf(saved)), [saved])
  const dirty = !sameInput(toInput(draft), savedInput)

  function touch(key: string) {
    setTouched((prev) => (prev.has(key) ? prev : new Set(prev).add(key)))
  }

  function clearServerError(field: ProfileField) {
    setServerErrors((prev) => {
      if (!prev[field]) return prev
      const next = { ...prev }
      delete next[field]
      return next
    })
  }

  function update<K extends ProfileField>(field: K, value: FormDraft[K]) {
    setDraft((prev) => ({ ...prev, [field]: value }))
    clearServerError(field)
  }

  // shownError: a server error wins; a client error shows once the field was
  // left or a submit was tried. A server error the client rules don't
  // explain (e.g. links) falls back to a generic "check this field".
  function shownError(field: ProfileField): FieldError | undefined {
    if (serverErrors[field]) return serverErrors[field]
    if (touched.has(field) || submitted) return clientErrors[field]
    return undefined
  }

  function linkError(index: number, part: 'label' | 'url', rowId: number): FieldError | undefined {
    const key = part === 'label' ? ids.linkLabel(rowId) : ids.linkUrl(rowId)
    if (touched.has(key) || submitted) return clientErrors.linkRows[index]?.[part]
    return undefined
  }

  function toggleGenre(genre: Genre) {
    const selected = draft.genres.includes(genre)
    if (!selected && draft.genres.length >= limits.genres) return
    update('genres', selected ? draft.genres.filter((g) => g !== genre) : [...draft.genres, genre])
  }

  function updateLink(rowId: number, part: 'label' | 'url', value: string) {
    update('links', draft.links.map((row) => (row.id === rowId ? { ...row, [part]: value } : row)))
  }

  function addLink() {
    if (draft.links.length >= limits.links) return
    const row: LinkRow = { id: newRowId(), label: '', url: '' }
    update('links', [...draft.links, row])
    // focus the new row once it is rendered
    requestAnimationFrame(() => focusById(ids.linkLabel(row.id)))
  }

  function removeLink(rowId: number) {
    const index = draft.links.findIndex((row) => row.id === rowId)
    const rest = draft.links.filter((row) => row.id !== rowId)
    update('links', rest)
    // keep focus in the list: the next row, else the previous, else "add"
    const next = rest[index] ?? rest[index - 1]
    requestAnimationFrame(() => focusById(next ? ids.linkLabel(next.id) : ids.addLink))
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!dirty || saving) return
    setSubmitted(true)
    if (hasErrors(clientErrors)) {
      focusFirstError(clientErrors, draft)
      return
    }

    setSaving(true)
    try {
      const response = await api.updateMyAuthorProfile(toInput(draft))
      setSaved(response.data)
      setDraft(formDraftOf(response.data))
      setTouched(new Set())
      setSubmitted(false)
      setServerErrors({})
      addSuccess(t('authorProfile.saved'))
    } catch (error: unknown) {
      const code = errorCode(error)
      const field = errorField(error)
      if (code === ErrorCode.PenNameTaken) {
        setServerErrors({ penName: { key: 'errors.codes.PEN_NAME_TAKEN' } })
        focusField('penName', draft)
      } else if (code === ErrorCode.InvalidAuthorProfile && isProfileField(field)) {
        setServerErrors({ [field]: clientErrors[field] ?? { key: 'authorProfile.errors.invalidField' } })
        focusField(field, draft)
      } else {
        addError(t(errorKey(error)))
      }
    } finally {
      setSaving(false)
    }
  }

  function errorText(error: FieldError | undefined, id: string): ReactNode {
    if (!error) return null
    return <p id={id} className={form.fieldError}>{t(error.key, error.params)}</p>
  }

  function counter(value: string, max: number, id: string): ReactNode {
    const count = charCount(value)
    return (
      <span id={id} className={`${styles.counter} ${count > max ? styles.counterOver : ''}`}>
        {t('authorProfile.counter', { count, max })}
      </span>
    )
  }

  // aria-describedby from the ids that are actually rendered
  function describedBy(...parts: (string | false | undefined)[]): string | undefined {
    const value = parts.filter(Boolean).join(' ')
    return value || undefined
  }

  const header = (
    <PageHeader
      title={t('authorProfile.title')}
      description={t('authorProfile.subtitle')}
      actions={saved ? (
        <Link className={buttonClassName({ variant: 'secondary' })} to={`/authors/${encodeURIComponent(saved.userId)}`}>
          <Icon icon={ExternalLink} />
          {t('authorProfile.preview.viewPublic')}
        </Link>
      ) : undefined}
    />
  )

  if (load.status === 'loading') {
    return (
      <div className={styles.page}>
        {header}
        <p className={styles.message} role="status">{t('common.loading')}</p>
      </div>
    )
  }

  if (load.status === 'failed') {
    return (
      <div className={styles.page}>
        {header}
        <p className={styles.error} role="alert">{t(load.error)}</p>
      </div>
    )
  }

  const penNameError = shownError('penName')
  const bioError = shownError('bio')
  const genresError = shownError('genres')
  const announcementError = shownError('announcement')
  const emailError = shownError('contactEmail')
  const linksError = shownError('links')
  const genresFull = draft.genres.length >= limits.genres
  const linksFull = draft.links.length >= limits.links

  return (
    <div className={styles.page}>
      <NotificationContainer errors={toastErrors} successes={successes} onClose={removeNotification} />

      {header}

      {!saved && (
        <section className={styles.banner} aria-labelledby="author-setup-title">
          <Icon icon={Info} className={styles.bannerIcon} />
          <div className={styles.bannerText}>
            <h2 id="author-setup-title" className={styles.bannerTitle}>{t('authorProfile.setup.title')}</h2>
            <p className={styles.bannerBody}>{t('authorProfile.setup.body')}</p>
          </div>
        </section>
      )}

      <div className={styles.layout}>
        <form className={styles.formCard} onSubmit={handleSubmit} noValidate aria-labelledby="author-form-title">
          <div className={styles.cardHeader}>
            <h2 id="author-form-title" className={styles.cardTitle}>{t('authorProfile.formTitle')}</h2>
          </div>
          <div className={styles.cardBody}>
            {/* pen name */}
            <div className={form.field}>
              <div className={styles.labelRow}>
                <label className={form.label} htmlFor={ids.penName}>
                  {t('authorProfile.penName.label')}
                  <span className={styles.required}>{t('authorProfile.required')}</span>
                </label>
                {counter(draft.penName, limits.penName, 'author-pen-name-count')}
              </div>
              <input
                id={ids.penName}
                className={form.input}
                value={draft.penName}
                onChange={(event) => update('penName', event.target.value)}
                onBlur={() => touch('penName')}
                placeholder={t('authorProfile.penName.placeholder')}
                autoComplete="off"
                required
                aria-invalid={!!penNameError}
                aria-describedby={describedBy('author-pen-name-hint', 'author-pen-name-count', penNameError && 'author-pen-name-error')}
              />
              <p id="author-pen-name-hint" className={form.hint}>{t('authorProfile.penName.hint')}</p>
              {errorText(penNameError, 'author-pen-name-error')}
            </div>

            {/* bio */}
            <div className={form.field}>
              <div className={styles.labelRow}>
                <label className={form.label} htmlFor={ids.bio}>{t('authorProfile.bio.label')}</label>
                {counter(draft.bio, limits.bio, 'author-bio-count')}
              </div>
              <textarea
                id={ids.bio}
                className={`${form.input} ${styles.textarea}`}
                value={draft.bio}
                onChange={(event) => update('bio', event.target.value)}
                onBlur={() => touch('bio')}
                placeholder={t('authorProfile.bio.placeholder')}
                rows={6}
                aria-invalid={!!bioError}
                aria-describedby={describedBy('author-bio-count', bioError && 'author-bio-error')}
              />
              {errorText(bioError, 'author-bio-error')}
            </div>

            {/* genres */}
            <div className={form.field}>
              <div className={styles.labelRow}>
                <span id="author-genres-label" className={form.label}>{t('authorProfile.genres.label')}</span>
                <span className={styles.counter}>{t('authorProfile.counter', { count: draft.genres.length, max: limits.genres })}</span>
              </div>
              <div
                id={ids.genres}
                className={styles.chips}
                role="group"
                aria-labelledby="author-genres-label"
                aria-describedby={describedBy('author-genres-hint', genresError && 'author-genres-error')}
              >
                {allGenres.map((genre) => {
                  const selected = draft.genres.includes(genre)
                  return (
                    <button
                      key={genre}
                      type="button"
                      className={`${styles.chip} ${selected ? styles.chipSelected : ''}`}
                      aria-pressed={selected}
                      disabled={!selected && genresFull}
                      onClick={() => toggleGenre(genre)}
                    >
                      {selected && <Icon icon={Check} size={14} />}
                      {t(genreKey(genre))}
                    </button>
                  )
                })}
              </div>
              <p id="author-genres-hint" className={form.hint} aria-live="polite">
                {genresFull
                  ? t('authorProfile.genres.limitReached', { max: limits.genres })
                  : t('authorProfile.genres.hint', { max: limits.genres })}
              </p>
              {errorText(genresError, 'author-genres-error')}
            </div>

            {/* announcement */}
            <div className={form.field}>
              <div className={styles.labelRow}>
                <label className={form.label} htmlFor={ids.announcement}>{t('authorProfile.announcement.label')}</label>
                {counter(draft.announcement, limits.announcement, 'author-announcement-count')}
              </div>
              <textarea
                id={ids.announcement}
                className={`${form.input} ${styles.textarea}`}
                value={draft.announcement}
                onChange={(event) => update('announcement', event.target.value)}
                onBlur={() => touch('announcement')}
                placeholder={t('authorProfile.announcement.placeholder')}
                rows={2}
                aria-invalid={!!announcementError}
                aria-describedby={describedBy('author-announcement-hint', 'author-announcement-count', announcementError && 'author-announcement-error')}
              />
              <p id="author-announcement-hint" className={form.hint}>{t('authorProfile.announcement.hint')}</p>
              {errorText(announcementError, 'author-announcement-error')}
            </div>

            {/* contact email */}
            <div className={form.field}>
              <label className={form.label} htmlFor={ids.contactEmail}>{t('authorProfile.contactEmail.label')}</label>
              <input
                id={ids.contactEmail}
                type="email"
                className={form.input}
                value={draft.contactEmail}
                onChange={(event) => update('contactEmail', event.target.value)}
                onBlur={() => touch('contactEmail')}
                placeholder={t('authorProfile.contactEmail.placeholder')}
                autoComplete="email"
                aria-invalid={!!emailError}
                aria-describedby={describedBy('author-contact-email-hint', emailError && 'author-contact-email-error')}
              />
              <p id="author-contact-email-hint" className={form.hint}>{t('authorProfile.contactEmail.hint')}</p>
              {errorText(emailError, 'author-contact-email-error')}
            </div>

            {/* links */}
            <fieldset className={styles.fieldset} aria-describedby={describedBy('author-links-hint', linksError && 'author-links-error')}>
              <legend className={styles.legend}>
                <span className={form.label}>{t('authorProfile.links.label')}</span>
                <span className={styles.counter}>{t('authorProfile.counter', { count: draft.links.length, max: limits.links })}</span>
              </legend>
              <p id="author-links-hint" className={form.hint}>
                {linksFull ? t('authorProfile.links.limitReached', { max: limits.links }) : t('authorProfile.links.hint')}
              </p>

              {draft.links.length > 0 && (
                <ol id={ids.links} className={styles.linkList}>
                  {draft.links.map((row, index) => {
                    const labelError = linkError(index, 'label', row.id)
                    const urlError = linkError(index, 'url', row.id)
                    const labelId = ids.linkLabel(row.id)
                    const urlId = ids.linkUrl(row.id)
                    return (
                      <li key={row.id} className={styles.linkRow}>
                        <div className={form.field}>
                          <label className={form.label} htmlFor={labelId}>{t('authorProfile.links.labelField')}</label>
                          <input
                            id={labelId}
                            className={form.input}
                            value={row.label}
                            onChange={(event) => updateLink(row.id, 'label', event.target.value)}
                            onBlur={() => touch(labelId)}
                            placeholder={t('authorProfile.links.labelPlaceholder')}
                            aria-invalid={!!labelError}
                            aria-describedby={labelError ? `${labelId}-error` : undefined}
                          />
                          {errorText(labelError, `${labelId}-error`)}
                        </div>
                        <div className={form.field}>
                          <label className={form.label} htmlFor={urlId}>{t('authorProfile.links.urlField')}</label>
                          <input
                            id={urlId}
                            type="url"
                            inputMode="url"
                            className={form.input}
                            value={row.url}
                            onChange={(event) => updateLink(row.id, 'url', event.target.value)}
                            onBlur={() => touch(urlId)}
                            placeholder={t('authorProfile.links.urlPlaceholder')}
                            aria-invalid={!!urlError}
                            aria-describedby={urlError ? `${urlId}-error` : undefined}
                          />
                          {errorText(urlError, `${urlId}-error`)}
                        </div>
                        <div className={styles.linkRemove}>
                          <Button
                            variant="ghost"
                            icon={Trash2}
                            onClick={() => removeLink(row.id)}
                            ariaLabel={t('authorProfile.links.removeLabel', { index: index + 1 })}
                            title={t('authorProfile.links.remove')}
                          />
                        </div>
                      </li>
                    )
                  })}
                </ol>
              )}

              <div>
                <button
                  id={ids.addLink}
                  type="button"
                  className={buttonClassName({ variant: 'secondary', size: 'sm' })}
                  onClick={addLink}
                  disabled={linksFull}
                >
                  <Icon icon={Plus} size={14} />
                  {t('authorProfile.links.add')}
                </button>
              </div>
              {errorText(linksError, 'author-links-error')}
            </fieldset>
          </div>
          <div className={styles.actions}>
            <p className={`${styles.saveStatus} ${dirty ? styles.saveStatusDirty : ''}`} aria-live="polite">
              {dirty
                ? t('authorProfile.unsaved')
                : saved && t('authorProfile.lastSaved', { date: formatDate(saved.updatedAt, locale) })}
            </p>
            <Button type="submit" disabled={!dirty || saving}>
              {saving ? t('common.saving') : t('common.save')}
            </Button>
          </div>
        </form>

        <aside className={styles.preview} aria-labelledby="author-preview-title">
          <div className={styles.previewHeader}>
            <h2 id="author-preview-title" className={styles.previewTitle}>{t('authorProfile.preview.title')}</h2>
            {dirty && saved && <p className={styles.previewNote}>{t('authorProfile.preview.unsavedNote')}</p>}
          </div>
          <AuthorCard author={draft} preview />
        </aside>
      </div>
    </div>
  )
}
