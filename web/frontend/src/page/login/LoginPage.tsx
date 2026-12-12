import { useState, type FormEvent } from 'react'
import Button from '../../components/button/button'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, extractErrorMessage } from '../../apiClient'
import { useNavigate } from 'react-router-dom'
import styles from './login-page.module.css'

export default function LoginPage() {
  const navigate = useNavigate()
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
      addSuccess(response.data.message || 'Login successful')
      navigate('/', { replace: true })
    } catch (error: unknown) {
      addError(extractErrorMessage(error, 'Login failed'))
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
        <div className={styles.brand}>
          <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={48} height={48} />
          <span className={styles.wordmark}>Artemis</span>
        </div>

        <div className={styles.formWrap}>
          <div className={styles.headerBlock}>
            <h1 className={styles.title}>Welcome back</h1>
            <p className={styles.subtitle}>Sign in and pick up the story where you left it.</p>
          </div>

          <form className={styles.form} onSubmit={handleSubmit}>
            <label className={styles.label} htmlFor="username">Username</label>
            <input
              id="username"
              className={styles.input}
              value={username}
              onChange={(event) => setUsername(event.target.value)}
              autoComplete="username"
              required
            />

            <label className={styles.label} htmlFor="password">Password</label>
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
                {isLoading ? 'Signing in...' : 'Sign In'}
              </Button>
            </div>
          </form>
        </div>

        <p className={styles.footnote}>A quiet place to write your novels.</p>
      </main>

      <aside className={styles.hero} aria-hidden="true" />
    </div>
  )
}
