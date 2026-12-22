import { useEffect, useRef, useState, type FormEvent } from 'react'
import { Link, useNavigate, useSearchParams } from 'react-router-dom'
import { Info } from 'lucide-react'
import Button from '../../components/button/button'
import Icon from '../../components/icon/Icon'
import AuthLayout from '../../components/authLayout/AuthLayout'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, codeKey, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import form from '../../components/form/form.module.css'
import styles from './google-auth-page.module.css'

type Step =
  | { kind: 'working' }
  | { kind: 'failed', message: TranslationKey }
  | { kind: 'signup', email: string }

// GoogleAuthPage finishes a Google sign-in: Google sent the browser back to
// the backend, which redirects here (with ?error= when it failed already).
// A linked Google account signs in, a link from Settings is made, and a
// Google account linked to no account is offered a new account: nothing is
// created until the member picks a username and confirms. See
// docs/accounts.md#google-sign-in.
export default function GoogleAuthPage() {
  const { t } = useI18n()
  const { user, setSession } = useAuth()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const errorParam = params.get('error')
  const [step, setStep] = useState<Step>(() => (errorParam ? { kind: 'failed', message: codeKey(errorParam) } : { kind: 'working' }))
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [busy, setBusy] = useState(false)
  const { errors, successes, addError, removeNotification } = useNotifications()
  // the result is used up by the first call: never send it twice (React's
  // development mode runs effects twice)
  const completing = useRef(false)

  useEffect(() => {
    if (errorParam || completing.current) return
    completing.current = true
    api.completeGoogleSignIn()
      .then((response) => {
        const result = response.data
        if (result.result === 'signedIn' && result.user) {
          setSession(result.user)
          navigate('/', { replace: true })
        } else if (result.result === 'linked') {
          navigate('/settings?google=linked', { replace: true })
        } else {
          setStep({ kind: 'signup', email: result.email ?? '' })
        }
      })
      .catch((error: unknown) => setStep({ kind: 'failed', message: errorKey(error) }))
  }, [errorParam, navigate, setSession])

  async function handleCreate(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setBusy(true)
    try {
      const response = await api.googleSignup({
        username: username.trim(),
        displayName: displayName.trim() || undefined,
      })
      setSession(response.data.user)
      navigate('/', { replace: true })
    } catch (error: unknown) {
      addError(t(errorKey(error)))
      setBusy(false)
    }
  }

  async function handleExisting() {
    setBusy(true)
    try {
      await api.cancelGoogleSignup()
    } catch {
      // the waiting sign-up expires on its own
    }
    navigate('/login', { replace: true })
  }

  if (step.kind === 'signup') {
    return (
      <>
        <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
        <AuthLayout title={t('googleAuth.signupTitle')} subtitle={t('googleAuth.signupSubtitle')}>
          <p className={styles.lead}>
            {t('googleAuth.signupBody', { email: step.email, brand: t('brand.name') })}
          </p>
          <div className={styles.notice} role="note">
            <Icon icon={Info} className={styles.noticeIcon} />
            <div>
              <p className={styles.noticeTitle}>{t('googleAuth.existingTitle')}</p>
              <p>{t('googleAuth.existingBody')}</p>
            </div>
          </div>
          <form className={styles.form} onSubmit={handleCreate}>
            <div className={form.field}>
              <label className={form.label} htmlFor="google-username">{t('googleAuth.username')}</label>
              <input
                id="google-username"
                className={form.input}
                value={username}
                onChange={(event) => setUsername(event.target.value)}
                autoComplete="username"
                aria-describedby="google-username-hint"
                required
              />
              <p id="google-username-hint" className={form.hint}>{t('googleAuth.usernameHint')}</p>
            </div>
            <div className={form.field}>
              <label className={form.label} htmlFor="google-display-name">{t('googleAuth.displayName')}</label>
              <input
                id="google-display-name"
                className={form.input}
                value={displayName}
                onChange={(event) => setDisplayName(event.target.value)}
                autoComplete="nickname"
                aria-describedby="google-display-name-hint"
              />
              <p id="google-display-name-hint" className={form.hint}>{t('googleAuth.displayNameHint')}</p>
            </div>
            <div className={styles.actions}>
              <Button type="submit" disabled={busy || username.trim() === ''} block>
                {busy ? t('googleAuth.creating') : t('googleAuth.create')}
              </Button>
              <Button variant="secondary" onClick={handleExisting} disabled={busy} block>
                {t('googleAuth.existingAction')}
              </Button>
            </div>
          </form>
        </AuthLayout>
      </>
    )
  }

  if (step.kind === 'failed') {
    // a link is started from Settings: go back there when still signed in
    const back = user ? { to: '/settings', label: t('googleAuth.backToSettings') } : { to: '/login', label: t('googleAuth.backToLogin') }
    return (
      <AuthLayout title={t('googleAuth.failedTitle')} subtitle={t(step.message)}>
        <Link className={styles.back} to={back.to} replace>{back.label}</Link>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout title={t('googleAuth.working')}>
      <span className={styles.working} role="status" aria-live="polite" />
    </AuthLayout>
  )
}
