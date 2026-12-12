import axios from 'axios'
import { Configuration, DefaultApi, ErrorCode } from './api'
import { clearToken, getToken } from './auth/token'
import type { TranslationKey } from './i18n/types'

// apiBaseUrl is where the backend's API lives. The backend serves this page
// too, so by default it is the page's own origin (any port, http or https,
// behind a reverse proxy or not). VITE_API_BASE_URL overrides it;
// `yarn dev` instead proxies /api to the backend (vite.config.ts).
export const apiBaseUrl = import.meta.env.VITE_API_BASE_URL || window.location.origin
const apiBasePath = apiBaseUrl

const axiosInstance = axios.create()

// a 401 here means the JWT itself is gone/expired (not a bad login attempt -
// that's handled by the caller's own catch), so the session is unrecoverable
// and the only sane move is to drop the stale token and send the user back
// to /login, same as a manual logout. Module-level, so this can't use
// react-router's useNavigate - a hard redirect is the simplest way to force
// every component back to a clean, logged-out state.
//
// So the backend must answer 401 only when its own JWT check fails. When a
// call it makes to another service is rejected, it answers 502 (or 403)
// instead - passing that 401 through would log the user out.
axiosInstance.interceptors.response.use(
  (response) => response,
  (error) => {
    if (error.response?.status === 401) {
      clearToken()
      if (window.location.pathname !== '/login') {
        window.location.assign('/login')
      }
    }
    return Promise.reject(error)
  },
)

export const api = new DefaultApi(new Configuration({
  basePath: apiBasePath,
  accessToken: () => getToken() ?? '',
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
  const code: unknown = (error.response?.data as { code?: unknown } | undefined)?.code
  return typeof code === 'string' && knownCodes.has(code) ? (code as ErrorCode) : undefined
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
