import { useId } from 'react'
import { useI18n } from '../../i18n/useI18n'
import { locales, type Locale } from '../../i18n/locales'
import styles from './languageSwitcher.module.css'

// LanguageSwitcher overrides the browser-detected language; the choice is
// remembered in localStorage. The label is for screen readers only unless
// showLabel is set (e.g. on the Settings page).
export default function LanguageSwitcher({ showLabel = false }: { showLabel?: boolean }) {
  const { locale, setLocale, t } = useI18n()
  const id = useId()

  return (
    <div className={styles.wrap}>
      <label className={showLabel ? styles.visibleLabel : styles.label} htmlFor={id}>{t('common.language')}</label>
      <select
        id={id}
        className={styles.select}
        value={locale}
        onChange={(event) => setLocale(event.target.value as Locale)}
      >
        {(Object.keys(locales) as Locale[]).map((code) => (
          <option key={code} value={code} lang={code}>{locales[code].label}</option>
        ))}
      </select>
    </div>
  )
}
