import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import type { User } from '../api'
import { api } from '../apiClient'
import { useI18n } from '../i18n/useI18n'
import { AuthContext } from './context'
import { canManage, canReview, isAuthor } from './roles'
import { clearToken, getToken, setToken } from './token'
import styles from './auth.module.css'

// AuthProvider loads the user of a saved token once at start-up (showing a
// loading state meanwhile) and keeps it for every page.
export default function AuthProvider({ children }: { children: ReactNode }) {
  const { t } = useI18n()
  const [user, setUserState] = useState<User | null>(null)
  const [loading, setLoading] = useState(() => !!getToken())

  useEffect(() => {
    if (!getToken()) return
    let cancelled = false
    api.getMe()
      .then((response) => {
        if (!cancelled) setUserState(response.data)
      })
      .catch(() => {
        // a 401 already dropped the token (apiClient); for anything else the
        // guards send the user to /login, where signing in replaces the token
        if (!cancelled) setUserState(null)
      })
      .finally(() => {
        if (!cancelled) setLoading(false)
      })
    return () => {
      cancelled = true
    }
  }, [])

  const setSession = useCallback((token: string, next: User) => {
    setToken(token)
    setUserState(next)
  }, [])

  const setUser = useCallback((next: User) => setUserState(next), [])

  const refresh = useCallback(async () => {
    const response = await api.getMe()
    setUserState(response.data)
  }, [])

  const logout = useCallback(() => {
    // best-effort: the session ends locally whatever the backend answers
    api.logout().catch(() => undefined)
    clearToken()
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
