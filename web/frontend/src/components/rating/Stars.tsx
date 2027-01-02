import { Star } from 'lucide-react'
import styles from './rating.module.css'

interface StarsProps {
  // 0 to 5; fractions fill part of a star
  value: number
  size?: number
  className?: string
}

const all = [1, 2, 3, 4, 5]

// Stars draws a read-only row of five stars filled up to value. It is
// decorative (aria-hidden): the caller says the value in text.
export default function Stars({ value, size = 16, className }: StarsProps) {
  const percent = Math.max(0, Math.min(5, value)) * 20
  return (
    <span className={`${styles.stars} ${className ?? ''}`} aria-hidden="true">
      <span className={styles.starsEmpty}>
        {all.map((i) => <Star key={i} size={size} strokeWidth={1.75} focusable="false" />)}
      </span>
      <span className={styles.starsFilled} style={{ width: `${percent}%` }}>
        {all.map((i) => <Star key={i} size={size} strokeWidth={1.75} focusable="false" />)}
      </span>
    </span>
  )
}
