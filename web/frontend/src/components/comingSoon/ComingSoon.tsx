import type { ReactNode } from 'react'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './coming-soon.module.css'

interface ComingSoonProps {
  // area heading above the title, e.g. "sidebar.groups.author"
  kicker?: TranslationKey
  title: TranslationKey
  body: TranslationKey
  // shown between the title and the placeholder card (e.g. a setup hint)
  children?: ReactNode
}

// ComingSoon is the placeholder of a page whose feature isn't built yet.
export default function ComingSoon({ kicker, title, body, children }: ComingSoonProps) {
  const { t } = useI18n()

  return (
    <section className={styles.wrap}>
      <header className={styles.header}>
        {kicker && <p className={styles.kicker}>{t(kicker)}</p>}
        <h2 className={styles.title}>{t(title)}</h2>
      </header>

      {children}

      <div className={styles.card}>
        <span className={styles.badge}>{t('common.comingSoon')}</span>
        <p className={styles.body}>{t(body)}</p>
      </div>
    </section>
  )
}
