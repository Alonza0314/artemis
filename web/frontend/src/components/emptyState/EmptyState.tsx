import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import Icon from '../icon/Icon'
import styles from './empty-state.module.css'

interface EmptyStateProps {
  // a lucide icon that says what is missing (BookOpenText for novels, ...)
  icon: LucideIcon
  title: string
  // one line of explanation (already translated)
  description?: ReactNode
  // usually one primary Button or a link styled with buttonClassName()
  action?: ReactNode
  // card: its own bordered box (default, on the page background); plain:
  // no box, inside a card that is already there
  variant?: 'card' | 'plain'
  // sm: tighter, for a panel or a list column
  size?: 'sm' | 'md'
}

// EmptyState is what a list or page shows when it has nothing yet: an icon,
// a title, one line of text and optionally the action that fills it.
export default function EmptyState({ icon, title, description, action, variant = 'card', size = 'md' }: EmptyStateProps) {
  return (
    <div className={`${styles.empty} ${styles[variant]} ${styles[size]}`}>
      <span className={styles.icon}><Icon icon={icon} size={size === 'sm' ? 18 : 20} /></span>
      <p className={styles.title}>{title}</p>
      {description && <p className={styles.description}>{description}</p>}
      {action && <div className={styles.action}>{action}</div>}
    </div>
  )
}
