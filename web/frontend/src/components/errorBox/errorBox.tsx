import { useI18n } from '../../i18n/useI18n'
import Toast, { type ToastMessage } from '../toast/Toast'

interface ErrorBoxProps {
  errors: ToastMessage[]
  onClose: (id: string) => void
  duration?: number
  // toasts already shown above this stack
  offset?: number
}

// ErrorBox shows error notifications as a stack of toasts, top right.
export default function ErrorBox({ errors, onClose, duration = 5000, offset = 0 }: ErrorBoxProps) {
  const { t } = useI18n()
  return (
    <>
      {errors.map((error, index) => (
        <Toast key={error.id} toast={error} tone="error" onClose={onClose} duration={duration} index={offset + index} closeLabel={t('notification.closeError')} />
      ))}
    </>
  )
}
