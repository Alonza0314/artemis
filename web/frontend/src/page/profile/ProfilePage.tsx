import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { CalendarDays, ExternalLink, Settings } from 'lucide-react'
import type { UserLevels } from '../../api'
import { api, errorKey } from '../../apiClient'
import { adminRoleKey } from '../../auth/roles'
import { useAuth } from '../../auth/useAuth'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import Icon from '../../components/icon/Icon'
import { formatDate } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import LevelCard from './LevelCard'
import styles from './profile-page.module.css'

type LevelsState = { status: 'loading' } | { status: 'ready', levels: UserLevels } | { status: 'failed', error: TranslationKey }

// ProfilePage (/me) is the signed-in member's own page, opened from the
// user block at the bottom of the sidebar: who they are, their roles and
// their author and reader levels.
export default function ProfilePage() {
  const { t, locale } = useI18n()
  const { user, isAuthor } = useAuth()
  const [levels, setLevels] = useState<LevelsState>({ status: 'loading' })

  useEffect(() => {
    let cancelled = false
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

      <section className={styles.levels} aria-labelledby="profile-levels">
        <div className={styles.levelsHeader}>
          <h2 id="profile-levels" className={styles.levelsTitle}>{t('profile.level.title')}</h2>
          <p className={styles.muted}>{t('profile.level.description')}</p>
        </div>
        {levels.status === 'loading' && <p className={styles.muted} role="status">{t('common.loading')}</p>}
        {levels.status === 'failed' && <p className={styles.error} role="alert">{t(levels.error)}</p>}
        {levels.status === 'ready' && (
          <div className={styles.levelCards}>
            {levels.levels.author && <LevelCard level={levels.levels.author} />}
            <LevelCard level={levels.levels.reader} />
          </div>
        )}
      </section>
    </div>
  )
}
