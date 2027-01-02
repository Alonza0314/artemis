import { useState } from 'react'
import Modal from '../modal/modal'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import { api, errorCode, errorKey } from '../../apiClient'
import { legalPaths } from '../../legal/content'
import { useLegalInfo } from '../../legal/useLegalInfo'
import styles from './legal.module.css'

// TermsGate asks a signed-in member who has not accepted the current terms
// of service and privacy policy (new terms, or an account from before
// them) to accept them before going on; declining signs them out.
export default function TermsGate() {
  const { t } = useI18n()
  const { user, setUser, logout } = useAuth()
  const { info, reload } = useLegalInfo()
  const [saving, setSaving] = useState(false)
  const [error, setError] = useState('')

  if (!user || !info || user.termsVersion === info.version) return null
  const firstTime = user.termsVersion === ''

  async function accept() {
    if (!info) return
    setSaving(true)
    setError('')
    try {
      const response = await api.acceptTerms({ version: info.version })
      setUser(response.data)
    } catch (err: unknown) {
      // the terms changed while this page was open: show the new version
      if (errorCode(err) === 'TERMS_OUTDATED') reload()
      setError(t(errorKey(err)))
    } finally {
      setSaving(false)
    }
  }

  return (
    <Modal
      isOpen
      onClose={logout}
      title={firstTime ? t('legal.gate.titleFirst') : t('legal.gate.titleUpdated')}
      onSubmit={accept}
      submitLabel={saving ? t('legal.gate.saving') : t('legal.gate.accept')}
      submitDisabled={saving}
      cancelLabel={t('legal.gate.signOut')}
      size="sm"
    >
      <p className={styles.gateText}>
        {firstTime
          ? t('legal.gate.bodyFirst')
          : t('legal.gate.bodyUpdated', { date: info.version })}
      </p>
      <ul className={styles.gateLinks}>
        <li><a href={legalPaths.terms} target="_blank" rel="noreferrer">{t('legal.terms')}</a></li>
        <li><a href={legalPaths.privacy} target="_blank" rel="noreferrer">{t('legal.privacy')}</a></li>
      </ul>
      {error && <p className={styles.gateError} role="alert">{error}</p>}
    </Modal>
  )
}
