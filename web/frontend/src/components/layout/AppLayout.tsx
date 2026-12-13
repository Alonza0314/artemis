import { useState } from 'react'
import { Outlet } from 'react-router-dom'
import Sidebar from '../sidebar/Sidebar'
import { SidebarSlotContext } from './sidebarSlot'
import styles from './app-layout.module.css'

// AppLayout is the frame of every signed-in page: the sidebar on the left,
// the routed page on the right. Pages can add a secondary navigation under
// the sidebar's "My works" link through SidebarSlotContext.
export default function AppLayout() {
  const [slot, setSlot] = useState<HTMLElement | null>(null)
  return (
    <SidebarSlotContext.Provider value={slot}>
      <div className={styles.layout}>
        <Sidebar subNavRef={setSlot} />
        <main className={styles.content}>
          <Outlet />
        </main>
      </div>
    </SidebarSlotContext.Provider>
  )
}
