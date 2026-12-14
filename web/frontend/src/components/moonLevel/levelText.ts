import type { LevelHeadline, LevelTier } from '../../api'
import { formatNumber } from '../../i18n/format'
import type { Locale } from '../../i18n/locales'
import type { TFunction, TranslationKey } from '../../i18n/types'

// the tiers in order, each worth 10 of the one before
export const levelTiers: LevelTier[] = ['newMoon', 'lastQuarter', 'firstQuarter', 'fullMoon', 'crown']

export function tierKey(tier: LevelTier): TranslationKey {
  return `level.tiers.${tier}`
}

// headlineText is the level in words: 「上弦月 3」, 「月冠 ×2」, or 「剛起步」
// before the first 新月.
// before the first 新月.
export function headlineText(headline: LevelHeadline, t: TFunction, locale: Locale): string {
  if (headline.count === 0) return t('level.justStarted')
  const params = { tier: t(tierKey(headline.tier)), count: formatNumber(headline.count, locale) }
  return headline.tier === 'crown' ? t('level.crownHeadline', params) : t('level.headline', params)
}

// headlineCount is the short form for tight places, next to the moon: 「3」.
export function headlineCount(headline: LevelHeadline, locale: Locale): string {
  const count = formatNumber(headline.count, locale)
  return count
}
