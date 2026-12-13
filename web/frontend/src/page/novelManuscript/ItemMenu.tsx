import { useEffect, useId, useRef, useState, type KeyboardEvent } from 'react'
import Icon from './icons'
import styles from './item-menu.module.css'

export interface MenuItem {
  key: string
  label: string
  onSelect: () => void
  disabled?: boolean
  danger?: boolean
  // starts a new group with this heading (e.g. "Move to volume")
  group?: string
}

interface ItemMenuProps {
  // accessible name of the trigger, e.g. "More actions for Chapter 3"
  label: string
  items: MenuItem[]
  disabled?: boolean
}

interface Position {
  top: number
  left: number
  // open upwards when there is no room below
  up: boolean
}

const menuWidth = 224

// ItemMenu is a small "⋯" menu: a button that opens a list of actions. It
// is placed fixed next to the button, so a scrolling list does not clip it.
// Arrow keys move between the items, Escape closes it and gives the focus
// back to the button; a click outside, scrolling or resizing closes it too.
export default function ItemMenu({ label, items, disabled = false }: ItemMenuProps) {
  const menuId = useId()
  const buttonRef = useRef<HTMLButtonElement>(null)
  const menuRef = useRef<HTMLDivElement>(null)
  const [position, setPosition] = useState<Position | null>(null)
  const open = position !== null

  function openMenu() {
    const rect = buttonRef.current?.getBoundingClientRect()
    if (!rect) return
    const left = Math.max(8, Math.min(rect.right - menuWidth, window.innerWidth - menuWidth - 8))
    const up = rect.bottom + 280 > window.innerHeight && rect.top > 280
    setPosition({ top: up ? rect.top - 4 : rect.bottom + 4, left, up })
  }

  function close(focusButton: boolean) {
    setPosition(null)
    if (focusButton) buttonRef.current?.focus()
  }

  // focus the first item when it opens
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
        className={styles.trigger}
        aria-label={label}
        title={label}
        aria-haspopup="menu"
        aria-expanded={open}
        aria-controls={open ? menuId : undefined}
        disabled={disabled}
        onClick={() => (open ? close(false) : openMenu())}
      >
        <Icon name="more" size={16} />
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
              {item.group && <div className={styles.group} role="presentation">{item.group}</div>}
              <button
                type="button"
                role="menuitem"
                className={`${styles.item} ${item.danger ? styles.itemDanger : ''}`}
                disabled={item.disabled}
                onClick={() => {
                  close(true)
                  item.onSelect()
                }}
              >
                {item.label}
              </button>
            </div>
          ))}
        </div>
      )}
    </>
  )
}
