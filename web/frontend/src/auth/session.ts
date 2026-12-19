// The session lives in cookies the backend sets when signing in:
//   - artemis_session: the JWT, HttpOnly, so this code (or an injected
//     script) can never read it; the browser sends it with every request.
//   - artemis_csrf: the CSRF token, readable here. Every state-changing
//     request sends it back in the X-CSRF-Token header (apiClient).
const csrfCookieName = 'artemis_csrf'

// before sign-in the backend takes any non-empty X-CSRF-Token value
const anonymousCsrf = 'anonymous'

function readCookie(name: string): string | null {
  for (const part of document.cookie.split(';')) {
    const [key, ...rest] = part.trim().split('=')
    if (key === name) return decodeURIComponent(rest.join('='))
  }
  return null
}

// csrfToken is the value for the X-CSRF-Token header.
export function csrfToken(): string {
  return readCookie(csrfCookieName) || anonymousCsrf
}

// hasSession reports whether this browser looks signed in (the CSRF cookie
// lives as long as the session), so start-up only asks the backend who is
// signed in when there is someone to ask about.
export function hasSession(): boolean {
  return !!readCookie(csrfCookieName)
}

// forgetSession drops the readable cookie after the backend refused the
// session, so the next start-up does not ask again. The HttpOnly session
// cookie is the backend's to delete (POST /api/logout).
export function forgetSession(): void {
  document.cookie = `${csrfCookieName}=; Max-Age=0; Path=/; SameSite=Strict`
}

// sessions used to keep the JWT in localStorage: drop a leftover one
try {
  localStorage.removeItem('token')
} catch {
  // storage blocked: nothing was stored either
}
