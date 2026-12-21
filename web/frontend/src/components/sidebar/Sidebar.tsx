import { Fragment, useEffect, useRef, useState } from 'react'
import { Link, NavLink, useLocation } from 'react-router-dom'
import {
  BookHeart,
  ChartLine,
  BookMarked,
  BookOpenText,
  ClipboardCheck,
  Compass,
  DatabaseBackup,
  House,
  IdCard,
  LogOut,
  Medal,
  RefreshCw,
  Settings,
  Sparkles,
  Trophy,
  Users,
  X,
  type LucideIcon,
} from 'lucide-react'
import type { UserLevels } from '../../api'
import { api } from '../../apiClient'
import Badge from '../badge/Badge'
import LevelBadge from '../moonLevel/LevelBadge'
import { headlineText } from '../moonLevel/levelText'
import Icon from '../icon/Icon'
import { useAuth } from '../../auth/useAuth'
import { adminRoleKey } from '../../auth/roles'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './sidebar.module.css'

interface NavItem {
  to: string
  // dictionary key of the link text
  label: TranslationKey
  icon: LucideIcon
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

const focusableSelector = 'a[href], button:not([disabled]), input:not([disabled]), select:not([disabled]), [tabindex]:not([tabindex="-1"])'

interface SidebarProps {
  // the element id, referenced by the mobile menu button (aria-controls)
  id?: string
  // receives the element under "My works" that pages fill with a secondary
  // navigation (see SidebarSlotContext)
  subNavRef?: (element: HTMLElement | null) => void
  // phones (< 900px): the sidebar is a drawer, open or closed
  open?: boolean
  onClose?: () => void
}

// Sidebar is the app's main navigation: brand, the link groups (home,
// author area, reader area, rankings, platform), and the signed-in user with
// settings and logout. On wide screens it is a fixed column; on phones it
// is a drawer opened from the top bar (AppLayout), with focus kept inside
// while it is open and Escape to close.
export default function Sidebar({ id, subNavRef, open = false, onClose }: SidebarProps) {
  const { t, locale } = useI18n()
  const { user, isAuthor, canReview, canManage, logout } = useAuth()
  const ref = useRef<HTMLElement>(null)
  const closeRef = useRef<HTMLButtonElement>(null)
  const { pathname } = useLocation()
  const [levels, setLevels] = useState<UserLevels | null>(null)

  // the member's levels for the user block; reloaded on navigation, since
  // reading and writing earn moonlight. A failure just hides the badges.
  const userId = user?.id
  useEffect(() => {
    if (!userId) return
    let cancelled = false
    api.getMyLevels()
      .then((response) => {
        if (!cancelled) setLevels(response.data)
      })
      .catch(() => {
        if (!cancelled) setLevels(null)
      })
    return () => {
      cancelled = true
    }
  }, [userId, pathname, isAuthor])

  // drawer open: focus its close button, keep Tab inside, Escape closes
  useEffect(() => {
    if (!open) return
    const root = ref.current
    if (!root) return
    closeRef.current?.focus()
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') {
        event.preventDefault()
        onClose?.()
        return
      }
      if (event.key !== 'Tab' || !root) return
      const items = [...root.querySelectorAll<HTMLElement>(focusableSelector)].filter((el) => el.offsetParent !== null)
      if (items.length === 0) return
      const firstItem = items[0]
      const lastItem = items[items.length - 1]
      if (event.shiftKey && (document.activeElement === firstItem || !root.contains(document.activeElement))) {
        event.preventDefault()
        lastItem.focus()
      } else if (!event.shiftKey && (document.activeElement === lastItem || !root.contains(document.activeElement))) {
        event.preventDefault()
        firstItem.focus()
      }
    }
    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [open, onClose])

  // add pages here; a new group gets its own small heading in the sidebar.
  // Everyone is a reader; the author area is opt-in (Settings) and the
  // platform group is for reviewers and managers only. The backend re-checks.
  const navGroups: NavGroup[] = [
    {
      items: [
        { to: '/', label: 'sidebar.nav.home', icon: House, end: true },
      ],
    },
    {
      title: 'sidebar.groups.author',
      visible: isAuthor,
      items: [
        { to: '/works', label: 'sidebar.nav.works', icon: BookOpenText, subNav: true },
        { to: '/author/profile', label: 'sidebar.nav.authorProfile', icon: IdCard },
        { to: '/author/mcp', label: 'sidebar.nav.mcp', icon: Sparkles },
      ],
    },
    {
      title: 'sidebar.groups.reader',
      items: [
        { to: '/explore', label: 'sidebar.nav.explore', icon: Compass },
        { to: '/shelf', label: 'sidebar.nav.shelf', icon: BookMarked },
      ],
    },
    {
      title: 'sidebar.groups.rankings',
      items: [
        { to: '/rankings/novels', label: 'sidebar.nav.novelRanking', icon: BookHeart },
        { to: '/rankings/authors', label: 'sidebar.nav.authorRanking', icon: Trophy },
        { to: '/rankings/readers', label: 'sidebar.nav.readerRanking', icon: Medal },
      ],
    },
    {
      title: 'sidebar.groups.admin',
      visible: canReview,
      items: [
        { to: '/admin/review', label: 'sidebar.nav.review', icon: ClipboardCheck },
        { to: '/admin/analytics', label: 'sidebar.nav.analytics', icon: ChartLine, visible: canManage },
        { to: '/admin/users', label: 'sidebar.nav.users', icon: Users, visible: canManage },
        { to: '/admin/backup', label: 'sidebar.nav.backup', icon: DatabaseBackup, visible: canManage },
        { to: '/admin/maintenance', label: 'sidebar.nav.maintenance', icon: RefreshCw, visible: canManage },
      ],
    },
  ]

  // the link's name includes the levels, since its aria-label hides the badges
  let profileLabel = ''
  if (user) {
    const name = user.displayName
    if (levels?.author) {
      profileLabel = t('sidebar.profileLevels', { name, reader: headlineText(levels.reader.headline, t, locale), author: headlineText(levels.author.headline, t, locale) })
    } else if (levels) {
      profileLabel = t('sidebar.profileReaderLevel', { name, reader: headlineText(levels.reader.headline, t, locale) })
    } else {
      profileLabel = t('sidebar.profile', { name })
    }
  }

  return (
    <aside
      id={id}
      ref={ref}
      className={`${styles.sidebar} ${open ? styles.open : ''}`}
      aria-label={t('shell.mainNav')}
    >
      <div className={styles.top}>
        <Link to="/" className={styles.brand}>
          <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={24} height={24} />
          <span className={styles.wordmark}>{t('brand.name')}</span>
        </Link>
        {/* phones only: close the drawer */}
        <button ref={closeRef} type="button" className={`${styles.iconButton} ${styles.closeButton}`} onClick={onClose} aria-label={t('shell.closeMenu')}>
          <Icon icon={X} size={18} />
        </button>
      </div>

      <div className={styles.navArea}>
        {navGroups.filter((group) => group.visible !== false).map((group, index) => (
          <div key={group.title ?? index} className={styles.group}>
            {group.title && <p className={styles.groupTitle}>{t(group.title)}</p>}
            <nav className={styles.nav} aria-label={group.title ? t(group.title) : undefined}>
              {group.items.filter((item) => item.visible !== false).map((item) => (
                <Fragment key={item.to}>
                  <NavLink to={item.to} end={item.end} className={navItemClassName}>
                    <Icon icon={item.icon} className={styles.navIcon} />
                    <span className={styles.navLabel}>{t(item.label)}</span>
                  </NavLink>
                  {item.subNav && <div ref={subNavRef} className={styles.subNavSlot} />}
                </Fragment>
              ))}
            </nav>
          </div>
        ))}
      </div>

      <div className={styles.footer}>
        {user && (
          <NavLink
            to="/me"
            className={({ isActive }) => `${styles.user} ${isActive ? styles.userActive : ''}`}
            aria-label={profileLabel}
          >
            <span className={styles.avatar} aria-hidden="true">{[...user.displayName][0]?.toUpperCase()}</span>
            <span className={styles.userText}>
              <span className={styles.userName}>{user.displayName}</span>
              {(levels || user.adminRole !== 'none') && (
                <span className={styles.userBadges}>
                  {levels && <LevelBadge level={levels.reader} track="reader" compact />}
                  {levels?.author && <LevelBadge level={levels.author} track="author" compact />}
                  {user.adminRole !== 'none' && <Badge tone="neutral">{t(adminRoleKey(user.adminRole))}</Badge>}
                </span>
              )}
            </span>
          </NavLink>
        )}
        <NavLink
          to="/settings"
          className={({ isActive }) => `${styles.iconButton} ${isActive ? styles.iconButtonActive : ''}`}
          aria-label={t('sidebar.nav.settings')}
          title={t('sidebar.nav.settings')}
        >
          <Icon icon={Settings} />
        </NavLink>
        {/* the /settings guard sends the signed-out user to /login */}
        <button type="button" className={styles.iconButton} onClick={logout} aria-label={t('common.logout')} title={t('common.logout')}>
          <Icon icon={LogOut} />
        </button>
      </div>
    </aside>
  )
}
