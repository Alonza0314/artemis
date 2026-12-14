import { useEffect, useMemo, useState } from 'react'
import type { AdminRole, User } from '../../api'
import { Search, SearchX } from 'lucide-react'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import Badge from '../../components/badge/Badge'
import Modal from '../../components/modal/modal'
import Switch from '../../components/switch/switch'
import Pager from '../../components/pager/Pager'
import { pageOf } from '../../components/pager/paging'
import PageHeader from '../../components/pageHeader/PageHeader'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { adminRoleKey, adminRoles } from '../../auth/roles'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import type { TranslationKey } from '../../i18n/types'
import form from '../../components/form/form.module.css'
import styles from './users-page.module.css'

const pageSize = 10

function matches(user: User, query: string): boolean {
  const q = query.trim().toLowerCase()
  if (!q) return true
  return user.username.toLowerCase().includes(q) || user.displayName.toLowerCase().includes(q)
}

// platform area: every account, its platform role and status (managers only)
export default function UsersPage() {
  const { t, locale } = useI18n()
  const { user: me } = useAuth()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [users, setUsers] = useState<User[] | null>(null)
  const [failure, setFailure] = useState<TranslationKey | null>(null)
  const [query, setQuery] = useState('')
  const [pageNumber, setPageNumber] = useState(1)
  // ids of users with a role/status change in flight
  const [busy, setBusy] = useState<ReadonlySet<string>>(new Set())
  const [confirmDisable, setConfirmDisable] = useState<User | null>(null)

  useEffect(() => {
    let cancelled = false
    api.listUsers()
      .then((response) => {
        if (!cancelled) setUsers(response.data)
      })
      .catch((error: unknown) => {
        if (!cancelled) setFailure(errorKey(error))
      })
    return () => {
      cancelled = true
    }
  }, [])

  const filtered = useMemo(() => (users ?? []).filter((user) => matches(user, query)), [users, query])
  const page = pageOf(filtered, pageNumber, pageSize)

  function replaceUser(next: User) {
    setUsers((current) => current?.map((user) => (user.id === next.id ? next : user)) ?? null)
  }

  function markBusy(id: string, on: boolean) {
    setBusy((current) => {
      const next = new Set(current)
      if (on) next.add(id)
      else next.delete(id)
      return next
    })
  }

  async function changeRole(target: User, adminRole: AdminRole) {
    markBusy(target.id, true)
    try {
      const response = await api.setUserRole(target.id, { adminRole })
      replaceUser(response.data)
      addSuccess(t('admin.users.roleChanged', {
        name: response.data.displayName,
        role: t(adminRoleKey(response.data.adminRole)),
      }))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      markBusy(target.id, false)
    }
  }

  async function changeStatus(target: User, disabled: boolean) {
    markBusy(target.id, true)
    try {
      const response = await api.setUserStatus(target.id, { disabled })
      replaceUser(response.data)
      addSuccess(t(disabled ? 'admin.users.statusDisabled' : 'admin.users.statusEnabled', {
        name: response.data.displayName,
      }))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      markBusy(target.id, false)
      setConfirmDisable(null)
    }
  }

  function handleStatusToggle(target: User, enabled: boolean) {
    if (enabled) {
      void changeStatus(target, false)
    } else {
      // disabling signs the user out: ask first
      setConfirmDisable(target)
    }
  }

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <PageHeader title={t('admin.users.title')} description={t('admin.users.subtitle')} />

      {users === null && !failure && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {failure && <p className={styles.error} role="alert">{t(failure)}</p>}

      {users && (
        <section className={styles.panel} aria-label={t('admin.users.title')}>
          <div className={styles.toolbar}>
            <div className={styles.searchBox}>
              <Icon icon={Search} className={styles.searchIcon} />
              <label className={styles.visuallyHidden} htmlFor="users-search">{t('admin.users.search')}</label>
              <input
                id="users-search"
                type="search"
                className={`${form.input} ${styles.search}`}
                placeholder={t('admin.users.searchPlaceholder')}
                value={query}
                onChange={(event) => {
                  setQuery(event.target.value)
                  setPageNumber(1)
                }}
              />
            </div>
            <span className={styles.count} aria-live="polite">
              {t('admin.users.count', { count: filtered.length, total: users.length })}
            </span>
          </div>

          {filtered.length === 0 && (
            <EmptyState icon={SearchX} title={t('admin.users.empty')} variant="plain" size="sm" />
          )}

          {filtered.length > 0 && (
            <table className={styles.table}>
              <thead>
                <tr>
                  <th scope="col">{t('admin.users.columns.user')}</th>
                  <th scope="col">{t('admin.users.columns.roles')}</th>
                  <th scope="col">{t('admin.users.columns.adminRole')}</th>
                  <th scope="col">{t('admin.users.columns.status')}</th>
                  <th scope="col">{t('admin.users.columns.createdAt')}</th>
                </tr>
              </thead>
              <tbody>
                {page.items.map((user) => {
                  const isSelf = user.id === me?.id
                  const locked = isSelf || busy.has(user.id)
                  return (
                    <tr key={user.id} className={user.disabled ? styles.rowDisabled : undefined}>
                      <td className={styles.userTd}>
                        <div className={styles.userCell}>
                          <span className={styles.name}>
                            {user.displayName}
                            {isSelf && <Badge tone="accent">{t('admin.users.you')}</Badge>}
                          </span>
                          <span className={styles.username}>@{user.username}</span>
                        </div>
                      </td>
                      <td data-label={t('admin.users.columns.roles')}>
                        <div className={styles.badges}>
                          <Badge>{t('roles.reader')}</Badge>
                          {user.isAuthor && <Badge tone="accent">{t('roles.author')}</Badge>}
                        </div>
                      </td>
                      <td data-label={t('admin.users.columns.adminRole')}>
                        <select
                          className={`${form.select} ${styles.roleSelect}`}
                          value={user.adminRole}
                          disabled={locked}
                          aria-label={t('admin.users.adminRoleLabel', { name: user.displayName })}
                          aria-describedby={isSelf ? 'users-self-hint' : undefined}
                          title={isSelf ? t('admin.users.selfHint') : undefined}
                          onChange={(event) => void changeRole(user, event.target.value as AdminRole)}
                        >
                          {adminRoles.map((role) => (
                            <option key={role} value={role}>{t(adminRoleKey(role))}</option>
                          ))}
                        </select>
                        {isSelf && <p id="users-self-hint" className={styles.selfHint}>{t('admin.users.selfHint')}</p>}
                      </td>
                      <td data-label={t('admin.users.columns.status')}>
                        <div className={styles.statusCell}>
                          <Switch
                            checked={!user.disabled}
                            disabled={locked}
                            ariaLabel={t('admin.users.statusLabel', { name: user.displayName })}
                            onChange={(enabled) => handleStatusToggle(user, enabled)}
                          />
                          <Badge tone={user.disabled ? 'danger' : 'success'}>
                            {t(user.disabled ? 'admin.users.disabled' : 'admin.users.enabled')}
                          </Badge>
                        </div>
                      </td>
                      <td data-label={t('admin.users.columns.createdAt')}>
                        <time className={styles.date} dateTime={user.createdAt}>{formatDate(user.createdAt, locale)}</time>
                      </td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          )}
        </section>
      )}

      {users && filtered.length > 0 && <Pager page={page} total={filtered.length} onChange={setPageNumber} />}

      <Modal
        isOpen={confirmDisable !== null}
        onClose={() => setConfirmDisable(null)}
        title={t('admin.users.confirmDisableTitle')}
        onSubmit={() => confirmDisable && void changeStatus(confirmDisable, true)}
        submitLabel={t('admin.users.confirmDisableSubmit')}
        submitDisabled={confirmDisable !== null && busy.has(confirmDisable.id)}
        submitVariant="danger"
        size="sm"
      >
        <p className={styles.modalBody}>
          {t('admin.users.confirmDisableBody', { name: confirmDisable?.displayName ?? '' })}
        </p>
      </Modal>
    </div>
  )
}
