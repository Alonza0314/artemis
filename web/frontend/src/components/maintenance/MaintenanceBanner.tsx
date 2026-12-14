import { useState } from 'react'
import { CalendarClock, CircleCheck, RotateCw, X } from 'lucide-react'
import Button from '../button/button'
import Icon from '../icon/Icon'
import { useI18n } from '../../i18n/useI18n'
import { dismissResumed } from '../../maintenance/maintenanceStore'
import { useMaintenance, useNow } from '../../maintenance/useMaintenance'
import { formatCountdown, formatDateTime } from '../../maintenance/time'
import styles from './maintenance.module.css'

const dismissKey = 'artemis.maintenanceBannerDismissed'
const hour = 60 * 60 * 1000

function readDismissed(): string | null {
  try {
    return window.localStorage.getItem(dismissKey)
  } catch {
    return null
  }
}

// MaintenanceBanner tells every member about a scheduled lock (time, a
// countdown in the last hour, the manager's message), dismissible per
// schedule: it comes back when the time changes. After the platform comes
// back it offers a reload instead.
export default function MaintenanceBanner() {
  const { t, locale } = useI18n()
  const { status, locked, clockOffset, resumed } = useMaintenance()
  const [dismissed, setDismissed] = useState(readDismissed)

  const scheduled = !locked && status?.state === 'scheduled' && status.startsAt ? status.startsAt : null
  const startsAtMs = scheduled ? Date.parse(scheduled) : NaN
  const now = useNow(1000, scheduled !== null) + clockOffset
  const remaining = startsAtMs - now
  const showCountdown = remaining > 0 && remaining < hour

  if (scheduled && dismissed !== scheduled) {
    const message = status?.message?.trim()
    const dismiss = () => {
      try {
        window.localStorage.setItem(dismissKey, scheduled)
      } catch {
        // private mode: hidden until the page reloads
      }
      setDismissed(scheduled)
    }
    return (
      <div className={styles.banner} role="status" data-maintenance-banner>
        <Icon icon={CalendarClock} className={styles.bannerIcon} />
        <div className={styles.bannerText}>
          <p className={styles.bannerTitle}>{t('maintenance.banner.title')}</p>
          <p>{t('maintenance.banner.body', { time: formatDateTime(scheduled, locale) })}</p>
          {message && <p className={styles.bannerMessage}>{message}</p>}
          {showCountdown && (
            <p className={styles.countdown}>{t('maintenance.banner.countdown', { time: formatCountdown(remaining, t) })}</p>
          )}
        </div>
        <Button variant="ghost" size="sm" icon={X} ariaLabel={t('maintenance.banner.dismiss')} title={t('maintenance.banner.dismiss')} onClick={dismiss} />
      </div>
    )
  }

  if (resumed && !locked) {
    return (
      <div className={`${styles.banner} ${styles.resumed}`} role="status" data-maintenance-resumed>
        <Icon icon={CircleCheck} className={styles.resumedIcon} />
        <div className={styles.bannerText}>
          <p>{t('maintenance.resumed.body')}</p>
        </div>
        <div className={styles.bannerActions}>
          <Button variant="secondary" size="sm" icon={RotateCw} onClick={() => window.location.reload()}>
            {t('maintenance.resumed.reload')}
          </Button>
          <Button variant="ghost" size="sm" icon={X} ariaLabel={t('maintenance.resumed.dismiss')} title={t('maintenance.resumed.dismiss')} onClick={dismissResumed} />
        </div>
      </div>
    )
  }

  return null
}
