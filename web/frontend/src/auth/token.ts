// The JWT lives in localStorage under this key; apiClient reads it for every
// request, AuthProvider writes and clears it.
const tokenStorageKey = 'token'

export function getToken(): string | null {
  try {
    return localStorage.getItem(tokenStorageKey)
  } catch {
    return null
  }
}

export function setToken(token: string): void {
  localStorage.setItem(tokenStorageKey, token)
}

export function clearToken(): void {
  try {
    localStorage.removeItem(tokenStorageKey)
  } catch {
    // storage blocked: nothing was stored either
  }
}
