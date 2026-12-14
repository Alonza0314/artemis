import type { LevelTier } from '../../api'
import styles from './moon-level.module.css'

interface MoonIconProps {
  tier: LevelTier
  // px; 16 next to body text, 12-14 in badges
  size?: number
  className?: string
}

// MoonIcon draws one level tier as a moon phase in the theme's accent: an
// outlined disc for 新月, the lit left half for 下弦月 (last quarter), the
// lit right half for 上弦月 (first quarter), a full disc for 滿月 and a
// crown for 月冠. It is decorative (aria-hidden): a text label always goes
// with it.
export default function MoonIcon({ tier, size = 16, className }: MoonIconProps) {
  return (
    <svg
      className={`${styles.moon} ${className ?? ''}`}
      width={size}
      height={size}
      viewBox="0 0 24 24"
      aria-hidden="true"
      focusable="false"
      data-tier={tier}
    >
      {tier === 'crown' ? (
        <>
          <path className={styles.lit} d="M3.5 18.5 4.6 8.2l4.6 4.3L12 5.5l2.8 7 4.6-4.3 1.1 10.3Z" />
          <circle className={styles.lit} cx="12" cy="3.6" r="1.6" />
          <path className={styles.rim} d="M4 21h16" />
        </>
      ) : (
        <>
          <circle className={tier === 'fullMoon' ? styles.lit : styles.dark} cx="12" cy="12" r="8.6" />
          {tier === 'lastQuarter' && <path className={styles.lit} d="M12 3.4a8.6 8.6 0 0 0 0 17.2Z" />}
          {tier === 'firstQuarter' && <path className={styles.lit} d="M12 3.4a8.6 8.6 0 0 1 0 17.2Z" />}
          <circle className={styles.rim} cx="12" cy="12" r="8.6" />
        </>
      )}
    </svg>
  )
}
