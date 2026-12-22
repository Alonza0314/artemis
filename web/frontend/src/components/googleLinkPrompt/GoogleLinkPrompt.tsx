import { useEffect, useState } from 'react'
import { useLocation } from 'react-router-dom'
import { X } from 'lucide-react'
import Button from '../button/button'
import GoogleButton from '../googleButton/GoogleButton'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { goToGoogle, useGoogleEnabled } from '../../auth/google'
import { useI18n } from '../../i18n/useI18n'
import { useMaintenance } from '../../maintenance/useMaintenance'
import styles from './google-link-prompt.module.css'

// "later" hides the prompt for a week, "don't ask again" for good; both are
// remembered on this device, per account
const laterMs = 7 * 24 * 60 * 60 * 1000
const never = 'never'
const storageKey = (userId: string) => `artemis.googleLinkPrompt.${userId}`

function isDismissed(userId: string): boolean {
  try {
    const saved = window.localStorage.getItem(storageKey(userId))
    if (saved === null) return false
    if (saved === never) return true
    return Date.now() < Number(saved)
  } catch {
    return false
  }
}

function dismiss(userId: string, value: string) {
  try {
    window.localStorage.setItem(storageKey(userId), value)
  } catch {
    // private mode: hidden until the page reloads
  }
}

// GoogleLinkPrompt asks a member whose account has a password but no linked
// Google account to link one (Settings → 登入方式 does the same), so they
// sign in with Google later instead of making a second account through it.
// Only when the site offers Google sign-in; never on the settings page or
// while a maintenance notice is up (that one comes first).
export default function GoogleLinkPrompt() {
  const { t } = useI18n()
  const { user } = useAuth()
  const location = useLocation()
  const { status, locked } = useMaintenance()
  const googleEnabled = useGoogleEnabled()
  const [unlinked, setUnlinked] = useState(false)
  const [hidden, setHidden] = useState(() => (user ? isDismissed(user.id) : true))
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)
  const userId = user?.id
  const hasPassword = user?.hasPassword ?? false

  useEffect(() => {
    if (!googleEnabled || !userId || !hasPassword || hidden) return
    let cancelled = false
    api.getSignInMethods()
      .then((response) => {
        if (!cancelled) setUnlinked(!response.data.google)
      })
      .catch(() => {
        // no prompt; Settings still offers the link
      })
    return () => {
      cancelled = true
    }
  }, [googleEnabled, userId, hasPassword, hidden])

  const maintenanceNotice = locked || (status?.state !== undefined && status.state !== 'none')
  if (!user || !unlinked || hidden || maintenanceNotice || location.pathname === '/settings') return null

  const close = (value: string) => {
    dismiss(user.id, value)
    setHidden(true)
  }

  async function handleLink() {
    setBusy(true)
    setError(null)
    try {
      await goToGoogle(() => api.startGoogleLink())
    } catch (err: unknown) {
      setError(t(errorKey(err)))
      setBusy(false)
    }
  }

  return (
    <section className={styles.prompt} aria-labelledby="google-link-prompt-title" data-google-link-prompt>
      <div className={styles.head}>
        <h2 id="google-link-prompt-title" className={styles.title}>{t('googleLinkPrompt.title')}</h2>
        <Button
          variant="ghost"
          size="sm"
          icon={X}
          ariaLabel={t('googleLinkPrompt.later')}
          title={t('googleLinkPrompt.later')}
          onClick={() => close(String(Date.now() + laterMs))}
        />
      </div>
      <p className={styles.body}>{t('googleLinkPrompt.body')}</p>
      {error && <p className={styles.error} role="alert">{error}</p>}
      <GoogleButton onClick={handleLink} disabled={busy}>
        {busy ? t('settings.signIn.linking') : t('settings.signIn.link')}
      </GoogleButton>
      <div className={styles.actions}>
        <Button variant="ghost" size="sm" onClick={() => close(String(Date.now() + laterMs))}>
          {t('googleLinkPrompt.later')}
        </Button>
        <Button variant="ghost" size="sm" onClick={() => close(never)}>
          {t('googleLinkPrompt.never')}
        </Button>
      </div>
    </section>
  )
}
