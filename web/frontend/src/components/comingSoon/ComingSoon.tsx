import type { ReactNode } from 'react'
import { Hourglass } from 'lucide-react'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import PageHeader from '../pageHeader/PageHeader'
import EmptyState from '../emptyState/EmptyState'
import styles from './coming-soon.module.css'

interface ComingSoonProps {
  // legacy: the area name above the title; no longer shown (the sidebar
  // says where you are)
  kicker?: TranslationKey
  title: TranslationKey
  body: TranslationKey
  // shown between the title and the placeholder (e.g. a setup hint)
  children?: ReactNode
}

// ComingSoon is the placeholder of a page whose feature isn't built yet.
export default function ComingSoon({ title, body, children }: ComingSoonProps) {
  const { t } = useI18n()

  return (
    <section className={styles.wrap}>
      <PageHeader title={t(title)} />
      {children}
      <EmptyState icon={Hourglass} title={t('common.comingSoon')} description={t(body)} />
    </section>
  )
}
