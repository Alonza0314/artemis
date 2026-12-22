import axios from 'axios'
import { Configuration, DefaultApi, ErrorCode } from './api'
import { csrfToken, forgetSession, hasSession } from './auth/session'
import { reportMaintenance } from './maintenance/maintenanceStore'
import type { TranslationKey } from './i18n/types'

// apiBaseUrl is where the backend's API lives. The backend serves this page
// too, so by default it is the page's own origin (any port, http or https,
// behind a reverse proxy or not). VITE_API_BASE_URL overrides it, but the
// session cookies are SameSite=Strict and the backend sends no CORS headers,
// so it must stay on the same site; `pnpm dev` proxies /api to the backend
// (vite.config.ts) instead.
export const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || window.location.origin
const apiBasePath = apiBaseUrl

const axiosInstance = axios.create()

// every state-changing request carries the CSRF token (see auth/session.ts)
axiosInstance.interceptors.request.use((config) => {
  const method = (config.method ?? 'get').toLowerCase()
  if (!['get', 'head', 'options'].includes(method)) {
    config.headers.set('X-CSRF-Token', csrfToken())
  }
  return config
})

// A 401 means the access token (the session cookie, short-lived) was
// refused. If a session may exist, the refresh cookie is traded for a new
// one once (POST /api/auth/refresh, shared by every request that failed
// meanwhile) and the request is sent again. When that fails too the session
// is over: drop it and send the user back to /login, same as a manual
// logout. Module-level, so this can't use react-router's useNavigate - a
// hard redirect is the simplest way to force every component back to a
// clean, logged-out state. A 401 of sign-in itself (wrong password) is the
// login page's to show.
//
// So the backend must answer 401 only when its own session check fails.
// When a call it makes to another service is rejected, it answers 502 (or
// 403) instead - passing that 401 through would log the user out.
//
// A 503 MAINTENANCE means the platform is locked for a version update: it
// never logs anyone out. It shows the maintenance overlay (the app stays
// mounted underneath) until the lock is lifted.
const sessionCalls = ['/api/login', '/api/register', '/api/logout', '/api/auth/refresh']
const retried = new WeakSet<object>()
let renewing: Promise<boolean> | null = null

// renewSession trades the refresh cookie for a new session, once for all
// the requests waiting on it.
function renewSession(): Promise<boolean> {
  renewing ??= api.refreshSession()
    .then(() => true, () => false)
    .finally(() => {
      renewing = null
    })
  return renewing
}

axiosInstance.interceptors.response.use(
  (response) => response,
  async (error) => {
    if (error.response?.status === 503 && codeOf(error.response.data) === ErrorCode.Maintenance) {
      reportMaintenance()
    }
    const config = error.config
    const url: string = config?.url ?? ''
    if (error.response?.status === 401 && !sessionCalls.some((path) => url.endsWith(path))) {
      if (config && !retried.has(config) && hasSession() && await renewSession()) {
        retried.add(config)
        return axiosInstance(config)
      }
      forgetSession()
      if (window.location.pathname !== '/login') {
        window.location.assign('/login')
      }
    }
    return Promise.reject(error)
  },
)

export const api = new DefaultApi(new Configuration({
  basePath: apiBasePath,
}), apiBasePath, axiosInstance)

export function extractErrorMessage(error: unknown, fallback: string): string {
  const message =
    typeof error === 'object' &&
    error !== null &&
    'response' in error &&
    typeof (error as { response?: { data?: { message?: string } } }).response?.data?.message === 'string'
      ? (error as { response?: { data?: { message?: string } } }).response?.data?.message
      : undefined

  return message || fallback
}

const knownCodes = new Set<string>(Object.values(ErrorCode))

// errorCode is the stable `code` of a failed API call's ErrorResponse body,
// or undefined when there was no response or no known code.
export function errorCode(error: unknown): ErrorCode | undefined {
  if (!axios.isAxiosError(error)) return undefined
  return codeOf(error.response?.data)
}

// errorField is the `field` of a failed API call's ErrorResponse body (set
// for validation errors such as INVALID_AUTHOR_PROFILE), if any.
export function errorField(error: unknown): string | undefined {
  if (!axios.isAxiosError(error)) return undefined
  const field: unknown = (error.response?.data as { field?: unknown } | null | undefined)?.field
  return typeof field === 'string' && field !== '' ? field : undefined
}

// codeOf is the known `code` of a parsed ErrorResponse body, if any.
function codeOf(data: unknown): ErrorCode | undefined {
  const code: unknown = (data as { code?: unknown } | null | undefined)?.code
  return typeof code === 'string' && knownCodes.has(code) ? (code as ErrorCode) : undefined
}

// codeKey is the dictionary key of a raw error code (e.g. the ?error= the
// Google callback redirects with), or the generic message for an unknown one.
export function codeKey(code: string | null | undefined): TranslationKey {
  return code && knownCodes.has(code) ? `errors.codes.${code as ErrorCode}` : 'errors.generic'
}

// errorKey picks the dictionary key to show for a failed API call: the
// translation of its code, else "can't reach the server" when no response
// came back, else a generic message. The backend's English `message` is for
// logs only.
export function errorKey(error: unknown): TranslationKey {
  const code = errorCode(error)
  if (code) return `errors.codes.${code}`
  if (axios.isAxiosError(error) && !error.response) return 'errors.network'
  return 'errors.generic'
}

// blobErrorKey is errorKey for a call made with responseType 'blob' (e.g. a
// file download): there the ErrorResponse body arrives as a Blob too, so it
// is read and parsed first. Anything else falls back to errorKey.
export async function blobErrorKey(error: unknown): Promise<TranslationKey> {
  const data: unknown = axios.isAxiosError(error) ? error.response?.data : undefined
  if (!(data instanceof Blob)) return errorKey(error)
  try {
    const code = codeOf(JSON.parse(await data.text()))
    if (code) return `errors.codes.${code}`
  } catch {
    // not a JSON body (e.g. a proxy's HTML error page)
  }
  return 'errors.generic'
}

// filenameFromDisposition reads the file name of a Content-Disposition
// header (filename*=UTF-8''... preferred, else filename="..."), or undefined.
export function filenameFromDisposition(header: unknown): string | undefined {
  if (typeof header !== 'string') return undefined
  const extended = /filename\*\s*=\s*(?:UTF-8|utf-8)''([^;]+)/.exec(header)
  if (extended) {
    try {
      return decodeURIComponent(extended[1].trim())
    } catch {
      // malformed escape: try the plain parameter
    }
  }
  const plain = /filename\s*=\s*(?:"([^"]*)"|([^;]+))/.exec(header)
  const name = (plain?.[1] ?? plain?.[2])?.trim()
  return name || undefined
}
