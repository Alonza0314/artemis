import { useEffect, useRef, useState } from 'react'
import { Check, Copy } from 'lucide-react'
import { useI18n } from '../../i18n/useI18n'
import Icon from '../icon/Icon'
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
        <Icon icon={state === 'copied' ? Check : Copy} size={14} />
        <span>{label}</span>
      </button>
      <span className={styles.srOnly} role="status" aria-live="polite">
        {state === 'copied' ? t('copy.copied') : state === 'failed' ? t('copy.failed') : ''}
      </span>
    </>
  )
}
