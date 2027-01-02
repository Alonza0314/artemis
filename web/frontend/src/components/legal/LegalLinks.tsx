import { Link } from 'react-router-dom'
import { useI18n } from '../../i18n/useI18n'
import { legalPaths } from '../../legal/content'
import styles from './legal.module.css'

interface LegalLinksProps {
  className?: string
}

// LegalLinks is the row of links to the terms of service, the privacy
// policy and the copyright notice.
export default function LegalLinks({ className }: LegalLinksProps) {
  const { t } = useI18n()
  return (
    <nav className={className ? `${styles.links} ${className}` : styles.links} aria-label={t('legal.nav')}>
      <Link to={legalPaths.terms}>{t('legal.terms')}</Link>
      <Link to={legalPaths.privacy}>{t('legal.privacy')}</Link>
      <Link to={legalPaths.copyright}>{t('legal.copyright')}</Link>
    </nav>
  )
}
