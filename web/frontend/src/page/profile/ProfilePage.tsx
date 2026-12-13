import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import type { UserStats } from '../../api'
import { api, errorKey } from '../../apiClient'
import { adminRoleKey } from '../../auth/roles'
import { useAuth } from '../../auth/useAuth'
import Badge from '../../components/badge/Badge'
import { formatCompact, formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './profile-page.module.css'

type StatsState = { status: 'loading' } | { status: 'ready', stats: UserStats } | { status: 'failed', error: TranslationKey }

// ProfilePage (/me) is the signed-in member's own page, opened from the
// user block at the bottom of the sidebar: who they are, their roles, a
// summary of their reading and writing, and room for a level system later.
export default function ProfilePage() {
  const { t, locale } = useI18n()
  const { user, isAuthor } = useAuth()
  const [stats, setStats] = useState<StatsState>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
    api.getMyStats()
      .then((response) => {
        if (!cancelled) setStats({ status: 'ready', stats: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setStats({ status: 'failed', error: errorKey(error) })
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
      <section className={styles.hero} aria-labelledby="profile-name">
        <span className={styles.avatar} aria-hidden="true">{user.displayName.slice(0, 1).toUpperCase()}</span>
        <div className={styles.identity}>
          <p className={styles.kicker}>{t('profile.kicker')}</p>
          <h2 id="profile-name" className={styles.name}>{user.displayName}</h2>
          <p className={styles.username}>@{user.username}</p>
          <div className={styles.badges}>
            <Badge tone="neutral">{t('roles.reader')}</Badge>
            {isAuthor && <Badge tone="accent">{t('roles.author')}</Badge>}
            {user.adminRole !== 'none' && <Badge tone="strong">{t(adminRoleKey(user.adminRole))}</Badge>}
          </div>
          <p className={styles.joined}>{t('profile.joined', { date: formatDate(user.createdAt, locale) })}</p>
        </div>
        <div className={styles.heroLinks}>
          {isAuthor && <Link to={`/authors/${encodeURIComponent(user.id)}`} className={styles.link}>{t('profile.publicPage')}</Link>}
          <Link to="/settings" className={styles.link}>{t('profile.settings')}</Link>
        </div>
      </section>

      {/* placeholder until the level system is designed */}
      <section className={styles.card} aria-labelledby="profile-level">
        <div className={styles.cardHead}>
          <h3 id="profile-level" className={styles.cardTitle}>{t('profile.level.title')}</h3>
          <Badge tone="muted">{t('profile.level.soon')}</Badge>
        </div>
        <div className={styles.levelTrack} aria-hidden="true"><span className={styles.levelFill} /></div>
        <p className={styles.muted}>{t('profile.level.body')}</p>
      </section>

      <section className={styles.card} aria-labelledby="profile-summary">
        <h3 id="profile-summary" className={styles.cardTitle}>{t('profile.summary.title')}</h3>
        {stats.status === 'loading' && <p className={styles.muted} role="status">{t('common.loading')}</p>}
        {stats.status === 'failed' && <p className={styles.error} role="alert">{t(stats.error)}</p>}
        {stats.status === 'ready' && (
          <>
            <h4 className={styles.groupTitle}>{t('profile.summary.reading')}</h4>
            <dl className={styles.stats}>
              <Stat label={t('home.reader.novels')} value={n(stats.stats.reader.novelsRead)} />
              <Stat label={t('home.reader.chapters')} value={n(stats.stats.reader.chaptersRead)} />
              <Stat label={t('home.reader.words')} value={c(stats.stats.reader.wordsRead)} title={n(stats.stats.reader.wordsRead)} />
              <Stat label={t('profile.summary.readingDays')} value={n(stats.stats.reader.readingDays)} />
            </dl>
            {stats.stats.author && (
              <>
                <h4 className={styles.groupTitle}>{t('profile.summary.writing')}</h4>
                <dl className={styles.stats}>
                  <Stat label={t('profile.summary.totalWords')} value={c(stats.stats.author.totalWords)} title={n(stats.stats.author.totalWords)} />
                  <Stat label={t('profile.summary.novels')} value={n(stats.stats.author.novelCount)} />
                  <Stat label={t('profile.summary.writingDays')} value={n(stats.stats.author.writingDays)} />
                  <Stat label={t('profile.summary.readers')} value={n(stats.stats.author.readers.uniqueReaders)} />
                </dl>
              </>
            )}
            <Link to="/" className={styles.more}>{t('profile.summary.more')}</Link>
          </>
        )}
      </section>
    </div>
  )
}

function Stat({ label, value, title }: { label: string, value: string, title?: string }) {
  return (
    <div className={styles.stat}>
      <dt className={styles.statLabel}>{label}</dt>
      <dd className={styles.statValue} title={title}>{value}</dd>
    </div>
  )
}
