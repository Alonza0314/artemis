import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import Button from '../../components/button/button'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import AuthLayout from '../../components/authLayout/AuthLayout'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import form from '../../components/form/form.module.css'
import styles from './register-page.module.css'

export default function RegisterPage() {
  const { t } = useI18n()
  const { setSession } = useAuth()
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [acceptTerms, setAcceptTerms] = useState(false)
  const [isLoading, setIsLoading] = useState(false)

  const { errors, successes, addError, removeNotification } = useNotifications()

  // the match is checked here; the length rule (WEAK_PASSWORD /
  // PASSWORD_TOO_LONG) by the backend, whose code is translated
  const mismatch = confirmPassword !== '' && password !== confirmPassword

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (password !== confirmPassword) {
      addError(t('register.mismatch'))
      return
    }
    setIsLoading(true)

    try {
      const response = await api.register({
        username: username.trim(),
        password,
        displayName: displayName.trim() || undefined,
        acceptTerms,
      })
      // signed in: the /register route's guard now sends the user to /
      setSession(response.data.user)
    } catch (error: unknown) {
      addError(t(errorKey(error)))
      setIsLoading(false)
    }
  }

  return (
    <>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <AuthLayout
        title={t('register.title')}
        subtitle={t('register.subtitle')}
        switchLink={(
          <>
            {t('register.haveAccount')} <Link to="/login">{t('register.loginLink')}</Link>
          </>
        )}
      >
        <form className={styles.form} onSubmit={handleSubmit}>
          <div className={form.field}>
            <label className={form.label} htmlFor="username">{t('register.username')}</label>
            <input
              id="username"
              className={form.input}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />
          </div>

          <div className={form.field}>
            <label className={form.label} htmlFor="displayName">{t('register.displayName')}</label>
            <input
              id="displayName"
              className={form.input}
              value={displayName}
              onChange={(event) => setDisplayName(event.target.value)}
              autoComplete="nickname"
              aria-describedby="displayNameHint"
            />
            <p id="displayNameHint" className={form.hint}>{t('register.displayNameHint')}</p>
          </div>

          <div className={form.field}>
            <label className={form.label} htmlFor="password">{t('register.password')}</label>
            <input
              id="password"
              type="password"
              className={form.input}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              autoComplete="new-password"
              aria-describedby="passwordHint"
              required
            />
            <p id="passwordHint" className={form.hint}>{t('register.passwordHint')}</p>
          </div>

          <div className={form.field}>
            <label className={form.label} htmlFor="confirmPassword">{t('register.confirmPassword')}</label>
            <input
              id="confirmPassword"
              type="password"
              className={form.input}
              value={confirmPassword}
              onChange={(event) => setConfirmPassword(event.target.value)}
              autoComplete="new-password"
              aria-invalid={mismatch}
              aria-describedby={mismatch ? 'confirmPasswordError' : undefined}
              required
            />
            {mismatch && <p id="confirmPasswordError" className={form.fieldError}>{t('register.mismatch')}</p>}
          </div>

          <label className={styles.terms}>
            <input
              type="checkbox"
              checked={acceptTerms}
              onChange={(event) => setAcceptTerms(event.target.checked)}
              required
            />
            <span>
              {t('register.termsBefore')}
              <Link to="/terms" target="_blank" rel="noreferrer">{t('legal.terms')}</Link>
              {t('register.termsAnd')}
              <Link to="/privacy" target="_blank" rel="noreferrer">{t('legal.privacy')}</Link>
              {t('register.termsAfter')}
            </span>
          </label>

          <div className={styles.actionRow}>
            <Button type="submit" disabled={isLoading || mismatch || !acceptTerms} block>
              {isLoading ? t('register.submitting') : t('register.submit')}
            </Button>
          </div>
        </form>
      </AuthLayout>
    </>
  )
}
