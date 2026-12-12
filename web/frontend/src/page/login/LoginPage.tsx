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
import styles from './login-page.module.css'

export default function LoginPage() {
  const { t } = useI18n()
  const { setSession } = useAuth()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  const { errors, successes, addError, removeNotification } = useNotifications()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setIsLoading(true)

    try {
      const response = await api.login({ username, password })
      // signed in: the /login route's guard now sends the user to /
      setSession(response.data.token, response.data.user)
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
      </AuthLayout>
    </>
  )
}
