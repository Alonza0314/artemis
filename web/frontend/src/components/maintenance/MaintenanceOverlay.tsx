import { useEffect, useRef } from 'react'
import { useNavigate } from 'react-router-dom'
import { ArrowRight, LoaderCircle } from 'lucide-react'
import Button from '../button/button'
import Icon from '../icon/Icon'
import { useI18n } from '../../i18n/useI18n'
import { useMaintenance } from '../../maintenance/useMaintenance'
import { formatClock } from '../../maintenance/time'
import styles from './maintenance.module.css'

interface Props {
  // a platform manager: offer the way to the version update page
  canManage: boolean
}

// MaintenanceOverlay covers the app while the platform is locked. The app
// stays mounted underneath (unsaved editor text stays in memory) and the
// overlay goes away by itself when the status says the lock is lifted.
export default function MaintenanceOverlay({ canManage }: Props) {
  const { t, locale } = useI18n()
  const navigate = useNavigate()
  const { status, checkedAt } = useMaintenance()
  const dialogRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    dialogRef.current?.focus()
  }, [])

  const message = status?.message?.trim()
  return (
    <div className={styles.overlay}>
      <div
        ref={dialogRef}
        className={styles.panel}
        role="alertdialog"
        aria-modal="true"
        aria-labelledby="maintenance-title"
        aria-describedby="maintenance-body"
        tabIndex={-1}
        data-maintenance-overlay
      >
        <img src="/artemis-icon-192.png" alt={t('brand.name')} width={56} height={56} className={styles.logo} />
        <h1 id="maintenance-title" className={styles.overlayTitle}>{t('maintenance.overlay.title')}</h1>
        <div id="maintenance-body" className={styles.overlayBody}>
          <p>{t('maintenance.overlay.body')}</p>
          {message && <p className={styles.message}>{message}</p>}
          <p>{t('maintenance.overlay.resume')}</p>
        </div>
        <p className={styles.checking} aria-live="polite">
          <Icon icon={LoaderCircle} size={14} className={styles.spin} />
          {checkedAt !== null && t('maintenance.overlay.checking', { time: formatClock(checkedAt, locale) })}
        </p>
        {canManage && (
          <Button icon={ArrowRight} onClick={() => navigate('/admin/maintenance')}>
            {t('maintenance.overlay.manage')}
          </Button>
        )}
      </div>
    </div>
  )
}
