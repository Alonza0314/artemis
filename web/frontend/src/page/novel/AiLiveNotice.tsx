import { useEffect } from 'react'
import AiBadge from '../../components/aiBadge/AiBadge'
import { useI18n } from '../../i18n/useI18n'
import styles from './novel-layout.module.css'

export interface LiveNotice {
  // changes with every notice, so the dismiss timer restarts
  id: number
  items: string
}

interface AiLiveNoticeProps {
  notice: LiveNotice | null
  onClose: () => void
}

const visibleFor = 8000

// AiLiveNotice is the small, unobtrusive toast "the AI just updated: ..."
// in the corner of the workspace; it goes away by itself.
export default function AiLiveNotice({ notice, onClose }: AiLiveNoticeProps) {
  const { t } = useI18n()

  useEffect(() => {
    if (!notice) return
    const timer = window.setTimeout(onClose, visibleFor)
    return () => window.clearTimeout(timer)
  }, [notice, onClose])

  return (
    <div className={styles.liveRegion} role="status" aria-live="polite">
      {notice && (
        <div className={styles.liveNotice}>
          <AiBadge size="sm" />
          <span className={styles.liveText}>{t('ai.live.updated', { items: notice.items })}</span>
          <button
            type="button"
            className={styles.liveClose}
            onClick={onClose}
            aria-label={t('ai.live.close')}
          >
            <span aria-hidden="true">×</span>
          </button>
        </div>
      )}
    </div>
  )
}
