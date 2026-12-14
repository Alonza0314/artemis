import { useEffect, useId, useRef, useState, type FormEvent, type KeyboardEvent } from 'react'
import { Bookmark, BookmarkCheck, BookmarkPlus, Check, ChevronDown, Plus, Trash2 } from 'lucide-react'
import { ErrorCode, type ShelfGroup } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { validateGroupName } from '../../shelf/shelfGroup'
import { buttonClassName } from '../button/buttonClass'
import Icon from '../icon/Icon'
import NotificationContainer from '../notifications/NotificationContainer'
import styles from './shelf-button.module.css'

export interface ShelfState {
  inShelf: boolean
  // empty = ungrouped
  groupId: string
}

interface ShelfButtonProps {
  novelId: string
  // the state from the novel detail (inShelf / shelfGroupId)
  initial: ShelfState
  // button: "Add to shelf" + a group chooser (the novel page); icon: one
  // bookmark icon button that opens the chooser (the chapter page's bar)
  variant?: 'button' | 'icon'
  onChange?: (state: ShelfState) => void
}

interface Position {
  top: number
  left: number
  up: boolean
}

const panelWidth = 272

// ShelfButton puts a novel on the member's bookshelf. "Add to shelf" adds
// it ungrouped right away; the chooser picks a group (also a new one, made
// inline) or takes it off the shelf.
export default function ShelfButton({ novelId, initial, variant = 'button', onChange }: ShelfButtonProps) {
  const { t } = useI18n()
  const panelId = useId()
  const anchorRef = useRef<HTMLDivElement>(null)
  const triggerRef = useRef<HTMLButtonElement>(null)
  const panelRef = useRef<HTMLDivElement>(null)
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [state, setState] = useState<ShelfState>(initial)
  const [busy, setBusy] = useState(false)
  const [position, setPosition] = useState<Position | null>(null)
  const [groups, setGroups] = useState<ShelfGroup[] | null>(null)
  const [creating, setCreating] = useState(false)
  const [newName, setNewName] = useState('')
  const [nameError, setNameError] = useState<TranslationKey | null>(null)
  const open = position !== null

  function update(next: ShelfState) {
    setState(next)
    onChange?.(next)
  }

  function openPanel() {
    const rect = anchorRef.current?.getBoundingClientRect()
    if (!rect) return
    // the icon sits at the end of a bar: open towards the start; the button
    // opens under itself, unless there is no room on that side
    const fitsLeft = rect.left + panelWidth <= window.innerWidth - 8
    const alignLeft = variant === 'button' ? fitsLeft : rect.right - panelWidth < 8
    const left = Math.max(8, alignLeft ? rect.left : Math.min(rect.right - panelWidth, window.innerWidth - panelWidth - 8))
    const up = rect.bottom + 360 > window.innerHeight && rect.top > 360
    setPosition({ top: up ? rect.top - 6 : rect.bottom + 6, left, up })
    setCreating(false)
    setNewName('')
    setNameError(null)
    // the groups are loaded each time it opens, so a group made on the
    // shelf page meanwhile is there
    api.getMyShelf()
      .then((response) => setGroups(response.data.groups))
      .catch((error: unknown) => {
        setGroups([])
        addError(t(errorKey(error)))
      })
  }

  function close(focusTrigger: boolean) {
    setPosition(null)
    if (focusTrigger) triggerRef.current?.focus()
  }

  // focus the current choice (or the first one) once the groups are there
  useEffect(() => {
    if (!open || groups === null) return
    const panel = panelRef.current
    const current = panel?.querySelector<HTMLButtonElement>('button[aria-pressed="true"]')
    ;(current ?? panel?.querySelector<HTMLButtonElement>('button:not(:disabled)'))?.focus()
  }, [open, groups])

  useEffect(() => {
    if (!open) return
    function onPointerDown(event: PointerEvent) {
      const target = event.target as Node
      if (panelRef.current?.contains(target) || anchorRef.current?.contains(target)) return
      setPosition(null)
    }
    function onViewportChange(event: Event) {
      if (event.type === 'scroll' && panelRef.current?.contains(event.target as Node)) return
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

  function onPanelKeyDown(event: KeyboardEvent<HTMLDivElement>) {
    if (event.key === 'Escape') {
      event.preventDefault()
      event.stopPropagation()
      close(true)
    }
  }

  function groupName(id: string, list: ShelfGroup[] | null = groups): string {
    return list?.find((g) => g.id === id)?.name ?? ''
  }

  // put the novel in group id ('' = ungrouped)
  async function put(id: string, list: ShelfGroup[] | null = groups) {
    if (busy) return
    setBusy(true)
    const wasInShelf = state.inShelf
    try {
      await api.putShelfNovel(novelId, { groupId: id })
      update({ inShelf: true, groupId: id })
      close(true)
      const name = groupName(id, list)
      if (!wasInShelf) addSuccess(id ? t('shelf.toast.addedTo', { name }) : t('shelf.toast.added'))
      else addSuccess(id ? t('shelf.toast.moved', { name }) : t('shelf.toast.movedUngrouped'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setBusy(false)
    }
  }

  async function remove() {
    if (busy) return
    setBusy(true)
    try {
      await api.removeShelfNovel(novelId)
      update({ inShelf: false, groupId: '' })
      close(true)
      addSuccess(t('shelf.toast.removed'))
    } catch (error: unknown) {
      // already gone: the state is what was wanted
      if (errorCode(error) === ErrorCode.ShelfEntryNotFound) {
        update({ inShelf: false, groupId: '' })
        close(true)
      } else {
        addError(t(errorKey(error)))
      }
    } finally {
      setBusy(false)
    }
  }

  async function createAndPut(event: FormEvent) {
    event.preventDefault()
    if (busy) return
    const invalid = validateGroupName(newName)
    if (invalid) {
      setNameError(invalid)
      return
    }
    setBusy(true)
    let created: ShelfGroup
    try {
      created = (await api.createShelfGroup({ name: newName.trim() })).data
    } catch (error: unknown) {
      const code = errorCode(error)
      if (code === ErrorCode.ShelfGroupExists || code === ErrorCode.InvalidShelf) setNameError(errorKey(error))
      else addError(t(errorKey(error)))
      setBusy(false)
      return
    }
    const list = [...(groups ?? []), created]
    setGroups(list)
    setBusy(false)
    await put(created.id, list)
  }

  const current = state.inShelf ? state.groupId : null
  const options = [{ id: '', name: t('shelf.ungrouped') }, ...(groups ?? [])]

  const panel = position && (
    <div
      ref={panelRef}
      id={panelId}
      role="dialog"
      aria-label={state.inShelf ? t('shelf.button.moveTitle') : t('shelf.button.addTitle')}
      className={`${styles.panel} ${position.up ? styles.panelUp : ''}`}
      style={{ top: position.top, left: position.left, width: panelWidth }}
      onKeyDown={onPanelKeyDown}
    >
      <p className={styles.heading}>{state.inShelf ? t('shelf.button.moveTitle') : t('shelf.button.addTitle')}</p>
      {groups === null ? (
        <p className={styles.loading} role="status">{t('shelf.button.loading')}</p>
      ) : (
        <ul className={styles.options}>
          {options.map((option) => (
            <li key={option.id || 'ungrouped'}>
              <button
                type="button"
                className={styles.option}
                aria-pressed={current === option.id}
                disabled={busy}
                onClick={() => {
                  if (current === option.id) close(true)
                  else void put(option.id)
                }}
              >
                <span className={styles.optionName}>{option.name}</span>
                {current === option.id && <Icon icon={Check} size={14} className={styles.check} />}
              </button>
            </li>
          ))}
        </ul>
      )}
      <div className={styles.section}>
        {creating ? (
          <form className={styles.newGroup} onSubmit={createAndPut} noValidate>
            <label className={styles.srOnly} htmlFor={`${panelId}-name`}>{t('shelf.button.newGroupName')}</label>
            <input
              id={`${panelId}-name`}
              className={styles.input}
              value={newName}
              placeholder={t('shelf.button.newGroupName')}
              autoFocus
              aria-invalid={nameError ? true : undefined}
              aria-describedby={nameError ? `${panelId}-error` : undefined}
              onChange={(event) => {
                setNewName(event.target.value)
                setNameError(null)
              }}
            />
            <button type="submit" className={buttonClassName({ size: 'sm' })} disabled={busy}>
              {t('shelf.button.createAndAdd')}
            </button>
            {nameError && <p id={`${panelId}-error`} className={styles.error} role="alert">{t(nameError)}</p>}
          </form>
        ) : (
          <button type="button" className={styles.action} onClick={() => setCreating(true)} disabled={busy || groups === null}>
            <Icon icon={Plus} size={14} />
            {t('shelf.button.newGroup')}
          </button>
        )}
      </div>
      {state.inShelf && (
        <div className={styles.section}>
          <button type="button" className={`${styles.action} ${styles.danger}`} onClick={() => void remove()} disabled={busy}>
            <Icon icon={Trash2} size={14} />
            {t('shelf.button.remove')}
          </button>
        </div>
      )}
    </div>
  )

  const toggle = () => (open ? close(false) : openPanel())
  const notifications = <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

  if (variant === 'icon') {
    const label = state.inShelf ? t('shelf.button.iconInShelf') : t('shelf.button.iconAdd')
    return (
      <div ref={anchorRef} className={styles.anchor}>
        <button
          ref={triggerRef}
          type="button"
          className={`${buttonClassName({ variant: 'secondary', size: 'sm', iconOnly: true })} ${state.inShelf ? styles.active : ''}`}
          aria-label={label}
          title={label}
          aria-haspopup="dialog"
          aria-expanded={open}
          aria-controls={open ? panelId : undefined}
          onClick={toggle}
        >
          <Icon icon={state.inShelf ? BookmarkCheck : Bookmark} />
        </button>
        {panel}
        {notifications}
      </div>
    )
  }

  return (
    <div ref={anchorRef} className={styles.anchor}>
      {state.inShelf ? (
        <button
          ref={triggerRef}
          type="button"
          className={`${buttonClassName({ variant: 'secondary' })} ${styles.active}`}
          aria-haspopup="dialog"
          aria-expanded={open}
          aria-controls={open ? panelId : undefined}
          onClick={toggle}
        >
          <Icon icon={BookmarkCheck} />
          {t('shelf.button.inShelf')}
          <Icon icon={ChevronDown} size={14} />
        </button>
      ) : (
        <div className={styles.split}>
          <button
            type="button"
            className={`${buttonClassName({ variant: 'secondary' })} ${styles.splitMain}`}
            disabled={busy}
            onClick={() => void put('', groups)}
          >
            <Icon icon={BookmarkPlus} />
            {t('shelf.button.add')}
          </button>
          <button
            ref={triggerRef}
            type="button"
            className={`${buttonClassName({ variant: 'secondary', iconOnly: true })} ${styles.splitToggle}`}
            aria-label={t('shelf.button.chooseGroup')}
            title={t('shelf.button.chooseGroup')}
            aria-haspopup="dialog"
            aria-expanded={open}
            aria-controls={open ? panelId : undefined}
            onClick={toggle}
          >
            <Icon icon={ChevronDown} />
          </button>
        </div>
      )}
      {panel}
      {notifications}
    </div>
  )
}
