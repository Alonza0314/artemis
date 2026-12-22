import { useState } from 'react'
import { api, errorKey } from '../../apiClient'
import { goToGoogle, useGoogleEnabled } from '../../auth/google'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import GoogleButton from './GoogleButton'
import styles from './google-button.module.css'

interface GoogleSignInProps {
  // the button's label (sign in or sign up: the flow is the same, a new
  // Google account is asked before an account is made)
  label: TranslationKey
  onError: (message: string) => void
}

// GoogleSignIn is the "or" line and the Google button under the sign-in and
// sign-up forms; nothing when the site has no Google sign-in.
export default function GoogleSignIn({ label, onError }: GoogleSignInProps) {
  const { t } = useI18n()
  const enabled = useGoogleEnabled()
  const [starting, setStarting] = useState(false)
  if (!enabled) return null

  async function start() {
    setStarting(true)
    try {
      await goToGoogle(() => api.startGoogleSignIn())
    } catch (error: unknown) {
      onError(t(errorKey(error)))
      setStarting(false)
    }
  }

  return (
    <>
      <div className={styles.divider}>{t('login.or')}</div>
      <GoogleButton onClick={start} disabled={starting}>
        {starting ? t('login.googleStarting') : t(label)}
      </GoogleButton>
    </>
  )
}
