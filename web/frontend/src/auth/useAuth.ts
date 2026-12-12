import { useContext } from 'react'
import { AuthContext, type AuthContextValue } from './context'

// useAuth gives the signed-in user, their permissions and session actions.
export function useAuth(): AuthContextValue {
  const value = useContext(AuthContext)
  if (!value) {
    throw new Error('useAuth must be used inside <AuthProvider>')
  }
  return value
}
