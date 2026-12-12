import { NavLink, useNavigate } from 'react-router-dom'
import Button from '../button/button'
import LanguageSwitcher from '../languageSwitcher/LanguageSwitcher'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './sidebar.module.css'

interface NavItem {
  to: string
  // dictionary key of the link text
  label: TranslationKey
  // match only this exact path, not its children (e.g. "/")
  end?: boolean
}

interface NavGroup {
  // shown above the group's links; leave empty for the top group
  title?: TranslationKey
  items: NavItem[]
}

// add pages here; a new group gets its own small heading in the sidebar
const navGroups: NavGroup[] = [
  {
    items: [
      { to: '/', label: 'sidebar.nav.home', end: true },
    ],
  },
]

function navItemClassName({ isActive }: { isActive: boolean }): string {
  return `${styles.navItem} ${isActive ? styles.navItemActive : ''}`
}

export default function Sidebar() {
  const navigate = useNavigate()
  const { t } = useI18n()

  function handleLogout() {
    localStorage.removeItem('token')
    navigate('/login', { replace: true })
  }

  return (
    <aside className={styles.sidebar}>
      <div>
        <div className={styles.brand}>
          <img className={styles.logo} src="/artemis-icon-192.png" alt="" width={40} height={40} />
          <div>
            <p className={styles.wordmark}>{t('brand.name')}</p>
            <p className={styles.tagline}>{t('sidebar.tagline')}</p>
          </div>
        </div>

        {navGroups.map((group, index) => (
          <div key={group.title ?? index}>
            {group.title && <p className={styles.navGroup}>{t(group.title)}</p>}
            <nav className={styles.nav}>
              {group.items.map((item) => (
                <NavLink key={item.to} to={item.to} end={item.end} className={navItemClassName}>{t(item.label)}</NavLink>
              ))}
            </nav>
          </div>
        ))}
      </div>

      <div className={styles.footer}>
        <LanguageSwitcher />
        <Button variant="ghost" onClick={handleLogout} block>{t('common.logout')}</Button>
      </div>
    </aside>
  )
}
