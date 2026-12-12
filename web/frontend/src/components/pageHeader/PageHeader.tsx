import type { ReactNode } from 'react'
import styles from './page-header.module.css'

interface PageHeaderProps {
  // small area heading above the title (already translated)
  kicker?: string
  title: string
  subtitle?: ReactNode
}

// PageHeader is the kicker + title (+ subtitle) block on top of a page.
export default function PageHeader({ kicker, title, subtitle }: PageHeaderProps) {
  return (
    <header className={styles.header}>
      {kicker && <p className={styles.kicker}>{kicker}</p>}
      <h2 className={styles.title}>{title}</h2>
      {subtitle && <p className={styles.subtitle}>{subtitle}</p>}
    </header>
  )
}
