import type { ReactNode } from 'react'
import styles from './page-header.module.css'

interface PageHeaderProps {
  title: string
  // one or two lines under the title (already translated)
  description?: ReactNode
  // legacy name of description
  subtitle?: ReactNode
  // buttons on the right (primary action last), e.g. <Button icon={Plus}>
  actions?: ReactNode
  // a small muted line above the title: a breadcrumb (links) or the area
  // name. Leave it out where the sidebar already says where you are.
  breadcrumb?: ReactNode
  // legacy: the area name above the title; rendered like breadcrumb
  kicker?: string
}

// PageHeader is the top of a page: title, optional description and a row
// of actions on the right that wraps under the title on narrow screens.
export default function PageHeader({ title, description, subtitle, actions, breadcrumb, kicker }: PageHeaderProps) {
  const lead = breadcrumb ?? kicker
  const text = description ?? subtitle
  return (
    <header className={styles.header}>
      <div className={styles.main}>
        {lead && <div className={styles.breadcrumb}>{lead}</div>}
        <h1 className={styles.title}>{title}</h1>
        {text && <p className={styles.description}>{text}</p>}
      </div>
      {actions && <div className={styles.actions}>{actions}</div>}
    </header>
  )
}
