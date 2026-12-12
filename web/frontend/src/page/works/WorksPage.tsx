import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { ErrorCode } from '../../api'
import ComingSoon from '../../components/comingSoon/ComingSoon'
import { api, errorCode } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import styles from './works-page.module.css'

// author area: the member's own novels
export default function WorksPage() {
  const { t } = useI18n()
  // true only once the server said there's no profile yet; any other
  // failure just leaves the hint out
  const [needsProfile, setNeedsProfile] = useState(false)

  useEffect(() => {
    let cancelled = false
    api.getMyAuthorProfile().catch((error: unknown) => {
      if (!cancelled && errorCode(error) === ErrorCode.AuthorProfileNotFound) setNeedsProfile(true)
    })
    return () => {
      cancelled = true
    }
  }, [])

  return (
    <ComingSoon kicker="sidebar.groups.author" title="works.title" body="works.body">
      {needsProfile && (
        <Link to="/author/profile" className={styles.hint}>
          <span className={styles.hintTitle}>{t('works.profileHint.title')}</span>
          <span className={styles.hintBody}>{t('works.profileHint.body')}</span>
          <span className={styles.hintAction}>{t('works.profileHint.action')}</span>
        </Link>
      )}
    </ComingSoon>
  )
}
