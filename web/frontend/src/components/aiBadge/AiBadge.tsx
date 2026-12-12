import { useI18n } from '../../i18n/useI18n'
import styles from './ai-badge.module.css'

interface AiBadgeProps {
  size?: 'sm' | 'md'
}

// AiBadge marks something the AI created or changed that the author has not
// looked at yet.
export default function AiBadge({ size = 'md' }: AiBadgeProps) {
  const { t } = useI18n()
  const label = t('ai.badge.label')
  return (
    <span className={`${styles.badge} ${styles[size]}`} role="img" aria-label={label} title={label}>
      <svg className={styles.spark} viewBox="0 0 16 16" width="10" height="10" aria-hidden="true">
        <path d="M8 0.8l1.7 4.6 4.6 1.7-4.6 1.7L8 15.2l-1.7-6.4L1.7 7.1l4.6-1.7z" fill="currentColor" />
      </svg>
      <span aria-hidden="true">{t('ai.badge.text')}</span>
    </span>
  )
}
