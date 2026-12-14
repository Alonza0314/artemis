import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ArrowRight, BookOpen, CalendarCheck, CalendarDays, ExternalLink, FileText, Library, Settings, Type, Users } from 'lucide-react'
import type { UserLevels, UserStats } from '../../api'
import { api, errorKey } from '../../apiClient'
import { adminRoleKey } from '../../auth/roles'
import { useAuth } from '../../auth/useAuth'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import Card from '../../components/card/Card'
import Icon from '../../components/icon/Icon'
import StatGrid from '../../components/statTile/StatGrid'
import StatTile from '../../components/statTile/StatTile'
import { formatCompact, formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import LevelCard from './LevelCard'
import styles from './profile-page.module.css'

type StatsState = { status: 'loading' } | { status: 'ready', stats: UserStats } | { status: 'failed', error: TranslationKey }
type LevelsState = { status: 'loading' } | { status: 'ready', levels: UserLevels } | { status: 'failed', error: TranslationKey }

// ProfilePage (/me) is the signed-in member's own page, opened from the
// user block at the bottom of the sidebar: who they are, their roles, a
// summary of their reading and writing, and their reader and author levels.
export default function ProfilePage() {
  const { t, locale } = useI18n()
  const { user, isAuthor } = useAuth()
  const [stats, setStats] = useState<StatsState>({ status: 'loading' })
  const [levels, setLevels] = useState<LevelsState>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    api.getMyStats()
      .then((response) => {
        if (!cancelled) setStats({ status: 'ready', stats: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setStats({ status: 'failed', error: errorKey(error) })
      })
    api.getMyLevels()
      .then((response) => {
        if (!cancelled) setLevels({ status: 'ready', levels: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setLevels({ status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [])

  if (!user) return null
  const c = (v: number) => formatCompact(v, locale)
  const n = (v: number) => formatNumber(v, locale)

  return (
    <div className={styles.page}>
      <header className={styles.hero}>
        <span className={styles.avatar} aria-hidden="true">{[...user.displayName][0]?.toUpperCase()}</span>
        <div className={styles.identity}>
          <h1 className={styles.name}>{user.displayName}</h1>
          <p className={styles.meta}>
            <span>@{user.username}</span>
            <span className={styles.dot} aria-hidden="true">·</span>
            <span className={styles.joined}>
              <Icon icon={CalendarDays} size={14} />
              {t('profile.joined', { date: formatDate(user.createdAt, locale) })}
            </span>
          </p>
          <div className={styles.badges}>
            <Badge tone="neutral">{t('roles.reader')}</Badge>
            {isAuthor && <Badge tone="accent">{t('roles.author')}</Badge>}
            {user.adminRole !== 'none' && <Badge tone="strong">{t(adminRoleKey(user.adminRole))}</Badge>}
          </div>
        </div>
        <div className={styles.heroActions}>
          {isAuthor && (
            <Link to={`/authors/${encodeURIComponent(user.id)}`} className={buttonClassName({ variant: 'secondary' })}>
              <Icon icon={ExternalLink} />
              {t('profile.publicPage')}
            </Link>
          )}
          <Link to="/settings" className={buttonClassName({ variant: 'secondary' })}>
            <Icon icon={Settings} />
            {t('profile.settings')}
          </Link>
        </div>
      </header>

      <Card
        title={t('profile.summary.title')}
        titleId="profile-summary"
        actions={stats.status === 'ready' ? (
          <Link to="/" className={styles.more}>
            {t('profile.summary.more')}
            <Icon icon={ArrowRight} size={14} />
          </Link>
        ) : undefined}
      >
        {stats.status === 'loading' && <p className={styles.muted} role="status">{t('common.loading')}</p>}
        {stats.status === 'failed' && <p className={styles.error} role="alert">{t(stats.error)}</p>}
        {stats.status === 'ready' && (
          <div className={styles.groups}>
            <div className={styles.group}>
              <h3 className={styles.groupTitle}>{t('profile.summary.reading')}</h3>
              <StatGrid variant="plain" label={t('profile.summary.reading')}>
                <StatTile icon={BookOpen} label={t('home.reader.novels')} value={n(stats.stats.reader.novelsRead)} />
                <StatTile icon={FileText} label={t('home.reader.chapters')} value={n(stats.stats.reader.chaptersRead)} />
                <StatTile icon={Type} label={t('home.reader.words')} value={c(stats.stats.reader.wordsRead)} title={n(stats.stats.reader.wordsRead)} />
                <StatTile icon={CalendarCheck} label={t('profile.summary.readingDays')} value={n(stats.stats.reader.readingDays)} />
              </StatGrid>
            </div>
            {stats.stats.author && (
              <div className={styles.group}>
                <h3 className={styles.groupTitle}>{t('profile.summary.writing')}</h3>
                <StatGrid variant="plain" label={t('profile.summary.writing')}>
                  <StatTile icon={Type} label={t('profile.summary.totalWords')} value={c(stats.stats.author.totalWords)} title={n(stats.stats.author.totalWords)} />
                  <StatTile icon={Library} label={t('profile.summary.novels')} value={n(stats.stats.author.novelCount)} />
                  <StatTile icon={CalendarCheck} label={t('profile.summary.writingDays')} value={n(stats.stats.author.writingDays)} />
                  <StatTile icon={Users} label={t('profile.summary.readers')} value={n(stats.stats.author.readers.uniqueReaders)} />
                </StatGrid>
              </div>
            )}
          </div>
        )}
      </Card>

      <section className={styles.levels} aria-labelledby="profile-levels">
        <div className={styles.levelsHeader}>
          <h2 id="profile-levels" className={styles.levelsTitle}>{t('profile.level.title')}</h2>
          <p className={styles.muted}>{t('profile.level.description')}</p>
        </div>
        {levels.status === 'loading' && <p className={styles.muted} role="status">{t('common.loading')}</p>}
        {levels.status === 'failed' && <p className={styles.error} role="alert">{t(levels.error)}</p>}
        {levels.status === 'ready' && (
          <div className={styles.levelCards}>
            <LevelCard level={levels.levels.reader} />
            {levels.levels.author && <LevelCard level={levels.levels.author} />}
          </div>
        )}
      </section>
    </div>
  )
}
