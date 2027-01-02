import { useState } from 'react'
import { Star, X } from 'lucide-react'
import type { NovelRating } from '../../api'
import { api, errorKey } from '../../apiClient'
import { useNotifications } from '../../hooks/useNotifications'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import Card from '../card/Card'
import Icon from '../icon/Icon'
import NotificationContainer from '../notifications/NotificationContainer'
import { formatAverage } from './formatAverage'
import Stars from './Stars'
import styles from './rating.module.css'

interface RatingPanelProps {
  novelId: string
  rating: NovelRating
  // the novel's author sees the rating but cannot rate
  isAuthor: boolean
  onChange: (rating: NovelRating) => void
}

const values = [1, 2, 3, 4, 5] as const
const wordKeys: Record<number, TranslationKey> = {
  1: 'rating.words.one',
  2: 'rating.words.two',
  3: 'rating.words.three',
  4: 'rating.words.four',
  5: 'rating.words.five',
}

// RatingPanel is the 評分 card of a novel page: the average with its stars,
// how many gave each value, and the member's own rating (five star buttons
// and 取消評分). The author of the novel and members who have not read a
// chapter yet see why they cannot rate instead.
export default function RatingPanel({ novelId, rating, isAuthor, onChange }: RatingPanelProps) {
  const { t, locale } = useI18n()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const [hover, setHover] = useState(0)
  const [saving, setSaving] = useState(false)
  const shown = hover || rating.myRating
  const max = Math.max(1, ...rating.stars)

  const save = async (stars: number) => {
    if (saving) return
    setSaving(true)
    try {
      const response = stars === 0 ? await api.unrateNovel(novelId) : await api.rateNovel(novelId, { stars })
      onChange(response.data)
      if (stars !== 0 && rating.myRating === 0) addSuccess(t('rating.saved'))
    } catch (error) {
      addError(t(errorKey(error)))
    } finally {
      setSaving(false)
      setHover(0)
    }
  }

  return (
    <Card title={t('rating.title')} titleId="read-rating">
      <div className={styles.panel}>
        <div className={styles.summary}>
          <p className={styles.average}>
            <span className={styles.srOnly}>{t('rating.average')} </span>
            {rating.count > 0 ? formatAverage(rating.average, locale) : '–'}
            <span className={styles.outOf}>{t('rating.outOf')}</span>
          </p>
          <Stars value={rating.average} size={18} />
          <p className={styles.count}>{t('rating.count', { count: formatNumber(rating.count, locale) })}</p>
        </div>

        <ol className={styles.bars} aria-label={t('rating.distribution')}>
          {[...values].reverse().map((v) => {
            const n = rating.stars[v - 1] ?? 0
            return (
              <li key={v} className={styles.bar}>
                <span className={styles.barLabel} aria-hidden="true">
                  {formatNumber(v, locale)}
                  <Icon icon={Star} size={12} />
                </span>
                <span className={styles.barTrack} aria-hidden="true">
                  <span className={styles.barFill} style={{ width: `${(n / max) * 100}%` }} />
                </span>
                <span className={styles.barCount}>
                  <span className={styles.srOnly}>{t('rating.bar', { stars: formatNumber(v, locale), count: formatNumber(n, locale) })}</span>
                  <span aria-hidden="true">{formatNumber(n, locale)}</span>
                </span>
              </li>
            )
          })}
        </ol>

        <div className={styles.mine}>
          <p className={styles.mineTitle} id="read-rating-mine">{t('rating.mine')}</p>
          {isAuthor && <p className={styles.hint}>{t('rating.ownNovel')}</p>}
          {!isAuthor && !rating.canRate && <p className={styles.hint}>{t('rating.needsReading')}</p>}
          {!isAuthor && rating.canRate && (
            <>
              <div
                className={styles.picker}
                role="radiogroup"
                aria-labelledby="read-rating-mine"
                onMouseLeave={() => setHover(0)}
              >
                {values.map((v) => (
                  <button
                    key={v}
                    type="button"
                    role="radio"
                    aria-checked={rating.myRating === v}
                    aria-label={t('rating.pick', { stars: formatNumber(v, locale) })}
                    className={`${styles.pick} ${v <= shown ? styles.pickOn : ''}`}
                    disabled={saving}
                    onMouseEnter={() => setHover(v)}
                    onFocus={() => setHover(v)}
                    onBlur={() => setHover(0)}
                    onClick={() => void save(v)}
                  >
                    <Star size={26} strokeWidth={1.75} aria-hidden="true" focusable="false" />
                  </button>
                ))}
              </div>
              <p className={styles.word} aria-live="polite">
                {shown > 0 ? `${t('rating.starsLabel', { stars: formatNumber(shown, locale) })} · ${t(wordKeys[shown])}` : '\u00a0'}
              </p>
              {rating.myRating > 0 && (
                <button type="button" className={styles.clear} disabled={saving} onClick={() => void save(0)}>
                  <Icon icon={X} size={14} />
                  {t('rating.clear')}
                </button>
              )}
            </>
          )}
        </div>
      </div>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
    </Card>
  )
}
