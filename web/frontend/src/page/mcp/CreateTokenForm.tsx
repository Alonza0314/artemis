import { useId, useMemo, useState, type FormEvent } from 'react'
import { ErrorCode, type CreatedAiToken, type Novel } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { Plus } from 'lucide-react'
import Button from '../../components/button/button'
import { useI18n } from '../../i18n/useI18n'
import form from '../../components/form/form.module.css'
import {
  defaultExpiry,
  expiryOptions,
  isTokenField,
  tokenLimits,
  validateToken,
  type TokenDraft,
  type TokenErrors,
} from './tokens'
import styles from './mcp-page.module.css'

interface CreateTokenFormProps {
  // my novels, null while loading
  novels: Novel[] | null
  // tokens I already have (the server allows 20)
  tokenCount: number
  onCreated: (created: CreatedAiToken) => void
  addError: (message: string) => void
}

const emptyDraft: TokenDraft = { name: '', allNovels: true, novelIds: [], expiresInDays: defaultExpiry }

// CreateTokenForm: name, which novels the token may touch, and expiry
export default function CreateTokenForm({ novels, tokenCount, onCreated, addError }: CreateTokenFormProps) {
  const { t } = useI18n()
  const uid = useId()
  const id = (name: string) => `${uid}-${name}`

  const [draft, setDraft] = useState<TokenDraft>(emptyDraft)
  const [submitted, setSubmitted] = useState(false)
  const [serverErrors, setServerErrors] = useState<TokenErrors>({})
  const [saving, setSaving] = useState(false)

  const clientErrors = useMemo(() => validateToken(draft), [draft])
  const full = tokenCount >= tokenLimits.tokens

  function update(patch: Partial<TokenDraft>) {
    setDraft((prev) => ({ ...prev, ...patch }))
    setServerErrors({})
  }

  function toggleNovel(novelId: string) {
    const selected = draft.novelIds.includes(novelId)
    if (!selected && draft.novelIds.length >= tokenLimits.novels) return
    update({ novelIds: selected ? draft.novelIds.filter((x) => x !== novelId) : [...draft.novelIds, novelId] })
  }

  const shown = (field: keyof TokenErrors) => serverErrors[field] ?? (submitted ? clientErrors[field] : undefined)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (saving || full) return
    setSubmitted(true)
    if (Object.keys(clientErrors).length > 0) {
      const first = clientErrors.name ? 'name' : clientErrors.novelIds ? 'novels' : 'expiry'
      document.getElementById(id(first))?.focus()
      return
    }
    setSaving(true)
    try {
      const response = await api.createAiToken({
        name: draft.name.trim(),
        allNovels: draft.allNovels,
        novelIds: draft.allNovels ? [] : draft.novelIds,
        expiresInDays: draft.expiresInDays,
      })
      setDraft(emptyDraft)
      setSubmitted(false)
      onCreated(response.data)
    } catch (error: unknown) {
      const field = errorField(error)
      if (errorCode(error) === ErrorCode.InvalidAiToken && isTokenField(field)) {
        setServerErrors({ [field]: clientErrors[field] ?? `mcp.create.errors.server.${field}` })
      } else {
        addError(t(errorKey(error)))
      }
    } finally {
      setSaving(false)
    }
  }

  const nameError = shown('name')
  const novelsError = shown('novelIds')
  const expiryError = shown('expiresInDays')
  const nameLength = [...draft.name.trim()].length

  return (
    <form className={styles.createForm} onSubmit={handleSubmit} noValidate aria-labelledby={id('title')}>
      <h4 id={id('title')} className={styles.subTitle}>{t('mcp.create.title')}</h4>

      <div className={form.field}>
        <div className={styles.labelRow}>
          <label className={form.label} htmlFor={id('name')}>{t('mcp.create.name')}</label>
          <span className={`${styles.counter} ${nameLength > tokenLimits.name ? styles.counterOver : ''}`}>
            {t('mcp.create.counter', { count: nameLength, max: tokenLimits.name })}
          </span>
        </div>
        <input
          id={id('name')}
          className={form.input}
          value={draft.name}
          onChange={(event) => update({ name: event.target.value })}
          placeholder={t('mcp.create.namePlaceholder')}
          autoComplete="off"
          aria-invalid={!!nameError}
          aria-describedby={nameError ? id('name-error') : id('name-hint')}
        />
        {nameError
          ? <p id={id('name-error')} className={form.fieldError}>{t(nameError, { max: tokenLimits.name })}</p>
          : <p id={id('name-hint')} className={form.hint}>{t('mcp.create.nameHint')}</p>}
      </div>

      <fieldset className={styles.fieldset}>
        <legend className={form.label}>{t('mcp.create.scope')}</legend>
        <label className={styles.radio}>
          <input
            type="radio"
            name={id('scope')}
            checked={draft.allNovels}
            onChange={() => update({ allNovels: true })}
          />
          <span>
            <span className={styles.radioTitle}>{t('mcp.create.scopeAll')}</span>
            <span className={styles.radioHint}>{t('mcp.create.scopeAllHint')}</span>
          </span>
        </label>
        <label className={styles.radio}>
          <input
            type="radio"
            name={id('scope')}
            checked={!draft.allNovels}
            onChange={() => update({ allNovels: false })}
          />
          <span>
            <span className={styles.radioTitle}>{t('mcp.create.scopeSome')}</span>
            <span className={styles.radioHint}>{t('mcp.create.scopeSomeHint')}</span>
          </span>
        </label>

        {!draft.allNovels && (
          <div
            id={id('novels')}
            className={styles.novelPicker}
            role="group"
            aria-label={t('mcp.create.novels')}
            aria-describedby={novelsError ? id('novels-error') : undefined}
            tabIndex={-1}
          >
            {novels === null && <p className={form.hint}>{t('common.loading')}</p>}
            {novels !== null && novels.length === 0 && <p className={form.hint}>{t('mcp.create.noNovels')}</p>}
            {novels?.map((novel) => (
              <label key={novel.id} className={styles.check}>
                <input
                  type="checkbox"
                  checked={draft.novelIds.includes(novel.id)}
                  onChange={() => toggleNovel(novel.id)}
                  disabled={!draft.novelIds.includes(novel.id) && draft.novelIds.length >= tokenLimits.novels}
                />
                <span className={styles.checkText}>{novel.title}</span>
              </label>
            ))}
          </div>
        )}
        {!draft.allNovels && novelsError && (
          <p id={id('novels-error')} className={form.fieldError}>{t(novelsError, { max: tokenLimits.novels })}</p>
        )}
      </fieldset>

      <div className={form.field}>
        <label className={form.label} htmlFor={id('expiry')}>{t('mcp.create.expiry')}</label>
        <select
          id={id('expiry')}
          className={`${form.select} ${styles.expirySelect}`}
          value={draft.expiresInDays}
          onChange={(event) => update({ expiresInDays: Number(event.target.value) })}
          aria-invalid={!!expiryError}
        >
          {expiryOptions.map((days) => (
            <option key={days} value={days}>
              {days === 0 ? t('mcp.create.expiryNever') : t('mcp.create.expiryDays', { days })}
            </option>
          ))}
        </select>
        {expiryError && <p className={form.fieldError}>{t(expiryError)}</p>}
      </div>

      <div className={styles.formActions}>
        <Button type="submit" icon={Plus} disabled={saving || full}>
          {saving ? t('mcp.create.creating') : t('mcp.create.submit')}
        </Button>
        {full && <p className={form.hint}>{t('mcp.create.full', { max: tokenLimits.tokens })}</p>}
      </div>
    </form>
  )
}
