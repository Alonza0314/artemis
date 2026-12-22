import { useEffect, useState } from 'react'
import { api } from '../apiClient'

// Google sign-in, see docs/accounts.md#google-sign-in. The backend answers
// Google's sign-in URL; the browser goes there and comes back to the page
// /auth/google (GoogleAuthPage), which finishes it.

let providers: Promise<boolean> | null = null

// useGoogleEnabled reports whether this site offers Google sign-in (asked
// once per page load; false until known, and when the backend can't say).
export function useGoogleEnabled(): boolean {
  const [enabled, setEnabled] = useState(false)
  useEffect(() => {
    let cancelled = false
    providers ??= api.getAuthProviders().then((r) => r.data.google, () => {
      providers = null
      return false
    })
    providers.then((google) => {
      if (!cancelled) setEnabled(google)
    })
    return () => {
      cancelled = true
    }
  }, [])
  return enabled
}

// goToGoogle sends the browser to the sign-in URL start answers (sign in or
// sign up: api.startGoogleSignIn; link: api.startGoogleLink). It only
// returns on failure, by throwing the API error.
export async function goToGoogle(start: () => Promise<{ data: { url: string } }>): Promise<void> {
  const response = await start()
  window.location.assign(response.data.url)
}
