import type { Level } from '../../api'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import MoonIcon from './MoonIcon'
import { levelTiers, tierKey } from './levelText'
import styles from './moon-level.module.css'

interface LevelBreakdownProps {
  level: Pick<Level, 'points' | 'tiers' | 'progress'>
}

// LevelBreakdown shows all five tiers with their counts (月冠 as × N), the
// total moonlight and the progress bar to the next 新月.
export default function LevelBreakdown({ level }: LevelBreakdownProps) {
  const { t, locale } = useI18n()
  const { progress } = level
  const left = progress.perMoon - progress.points
  return (
    <div className={styles.breakdown}>
      <ol className={styles.tiers} aria-label={t('level.breakdown')}>
        {levelTiers.map((tier) => {
          const count = level.tiers[tier]
          return (
            <li key={tier} className={`${styles.tier} ${count > 0 ? styles.tierEarned : ''}`}>
              <MoonIcon tier={tier} size={24} />
              <span className={styles.tierName}>{t(tierKey(tier))}</span>
              <span className={styles.tierCount}>
                {tier === 'crown' && count > 0 ? t('level.crownCount', { count: formatNumber(count, locale) }) : formatNumber(count, locale)}
              </span>
            </li>
          )
        })}
      </ol>
      <div className={styles.progress}>
        <div
          className={styles.track}
          role="progressbar"
          aria-label={t('level.progress')}
          aria-valuemin={0}
          aria-valuemax={progress.perMoon}
          aria-valuenow={progress.points}
          aria-valuetext={t('level.toNext', { points: formatNumber(left, locale) })}
        >
          <span className={styles.fill} style={{ width: `${(progress.points / progress.perMoon) * 100}%` }} />
        </div>
        <p className={styles.progressText}>
          <span>{t('level.toNext', { points: formatNumber(left, locale) })}</span>
          <span className={styles.total}>{t('level.points', { points: formatNumber(level.points, locale) })}</span>
        </p>
      </div>
    </div>
  )
}
