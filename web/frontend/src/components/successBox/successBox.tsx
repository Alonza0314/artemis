import { useI18n } from '../../i18n/useI18n'
import Toast, { type ToastMessage } from '../toast/Toast'

interface SuccessBoxProps {
  successes: ToastMessage[]
  onClose: (id: string) => void
  duration?: number
  // toasts already shown above this stack
  offset?: number
}

// SuccessBox shows success notifications as a stack of toasts, top right.
export default function SuccessBox({ successes, onClose, duration = 3000, offset = 0 }: SuccessBoxProps) {
  const { t } = useI18n()
  return (
    <>
      {successes.map((success, index) => (
        <Toast key={success.id} toast={success} tone="success" onClose={onClose} duration={duration} index={offset + index} closeLabel={t('notification.closeSuccess')} />
      ))}
    </>
  )
}
