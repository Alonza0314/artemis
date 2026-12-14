import type { Locale } from './locales'

// formatDate shows an ISO date-time as a date in the current language,
// e.g. "Dec 12, 2026" / "2026年12月12日"; an unparsable value is shown as is.
export function formatDate(iso: string, locale: Locale): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  return new Intl.DateTimeFormat(locale, { year: 'numeric', month: 'short', day: 'numeric' }).format(date)
}

// formatNumber shows a count with the current language's digit grouping,
// e.g. 12,345
export function formatNumber(value: number, locale: Locale): string {
  return new Intl.NumberFormat(locale).format(value)
}

// formatCompact shows a large count briefly in the current language, e.g.
// "12.3K" / "1.2萬"; below 10,000 it is formatNumber.
export function formatCompact(value: number, locale: Locale): string {
  if (Math.abs(value) < 10000) return formatNumber(value, locale)
  return new Intl.NumberFormat(locale, { notation: 'compact', maximumFractionDigits: 1 }).format(value)
}

// formatDay shows a YYYY-MM-DD day (no time zone) as a short date in the
// current language, e.g. "Dec 12" / "12月12日"; an unparsable value is
// shown as is.
export function formatDay(day: string, locale: Locale): string {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(day)
  if (!match) return day
  const date = new Date(Number(match[1]), Number(match[2]) - 1, Number(match[3]))
  return new Intl.DateTimeFormat(locale, { month: 'short', day: 'numeric' }).format(date)
}

// formatLongDate shows a date with its weekday in the current language,
// e.g. "Sunday, December 13" / "12月13日 星期日"
export function formatLongDate(date: Date, locale: Locale): string {
  return new Intl.DateTimeFormat(locale, { weekday: 'long', month: 'long', day: 'numeric' }).format(date)
}
