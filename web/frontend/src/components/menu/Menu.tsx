import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import { Check, Ellipsis, type LucideIcon } from 'lucide-react'
import Icon from '../icon/Icon'
import styles from './menu.module.css'

export interface MenuItem {
  key: string
  label: string
  onSelect: () => void
  icon?: LucideIcon
  disabled?: boolean
  danger?: boolean
  // shows a check mark (the current choice of a group of options)
  checked?: boolean
  // starts a new group with this heading (e.g. "Move to group")
  group?: string
  // a line above the item, without a heading
  divider?: boolean
}

interface MenuProps {
  // accessible name of the trigger, e.g. "Actions for 奇幻"
  label: string
  items: MenuItem[]
  disabled?: boolean
  className?: string
}

interface Position {
  top: number
  left: number
  // open upwards when there is no room below
  up: boolean
}

const menuWidth = 232

// Menu is a small "⋯" menu: an icon button that opens a list of actions,
// placed fixed next to the button so a scrolling list does not clip it.
// Arrow keys move between the items, Escape closes it and gives the focus
// back to the button; a click outside, scrolling or resizing closes it too.
export default function Menu({ label, items, disabled = false, className }: MenuProps) {
  const menuId = useId()
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const [position, setPosition] = useState<Position | null>(null)
  const open = position !== null

  function openMenu() {
    const rect = buttonRef.current?.getBoundingClientRect()
    if (!rect) return
    const left = Math.max(8, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - 8))
    const up = rect.bottom + 300 > window.innerHeight && rect.top > 300
    setPosition({ top: up ? rect.top - 4 : rect.bottom + 4, left, up })
  }

  function close(focusButton: boolean) {
    setPosition(null)
    if (focusButton) buttonRef.current?.focus()
  }

  useEffect(() => {
    if (!open) return
    menuRef.current?.querySelector<HTMLButtonElement>('button:not(:disabled)')?.focus()
  }, [open])

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: PointerEvent) {
      const target = event.target as Node
      if (menuRef.current?.contains(target) || buttonRef.current?.contains(target)) return
      setPosition(null)
    }
    function onViewportChange(event: Event) {
      if (event.type === 'scroll' && menuRef.current?.contains(event.target as Node)) return
      setPosition(null)
    }
    document.addEventListener('pointerdown', onPointerDown)
    window.addEventListener('resize', onViewportChange)
    window.addEventListener('scroll', onViewportChange, true)
    return () => {
      document.removeEventListener('pointerdown', onPointerDown)
      window.removeEventListener('resize', onViewportChange)
      window.removeEventListener('scroll', onViewportChange, true)
    }
  }, [open])

  function onMenuKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    const buttons = [...(menuRef.current?.querySelectorAll<HTMLButtonElement>('button:not(:disabled)') ?? [])]
    const index = buttons.indexOf(document.activeElement as HTMLButtonElement)
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      close(true)
    } else if (event.key === 'ArrowDown') {
      event.preventDefault()
      buttons[(index + 1) % buttons.length]?.focus()
    } else if (event.key === 'ArrowUp') {
      event.preventDefault()
      buttons[(index - 1 + buttons.length) % buttons.length]?.focus()
    } else if (event.key === 'Home') {
      event.preventDefault()
      buttons[0]?.focus()
    } else if (event.key === 'End') {
      event.preventDefault()
      buttons[buttons.length - 1]?.focus()
    } else if (event.key === 'Tab') {
      close(false)
    }
  }

  return (
    <>
      <button
        ref={buttonRef}
        type="button"
        className={`${styles.trigger} ${className ?? ''}`}
        aria-label={label}
        title={label}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        disabled={disabled}
        onClick={(event) => {
          event.preventDefault()
          event.stopPropagation()
          if (open) close(false)
          else openMenu()
        }}
      >
        <Icon icon={Ellipsis} />
      </button>
      {position && (
        <div
          ref={menuRef}
          id={menuId}
          role="menu"
          aria-label={label}
          className={`${styles.menu} ${position.up ? styles.menuUp : ''}`}
          style={{ top: position.top, left: position.left, width: menuWidth }}
          onKeyDown={onMenuKeyDown}
        >
          {items.map((item) => (
            <div key={item.key} role="none">
              {item.group ? (
                <div className={styles.group} role="presentation">{item.group}</div>
              ) : item.divider && <div className={styles.divider} role="presentation" />}
              <button
                type="button"
                role={item.checked === undefined ? 'menuitem' : 'menuitemradio'}
                aria-checked={item.checked}
                className={`${styles.item} ${item.danger ? styles.itemDanger : ''}`}
                disabled={item.disabled}
                onClick={() => {
                  close(true)
                  item.onSelect()
                }}
              >
                {item.icon && <Icon icon={item.icon} size={14} />}
                <span className={styles.label}>{item.label}</span>
                {item.checked && <Icon icon={Check} size={14} className={styles.check} />}
              </button>
            </div>
          ))}
        </div>
      )}
    </>
  )
}
