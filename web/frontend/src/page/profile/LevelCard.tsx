import { useState } from 'react'
import { ChevronDown, ChevronRight, ChevronUp } from 'lucide-react'
import type { Level, LevelGain } from '../../api'
import Button from '../../components/button/button'
import Card from '../../components/card/Card'
import Icon from '../../components/icon/Icon'
import LevelBadge from '../../components/moonLevel/LevelBadge'
import LevelBreakdown from '../../components/moonLevel/LevelBreakdown'
import { formatDate, formatDay, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TFunction, TranslationKey } from '../../i18n/types'
import styles from './profile-page.module.css'

// gainText describes one source of moonlight: 「讀完《書名》第3章」, 「閱讀日」…
// Titles are missing when the novel or chapter is gone.
function gainText(gain: LevelGain, t: TFunction): string {
  const novel = gain.ref?.novelTitle
  const chapter = gain.ref?.chapterTitle
  const titled = (full: TranslationKey, novelOnly: TranslationKey, unknown: TranslationKey) => {
    if (novel && chapter) return t(full, { novel, chapter })
    if (novel) return t(novelOnly, { novel })
    return t(unknown)
  }
  switch (gain.kind) {
    case 'read': return titled('level.gain.read', 'level.gain.readNovel', 'level.gain.readUnknown')
    case 'pub': return titled('level.gain.pub', 'level.gain.pubNovel', 'level.gain.pubUnknown')
    case 'approve': return titled('level.gain.approve', 'level.gain.approveNovel', 'level.gain.approveUnknown')
    case 'listed': return novel ? t('level.gain.listed', { novel }) : t('level.gain.listedUnknown')
    case 'reader': return novel ? t('level.gain.reader', { novel }) : t('level.gain.readerUnknown')
    case 'rday': return t('level.gain.rday')
    case 'rstreak': return t('level.gain.rstreak')
    case 'wday': return t('level.gain.wday')
  }
}

// how many recent gains show before "show all"
const recentShown = 5

const howTo: Record<Level['track'], TranslationKey[]> = {
  reader: ['level.howTo.reader.read', 'level.howTo.reader.day', 'level.howTo.reader.streak'],
  author: ['level.howTo.author.pub', 'level.howTo.author.approve', 'level.howTo.author.listed', 'level.howTo.author.reader', 'level.howTo.author.day'],
}

interface LevelCardProps {
  level: Level
}

// LevelCard is one level of the member on their own page: the breakdown,
// the recent moonlight and how to earn more.
export default function LevelCard({ level }: LevelCardProps) {
  const { t, locale } = useI18n()
  const title = t(level.track === 'author' ? 'level.author' : 'level.reader')
  const titleId = `profile-level-${level.track}`
  const [allRecent, setAllRecent] = useState(false)
  const recent = allRecent ? level.recent : level.recent.slice(0, recentShown)
  return (
    <Card
      title={title}
      titleId={titleId}
      headingLevel={3}
      actions={<LevelBadge level={level} track={level.track} size="md" />}
    >
      <div className={styles.levelBody}>
        <LevelBreakdown level={level} />

        <div className={styles.levelSection}>
          <h4 className={styles.groupTitle}>{t('level.recent.title')}</h4>
          {level.recent.length === 0 ? (
            <p className={styles.muted}>{t('level.recent.empty')}</p>
          ) : (
            <ul className={styles.gains}>
              {recent.map((gain, index) => {
                const date = gain.ref?.date ? formatDay(gain.ref.date, locale) : formatDate(gain.at, locale)
                return (
                  <li key={`${gain.kind}-${gain.at}-${index}`} className={styles.gain}>
                    <span className={styles.gainText}>{gainText(gain, t)}</span>
                    <time className={styles.gainDate} dateTime={gain.ref?.date ?? gain.at}>{date}</time>
                    <span className={styles.gainPoints}>{t('level.recent.points', { points: formatNumber(gain.points, locale) })}</span>
                  </li>
                )
              })}
            </ul>
          )}
          {level.recent.length > recentShown && (
            <div>
              <Button
                variant="ghost"
                size="sm"
                icon={allRecent ? ChevronUp : ChevronDown}
                onClick={() => setAllRecent((v) => !v)}
              >
                {allRecent ? t('level.recent.less') : t('level.recent.all', { count: level.recent.length })}
              </Button>
            </div>
          )}
        </div>

        <details className={styles.howTo}>
          <summary className={styles.howToSummary}>
            <Icon icon={ChevronRight} size={14} className={styles.howToChevron} />
            {t('level.howTo.title')}
          </summary>
          <div className={styles.howToBody}>
            <ul className={styles.howToList}>
              {howTo[level.track].map((key) => <li key={key}>{t(key)}</li>)}
            </ul>
            {level.track === 'author' && <p className={styles.howToNote}>{t('level.howTo.author.note')}</p>}
            <p className={styles.howToNote}>{t('level.howTo.once')}</p>
            <p className={styles.howToNote}>{t('level.howTo.tiers')}</p>
          </div>
        </details>
      </div>
    </Card>
  )
}
