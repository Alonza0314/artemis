import { useState, type FormEvent } from 'react'
import Button from '../../components/button/button'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorStatus } from '../../apiClient'
import LanguageSwitcher from '../../components/languageSwitcher/LanguageSwitcher'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { useNavigate } from 'react-router-dom'
import styles from './login-page.module.css'

// the backend answers in English, so map its status to a translated message
function loginErrorKey(error: unknown): TranslationKey {
  switch (errorStatus(error)) {
    case 401:
      return 'login.invalidCredentials'
    case 400:
      return 'errors.invalidRequest'
    case undefined:
      return 'errors.network'
    default:
      return 'errors.generic'
  }
}

export default function LoginPage() {
  const navigate = useNavigate()
  const { t } = useI18n()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')
  const [isLoading, setIsLoading] = useState(false)

  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setIsLoading(true)

    try {
      const response = await api.login({ username, password })
      const token = response.data.token || ''
      localStorage.setItem('token', token)
      addSuccess(t('login.success'))
      navigate('/', { replace: true })
    } catch (error: unknown) {
      addError(t(loginErrorKey(error)))
    } finally {
      setIsLoading(false)
    }
  }

  return (
    <div className={styles.page}>
      <NotificationContainer
        errors={errors}
        successes={successes}
        onClose={removeNotification}
      />

      <main className={styles.panel}>
        <div className={styles.topRow}>
          <div className={styles.brand}>
            <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={48} height={48} />
            <span className={styles.wordmark}>{t('brand.name')}</span>
          </div>
          <LanguageSwitcher />
        </div>

        <div className={styles.formWrap}>
          <div className={styles.headerBlock}>
            <h1 className={styles.title}>{t('login.title')}</h1>
            <p className={styles.subtitle}>{t('login.subtitle')}</p>
          </div>

          <form className={styles.form} onSubmit={handleSubmit}>
            <label className={styles.label} htmlFor="username">{t('login.username')}</label>
            <input
              id="username"
              className={styles.input}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />

            <label className={styles.label} htmlFor="password">{t('login.password')}</label>
            <input
              id="password"
              type="password"
              className={styles.input}
              value={password}
              onChange={(event) => setPassword(event.target.value)}
              autoComplete="current-password"
              required
            />

            <div className={styles.actionRow}>
              <Button type="submit" disabled={isLoading} block>
                {isLoading ? t('login.submitting') : t('login.submit')}
              </Button>
            </div>
          </form>
        </div>

        <p className={styles.footnote}>{t('login.footnote')}</p>
      </main>

      <aside className={styles.hero} aria-hidden="true" />
    </div>
  )
}
