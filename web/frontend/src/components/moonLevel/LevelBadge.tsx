import type { LevelSummary, LevelTrack } from '../../api'
import { useI18n } from '../../i18n/useI18n'
import MoonIcon from './MoonIcon'
import { headlineCount, headlineText } from './levelText'
import styles from './moon-level.module.css'

interface LevelBadgeProps {
  level: Pick<LevelSummary, 'headline'>
  // whose level it is; names it for screen readers and the tooltip
  track: LevelTrack
  // sm: next to an author name in lists; md: headers
  size?: 'sm' | 'md'
  // just the moon and the count; the color tells reader (neutral) from
  // author (accent) (the sidebar)
  compact?: boolean
  className?: string
}

// LevelBadge shows a level's headline tier: its moon and 「上弦月 3」 (or the
// count alone when compact), with the full text as tooltip and label.
export default function LevelBadge({ level, track, size = 'sm', compact = false, className }: LevelBadgeProps) {
  const { t, locale } = useI18n()
  const text = headlineText(level.headline, t, locale)
  const label = t('level.badgeLabel', { track: t(track === 'author' ? 'level.author' : 'level.reader'), level: text })
  return (
    <span
      className={`${styles.badge} ${styles[size]} ${track === 'author' ? styles.author : styles.reader} ${className ?? ''}`}
      role="img"
      aria-label={label}
      title={label}
    >
      <MoonIcon tier={level.headline.tier} size={size === 'md' ? 14 : 12} />
      <span className={styles.badgeText} aria-hidden="true">
        {compact ? headlineCount(level.headline, locale) : text}
      </span>
    </span>
  )
}
