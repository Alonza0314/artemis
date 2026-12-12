import { Link } from 'react-router-dom'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import styles from './home-page.module.css'

export default function HomePage() {
  const { t } = useI18n()
  const { user, isAuthor } = useAuth()

  return (
    <div className={styles.page}>
      <header className={styles.banner}>
        <p className={styles.kicker}>{t('home.kicker')}</p>
        {user && <p className={styles.greeting}>{t('home.greeting', { name: user.displayName })}</p>}
        <h2 className={styles.title}>{t('home.title')}</h2>
        <p className={styles.subtitle}>{t('home.subtitle')}</p>
      </header>

      {/* one door into each area; a reader is invited to open the author area */}
      <section className={styles.cardGrid}>
        {isAuthor ? (
          <Link to="/works" className={styles.card}>
            <p className={styles.cardKicker}>{t('home.authorKicker')}</p>
            <h3>{t('home.authorTitle')}</h3>
            <p>{t('home.authorBody')}</p>
          </Link>
        ) : (
          <Link to="/settings" className={`${styles.card} ${styles.cardInvite}`}>
            <p className={styles.cardKicker}>{t('home.authorKicker')}</p>
            <h3>{t('home.authorInviteTitle')}</h3>
            <p>{t('home.authorInviteBody')}</p>
          </Link>
        )}
        <Link to="/shelf" className={styles.card}>
          <p className={styles.cardKicker}>{t('home.readerKicker')}</p>
          <h3>{t('home.readerTitle')}</h3>
          <p>{t('home.readerBody')}</p>
        </Link>
      </section>
    </div>
  )
}
