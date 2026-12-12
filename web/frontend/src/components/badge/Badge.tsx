import type { ReactNode } from 'react'
import styles from './badge.module.css'

interface BadgeProps {
  children: ReactNode
  // neutral: everyone has it (reader); accent: opted in (author);
  // strong: platform roles; muted: disabled / inactive
  tone?: 'neutral' | 'accent' | 'strong' | 'muted' | 'danger'
}

// Badge is a small pill for a role or status.
export default function Badge({ children, tone = 'neutral' }: BadgeProps) {
  return <span className={`${styles.badge} ${styles[tone]}`}>{children}</span>
}
