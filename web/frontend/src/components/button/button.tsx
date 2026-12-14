import type { LucideIcon } from 'lucide-react'
import type { ReactNode } from 'react'
import Icon from '../icon/Icon'
import { buttonClassName, type ButtonSize, type ButtonVariant } from './buttonClass'

interface ButtonProps {
  // the label; leave out for an icon-only button (then ariaLabel is required)
  children?: ReactNode
  onClick?: () => void
  variant?: ButtonVariant
  // md (36px, default) or sm (30px, toolbars, table rows, card headers)
  size?: ButtonSize
  // a lucide icon shown before the label
  icon?: LucideIcon
  type?: 'button' | 'submit' | 'reset'
  disabled?: boolean
  // stretch to the full width of the parent
  block?: boolean
  // accessible name, for icon-only buttons
  ariaLabel?: string
  // a tooltip, e.g. the name of an icon-only button
  title?: string
  className?: string
}

export default function Button({
  children,
  onClick,
  variant = 'primary',
  size = 'md',
  icon,
  type = 'button',
  disabled = false,
  block = false,
  ariaLabel,
  title,
  className,
}: ButtonProps) {
  const iconOnly = !!icon && (children === undefined || children === null || children === false)
  return (
    <button
      type={type}
      className={`${buttonClassName({ variant, size, block, iconOnly })} ${className ?? ''}`}
      onClick={onClick}
      disabled={disabled}
      aria-label={ariaLabel}
      title={title}
    >
      {icon && <Icon icon={icon} size={size === 'sm' ? 14 : 16} />}
      {children}
    </button>
  )
}
