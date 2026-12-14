import type { CSSProperties, ReactNode } from 'react'
import styles from './stat-tile.module.css'

interface StatGridProps {
  // StatTile elements
  children: ReactNode
  // accessible name of the list
  label?: string
  // the narrowest a tile gets before the grid wraps (default 160px)
  minTileWidth?: number
  // card: each tile is a bordered box (on the page background); plain: no
  // boxes, for figures inside a Card (no cards in cards)
  variant?: 'card' | 'plain'
}

// StatGrid lays StatTiles out in a responsive grid (two columns on phones).
export default function StatGrid({ children, label, minTileWidth = 160, variant = 'card' }: StatGridProps) {
  return (
    <ul className={`${styles.grid} ${variant === 'plain' ? styles.plain : ''}`} aria-label={label} style={{ '--stat-min': `${minTileWidth}px` } as CSSProperties}>
      {children}
    </ul>
  )
}
