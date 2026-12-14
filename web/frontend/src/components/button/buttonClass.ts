import styles from './button.module.css'

export type ButtonVariant = 'primary' | 'secondary' | 'ghost' | 'danger'
export type ButtonSize = 'sm' | 'md'

// buttonClassName gives a link (or any element) the look of a Button, e.g.
// <Link className={buttonClassName({ variant: 'secondary' })}>
export function buttonClassName({
  variant = 'primary',
  size = 'md',
  block = false,
  iconOnly = false,
}: { variant?: ButtonVariant, size?: ButtonSize, block?: boolean, iconOnly?: boolean } = {}): string {
  return [styles.button, styles[variant], styles[size], block ? styles.block : '', iconOnly ? styles.iconOnly : '']
    .filter(Boolean)
    .join(' ')
}
