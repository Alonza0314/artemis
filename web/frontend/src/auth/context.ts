import { createContext } from 'react'
import type { User } from '../api'

export interface AuthContextValue {
  // the signed-in user, null when signed out
  user: User | null
  // true while the user of a saved token is being loaded
  loading: boolean
  isAuthor: boolean
  canReview: boolean
  canManage: boolean
  // the user of a new session (login, register, change password, ...)
  setSession: (user: User) => void
  // replace the user with one an API call returned (updateMe, enableAuthor, ...)
  setUser: (user: User) => void
  // reload the user from GET /api/me
  refresh: () => Promise<void>
  // drop the session (the backend is told best-effort)
  logout: () => void
}

export const AuthContext = createContext<AuthContextValue | null>(null)
