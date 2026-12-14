import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import Icon from '../icon/Icon'
import styles from './badge.module.css'

export type BadgeTone = 'neutral' | 'accent' | 'strong' | 'muted' | 'success' | 'warning' | 'danger' | 'info' | 'ai'

interface BadgeProps {
  children: ReactNode
  // neutral: plain facts (reader, a genre); accent: opted in / active (author,
  // serializing); strong: platform roles, completed; muted: disabled /
  // inactive; success / warning / danger / info: states; ai: AI marks
  tone?: BadgeTone
  // a small lucide icon before the text
  icon?: LucideIcon
}

// Badge is a small 6px-radius label for a role or status.
export default function Badge({ children, tone = 'neutral', icon }: BadgeProps) {
  return (
    <span className={`${styles.badge} ${styles[tone]}`}>
      {icon && <Icon icon={icon} size={12} />}
      {children}
    </span>
  )
}
