import { useEffect, useId, type ReactNode } from 'react'
import styles from './modal.module.css'
import Button from '../button/button'
import { useI18n } from '../../i18n/useI18n'

interface ModalProps {
  isOpen: boolean
  onClose: () => void
  title: string
  children: ReactNode
  onSubmit?: () => void
  submitLabel?: string
  submitDisabled?: boolean
  // extra buttons, shown between Cancel and the submit button
  actions?: ReactNode
  // text of the closing button (default: Cancel), e.g. "Done"
  cancelLabel?: string
}

export default function Modal({ 
  isOpen, 
  onClose, 
  title, 
  children,
  onSubmit,
  submitLabel,
  submitDisabled = false,
  actions,
  cancelLabel,
}: ModalProps) {
  const { t } = useI18n()
  const titleId = useId()

  // Escape closes the dialog like Cancel
  useEffect(() => {
    if (!isOpen) return
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [isOpen, onClose])

  if (!isOpen) return null

  return (
    <div className={styles.overlay}>
      <div className={styles.modal} role="dialog" aria-modal="true" aria-labelledby={titleId}>
        <div className={styles.header}>
          <h2 id={titleId} className={styles.title}>{title}</h2>
        </div>
        <div className={styles.body}>
          {children}
        </div>
        <div className={styles.footer}>
          <Button variant="secondary" onClick={onClose}>
            {cancelLabel ?? t('common.cancel')}
          </Button>
          {actions}
          {onSubmit && (
            <Button onClick={onSubmit} disabled={submitDisabled}>
              {submitLabel ?? t('common.submit')}
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
