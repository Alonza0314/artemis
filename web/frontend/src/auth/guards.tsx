import type { ReactNode } from 'react'
import { Navigate } from 'react-router-dom'
import { useAuth } from './useAuth'

// Route guards. AuthProvider has already finished loading by the time these
// render, so `user` is final: null means signed out.

export function RequireAuth({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  if (!user) {
    return <Navigate to="/login" replace />
  }
  return <>{children}</>
}

// the author area is opt-in: send readers to Settings to turn it on
export function RequireAuthor({ children }: { children: ReactNode }) {
  const { isAuthor } = useAuth()
  if (!isAuthor) {
    return <Navigate to="/settings" replace />
  }
  return <>{children}</>
}

export function RequireReviewer({ children }: { children: ReactNode }) {
  const { canReview } = useAuth()
  if (!canReview) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}

export function RequireManager({ children }: { children: ReactNode }) {
  const { canManage } = useAuth()
  if (!canManage) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}

// /login and /register: a signed-in user has nothing to do there
export function RequireSignedOut({ children }: { children: ReactNode }) {
  const { user } = useAuth()
  if (user) {
    return <Navigate to="/" replace />
  }
  return <>{children}</>
}
