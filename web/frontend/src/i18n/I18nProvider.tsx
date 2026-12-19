import { useCallback, useEffect, useMemo, useState, type ReactNode } from 'react'
import { I18nContext } from './context'
import { detectLocale, localeStorageKey, locales, translate, type Locale } from './locales'
import type { TFunction } from './types'

export default function I18nProvider({ children }: { children: ReactNode }) {
  const [locale, setLocaleState] = useState<Locale>(detectLocale)

  const setLocale = useCallback((next: Locale) => {
    setLocaleState(next)
    try {
      localStorage.setItem(localeStorageKey, next)
    } catch {
      // storage blocked: the choice lasts for this page load only
    }
  }, [])

  const t = useCallback<TFunction>(
    (key, params) => translate(locales[locale].dictionary, key, params, locale),
    [locale],
  )

  // keep <html lang> in sync for screen readers, fonts and hyphenation, and
  // name the tab with the brand in the current language
  useEffect(() => {
    document.documentElement.lang = locale
    document.title = t('brand.name')
  }, [locale, t])

  const value = useMemo(() => ({ locale, setLocale, t }), [locale, setLocale, t])

  return <I18nContext.Provider value={value}>{children}</I18nContext.Provider>
}
