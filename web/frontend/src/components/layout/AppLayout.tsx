import { Outlet } from 'react-router-dom'
import Sidebar from '../sidebar/Sidebar'
import styles from './app-layout.module.css'

// AppLayout is the frame of every signed-in page: the sidebar on the left,
// the routed page on the right.
export default function AppLayout() {
  return (
    <div className={styles.layout}>
      <Sidebar />
      <main className={styles.content}>
        <Outlet />
      </main>
    </div>
  )
}
