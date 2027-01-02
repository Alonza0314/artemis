import { useEffect } from 'react'
import { Link, NavLink } from 'react-router-dom'
import LanguageSwitcher from '../../components/languageSwitcher/LanguageSwitcher'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import { fillLegal, legalContent, legalPaths } from '../../legal/content'
import { useLegalInfo } from '../../legal/useLegalInfo'
import { useLegalVars } from '../../legal/useLegalVars'
import type { LegalDocumentKey } from '../../legal/types'
import styles from './legal-page.module.css'

const documentKeys: LegalDocumentKey[] = ['terms', 'privacy', 'copyright']

interface LegalPageProps {
  document: LegalDocumentKey
}

// LegalPage shows one legal document (terms of service, privacy policy,
// copyright notice). Visitors can read it too, so it has its own frame
// instead of the sidebar layout.
export default function LegalPage({ document: key }: LegalPageProps) {
  const { locale, t } = useI18n()
  const { user } = useAuth()
  const { info } = useLegalInfo()
  const vars = useLegalVars(info)
  const doc = legalContent[locale].documents[key]
  const fill = (text: string) => fillLegal(text, vars)

  // a new document starts at its top
  useEffect(() => {
    window.scrollTo(0, 0)
  }, [key])

  const home = user ? '/' : '/login'

  return (
    <div className={styles.page}>
      <header className={styles.topRow}>
        <Link to={home} className={styles.brand}>
          <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={28} height={28} />
          <span className={styles.wordmark}>{t('brand.name')}</span>
        </Link>
        <LanguageSwitcher />
      </header>

      <main className={styles.main}>
        <nav className={styles.tabs} aria-label={t('legal.nav')}>
          {documentKeys.map((k) => (
            <NavLink
              key={k}
              to={legalPaths[k]}
              className={({ isActive }) => (isActive ? `${styles.tab} ${styles.tabActive}` : styles.tab)}
            >
              {t(`legal.${k}`)}
            </NavLink>
          ))}
        </nav>

        <article className={styles.article}>
          <h1 className={styles.title}>{doc.title}</h1>
          {info && <p className={styles.meta}>{t('legal.effective', { date: info.version })}</p>}
          <p className={styles.summary}>{fill(doc.summary)}</p>

          {doc.sections.map((section) => (
            <section key={section.heading} className={styles.section}>
              <h2 className={styles.heading}>{section.heading}</h2>
              {section.body.map((block, i) => (typeof block === 'string'
                ? <p key={i} className={styles.paragraph}>{fill(block)}</p>
                : (
                    <ul key={i} className={styles.list}>
                      {block.list.map((item) => <li key={item}>{fill(item)}</li>)}
                    </ul>
                  )))}
            </section>
          ))}
        </article>

        <p className={styles.back}>
          <Link to={home}>{user ? t('legal.backHome', { brand: t('brand.name') }) : t('legal.backLogin')}</Link>
        </p>
      </main>
    </div>
  )
}
