import { useI18n } from '../i18n/useI18n'
import type { LegalInfo } from '../api'
import { legalContent, type LegalVars } from './content'

// useLegalVars fills the placeholders of the legal documents: the site
// name, the operator (or the site name) and how to contact them.
export function useLegalVars(info: LegalInfo | null): LegalVars {
  const { locale, t } = useI18n()
  const content = legalContent[locale]
  const site = t('brand.name')
  const email = info?.contactEmail.trim() ?? ''
  return {
    site,
    operator: info?.operator.trim() || site,
    contact: email ? content.contactEmail.replace('{email}', email) : content.noContact,
  }
}
