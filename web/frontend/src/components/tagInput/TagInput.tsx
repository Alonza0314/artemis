import { useState, type ClipboardEvent, type KeyboardEvent } from 'react'
import { X } from 'lucide-react'
import Icon from '../icon/Icon'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey, TranslationParams } from '../../i18n/types'
import form from '../form/form.module.css'
import styles from './tag-input.module.css'

interface TagInputProps {
  id: string
  values: string[]
  onChange: (values: string[]) => void
  // at most this many values
  max: number
  // each value at most this many characters (code points)
  maxLength: number
  // duplicates compare ignoring case (novel tags) or exactly (aliases)
  ignoreCase?: boolean
  placeholder?: string
  // ids of hint / error elements outside the component
  describedBy?: string
  invalid?: boolean
  onBlur?: () => void
}

interface TagProblem {
  key: TranslationKey
  params?: TranslationParams
}

// Enter or a comma (half or full width) adds what was typed
const separators = /[,，、]/

// TagInput is a text box that turns what is typed into removable chips:
// novel tags, character aliases. It refuses empty, too long, duplicate
// values and anything past `max`, and says why right below.
export default function TagInput({
  id,
  values,
  onChange,
  max,
  maxLength,
  ignoreCase = false,
  placeholder,
  describedBy,
  invalid = false,
  onBlur,
}: TagInputProps) {
  const { t } = useI18n()
  const [text, setText] = useState('')
  const [problem, setProblem] = useState<TagProblem | null>(null)
  const full = values.length >= max
  const problemId = `${id}-problem`

  function normalize(value: string): string {
    return ignoreCase ? value.toLocaleLowerCase() : value
  }

  // add tries to add each of `parts`; returns the parts that were refused
  // (kept in the box so nothing typed is lost)
  function add(parts: string[]): string[] {
    const next = [...values]
    const refused: string[] = []
    let firstProblem: TagProblem | null = null
    for (const part of parts) {
      const value = part.trim()
      if (value === '') continue
      let reason: TagProblem | null = null
      if ([...value].length > maxLength) reason = { key: 'novel.tagInput.tooLong', params: { max: maxLength } }
      else if (next.some((existing) => normalize(existing) === normalize(value))) reason = { key: 'novel.tagInput.duplicate', params: { value } }
      else if (next.length >= max) reason = { key: 'novel.tagInput.full', params: { max } }
      if (reason) {
        refused.push(value)
        firstProblem ??= reason
      } else {
        next.push(value)
      }
    }
    if (next.length !== values.length) onChange(next)
    setProblem(firstProblem)
    return refused
  }

  function commit() {
    const refused = add(text.split(separators))
    setText(refused.join(', '))
  }

  function handleKeyDown(event: KeyboardEvent<HTMLInputElement>) {
    // composing CJK text: Enter confirms the IME candidate, not the tag
    if (event.nativeEvent.isComposing) return
    if (event.key === 'Enter' || event.key === ',') {
      event.preventDefault()
      commit()
    } else if (event.key === 'Backspace' && text === '' && values.length > 0) {
      onChange(values.slice(0, -1))
      setProblem(null)
    }
  }

  function handleChange(value: string) {
    // a full-width comma typed via an IME arrives in the value, not as a key
    if (separators.test(value)) {
      const parts = value.split(separators)
      const last = parts.pop() ?? ''
      const refused = add(parts)
      setText([...refused, last].filter(Boolean).join(', '))
      return
    }
    setText(value)
    if (problem) setProblem(null)
  }

  function handlePaste(event: ClipboardEvent<HTMLInputElement>) {
    const pasted = event.clipboardData.getData('text')
    if (!separators.test(pasted) && !pasted.includes('\n')) return
    event.preventDefault()
    const refused = add((text + pasted).split(/[,，、\n]/))
    setText(refused.join(', '))
  }

  function remove(index: number) {
    onChange(values.filter((_, i) => i !== index))
    setProblem(null)
    document.getElementById(id)?.focus()
  }

  const described = [describedBy, problem && problemId].filter(Boolean).join(' ') || undefined

  return (
    <div className={styles.wrap}>
      {values.length > 0 && (
        <ul className={styles.chips} aria-label={t('novel.tagInput.listLabel')}>
          {values.map((value, index) => (
            <li key={`${value}-${index}`} className={styles.chip}>
              <span className={styles.chipText}>{value}</span>
              <button
                type="button"
                className={styles.remove}
                onClick={() => remove(index)}
                aria-label={t('novel.tagInput.remove', { value })}
              >
                <Icon icon={X} size={12} />
              </button>
            </li>
          ))}
        </ul>
      )}
      <input
        id={id}
        className={form.input}
        value={text}
        onChange={(event) => handleChange(event.target.value)}
        onKeyDown={handleKeyDown}
        onPaste={handlePaste}
        onBlur={() => {
          if (text.trim() !== '') commit()
          onBlur?.()
        }}
        placeholder={full ? t('novel.tagInput.fullPlaceholder', { max }) : placeholder}
        autoComplete="off"
        enterKeyHint="done"
        aria-invalid={invalid || !!problem}
        aria-describedby={described}
      />
      {problem && (
        <p id={problemId} className={form.fieldError} role="alert">{t(problem.key, problem.params)}</p>
      )}
    </div>
  )
}
