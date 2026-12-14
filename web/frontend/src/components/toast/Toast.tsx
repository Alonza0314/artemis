import { useEffect } from 'react'
import { CircleAlert, CircleCheck, X } from 'lucide-react'
import Icon from '../icon/Icon'
import styles from './toast.module.css'

export interface ToastMessage {
  id: string
  message: string
  timestamp: number
}

interface ToastProps {
  toast: ToastMessage
  tone: 'error' | 'success'
  onClose: (id: string) => void
  duration: number
  // its place in the stack, from the top
  index: number
  closeLabel: string
}

// Toast is one notification in the top-right stack (ErrorBox, SuccessBox):
// an icon, the message and a close button; it closes itself after
// `duration` ms.
export default function Toast({ toast, tone, onClose, duration, index, closeLabel }: ToastProps) {
  useEffect(() => {
    const timer = setTimeout(() => onClose(toast.id), duration)
    return () => clearTimeout(timer)
  }, [toast.id, duration, onClose])

  return (
    <div
      className={`${styles.toast} ${styles[tone]}`}
      role={tone === 'error' ? 'alert' : 'status'}
      style={{ top: `${index * 4.25 + 1}rem`, animationDelay: `${index * 0.05}s` }}
    >
      <Icon icon={tone === 'error' ? CircleAlert : CircleCheck} className={styles.icon} />
      <span className={styles.message}>{toast.message}</span>
      <button type="button" className={styles.close} onClick={() => onClose(toast.id)} aria-label={closeLabel}>
        <Icon icon={X} size={14} />
      </button>
    </div>
  )
}
