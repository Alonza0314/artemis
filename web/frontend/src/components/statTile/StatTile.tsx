import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import { Link } from 'react-router-dom'
import Icon from '../icon/Icon'
import styles from './stat-tile.module.css'

interface StatTileProps {
  label: string
  // already formatted (formatNumber / formatCompact)
  value: string
  icon?: LucideIcon
  // the full number when value is shortened, as a tooltip
  title?: string
  // a small line under the value: a delta, a breakdown
  sub?: ReactNode
  // makes the whole tile a link
  to?: string
  // accessible name of the link (the visible text is too terse)
  linkLabel?: string
}

// StatTile is one figure: a 12px label with an icon, the value in 24px
// tabular figures and a muted line under it. Put tiles in a StatGrid.
export default function StatTile({ label, value, icon, title, sub, to, linkLabel }: StatTileProps) {
  const body = (
    <>
      <span className={styles.label}>
        {icon && <Icon icon={icon} size={14} className={styles.icon} />}
        {label}
      </span>
      <span className={styles.value} title={title}>{value}</span>
      {sub && <span className={styles.sub}>{sub}</span>}
    </>
  )
  if (to) {
    return <li className={styles.item}><Link to={to} className={`${styles.tile} ${styles.link}`} aria-label={linkLabel}>{body}</Link></li>
  }
  return <li className={`${styles.item} ${styles.tile}`}>{body}</li>
}
