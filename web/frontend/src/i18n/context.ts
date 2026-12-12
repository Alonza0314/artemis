import { createContext } from 'react'
import type { Locale } from './locales'
import type { TFunction } from './types'

export interface I18nContextValue {
  locale: Locale
  setLocale: (locale: Locale) => void
  t: TFunction
}

export const I18nContext = createContext<I18nContextValue | null>(null)
