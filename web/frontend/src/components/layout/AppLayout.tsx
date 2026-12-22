import { useCallback, useEffect, useRef, useState } from 'react'
import { Link, Outlet, useLocation } from 'react-router-dom'
import { Menu } from 'lucide-react'
import Sidebar from '../sidebar/Sidebar'
import Icon from '../icon/Icon'
import { SidebarSlotContext } from './sidebarSlot'
import MaintenanceBanner from '../maintenance/MaintenanceBanner'
import MaintenanceOverlay from '../maintenance/MaintenanceOverlay'
import GoogleLinkPrompt from '../googleLinkPrompt/GoogleLinkPrompt'
import { useAuth } from '../../auth/useAuth'
import { useI18n } from '../../i18n/useI18n'
import { useMaintenance } from '../../maintenance/useMaintenance'
import { useAnalyticsBeacon } from '../../analytics/beacon'
import styles from './app-layout.module.css'

const sidebarId = 'app-sidebar'

// AppLayout is the frame of every signed-in page: the sidebar on the left,
// the routed page on the right. On phones (< 900px) a top bar with the
// brand and a menu button replaces the column and opens the sidebar as a
// drawer, which closes on navigation, Escape or a tap on the backdrop.
// Pages can add a secondary navigation under the sidebar's "My works" link
// through SidebarSlotContext.
//
// While the platform is locked for maintenance an overlay covers the page;
// the page stays mounted (and inert) underneath, so unsaved edits survive.
// A manager on the version update page works without the overlay.
export default function AppLayout() {
  const { t } = useI18n()
  const location = useLocation()
  const { canManage } = useAuth()
  const { locked } = useMaintenance()
  const showOverlay = locked && !(canManage && location.pathname === '/admin/maintenance')
  // page views and time on the site, for the platform analytics
  useAnalyticsBeacon(locked)
  const [slot, setSlot] = useState<HTMLElement | null>(null)
  // the drawer is open for the location it was opened on, so any
  // navigation closes it without an effect
  const [openedAt, setOpenedAt] = useState<string | null>(null)
  const drawerOpen = openedAt === location.key
  const menuButtonRef = useRef<HTMLButtonElement>(null)

  const closeDrawer = useCallback(() => {
    setOpenedAt(null)
    menuButtonRef.current?.focus()
  }, [])

  // the page under the open drawer does not scroll
  useEffect(() => {
    if (!drawerOpen) return
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previous
    }
  }, [drawerOpen])

  return (
    <SidebarSlotContext.Provider value={slot}>
      <div className={styles.layout} inert={showOverlay}>
        <header className={styles.topbar}>
          <button
            ref={menuButtonRef}
            type="button"
            className={styles.menuButton}
            onClick={() => (drawerOpen ? closeDrawer() : setOpenedAt(location.key))}
            aria-controls={sidebarId}
            aria-expanded={drawerOpen}
            aria-label={drawerOpen ? t('shell.closeMenu') : t('shell.openMenu')}
          >
            <Icon icon={Menu} size={20} />
          </button>
          <Link to="/" className={styles.brand}>
            <img src="/artemis-icon-192.png" alt="" width={24} height={24} className={styles.logo} />
            <span>{t('brand.name')}</span>
          </Link>
        </header>

        <Sidebar id={sidebarId} subNavRef={setSlot} open={drawerOpen} onClose={closeDrawer} />
        {drawerOpen && <div className={styles.backdrop} data-drawer-backdrop onClick={closeDrawer} aria-hidden="true" />}

        <main className={styles.content}>
          <Outlet />
        </main>
        {/* the version update page shows the status itself */}
        {location.pathname !== '/admin/maintenance' && <MaintenanceBanner />}
        {/* members with a password and no Google account: offer to link one */}
        <GoogleLinkPrompt />
      </div>
      {showOverlay && <MaintenanceOverlay canManage={canManage} />}
    </SidebarSlotContext.Provider>
  )
}
