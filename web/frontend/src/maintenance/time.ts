import type { Locale } from '../i18n/locales'
import type { TFunction } from '../i18n/types'

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

// formatCountdown shows a duration as mm:ss, h:mm:ss or "N d h:mm:ss"
export function formatCountdown(ms: number, t: TFunction): string {
  const total = Math.max(0, Math.ceil(ms / 1000))
  const days = Math.floor(total / 86400)
  const hours = Math.floor((total % 86400) / 3600)
  const minutes = Math.floor((total % 3600) / 60)
  const seconds = total % 60
  const clock = hours > 0 || days > 0 ? `${hours}:${pad(minutes)}:${pad(seconds)}` : `${pad(minutes)}:${pad(seconds)}`
  return days > 0 ? t('maintenance.countdownDays', { days, time: clock }) : clock
}

// formatElapsed shows how long something has lasted, in minutes or hours
export function formatElapsed(ms: number, t: TFunction): string {
  const minutes = Math.max(0, Math.floor(ms / 60000))
  if (minutes < 60) return t('maintenance.elapsedMinutes', { count: minutes })
  return t('maintenance.elapsedHours', { hours: Math.floor(minutes / 60), minutes: minutes % 60 })
}

// formatDateTime shows an instant as date and time in the current language
export function formatDateTime(value: string | number | Date, locale: Locale): string {
  const date = new Date(value)
  if (Number.isNaN(date.getTime())) return String(value)
  return new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric', hour: '2-digit', minute: '2-digit' }).format(date)
}

// formatClock shows the time of day with seconds
export function formatClock(value: number, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit', second: '2-digit' }).format(new Date(value))
}
