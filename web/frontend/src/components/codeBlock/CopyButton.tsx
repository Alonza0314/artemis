import { useEffect, useRef, useState } from 'react'
import { useI18n } from '../../i18n/useI18n'
import { copyText } from './copyText'
import styles from './code-block.module.css'

interface CopyButtonProps {
  text: string
  // what is copied, for screen readers, e.g. "Copy the endpoint URL"
  ariaLabel?: string
  // a quieter look for inline use
  subtle?: boolean
}

// CopyButton copies `text` and says so ("Copied") for a moment, also to
// screen readers through a live region.
export default function CopyButton({ text, ariaLabel, subtle = false }: CopyButtonProps) {
  const { t } = useI18n()
  const [state, setState] = useState<'idle' | 'copied' | 'failed'>('idle')
  const timerRef = useRef<number | undefined>(undefined)

  useEffect(() => () => window.clearTimeout(timerRef.current), [])

  async function copy() {
    const ok = await copyText(text)
    setState(ok ? 'copied' : 'failed')
    window.clearTimeout(timerRef.current)
    timerRef.current = window.setTimeout(() => setState('idle'), 2000)
  }

  const label = state === 'copied' ? t('copy.copied') : state === 'failed' ? t('copy.failed') : t('copy.copy')

  return (
    <>
      <button
        type="button"
        className={`${styles.copyButton} ${subtle ? styles.copySubtle : ''} ${state === 'copied' ? styles.copyDone : ''}`}
        onClick={() => void copy()}
        aria-label={state === 'idle' ? ariaLabel : undefined}
      >
        {state === 'copied' ? (
          <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
            <path d="M3 8.5l3 3 7-7" fill="none" stroke="currentColor" strokeWidth="1.8" strokeLinecap="round" strokeLinejoin="round" />
          </svg>
        ) : (
          <svg viewBox="0 0 16 16" width="14" height="14" aria-hidden="true">
            <rect x="5" y="5" width="8.5" height="8.5" rx="1.6" fill="none" stroke="currentColor" strokeWidth="1.4" />
            <path d="M10.5 3.2V3a1.5 1.5 0 0 0-1.5-1.5H3.5A1.5 1.5 0 0 0 2 3v5.5A1.5 1.5 0 0 0 3.5 10h.3" fill="none" stroke="currentColor" strokeWidth="1.4" />
          </svg>
        )}
        <span>{label}</span>
      </button>
      <span className={styles.srOnly} role="status" aria-live="polite">
        {state === 'copied' ? t('copy.copied') : state === 'failed' ? t('copy.failed') : ''}
      </span>
    </>
  )
}
