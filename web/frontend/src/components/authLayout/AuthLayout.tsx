import type { ReactNode } from 'react'
import LanguageSwitcher from '../languageSwitcher/LanguageSwitcher'
import LegalLinks from '../legal/LegalLinks'
import { useI18n } from '../../i18n/useI18n'
import styles from './auth-layout.module.css'

interface AuthLayoutProps {
  title: string
  subtitle: string
  // the form
  children: ReactNode
  // the "already have an account? / new here?" line under the form
  switchLink?: ReactNode
}

// AuthLayout is the frame of the signed-out pages (login, register): a
// split screen with the brand, language switcher and form on white on the
// left, and on wide screens a brand panel with the key visual on the right.
export default function AuthLayout({ title, subtitle, children, switchLink }: AuthLayoutProps) {
  const { t } = useI18n()

  return (
    <div className={styles.page}>
      <main className={styles.panel}>
        <div className={styles.topRow}>
          <div className={styles.brand}>
            <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={28} height={28} />
            <span className={styles.wordmark}>{t('brand.name')}</span>
          </div>
          {/* signed-out visitors have no Settings page, so the switcher lives here */}
          <LanguageSwitcher />
        </div>

        <div className={styles.formWrap}>
          <div className={styles.headerBlock}>
            <h1 className={styles.title}>{title}</h1>
            <p className={styles.subtitle}>{subtitle}</p>
          </div>

          {children}

          {switchLink && <p className={styles.switchLink}>{switchLink}</p>}
        </div>

        <div className={styles.footer}>
          <p className={styles.footnote}>{t('auth.copyright', { year: new Date().getFullYear(), name: t('brand.name') })}</p>
          <LegalLinks />
        </div>
      </main>

      <aside className={styles.hero} aria-hidden="true">
        <div className={styles.heroArt} />
        <div className={styles.heroText}>
          <p className={styles.heroBrand}>{t('brand.name')}</p>
          <p className={styles.heroLine}>{t('login.footnote')}</p>
        </div>
      </aside>
    </div>
  )
}
