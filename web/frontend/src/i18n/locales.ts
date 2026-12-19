import en from './locales/en'
import zhTW from './locales/zh-TW'
import { selectPlurals } from './plural'
import type { Dictionary } from './types'

// add a language: a dictionary in ./locales, then an entry here
export const locales = {
  en: { label: 'English', dictionary: en },
  'zh-TW': { label: '繁體中文', dictionary: zhTW },
} satisfies Record<string, { label: string, dictionary: Dictionary }>

export type Locale = keyof typeof locales

export const defaultLocale: Locale = 'en'

// the user's explicit choice from the language switcher, if any
export const localeStorageKey = 'locale'

function isLocale(value: string | null | undefined): value is Locale {
  return !!value && Object.hasOwn(locales, value)
}

// matchLocale maps a browser tag (e.g. "zh-Hant-TW", "zh-CN", "en-GB") to a
// supported locale: an exact match first, then the first locale with the
// same language ("zh-CN" -> "zh-TW", the only Chinese dictionary for now).
export function matchLocale(tag: string): Locale | undefined {
  const lower = tag.split(';')[0].trim().toLowerCase()
  const supported = Object.keys(locales) as Locale[]
  const exact = supported.find((locale) => locale.toLowerCase() === lower)
  if (exact) return exact
  const language = lower.split('-')[0]
  return supported.find((locale) => locale.toLowerCase().split('-')[0] === language)
}

// detectLocale: the saved choice, else the browser's languages in order of
// preference, else English.
export function detectLocale(): Locale {
  try {
    const saved = localStorage.getItem(localeStorageKey)
    if (isLocale(saved)) return saved
  } catch {
    // storage blocked (private mode etc.): fall through to the browser
  }

  const browserTags = navigator.languages?.length ? navigator.languages : [navigator.language]
  for (const tag of browserTags) {
    const match = tag && matchLocale(tag)
    if (match) return match
  }
  return defaultLocale
}

// translate looks key up in dictionary (of language locale), falls back to
// English, then to the key itself, picks the plural forms (see plural.ts)
// and fills {name} placeholders from params.
export function translate(dictionary: Dictionary, key: string, params?: Record<string, string | number>, locale: Locale = defaultLocale): string {
  const lookup = (dict: unknown): string | undefined => {
    const value = key.split('.').reduce<unknown>(
      (node, part) => (node && typeof node === 'object' ? (node as Record<string, unknown>)[part] : undefined),
      dict,
    )
    return typeof value === 'string' ? value : undefined
  }

  const own = lookup(dictionary)
  const fallback = own === undefined ? lookup(locales[defaultLocale].dictionary) : undefined
  const raw = own ?? fallback ?? key
  if (!params) return raw
  const template = selectPlurals(raw, own !== undefined ? locale : defaultLocale, params)
  return template.replace(/\{(\w+)\}/g, (match, name: string) => (name in params ? String(params[name]) : match))
}
