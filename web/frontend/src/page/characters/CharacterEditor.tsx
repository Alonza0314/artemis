import { useEffect, useId, useLayoutEffect, useMemo, useRef, useState, type FormEvent, type ReactNode } from 'react'
import { Trash2, X } from 'lucide-react'
import { ErrorCode, type Character, type CharacterRole } from '../../api'
import AiReviewChip from '../../components/aiBadge/AiReviewChip'
import Button from '../../components/button/button'
import Icon from '../../components/icon/Icon'
import Modal from '../../components/modal/modal'
import TagInput from '../../components/tagInput/TagInput'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { characterColors, characterColorVar } from '../../novel/characterColors'
import {
  allRoles,
  characterLimits,
  colorKey,
  draftOf,
  hasErrors,
  initialOf,
  isCharacterField,
  newDraft,
  roleKey,
  sameInput,
  textFields,
  toInput,
  validateCharacter,
  type CharacterDraft,
  type CharacterErrors,
  type CharacterField,
  type CharacterTextField,
} from '../../novel/character'
import { charCount, type FieldError } from '../../novel/novelInfo'
import form from '../../components/form/form.module.css'
import novelForm from '../../novel/novel-form.module.css'
import styles from './character-editor.module.css'

interface CharacterEditorProps {
  novelId: string
  // null: a new character
  character: Character | null
  // how many characters the novel has (picks a new character's color)
  existingCount: number
  onClose: () => void
  onSaved: (character: Character, created: boolean) => void
  onDeleted: (characterId: string) => void
  // the character vanished on the server (deleted elsewhere)
  onMissing: () => void
  addError: (message: string) => void
  // the character carries an AI mark the author has not seen
  aiPending: boolean
  // the mark was cleared ("mark as seen")
  onReviewed: () => void
  // the AI changed this character while the editor was open
  aiChanged: boolean
  // reopen the editor with the latest version (discards edits)
  onReload: () => void
}

const fieldOrder: CharacterField[] = ['name', 'aliases', 'role', 'gender', 'age', 'color', ...textFields]

const textLabels: Record<CharacterTextField, { label: TranslationKey, placeholder: TranslationKey }> = {
  appearance: { label: 'characters.fields.appearance', placeholder: 'characters.placeholders.appearance' },
  personality: { label: 'characters.fields.personality', placeholder: 'characters.placeholders.personality' },
  background: { label: 'characters.fields.background', placeholder: 'characters.placeholders.background' },
  notes: { label: 'characters.fields.notes', placeholder: 'characters.placeholders.notes' },
}

// CharacterEditor is a side panel (a full-screen sheet on phones) with every
// field of one character, for creating, editing and deleting it.
export default function CharacterEditor({
  novelId,
  character,
  existingCount,
  onClose,
  onSaved,
  onDeleted,
  onMissing,
  addError,
  aiPending,
  onReviewed,
  aiChanged,
  onReload,
}: CharacterEditorProps) {
  const { t } = useI18n()
  const uid = useId()
  const fieldId = (field: string) => `${uid}-${field}`
  const titleId = fieldId('title')

  const [initial] = useState<CharacterDraft>(() => (character ? draftOf(character) : newDraft(existingCount)))
  const [draft, setDraft] = useState<CharacterDraft>(initial)
  const [touched, setTouched] = useState<ReadonlySet<CharacterField>>(new Set())
  const [submitted, setSubmitted] = useState(false)
  const [serverErrors, setServerErrors] = useState<CharacterErrors>({})
  const [saving, setSaving] = useState(false)
  const [confirmingDelete, setConfirmingDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const clientErrors = useMemo(() => validateCharacter(draft), [draft])
  const dirty = !sameInput(toInput(draft), toInput(initial))
  const busy = saving || deleting

  // latest values for the document-level key handler
  const closeRef = useRef<() => void>(() => {})

  function requestClose() {
    if (busy) return
    if (dirty && !window.confirm(t('characters.editor.discardConfirm'))) return
    onClose()
  }
  useLayoutEffect(() => {
    closeRef.current = requestClose
  })

  // focus the name on open, give focus back to the opener on close, keep
  // the page behind from scrolling, and close on Escape
  const nameId = fieldId('name')
  useEffect(() => {
    const opener = document.activeElement instanceof HTMLElement ? document.activeElement : null
    document.getElementById(nameId)?.focus()
    const previousOverflow = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previousOverflow
      opener?.focus()
    }
  }, [nameId])

  useEffect(() => {
    if (confirmingDelete) return
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') closeRef.current()
    }
    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [confirmingDelete])

  function touch(field: CharacterField) {
    setTouched((prev) => (prev.has(field) ? prev : new Set(prev).add(field)))
  }

  function update<K extends CharacterField>(field: K, value: CharacterDraft[K]) {
    setDraft((prev) => ({ ...prev, [field]: value }))
    setServerErrors((prev) => {
      if (!prev[field]) return prev
      const next = { ...prev }
      delete next[field]
      return next
    })
  }

  function shownError(field: CharacterField): FieldError | undefined {
    if (serverErrors[field]) return serverErrors[field]
    if (touched.has(field) || submitted) return clientErrors[field]
    return undefined
  }

  function focusField(field: CharacterField) {
    const element = document.getElementById(fieldId(field))
    if (field === 'color') element?.querySelector('button')?.focus()
    else element?.focus()
  }

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy || (character && !dirty)) return
    setSubmitted(true)
    if (hasErrors(clientErrors)) {
      const first = fieldOrder.find((field) => clientErrors[field])
      if (first) focusField(first)
      return
    }
    setSaving(true)
    try {
      const input = toInput(draft)
      const response = character
        ? await api.updateCharacter(novelId, character.id, input)
        : await api.createCharacter(novelId, input)
      onSaved(response.data, !character)
    } catch (error: unknown) {
      setSaving(false)
      const code = errorCode(error)
      const field = errorField(error)
      if (code === ErrorCode.InvalidCharacter && field === 'novel') {
        addError(t('characters.errors.limitReached'))
      } else if (code === ErrorCode.InvalidCharacter && isCharacterField(field)) {
        setServerErrors({ [field]: clientErrors[field] ?? { key: 'novel.errors.invalidField' } })
        focusField(field)
      } else if (code === ErrorCode.CharacterNotFound) {
        addError(t(errorKey(error)))
        onMissing()
      } else {
        addError(t(errorKey(error)))
      }
    }
  }

  async function handleDelete() {
    if (!character || deleting) return
    setDeleting(true)
    try {
      await api.deleteCharacter(novelId, character.id)
      onDeleted(character.id)
    } catch (error: unknown) {
      setDeleting(false)
      setConfirmingDelete(false)
      if (errorCode(error) === ErrorCode.CharacterNotFound) {
        // already gone: same result as deleting it
        onDeleted(character.id)
        return
      }
      addError(t(errorKey(error)))
    }
  }

  function errorText(error: FieldError | undefined, id: string): ReactNode {
    if (!error) return null
    return <p id={id} className={form.fieldError}>{t(error.key, error.params)}</p>
  }

  function counter(value: string, max: number, id: string): ReactNode {
    const count = charCount(value)
    return (
      <span id={id} className={`${novelForm.counter} ${count > max ? novelForm.counterOver : ''}`}>
        {t('novel.counter', { count, max })}
      </span>
    )
  }

  function describedBy(...parts: (string | false | undefined)[]): string | undefined {
    return parts.filter(Boolean).join(' ') || undefined
  }

  // a single-line text field with a counter
  function shortField(field: 'gender' | 'age', label: TranslationKey, placeholder: TranslationKey, max: number) {
    const id = fieldId(field)
    const error = shownError(field)
    return (
      <div className={form.field}>
        <div className={novelForm.labelRow}>
          <label className={form.label} htmlFor={id}>{t(label)}</label>
          {counter(draft[field], max, `${id}-count`)}
        </div>
        <input
          id={id}
          className={form.input}
          value={draft[field]}
          onChange={(event) => update(field, event.target.value)}
          onBlur={() => touch(field)}
          placeholder={t(placeholder)}
          autoComplete="off"
          aria-invalid={!!error}
          aria-describedby={describedBy(`${id}-count`, error && `${id}-error`)}
        />
        {errorText(error, `${id}-error`)}
      </div>
    )
  }

  const nameError = shownError('name')
  const aliasesError = shownError('aliases')
  const roleError = shownError('role')
  const colorError = shownError('color')
  const displayName = draft.name.trim()

  return (
    <div className={styles.overlay} onMouseDown={(event) => {
      // a click on the dimmed page closes the panel
      if (event.target === event.currentTarget) requestClose()
    }}
    >
      <div className={styles.panel} role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <header className={styles.header}>
          <span
            className={styles.avatar}
            style={{ background: characterColorVar[draft.color] }}
            aria-hidden="true"
          >
            {initialOf(draft.name)}
          </span>
          <div className={styles.headerText}>
            <p className={styles.kicker}>{t(character ? 'characters.editor.editKicker' : 'characters.editor.newKicker')}</p>
            <h3 id={titleId} className={styles.title}>{displayName || t('characters.editor.untitled')}</h3>
          </div>
          <button
            type="button"
            className={styles.close}
            onClick={requestClose}
            aria-label={t('characters.editor.close')}
          >
            <Icon icon={X} />
          </button>
        </header>

        {character && (aiChanged || aiPending) && (
          <div className={styles.aiArea}>
            {aiChanged && (
              <div className={styles.aiChanged} role="alert">
                <p className={styles.aiChangedText}>
                  <strong>{t('ai.changed.characterTitle')}</strong>
                  <span>{t('ai.changed.characterBody')}</span>
                </p>
                <Button variant="secondary" onClick={onReload} disabled={busy}>{t('ai.changed.reload')}</Button>
              </div>
            )}
            {aiPending && !aiChanged && (
              <AiReviewChip target="character" targetId={character.id} onSeen={onReviewed} onError={addError} />
            )}
          </div>
        )}

        <form className={styles.form} onSubmit={handleSubmit} noValidate>
          <div className={`${novelForm.card} ${styles.body}`}>
            {/* name */}
            <div className={form.field}>
              <div className={novelForm.labelRow}>
                <label className={form.label} htmlFor={fieldId('name')}>
                  {t('characters.fields.name')}
                  <span className={novelForm.required}>{t('novel.required')}</span>
                </label>
                {counter(draft.name, characterLimits.name, fieldId('name-count'))}
              </div>
              <input
                id={fieldId('name')}
                className={form.input}
                value={draft.name}
                onChange={(event) => update('name', event.target.value)}
                onBlur={() => touch('name')}
                placeholder={t('characters.placeholders.name')}
                autoComplete="off"
                required
                aria-invalid={!!nameError}
                aria-describedby={describedBy(fieldId('name-count'), nameError && fieldId('name-error'))}
              />
              {errorText(nameError, fieldId('name-error'))}
            </div>

            {/* aliases */}
            <div className={form.field}>
              <div className={novelForm.labelRow}>
                <label className={form.label} htmlFor={fieldId('aliases')}>{t('characters.fields.aliases')}</label>
                <span className={novelForm.counter}>
                  {t('novel.counter', { count: draft.aliases.length, max: characterLimits.aliases })}
                </span>
              </div>
              <TagInput
                id={fieldId('aliases')}
                values={draft.aliases}
                onChange={(aliases) => update('aliases', aliases)}
                onBlur={() => touch('aliases')}
                max={characterLimits.aliases}
                maxLength={characterLimits.alias}
                placeholder={t('characters.placeholders.aliases')}
                invalid={!!aliasesError}
                describedBy={describedBy(fieldId('aliases-hint'), aliasesError && fieldId('aliases-error'))}
              />
              <p id={fieldId('aliases-hint')} className={form.hint}>
                {t('characters.hints.aliases', { max: characterLimits.aliases })}
              </p>
              {errorText(aliasesError, fieldId('aliases-error'))}
            </div>

            <div className={styles.row}>
              {/* role */}
              <div className={form.field}>
                <label className={form.label} htmlFor={fieldId('role')}>{t('characters.fields.role')}</label>
                <select
                  id={fieldId('role')}
                  className={form.select}
                  value={draft.role}
                  onChange={(event) => update('role', event.target.value as CharacterRole)}
                  aria-invalid={!!roleError}
                  aria-describedby={describedBy(roleError && fieldId('role-error'))}
                >
                  {allRoles.map((role) => (
                    <option key={role} value={role}>{t(roleKey(role))}</option>
                  ))}
                </select>
                {errorText(roleError, fieldId('role-error'))}
              </div>
              {shortField('gender', 'characters.fields.gender', 'characters.placeholders.gender', characterLimits.gender)}
              {shortField('age', 'characters.fields.age', 'characters.placeholders.age', characterLimits.age)}
            </div>

            {/* color */}
            <div className={form.field}>
              <span id={fieldId('color-label')} className={form.label}>{t('characters.fields.color')}</span>
              <div
                id={fieldId('color')}
                className={styles.swatches}
                role="group"
                aria-labelledby={fieldId('color-label')}
                aria-describedby={describedBy(fieldId('color-hint'), colorError && fieldId('color-error'))}
              >
                {characterColors.map((color) => {
                  const selected = draft.color === color
                  return (
                    <button
                      key={color}
                      type="button"
                      className={`${styles.swatch} ${selected ? styles.swatchSelected : ''}`}
                      style={{ background: characterColorVar[color] }}
                      aria-label={t(colorKey(color))}
                      aria-pressed={selected}
                      title={t(colorKey(color))}
                      onClick={() => update('color', color)}
                    >
                      {selected && <span aria-hidden="true">✓</span>}
                    </button>
                  )
                })}
              </div>
              <p id={fieldId('color-hint')} className={form.hint}>{t('characters.hints.color')}</p>
              {errorText(colorError, fieldId('color-error'))}
            </div>

            {/* long texts */}
            {textFields.map((field) => {
              const id = fieldId(field)
              const error = shownError(field)
              return (
                <div key={field} className={form.field}>
                  <div className={novelForm.labelRow}>
                    <label className={form.label} htmlFor={id}>{t(textLabels[field].label)}</label>
                    {counter(draft[field], characterLimits.text, `${id}-count`)}
                  </div>
                  <textarea
                    id={id}
                    className={`${form.input} ${novelForm.textarea}`}
                    value={draft[field]}
                    onChange={(event) => update(field, event.target.value)}
                    onBlur={() => touch(field)}
                    placeholder={t(textLabels[field].placeholder)}
                    rows={4}
                    aria-invalid={!!error}
                    aria-describedby={describedBy(`${id}-count`, error && `${id}-error`)}
                  />
                  {errorText(error, `${id}-error`)}
                </div>
              )
            })}
          </div>

          <footer className={styles.footer}>
            {character && (
              <Button variant="ghost" icon={Trash2} className={styles.deleteButton} onClick={() => setConfirmingDelete(true)} disabled={busy}>
                {t('characters.editor.delete')}
              </Button>
            )}
            <div className={styles.footerMain}>
              <Button variant="secondary" onClick={requestClose} disabled={busy}>{t('common.cancel')}</Button>
              <Button type="submit" disabled={busy || (!!character && !dirty)}>
                {saving
                  ? t('common.saving')
                  : t(character ? 'common.save' : 'characters.editor.create')}
              </Button>
            </div>
          </footer>
        </form>
      </div>

      <Modal
        isOpen={confirmingDelete}
        onClose={() => {
          if (!deleting) setConfirmingDelete(false)
        }}
        title={t('characters.deleteDialog.title', { name: character?.name ?? '' })}
        actions={(
          <Button variant="danger" onClick={() => void handleDelete()} disabled={deleting}>
            {deleting ? t('characters.deleteDialog.deleting') : t('characters.deleteDialog.submit')}
          </Button>
        )}
      >
        <p className={styles.deleteBody}>{t('characters.deleteDialog.body')}</p>
      </Modal>
    </div>
  )
}
