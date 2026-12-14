import type { ReactNode } from 'react'
import styles from './card.module.css'

interface CardProps {
  children: ReactNode
  // a header row: title (h2 by default), optional description and actions
  title?: string
  description?: ReactNode
  actions?: ReactNode
  // heading level of the title, to keep the page outline right
  headingLevel?: 2 | 3
  // id of the title, e.g. for aria-labelledby elsewhere
  titleId?: string
  // flush: no padding around the body (for row lists and tables that run to
  // the card's edges)
  flush?: boolean
  className?: string
}

// Card is a white panel with a 1px border and a 12px radius, no shadow. Use
// one card per group of content and dividers inside it, not cards in cards.
export default function Card({ children, title, description, actions, headingLevel = 2, titleId, flush = false, className }: CardProps) {
  const Heading = headingLevel === 2 ? 'h2' : 'h3'
  return (
    <section className={`${styles.card} ${className ?? ''}`} aria-labelledby={title ? titleId : undefined}>
      {(title || actions) && (
        <div className={styles.header}>
          <div className={styles.heading}>
            {title && <Heading id={titleId} className={styles.title}>{title}</Heading>}
            {description && <p className={styles.description}>{description}</p>}
          </div>
          {actions && <div className={styles.actions}>{actions}</div>}
        </div>
      )}
      <div className={flush ? styles.flush : styles.body}>{children}</div>
    </section>
  )
}
