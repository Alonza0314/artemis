import Sidebar from '../../components/sidebar/Sidebar'
import styles from './home-page.module.css'

export default function HomePage() {
  return (
    <div className={styles.layout}>
      <Sidebar />

      <main className={styles.content}>
        <header className={styles.banner}>
          <p className={styles.kicker}>Home</p>
          <h2 className={styles.title}>Tonight, write the next page.</h2>
          <p className={styles.subtitle}>Your stories, chapters and drafts in one place.</p>
        </header>

        <section className={styles.cardGrid}>
          <article className={styles.card}>
            <h3>My Novels</h3>
            <p>Your novels will be listed here.</p>
          </article>
          <article className={styles.card}>
            <h3>Recent Chapters</h3>
            <p>Pick up where you left off.</p>
          </article>
        </section>
      </main>
    </div>
  )
}
