import { useState } from 'react'
import type { RevisionTarget } from '../../api'
import { api, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import { useNovel } from '../../novel/useNovel'
import AiBadge from './AiBadge'
import styles from './ai-badge.module.css'

interface AiReviewChipProps {
  target: RevisionTarget
  // note / character / outline node id; the novel itself needs none
  targetId?: string
  // the mark was cleared on the server
  onSeen: () => void
  onError: (message: string) => void
}

// AiReviewChip shows the AI mark of one item with a "mark as seen" button.
// After clearing the mark it reloads the novel, so the workspace's count of
// AI updates stays right.
export default function AiReviewChip({ target, targetId, onSeen, onError }: AiReviewChipProps) {
  const { t } = useI18n()
  const { novel, reload } = useNovel()
  const [busy, setBusy] = useState(false)

  async function markSeen() {
    if (busy) return
    setBusy(true)
    try {
      await api.reviewAiChanges(novel.id, { target, targetId })
      onSeen()
      void reload()
    } catch (error: unknown) {
      onError(t(errorKey(error)))
    } finally {
      setBusy(false)
    }
  }

  return (
    <span className={styles.chip}>
      <AiBadge />
      <span className={styles.chipText}>{t('ai.review.changed')}</span>
      <button type="button" className={styles.seenButton} onClick={() => void markSeen()} disabled={busy}>
        {busy ? t('ai.review.marking') : t('ai.review.markSeen')}
      </button>
    </span>
  )
}
