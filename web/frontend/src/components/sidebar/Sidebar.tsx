import { Fragment } from 'react'
import { NavLink } from 'react-router-dom'
import Button from '../button/button'
import Badge from '../badge/Badge'
import { useAuth } from '../../auth/useAuth'
import { adminRoleKey } from '../../auth/roles'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './sidebar.module.css'

interface NavItem {
  to: string
  // dictionary key of the link text
  label: TranslationKey
  // match only this exact path, not its children (e.g. "/")
  end?: boolean
  // hide the link from users who can't use it
  visible?: boolean
  // render the secondary navigation slot right under this link
  subNav?: boolean
}

interface NavGroup {
  // shown above the group's links; leave empty for the top group
  title?: TranslationKey
  items: NavItem[]
  visible?: boolean
}

function navItemClassName({ isActive }: { isActive: boolean }): string {
  return `${styles.navItem} ${isActive ? styles.navItemActive : ''}`
}

interface SidebarProps {
  // receives the element under "My works" that pages fill with a secondary
  // navigation (see SidebarSlotContext)
  subNavRef?: (element: HTMLElement | null) => void
}

export default function Sidebar({ subNavRef }: SidebarProps) {
  const { t } = useI18n()
  const { user, isAuthor, canReview, canManage, logout } = useAuth()

  // add pages here; a new group gets its own small heading in the sidebar.
  // Everyone is a reader; the author area is opt-in (Settings) and the
  // platform group is for reviewers and managers only. The backend re-checks.
  const navGroups: NavGroup[] = [
    {
      items: [
        { to: '/', label: 'sidebar.nav.home', end: true },
      ],
    },
    {
      title: 'sidebar.groups.author',
      visible: isAuthor,
      items: [
        { to: '/author/profile', label: 'sidebar.nav.authorProfile' },
        { to: '/works', label: 'sidebar.nav.works', subNav: true },
        { to: '/author/mcp', label: 'sidebar.nav.mcp' },
      ],
    },
    {
      title: 'sidebar.groups.reader',
      items: [
        { to: '/explore', label: 'sidebar.nav.explore' },
        { to: '/shelf', label: 'sidebar.nav.shelf' },
      ],
    },
    {
      title: 'sidebar.groups.admin',
      visible: canReview,
      items: [
        { to: '/admin/review', label: 'sidebar.nav.review' },
        { to: '/admin/users', label: 'sidebar.nav.users', visible: canManage },
        { to: '/admin/backup', label: 'sidebar.nav.backup', visible: canManage },
      ],
    },
  ]

  return (
    <aside className={styles.sidebar}>
      <div>
        <div className={styles.brand}>
          <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={40} height={40} />
          <p className={styles.wordmark}>{t('brand.name')}</p>
        </div>

        <div className={styles.navArea}>
          {navGroups.filter((group) => group.visible !== false).map((group, index) => (
            <div key={group.title ?? index} className={group.title ? styles.group : undefined}>
              {group.title && <p className={styles.navGroup}>{t(group.title)}</p>}
              <nav className={styles.nav}>
                {group.items.filter((item) => item.visible !== false).map((item) => (
                  <Fragment key={item.to}>
                    <NavLink to={item.to} end={item.end} className={navItemClassName}>{t(item.label)}</NavLink>
                    {item.subNav && <div ref={subNavRef} className={styles.subNavSlot} />}
                  </Fragment>
                ))}
              </nav>
            </div>
          ))}
        </div>
      </div>

      <div className={styles.footer}>
        {user && (
          <NavLink
            to="/me"
            className={({ isActive }) => `${styles.user} ${isActive ? styles.userActive : ''}`}
            aria-label={t('sidebar.profile', { name: user.displayName })}
          >
            <span className={styles.avatar} aria-hidden="true">{user.displayName.slice(0, 1).toUpperCase()}</span>
            <div className={styles.userText}>
              <p className={styles.userName}>{user.displayName}</p>
              {user.adminRole !== 'none' && <Badge tone="strong">{t(adminRoleKey(user.adminRole))}</Badge>}
            </div>
          </NavLink>
        )}
        <div className={styles.footerActions}>
          <NavLink to="/settings" className={navItemClassName}>{t('sidebar.nav.settings')}</NavLink>
          {/* the /settings guard sends the signed-out user to /login */}
          <Button variant="ghost" onClick={logout}>{t('common.logout')}</Button>
        </div>
      </div>
    </aside>
  )
}
