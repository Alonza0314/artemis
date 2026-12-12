import Sidebar from '../../components/sidebar/Sidebar'
import { useI18n } from '../../i18n/useI18n'
import styles from './home-page.module.css'

export default function HomePage() {
  const { t } = useI18n()

  return (
    <div className={styles.layout}>
      <Sidebar />

      <main className={styles.content}>
        <header className={styles.banner}>
          <p className={styles.kicker}>{t('home.kicker')}</p>
          <h2 className={styles.title}>{t('home.title')}</h2>
          <p className={styles.subtitle}>{t('home.subtitle')}</p>
        </header>

        <section className={styles.cardGrid}>
          <article className={styles.card}>
            <h3>{t('home.novelsTitle')}</h3>
            <p>{t('home.novelsBody')}</p>
          </article>
          <article className={styles.card}>
            <h3>{t('home.chaptersTitle')}</h3>
            <p>{t('home.chaptersBody')}</p>
          </article>
        </section>
      </main>
    </div>
  )
}
