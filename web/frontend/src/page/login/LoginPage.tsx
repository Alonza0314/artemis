import { useState, type FormEvent } from 'react'
import { Link } from 'react-router-dom'
import Button from '../../components/button/button'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import AuthLayout from '../../components/authLayout/AuthLayout'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import { useMaintenance } from '../../maintenance/useMaintenance'
import { Wrench } from 'lucide-react'
import Icon from '../../components/icon/Icon'
import GoogleSignIn from '../../components/googleButton/GoogleSignIn'
import form from '../../components/form/form.module.css'
import notice from '../../components/maintenance/maintenance.module.css'
import styles from './login-page.module.css'

export default function LoginPage() {
  const { t } = useI18n()
  const { setSession } = useAuth()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isLoading, setIsLoading] = useState(false)
  // during a maintenance lock sign-in still works (for managers); members
  // who sign in see the maintenance overlay
  const { locked, status } = useMaintenance()
  const message = status?.message?.trim()

  const { errors, successes, addError, removeNotification } = useNotifications()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setIsLoading(true)

    try {
      const response = await api.login({ username, password })
      // signed in: the /login route's guard now sends the user to /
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
        title={t('login.title')}
        subtitle={t('login.subtitle')}
        switchLink={(
          <>
            {t('login.noAccount')} <Link to="/register">{t('login.registerLink')}</Link>
          </>
        )}
      >
        {locked && (
          <div className={notice.notice} role="status" data-maintenance-login>
            <Icon icon={Wrench} className={notice.bannerIcon} />
            <div className={notice.bannerText}>
              <p className={notice.bannerTitle}>{t('maintenance.login.title')}</p>
              <p>{t('maintenance.login.body')}</p>
              {message && <p className={notice.bannerMessage}>{message}</p>}
            </div>
          </div>
        )}
        <form className={styles.form} onSubmit={handleSubmit}>
          <div className={form.field}>
            <label className={form.label} htmlFor="username">{t('login.username')}</label>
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
            <label className={form.label} htmlFor="password">{t('login.password')}</label>
            <input
              id="password"
              type="password"
              className={form.input}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              autoComplete="current-password"
              required
            />
          </div>

          <div className={styles.actionRow}>
            <Button type="submit" disabled={isLoading} block>
              {isLoading ? t('login.submitting') : t('login.submit')}
            </Button>
          </div>
        </form>
        <GoogleSignIn label="login.google" onError={addError} />
      </AuthLayout>
    </>
  )
}
