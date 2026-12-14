import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type MouseEvent } from 'react'
import { Link, useLocation, useNavigate, useParams } from 'react-router-dom'
import { ErrorCode, type Note, type NoteSummary } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import AiBadge from '../../components/aiBadge/AiBadge'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { formatDate } from '../../i18n/format'
import type { Locale } from '../../i18n/locales'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { aiTouched, useNovelEvents } from '../../novel/useNovel'
import Icon from './icons'
import NoteEditor, { type NoteEditorHandle, type ViewMode } from './NoteEditor'
import { fallbackTitle, noteLimits, sortNotes, summaryOf } from './notes'
import styles from './novel-notes-page.module.css'

type LoadState = { kind: 'loading' } | { kind: 'error'; key: TranslationKey } | { kind: 'ready' }

// below this page width the list and the editor take turns; from `wideWidth`
// the editor also offers the side by side preview
const compactWidth = 760
const wideWidth = 1080
const viewStorageKey = 'artemis.notes.view'

function storedView(): ViewMode {
  try {
    const saved = localStorage.getItem(viewStorageKey)
    if (saved === 'edit' || saved === 'preview' || saved === 'split') return saved
  } catch {
    // storage unavailable (private mode, blocked): use the default
  }
  return 'edit'
}

// updatedLabel: the time for today's edits, else the date
function updatedLabel(iso: string, locale: Locale): string {
  const date = new Date(iso)
  if (Number.isNaN(date.getTime())) return iso
  if (date.toDateString() === new Date().toDateString()) {
    return new Intl.DateTimeFormat(locale, { hour: '2-digit', minute: '2-digit' }).format(date)
  }
  return formatDate(iso, locale)
}

// a plain click navigates inside the app; ctrl/cmd/shift/middle clicks keep
// the browser's "open in a new tab / window"
function isPlainClick(event: MouseEvent): boolean {
  return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey
}

interface LocationState {
  focusTitle?: boolean
}

// NovelNotesPage is the 隨筆 (notes) tab of a novel's workspace
// (/works/:novelId/notes and /notes/:noteId): a searchable list of free-form
// Markdown notes and the editor of the selected one. The selected note lives
// in the URL. Before switching notes (or creating one) the editor's pending
// edits are saved and awaited; when that fails the user stays on the note.
export default function NovelNotesPage() {
  const { t, locale } = useI18n()
  const { novelId = '', noteId } = useParams()
  const navigate = useNavigate()
  const location = useLocation()
  const focusTitle = (location.state as LocationState | null)?.focusTitle === true
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ kind: 'loading' })
  const [notes, setNotes] = useState<NoteSummary[]>([])
  const [query, setQuery] = useState('')
  const [creating, setCreating] = useState(false)
  const [view, setView] = useState<ViewMode>(storedView)
  // an action waiting for "discard and leave" while the open note has a conflict
  const [pendingLeave, setPendingLeave] = useState<(() => void) | null>(null)
  const [width, setWidth] = useState<number | null>(null)

  const editorRef = useRef<NoteEditorHandle | null>(null)
  // a note just created, handed to the editor so it opens without a fetch
  const [created, setCreated] = useState<Note | null>(null)
  const rootRef = useRef<HTMLDivElement>(null)
  const switchingRef = useRef(false)

  // ---- page width (the tab may be narrower than the window) ----

  useLayoutEffect(() => {
    const el = rootRef.current
    if (!el) return
    setWidth(el.getBoundingClientRect().width)
    const observer = new ResizeObserver((entries) => {
      const entry = entries[0]
      if (entry) setWidth(entry.contentRect.width)
    })
    observer.observe(el)
    return () => observer.disconnect()
  }, [])

  const compact = width !== null && width < compactWidth
  const wide = width !== null && width >= wideWidth

  // ---- list ----

  const loadList = useCallback(async () => {
    setLoad({ kind: 'loading' })
    try {
      const response = await api.listNotes(novelId)
      setNotes(sortNotes(response.data))
      setLoad({ kind: 'ready' })
    } catch (err) {
      setLoad({ kind: 'error', key: errorKey(err) })
    }
  }, [novelId])

  useEffect(() => {
    // fetching on mount / novel change is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadList()
  }, [loadList])

  // refreshList fetches the list again without the loading state (the AI
  // changed notes); a failure keeps the list as it is
  const refreshList = useCallback(async () => {
    try {
      const response = await api.listNotes(novelId)
      setNotes(sortNotes(response.data))
    } catch {
      // the next AI update or a reload tries again
    }
  }, [novelId])

  const clearAiMark = useCallback((id: string) => {
    setNotes((current) => current.map((n) => (n.id === id && n.aiPending ? { ...n, aiPending: false } : n)))
  }, [])

  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      setNotes((current) => current.map((n) => (n.aiPending ? { ...n, aiPending: false } : n)))
    } else if (aiTouched(event, 'note') && load.kind === 'ready') {
      void refreshList()
    }
  })

  const listPath = `/works/${novelId}/notes`
  const notePath = (id: string) => `/works/${novelId}/notes/${encodeURIComponent(id)}`

  const onSaved = useCallback((note: Note) => {
    setNotes((current) => {
      if (!current.some((n) => n.id === note.id)) return current
      return sortNotes(current.map((n) => (n.id === note.id ? summaryOf(note) : n)))
    })
  }, [])

  const removeFromList = useCallback((id: string) => {
    setNotes((current) => current.filter((n) => n.id !== id))
  }, [])

  const onGone = useCallback(() => {
    if (!noteId) return
    addError(t('notes.errors.gone'))
    removeFromList(noteId)
    navigate(listPath, { replace: true })
  }, [addError, listPath, navigate, noteId, removeFromList, t])

  const onDeleted = useCallback(() => {
    if (!noteId) return
    addSuccess(t('notes.deleted'))
    removeFromList(noteId)
    navigate(listPath, { replace: true })
  }, [addSuccess, listPath, navigate, noteId, removeFromList, t])

  const changeView = useCallback((next: ViewMode) => {
    setView(next)
    try {
      localStorage.setItem(viewStorageKey, next)
    } catch {
      // not remembered, that is fine
    }
  }, [])

  // ---- leaving the open note ----

  // guarded runs `action` once the open note's edits are saved. A failed
  // save keeps the user on the note; a conflict asks before discarding.
  const guarded = useCallback(
    async (action: () => void | Promise<void>) => {
      if (switchingRef.current) return
      switchingRef.current = true
      try {
        const editor = editorRef.current
        const result = editor ? await editor.flush() : 'ok'
        if (result === 'failed') {
          addError(t('notes.errors.unsavedStay'))
          return
        }
        if (result === 'conflict') {
          setPendingLeave(() => action)
          return
        }
        await action()
      } finally {
        switchingRef.current = false
      }
    },
    [addError, t],
  )

  const openNote = (id: string) => (event: MouseEvent<HTMLAnchorElement>) => {
    if (!isPlainClick(event)) return
    event.preventDefault()
    if (id === noteId) return
    void guarded(() => navigate(notePath(id)))
  }

  const backToList = () => {
    void guarded(() => navigate(listPath))
  }

  const create = async () => {
    if (notes.length >= noteLimits.notes) {
      addError(t('notes.errors.tooMany', { max: noteLimits.notes }))
      return
    }
    setCreating(true)
    try {
      const response = await api.createNote(novelId, { title: '', content: '' })
      setCreated(response.data)
      setNotes((current) => sortNotes([...current.filter((n) => n.id !== response.data.id), summaryOf(response.data)]))
      setQuery('')
      navigate(notePath(response.data.id), { state: { focusTitle: true } satisfies LocationState })
    } catch (err) {
      if (errorCode(err) === ErrorCode.InvalidNote && errorField(err) === 'novel') {
        addError(t('notes.errors.tooMany', { max: noteLimits.notes }))
      } else {
        addError(t(errorKey(err)))
      }
    } finally {
      setCreating(false)
    }
  }

  const onCreate = () => {
    if (creating) return
    void guarded(create)
  }

  const filtered = useMemo(() => {
    const q = query.trim().toLocaleLowerCase()
    if (!q) return notes
    return notes.filter(
      (n) => n.title.toLocaleLowerCase().includes(q) || n.excerpt.toLocaleLowerCase().includes(q),
    )
  }, [notes, query])

  // ---- render ----

  const notifications = (
    <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
  )

  const leaveModal = (
    <Modal
      isOpen={pendingLeave !== null}
      onClose={() => setPendingLeave(null)}
      title={t('notes.leave.title')}
      actions={
        <Button
          variant="danger"
          onClick={() => {
            const action = pendingLeave
            setPendingLeave(null)
            editorRef.current = null
            if (action) void action()
          }}
        >
          {t('notes.leave.confirm')}
        </Button>
      }
    >
      <p className={styles.modalText}>{t('notes.leave.body')}</p>
    </Modal>
  )

  let content
  if (load.kind === 'loading') {
    content = (
      <div className={styles.state} role="status">
        <span className={styles.spinner} aria-hidden="true" />
        {t('notes.loading')}
      </div>
    )
  } else if (load.kind === 'error') {
    content = (
      <div className={styles.state} role="alert">
        <p className={styles.stateTitle}>{t('notes.loadFailed')}</p>
        <p className={styles.stateText}>{t(load.key)}</p>
        <Button onClick={() => void loadList()}>{t('notes.retry')}</Button>
      </div>
    )
  } else if (notes.length === 0 && !noteId) {
    content = (
      <div className={styles.state}>
        <span className={styles.emptyIcon} aria-hidden="true">
          <Icon name="note" size={20} />
        </span>
        <h3 className={styles.stateTitle}>{t('notes.empty.title')}</h3>
        <p className={styles.emptyText}>{t('notes.empty.body')}</p>
        <Button onClick={onCreate} disabled={creating}>
          {creating ? t('notes.adding') : t('notes.empty.action')}
        </Button>
      </div>
    )
  } else {
    const showList = !compact || !noteId
    const showEditor = !compact || Boolean(noteId)
    const initialNote = noteId && created?.id === noteId ? created : undefined

    content = (
      <div className={`${styles.body} ${compact ? styles.bodyCompact : ''}`}>
        {showList && (
          <aside className={styles.listPane} aria-label={t('notes.listLabel')}>
            <div className={styles.listHeader}>
              <div className={styles.listTop}>
                <p className={styles.count}>{t('notes.count', { count: notes.length })}</p>
                <button type="button" className={styles.addButton} onClick={onCreate} disabled={creating}>
                  <Icon name="plus" size={14} />
                  {creating ? t('notes.adding') : t('notes.add')}
                </button>
              </div>
              <div className={styles.searchBox}>
                <Icon name="search" size={14} />
                <input
                  type="search"
                  className={styles.searchInput}
                  value={query}
                  onChange={(event) => setQuery(event.target.value)}
                  placeholder={t('notes.searchPlaceholder')}
                  aria-label={t('notes.search')}
                />
              </div>
            </div>
            {filtered.length === 0 ? (
              <p className={styles.noMatches}>{t('notes.noMatches', { query: query.trim() })}</p>
            ) : (
              <ul className={styles.list}>
                {filtered.map((note) => {
                  const title = note.title.trim() || fallbackTitle(note.excerpt)
                  const active = note.id === noteId
                  return (
                    <li key={note.id}>
                      <Link
                        to={notePath(note.id)}
                        className={`${styles.item} ${active ? styles.itemActive : ''}`}
                        aria-current={active ? 'page' : undefined}
                        onClick={openNote(note.id)}
                      >
                        <span className={styles.itemTop}>
                          <span className={`${styles.itemTitle} ${title ? '' : styles.itemUntitled}`}>
                            {title || t('notes.untitled')}
                          </span>
                          {note.aiPending && <AiBadge size="sm" />}
                          {note.pinned && (
                            <span className={styles.pin} title={t('notes.pinned')}>
                              <Icon name="pin" size={12} filled />
                              <span className={styles.srOnly}>{t('notes.pinned')}</span>
                            </span>
                          )}
                        </span>
                        <span className={styles.itemExcerpt}>
                          {note.excerpt || t('notes.emptyExcerpt')}
                        </span>
                        <time className={styles.itemDate} dateTime={note.updatedAt}>
                          {t('notes.updated', { date: updatedLabel(note.updatedAt, locale) })}
                        </time>
                      </Link>
                    </li>
                  )
                })}
              </ul>
            )}
          </aside>
        )}

        {showEditor && (
          <section className={styles.editorPane}>
            {noteId ? (
              <NoteEditor
                key={noteId}
                novelId={novelId}
                noteId={noteId}
                initialNote={initialNote}
                focusTitle={focusTitle}
                compact={compact}
                wide={wide}
                view={view}
                onViewChange={changeView}
                controller={editorRef}
                onSaved={onSaved}
                onReviewed={clearAiMark}
                onGone={onGone}
                onDeleted={onDeleted}
                onBack={backToList}
                onError={addError}
              />
            ) : (
              <div className={styles.noSelection}>
                <span className={styles.emptyIcon} aria-hidden="true">
                  <Icon name="note" size={20} />
                </span>
                <h3 className={styles.stateTitle}>{t('notes.noSelection.title')}</h3>
                <p className={styles.emptyText}>{t('notes.noSelection.body')}</p>
                <Button variant="secondary" onClick={onCreate} disabled={creating}>
                  {creating ? t('notes.adding') : t('notes.add')}
                </Button>
              </div>
            )}
          </section>
        )}
      </div>
    )
  }

  return (
    <div className={styles.page} ref={rootRef}>
      {notifications}
      {content}
      {leaveModal}
    </div>
  )
}
