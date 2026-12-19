import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import type { User } from '../api'
import { api } from '../apiClient'
import { useI18n } from '../i18n/useI18n'
import { AuthContext } from './context'
import { canManage, canReview, isAuthor } from './roles'
import { forgetSession, hasSession } from './session'
import styles from './auth.module.css'

// AuthProvider loads the user of the session cookie once at start-up (showing a
// loading state meanwhile) and keeps it for every page.
export default function AuthProvider({ children }: { children: ReactNode }) {
  const { t } = useI18n()
  const [user, setUserState] = useState<User | null>(null)
  const [loading, setLoading] = useState(() => hasSession())

  useEffect(() => {
    if (!hasSession()) return
    let cancelled = false
    api.getMe()
      .then((response) => {
        if (!cancelled) setUserState(response.data)
      })
      .catch(() => {
        // a 401 already dropped the session (apiClient); for anything else
        // the guards send the user to /login, where signing in replaces it
        if (!cancelled) setUserState(null)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  // the backend has already put the new session in the cookies
  const setSession = useCallback((next: User) => {
    setUserState(next)
  }, [])

  const setUser = useCallback((next: User) => setUserState(next), [])

  const refresh = useCallback(async () => {
    const response = await api.getMe()
    setUserState(response.data)
  }, [])

  const logout = useCallback(() => {
    // best-effort: the backend deletes the session cookies; the session
    // ends locally whatever it answers
    api.logout().catch(() => undefined)
    forgetSession()
    setUserState(null)
  }, [])

  const value = useMemo(() => ({
    user,
    loading,
    isAuthor: isAuthor(user),
    canReview: canReview(user),
    canManage: canManage(user),
    setSession,
    setUser,
    refresh,
    logout,
  }), [user, loading, setSession, setUser, refresh, logout])

  if (loading) {
    return (
      <div className={styles.loading} role="status">
        <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={48} height={48} />
        <p className={styles.loadingText}>{t('common.loading')}</p>
      </div>
    )
  }

  return <AuthContext.Provider value={value}>{children}</AuthContext.Provider>
}
