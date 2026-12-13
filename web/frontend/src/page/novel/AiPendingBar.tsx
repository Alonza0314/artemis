import { useState } from 'react'
import { api, errorKey } from '../../apiClient'
import AiBadge from '../../components/aiBadge/AiBadge'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './novel-layout.module.css'

interface AiPendingBarProps {
  novelId: string
  count: number
  // the marks were cleared: reload the novel and tell the tab
  onAllSeen: () => void
}

// AiPendingBar is the workspace header's chip "the AI has N updates you have
// not seen" with a button to mark them all as seen.
export default function AiPendingBar({ novelId, count, onAllSeen }: AiPendingBarProps) {
  const { t } = useI18n()
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<TranslationKey | null>(null)

  async function markAll() {
    if (busy) return
    setBusy(true)
    setError(null)
    try {
      await api.reviewAiChanges(novelId, {})
      onAllSeen()
    } catch (err: unknown) {
      setError(errorKey(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className={styles.aiBar} role="status">
      <AiBadge />
      <span className={styles.aiBarText}>{t('ai.pending.count', { count })}</span>
      <button type="button" className={styles.aiBarButton} onClick={() => void markAll()} disabled={busy}>
        {busy ? t('ai.review.marking') : t('ai.pending.markAll')}
      </button>
      {error && <span className={styles.aiBarError} role="alert">{t(error)}</span>}
    </div>
  )
}
