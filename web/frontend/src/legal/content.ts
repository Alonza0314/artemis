import type { Locale } from '../i18n/locales'
import type { LegalContent } from './types'
import en from './en'
import zhTW from './zh-TW'

// every locale has its legal documents; a new locale needs its own file
export const legalContent: Record<Locale, LegalContent> = {
  en,
  'zh-TW': zhTW,
}

export interface LegalVars {
  site: string
  operator: string
  contact: string
}

// fillLegal replaces the {site}, {operator} and {contact} placeholders.
export function fillLegal(text: string, vars: LegalVars): string {
  return text.replace(/\{(site|operator|contact)\}/g, (_, key: keyof LegalVars) => vars[key])
}

export const legalPaths = {
  terms: '/terms',
  privacy: '/privacy',
  copyright: '/copyright',
} as const
