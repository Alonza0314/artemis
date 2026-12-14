import { useEffect, useId, useRef, type ReactNode } from 'react'
import { X } from 'lucide-react'
import styles from './modal.module.css'
import Button from '../button/button'
import { useI18n } from '../../i18n/useI18n'

interface ModalProps {
  isOpen: boolean
  onClose: () => void
  title: string
  // one line under the title (already translated)
  description?: ReactNode
  children: ReactNode
  onSubmit?: () => void
  submitLabel?: string
  submitDisabled?: boolean
  // the submit button's look: danger for destructive confirmations
  submitVariant?: 'primary' | 'danger'
  // extra buttons, shown between Cancel and the submit button
  actions?: ReactNode
  // text of the closing button (default: Cancel), e.g. "Done"
  cancelLabel?: string
  // sm 420px, md 520px (default), lg 720px
  size?: 'sm' | 'md' | 'lg'
}

// Modal is a centered dialog: a header with the title and a close button,
// the body, and the actions right-aligned in the footer. Escape and the
// close button act like Cancel; focus moves into the dialog when it opens
// and back to where it was when it closes.
export default function Modal({
  isOpen,
  onClose,
  title,
  description,
  children,
  onSubmit,
  submitLabel,
  submitDisabled = false,
  submitVariant = 'primary',
  actions,
  cancelLabel,
  size = 'md',
}: ModalProps) {
  const { t } = useI18n()
  const titleId = useId()
  const descriptionId = useId()
  const dialogRef = useRef<HTMLDivElement>(null)

  // Escape closes the dialog like Cancel
  useEffect(() => {
    if (!isOpen) return
    function handleKey(event: KeyboardEvent) {
      if (event.key === 'Escape') onClose()
    }
    document.addEventListener('keydown', handleKey)
    return () => document.removeEventListener('keydown', handleKey)
  }, [isOpen, onClose])

  // focus the dialog when it opens (unless something inside already has
  // focus, e.g. an autoFocus field) and restore focus when it closes
  useEffect(() => {
    if (!isOpen) return
    const previous = document.activeElement instanceof HTMLElement ? document.activeElement : null
    const dialog = dialogRef.current
    if (dialog && !dialog.contains(document.activeElement)) dialog.focus()
    return () => {
      if (previous && document.contains(previous)) previous.focus()
    }
  }, [isOpen])

  if (!isOpen) return null

  return (
    <div className={styles.overlay}>
      <div
        ref={dialogRef}
        className={`${styles.modal} ${styles[size]}`}
        role="dialog"
        aria-modal="true"
        aria-labelledby={titleId}
        aria-describedby={description ? descriptionId : undefined}
        tabIndex={-1}
      >
        <div className={styles.header}>
          <div className={styles.heading}>
            <h2 id={titleId} className={styles.title}>{title}</h2>
            {description && <p id={descriptionId} className={styles.description}>{description}</p>}
          </div>
          <Button variant="ghost" size="sm" icon={X} ariaLabel={t('common.close')} title={t('common.close')} onClick={onClose} />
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
            <Button variant={submitVariant} onClick={onSubmit} disabled={submitDisabled}>
              {submitLabel ?? t('common.submit')}
            </Button>
          )}
        </div>
      </div>
    </div>
  )
}
