import type { Locale } from './locales'

// formatDate shows an ISO date-time as a date in the current language,
// e.g. "Dec 12, 2026" / "2026年12月12日"; an unparsable value is shown as is.
export function formatDate(iso: string, locale: Locale): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric' }).format(date)
}
