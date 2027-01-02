import { useState, type FormEvent } from 'react'
import Button from '../../components/button/button'
import Badge from '../../components/badge/Badge'
import LegalLinks from '../../components/legal/LegalLinks'
import Card from '../../components/card/Card'
import Switch from '../../components/switch/switch'
import Modal from '../../components/modal/modal'
import PageHeader from '../../components/pageHeader/PageHeader'
import LanguageSwitcher from '../../components/languageSwitcher/LanguageSwitcher'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { adminRoleKey } from '../../auth/roles'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import form from '../../components/form/form.module.css'
import styles from './settings-page.module.css'

export default function SettingsPage() {
  const { t, locale } = useI18n()
  const { user, isAuthor, setUser, setSession } = useAuth()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [displayName, setDisplayName] = useState(user?.displayName ?? '')
  const [savingProfile, setSavingProfile] = useState(false)

  const [authorBusy, setAuthorBusy] = useState(false)
  const [confirmDisable, setConfirmDisable] = useState(false)

  const [currentPassword, setCurrentPassword] = useState('')
  const [newPassword, setNewPassword] = useState('')
  const [confirmPassword, setConfirmPassword] = useState('')
  const [savingPassword, setSavingPassword] = useState(false)

  const [confirmLogoutAll, setConfirmLogoutAll] = useState(false)
  const [loggingOutAll, setLoggingOutAll] = useState(false)

  // RequireAuth guarantees a user; this only satisfies the type checker
  if (!user) return null

  const trimmedName = displayName.trim()
  const profileChanged = trimmedName !== '' && trimmedName !== user.displayName
  const passwordMismatch = confirmPassword !== '' && newPassword !== confirmPassword

  async function handleProfile(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!profileChanged) return
    setSavingProfile(true)
    try {
      const response = await api.updateMe({ displayName: trimmedName })
      setUser(response.data)
      setDisplayName(response.data.displayName)
      addSuccess(t('settings.profile.saved'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setSavingProfile(false)
    }
  }

  async function setAuthor(enable: boolean) {
    setAuthorBusy(true)
    try {
      const response = enable ? await api.enableAuthor() : await api.disableAuthor()
      setUser(response.data)
      addSuccess(t(enable ? 'settings.author.enabled' : 'settings.author.disabled'))
      setConfirmDisable(false)
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setAuthorBusy(false)
    }
  }

  async function handlePassword(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (newPassword !== confirmPassword) {
      addError(t('settings.password.mismatch'))
      return
    }
    setSavingPassword(true)
    try {
      // every older token (other devices, this one too) is revoked: keep
      // this device signed in with the fresh token the backend returns
      const response = await api.changePassword({ currentPassword, newPassword })
      setSession(response.data.user)
      setCurrentPassword('')
      setNewPassword('')
      setConfirmPassword('')
      addSuccess(t('settings.password.changed'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setSavingPassword(false)
    }
  }

  async function handleLogoutAll() {
    setLoggingOutAll(true)
    try {
      const response = await api.logoutAll()
      setSession(response.data.user)
      setConfirmLogoutAll(false)
      addSuccess(t('settings.sessions.done'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setLoggingOutAll(false)
    }
  }

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <PageHeader title={t('settings.title')} />

      <div className={styles.sections}>
        <Card title={t('settings.profile.title')} titleId="settings-profile">
          <form className={styles.form} onSubmit={handleProfile}>
            <div className={styles.fields}>
              <div className={form.field}>
                <label className={form.label} htmlFor="settings-username">{t('settings.profile.username')}</label>
                <input
                  id="settings-username"
                  className={form.input}
                  value={user.username}
                  readOnly
                  aria-describedby="settings-username-hint"
                />
                <p id="settings-username-hint" className={form.hint}>{t('settings.profile.usernameHint')}</p>
              </div>
              <div className={form.field}>
                <label className={form.label} htmlFor="settings-display-name">{t('settings.profile.displayName')}</label>
                <input
                  id="settings-display-name"
                  className={form.input}
                  value={displayName}
                  onChange={(event) => setDisplayName(event.target.value)}
                  autoComplete="nickname"
                  required
                  aria-describedby="settings-display-name-hint"
                />
                <p id="settings-display-name-hint" className={form.hint}>{t('settings.profile.displayNameHint')}</p>
              </div>
            </div>
            <div className={styles.footer}>
              <Button type="submit" disabled={!profileChanged || savingProfile}>
                {savingProfile ? t('common.saving') : t('common.save')}
              </Button>
            </div>
          </form>
        </Card>

        <Card title={t('settings.preferences.title')} titleId="settings-preferences" flush>
          <ul className={styles.rows}>
            <li className={styles.row}>
              <div className={styles.rowText}>
                <h3 id="settings-author" className={styles.rowTitle}>
                  {t('settings.author.title')}
                  <Badge tone={isAuthor ? 'success' : 'muted'}>
                    {t(isAuthor ? 'settings.author.on' : 'settings.author.off')}
                  </Badge>
                </h3>
                <p className={styles.rowBody}>{t('settings.author.body')}</p>
              </div>
              <div className={styles.rowControl}>
                <Switch
                  checked={isAuthor}
                  disabled={authorBusy}
                  ariaLabel={t('settings.author.title')}
                  onChange={(checked) => (checked ? setAuthor(true) : setConfirmDisable(true))}
                />
              </div>
            </li>
            <li className={styles.row}>
              <div className={styles.rowText}>
                <h3 className={styles.rowTitle}>{t('settings.language.title')}</h3>
                <p className={styles.rowBody}>{t('settings.language.body')}</p>
              </div>
              <div className={styles.rowControl}>
                <LanguageSwitcher />
              </div>
            </li>
          </ul>
        </Card>

        <Card title={t('settings.password.title')} titleId="settings-password">
          <form className={styles.form} onSubmit={handlePassword}>
            <div className={styles.fields}>
              <div className={form.field}>
                <label className={form.label} htmlFor="settings-current-password">{t('settings.password.current')}</label>
                <input
                  id="settings-current-password"
                  type="password"
                  className={form.input}
                  value={currentPassword}
                  onChange={(event) => setCurrentPassword(event.target.value)}
                  autoComplete="current-password"
                  required
                />
              </div>
              <div className={form.field}>
                <label className={form.label} htmlFor="settings-new-password">{t('settings.password.new')}</label>
                <input
                  id="settings-new-password"
                  type="password"
                  className={form.input}
                  value={newPassword}
                  onChange={(event) => setNewPassword(event.target.value)}
                  autoComplete="new-password"
                  aria-describedby="settings-new-password-hint"
                  required
                />
                <p id="settings-new-password-hint" className={form.hint}>{t('settings.password.newHint')}</p>
              </div>
              <div className={form.field}>
                <label className={form.label} htmlFor="settings-confirm-password">{t('settings.password.confirm')}</label>
                <input
                  id="settings-confirm-password"
                  type="password"
                  className={form.input}
                  value={confirmPassword}
                  onChange={(event) => setConfirmPassword(event.target.value)}
                  autoComplete="new-password"
                  aria-invalid={passwordMismatch}
                  aria-describedby={passwordMismatch ? 'settings-password-error' : undefined}
                  required
                />
                {passwordMismatch && (
                  <p id="settings-password-error" className={form.fieldError}>{t('settings.password.mismatch')}</p>
                )}
              </div>
            </div>
            <div className={styles.footer}>
              <Button type="submit" disabled={savingPassword || passwordMismatch}>
                {savingPassword ? t('settings.password.submitting') : t('settings.password.submit')}
              </Button>
            </div>
          </form>
        </Card>

        <Card title={t('settings.sessions.title')} titleId="settings-sessions" flush>
          <ul className={styles.rows}>
            <li className={styles.row}>
              <div className={styles.rowText}>
                <h3 className={styles.rowTitle}>{t('settings.sessions.logoutAllTitle')}</h3>
                <p className={styles.rowBody}>{t('settings.sessions.logoutAllBody')}</p>
              </div>
              <div className={styles.rowControl}>
                <Button variant="secondary" onClick={() => setConfirmLogoutAll(true)} disabled={loggingOutAll}>
                  {t('settings.sessions.logoutAll')}
                </Button>
              </div>
            </li>
          </ul>
        </Card>

        <Card title={t('settings.account.title')} titleId="settings-account" flush>
          <dl className={styles.facts}>
            <div className={styles.fact}>
              <dt>{t('settings.account.roles')}</dt>
              <dd className={styles.badges}>
                <Badge>{t('roles.reader')}</Badge>
                {isAuthor && <Badge tone="accent">{t('roles.author')}</Badge>}
                {user.adminRole !== 'none' && <Badge tone="strong">{t(adminRoleKey(user.adminRole))}</Badge>}
              </dd>
            </div>
            <div className={styles.fact}>
              <dt>{t('settings.account.createdAt')}</dt>
              <dd>
                <time dateTime={user.createdAt}>{formatDate(user.createdAt, locale)}</time>
              </dd>
            </div>
            <div className={styles.fact}>
              <dt>{t('settings.account.legal')}</dt>
              <dd className={styles.legal}>
                {user.termsVersion && <span>{t('settings.account.termsAccepted', { date: user.termsVersion })}</span>}
                <LegalLinks />
              </dd>
            </div>
          </dl>
        </Card>
      </div>

      <Modal
        isOpen={confirmDisable}
        onClose={() => setConfirmDisable(false)}
        title={t('settings.author.confirmTitle')}
        onSubmit={() => setAuthor(false)}
        submitLabel={t('settings.author.confirmSubmit')}
        submitDisabled={authorBusy}
        submitVariant="danger"
        size="sm"
      >
        <p className={styles.body}>{t('settings.author.confirmBody')}</p>
      </Modal>

      <Modal
        isOpen={confirmLogoutAll}
        onClose={() => setConfirmLogoutAll(false)}
        title={t('settings.sessions.confirmTitle')}
        onSubmit={handleLogoutAll}
        submitLabel={t('settings.sessions.confirmSubmit')}
        submitDisabled={loggingOutAll}
        submitVariant="danger"
        size="sm"
      >
        <p className={styles.body}>{t('settings.sessions.confirmBody')}</p>
      </Modal>
    </div>
  )
}
