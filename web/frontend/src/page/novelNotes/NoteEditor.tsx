import {
  useCallback,
  useEffect,
  useId,
  useImperativeHandle,
  useLayoutEffect,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
  type RefObject,
} from 'react'
import { ErrorCode, type Note } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import AiReviewChip from '../../components/aiBadge/AiReviewChip'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import { formatDate } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { aiTouched, useNovelEvents } from '../../novel/useNovel'
import { useMaintenanceEnd } from '../../maintenance/useMaintenance'
import Icon, { type IconName } from './icons'
import MarkdownPreview from './MarkdownPreview'
import { code, divider, indent, link, toc, prefixLines, wrap, type TextEdit, type TextState } from './markdownEdit'
import { noteLimits, runeLength } from './notes'
import styles from './note-editor.module.css'

// what a flush (save everything now) ended with: saved / nothing to save,
// a failed save, a version conflict (cannot be saved), or the note is gone
export type FlushResult = 'ok' | 'failed' | 'conflict' | 'gone'

// what the notes page can ask of the open editor
export interface NoteEditorHandle {
  // send pending edits now and wait for them (also for a save in flight)
  flush: () => Promise<FlushResult>
}

export type ViewMode = 'edit' | 'preview' | 'split'

interface Draft {
  title: string
  content: string
  pinned: boolean
}

type LoadState = { kind: 'loading' } | { kind: 'error'; key: TranslationKey } | { kind: 'ready' }

interface NoteEditorProps {
  novelId: string
  noteId: string
  // a note the page already has (just created), so it is not fetched again
  initialNote?: Note
  focusTitle: boolean
  compact: boolean
  // side by side preview is offered only when there is room for it
  wide: boolean
  view: ViewMode
  onViewChange: (view: ViewMode) => void
  controller: RefObject<NoteEditorHandle | null>
  onSaved: (note: Note) => void
  // the author marked the AI changes of this note as seen
  onReviewed: (noteId: string) => void
  onGone: () => void
  onDeleted: () => void
  onBack: () => void
  onError: (message: string) => void
}

const saveDelay = 800

function draftOf(note: Note): Draft {
  return { title: note.title, content: note.content, pinned: note.pinned }
}

// limitError is the translation key when the draft cannot be sent (the
// backend would refuse it), else null
function limitError(draft: Draft): TranslationKey | null {
  if (runeLength(draft.title.trim()) > noteLimits.title) return 'notes.errors.titleTooLong'
  if (runeLength(draft.content) > noteLimits.content) return 'notes.errors.contentTooLong'
  return null
}

// NoteEditor edits one note (the page mounts it with key={noteId}): title,
// Markdown content with a formatting toolbar and preview, pin and delete.
// Edits are saved automatically ~800ms after typing stops.
//
// Save loop: revisionRef counts edits, savedRevisionRef is the last one the
// server has. Only one PUT is in flight (inFlightRef); edits made meanwhile
// are sent right after it. A 409 NOTE_CONFLICT stops autosaving until the
// note is reloaded. flush() (via `controller`) waits for everything to be
// saved; the page calls it before switching notes. Unmounting without a
// flush (leaving the tab) sends pending edits once, best effort.
export default function NoteEditor({
  novelId,
  noteId,
  initialNote,
  focusTitle,
  compact,
  wide,
  view,
  onViewChange,
  controller,
  onSaved,
  onReviewed,
  onGone,
  onDeleted,
  onBack,
  onError,
}: NoteEditorProps) {
  const { t, locale } = useI18n()
  const titleId = useId()
  const contentId = useId()

  const [load, setLoad] = useState<LoadState>(initialNote ? { kind: 'ready' } : { kind: 'loading' })
  const [draft, setDraft] = useState<Draft>(() =>
    initialNote ? draftOf(initialNote) : { title: '', content: '', pinned: false },
  )
  const [createdAt, setCreatedAt] = useState(initialNote?.createdAt ?? '')
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [conflict, setConflict] = useState(false)
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)
  // the note carries an AI mark (the AI changed it, the author has not seen it)
  const [aiPending, setAiPending] = useState(initialNote?.aiPending ?? false)
  // the AI changed the note while it had unsaved edits here
  const [aiChanged, setAiChanged] = useState(false)

  const draftRef = useRef(draft)
  const versionRef = useRef(initialNote?.version ?? 0)
  const revisionRef = useRef(0)
  const savedRevisionRef = useRef(0)
  const inFlightRef = useRef<Promise<FlushResult> | null>(null)
  const conflictRef = useRef(false)
  const goneRef = useRef(false)
  const deletedRef = useRef(false)
  const disposedRef = useRef(false)
  const generationRef = useRef(0)
  const timerRef = useRef<number | undefined>(undefined)
  // the latest saveOnce, for the debounce timer
  const saveOnceRef = useRef<() => Promise<FlushResult>>(() => Promise.resolve('failed'))
  const titleRef = useRef<HTMLInputElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const pendingSelectionRef = useRef<[number, number] | null>(null)
  // set by Escape: the next Tab leaves the editor instead of indenting
  const tabReleasedRef = useRef(false)

  // callbacks from the page, read by timers and the unmount save
  const onSavedRef = useRef(onSaved)
  const onGoneRef = useRef(onGone)
  useEffect(() => {
    onSavedRef.current = onSaved
    onGoneRef.current = onGone
  }, [onSaved, onGone])

  // ---- loading ----

  const applyNote = useCallback((note: Note) => {
    const next = draftOf(note)
    draftRef.current = next
    versionRef.current = note.version
    revisionRef.current = 0
    savedRevisionRef.current = 0
    conflictRef.current = false
    setDraft(next)
    setCreatedAt(note.createdAt)
    setAiPending(note.aiPending)
    setAiChanged(false)
    setDirty(false)
    setSaveError(null)
    setConflict(false)
  }, [])

  const fetchNote = useCallback(async () => {
    const generation = ++generationRef.current
    window.clearTimeout(timerRef.current)
    setLoad({ kind: 'loading' })
    try {
      const response = await api.getNote(novelId, noteId)
      if (generation !== generationRef.current) return
      applyNote(response.data)
      setLoad({ kind: 'ready' })
    } catch (err) {
      if (generation !== generationRef.current) return
      if (errorCode(err) === ErrorCode.NoteNotFound) {
        goneRef.current = true
        onGoneRef.current()
        return
      }
      setLoad({ kind: 'error', key: errorKey(err) })
    }
  }, [applyNote, novelId, noteId])

  // reloadSilently fetches the note again without the loading state (the AI
  // changed it while there were no unsaved edits). Edits typed meanwhile win:
  // then the banner offers the reload instead.
  const reloadSilently = useCallback(async () => {
    const generation = generationRef.current
    const revision = revisionRef.current
    try {
      const response = await api.getNote(novelId, noteId)
      if (generation !== generationRef.current || disposedRef.current) return
      if (revisionRef.current !== revision || inFlightRef.current || conflictRef.current) {
        setAiChanged(true)
        return
      }
      applyNote(response.data)
    } catch (err) {
      if (generation !== generationRef.current || disposedRef.current) return
      if (errorCode(err) === ErrorCode.NoteNotFound) {
        goneRef.current = true
        onGoneRef.current()
      }
    }
  }, [applyNote, novelId, noteId])

  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      setAiPending(false)
      return
    }
    if (!aiTouched(event, 'note', noteId) || load.kind !== 'ready' || conflictRef.current) return
    const unsavedEdits = revisionRef.current !== savedRevisionRef.current || inFlightRef.current !== null
    if (unsavedEdits) setAiChanged(true)
    else void reloadSilently()
  })

  useEffect(() => {
    if (initialNote) return
    // fetching on mount is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchNote()
    // initialNote only matters for the first render of this note
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fetchNote])

  // a just-created note opens with its title focused
  useEffect(() => {
    if (focusTitle && load.kind === 'ready') titleRef.current?.focus()
  }, [focusTitle, load.kind])

  // ---- saving ----

  const schedule = useCallback((delay: number) => {
    window.clearTimeout(timerRef.current)
    if (conflictRef.current || goneRef.current || deletedRef.current || disposedRef.current) return
    timerRef.current = window.setTimeout(() => {
      // a save in flight schedules the next one when it is done
      if (!inFlightRef.current) void saveOnceRef.current()
    }, delay)
  }, [])

  // saveOnce sends the current draft once
  const saveOnce = useCallback((): Promise<FlushResult> => {
    if (conflictRef.current) return Promise.resolve('conflict')
    if (goneRef.current || deletedRef.current) return Promise.resolve('gone')
    const body = draftRef.current
    if (limitError(body)) return Promise.resolve('failed')
    const revision = revisionRef.current
    const generation = generationRef.current
    setSaving(true)
    const run = async (): Promise<FlushResult> => {
      let result: FlushResult = 'failed'
      try {
        const response = await api.updateNote(novelId, noteId, { version: versionRef.current, ...body })
        if (generation !== generationRef.current) return 'failed'
        versionRef.current = response.data.version
        savedRevisionRef.current = revision
        setSaveError(null)
        setCreatedAt(response.data.createdAt)
        // an author save clears the note's AI mark on the server
        setAiPending(false)
        onSavedRef.current({ ...response.data, aiPending: false })
        result = 'ok'
      } catch (err) {
        if (generation !== generationRef.current) return 'failed'
        const codeOfError = errorCode(err)
        if (codeOfError === ErrorCode.NoteConflict) {
          conflictRef.current = true
          setConflict(true)
          result = 'conflict'
        } else if (codeOfError === ErrorCode.NoteNotFound) {
          goneRef.current = true
          onGoneRef.current()
          result = 'gone'
        } else {
          const message = t(errorKey(err))
          const field = errorField(err)
          setSaveError(field ? t('notes.status.errorField', { message, field }) : message)
        }
      } finally {
        inFlightRef.current = null
        if (generation === generationRef.current && !disposedRef.current) {
          setSaving(false)
          const pending = revisionRef.current !== savedRevisionRef.current
          setDirty(pending)
          // edits made while saving go out right after; a failed save waits
          // for the next edit, a retry or a flush
          if (pending && result === 'ok' && !limitError(draftRef.current)) schedule(300)
        }
      }
      return result
    }
    const promise = run()
    inFlightRef.current = promise
    return promise
  }, [novelId, noteId, schedule, t])

  useEffect(() => {
    saveOnceRef.current = saveOnce
  }, [saveOnce])

  // a save refused by a maintenance lock (503) keeps the edits; they go out
  // as soon as the platform is unlocked
  useMaintenanceEnd(() => {
    if (revisionRef.current !== savedRevisionRef.current && !inFlightRef.current && !limitError(draftRef.current)) schedule(0)
  })

  const flush = useCallback(async (): Promise<FlushResult> => {
    window.clearTimeout(timerRef.current)
    // a few rounds: a save in flight, then whatever was typed meanwhile
    for (let round = 0; round < 5; round++) {
      if (inFlightRef.current) {
        await inFlightRef.current
        continue
      }
      if (conflictRef.current) return revisionRef.current === savedRevisionRef.current ? 'ok' : 'conflict'
      if (goneRef.current) return 'gone'
      if (revisionRef.current === savedRevisionRef.current) return 'ok'
      const result = await saveOnce()
      if (result !== 'ok') return result
    }
    return revisionRef.current === savedRevisionRef.current ? 'ok' : 'failed'
  }, [saveOnce])

  useImperativeHandle(controller, () => ({ flush }), [flush])

  const change = useCallback(
    (patch: Partial<Draft>, delay: number = saveDelay) => {
      const next = { ...draftRef.current, ...patch }
      draftRef.current = next
      setDraft(next)
      if (conflictRef.current) return
      revisionRef.current += 1
      setDirty(true)
      if (!limitError(next)) schedule(delay)
      else window.clearTimeout(timerRef.current)
    },
    [schedule],
  )

  // leaving the page: warn while edits are not saved yet
  const unsaved = dirty || saving
  useEffect(() => {
    if (!unsaved) return
    function onBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault()
      event.returnValue = ''
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [unsaved])

  // unmounting without a flush (e.g. another tab of the workspace): send
  // pending edits once, best effort, after a save in flight
  useEffect(() => {
    disposedRef.current = false
    return () => {
      disposedRef.current = true
      window.clearTimeout(timerRef.current)
      const send = () => {
        if (deletedRef.current || conflictRef.current || goneRef.current) return
        if (revisionRef.current === savedRevisionRef.current) return
        const body = draftRef.current
        if (limitError(body)) return
        savedRevisionRef.current = revisionRef.current
        api
          .updateNote(novelId, noteId, { version: versionRef.current, ...body })
          .then((response) => onSavedRef.current({ ...response.data, aiPending: false }))
          .catch(() => {})
      }
      if (inFlightRef.current) void inFlightRef.current.then(send)
      else send()
    }
  }, [novelId, noteId])

  // ---- textarea editing ----

  // after a fallback edit through React state, restore the selection once
  // the new value is in the DOM
  useLayoutEffect(() => {
    const selection = pendingSelectionRef.current
    const el = textareaRef.current
    if (!selection || !el) return
    pendingSelectionRef.current = null
    el.setSelectionRange(selection[0], selection[1])
  }, [draft.content])

  const textState = useCallback((): TextState | null => {
    const el = textareaRef.current
    if (!el) return null
    return { value: el.value, start: el.selectionStart, end: el.selectionEnd }
  }, [])

  // applyEdit makes one toolbar edit. execCommand('insertText') keeps the
  // browser's undo history and fires a normal input event (so onChange runs);
  // where it is unavailable the text is set through state instead.
  const applyEdit = useCallback(
    (edit: TextEdit) => {
      const el = textareaRef.current
      if (!el || conflictRef.current) return
      const before = el.value
      const expected = before.slice(0, edit.from) + edit.insert + before.slice(edit.to)
      el.focus()
      el.setSelectionRange(edit.from, edit.to)
      let applied: boolean
      try {
        applied =
          edit.insert === ''
            ? edit.from === edit.to || document.execCommand('delete')
            : document.execCommand('insertText', false, edit.insert)
      } catch {
        applied = false
      }
      if (applied && el.value === expected) {
        el.setSelectionRange(edit.selStart, edit.selEnd)
        return
      }
      pendingSelectionRef.current = [edit.selStart, edit.selEnd]
      change({ content: expected })
    },
    [change],
  )

  const runCommand = useCallback(
    (make: (state: TextState) => TextEdit | null) => {
      const state = textState()
      if (!state) return
      const edit = make(state)
      if (edit) applyEdit(edit)
    },
    [applyEdit, textState],
  )

  const commands: { icon: IconName; label: TranslationKey; make: (state: TextState) => TextEdit | null }[] = [
    { icon: 'heading', label: 'notes.toolbar.heading', make: (s) => prefixLines(s, 'heading') },
    { icon: 'bold', label: 'notes.toolbar.bold', make: (s) => wrap(s, '**', '**', t('notes.toolbar.boldPlaceholder')) },
    { icon: 'italic', label: 'notes.toolbar.italic', make: (s) => wrap(s, '*', '*', t('notes.toolbar.italicPlaceholder')) },
    { icon: 'bullet', label: 'notes.toolbar.bulletList', make: (s) => prefixLines(s, 'bullet') },
    { icon: 'numbered', label: 'notes.toolbar.numberedList', make: (s) => prefixLines(s, 'numbered') },
    { icon: 'task', label: 'notes.toolbar.taskList', make: (s) => prefixLines(s, 'task') },
    { icon: 'quote', label: 'notes.toolbar.quote', make: (s) => prefixLines(s, 'quote') },
    { icon: 'code', label: 'notes.toolbar.code', make: (s) => code(s, t('notes.toolbar.codePlaceholder')) },
    { icon: 'link', label: 'notes.toolbar.link', make: (s) => link(s, t('notes.toolbar.linkText')) },
    { icon: 'divider', label: 'notes.toolbar.divider', make: divider },
    { icon: 'toc', label: 'notes.toolbar.toc', make: toc },
  ]

  const onTextKeyDown = (event: ReactKeyboardEvent<HTMLTextAreaElement>) => {
    const mod = event.ctrlKey || event.metaKey
    if (mod && !event.altKey && !event.shiftKey) {
      const key = event.key.toLowerCase()
      if (key === 'b') {
        event.preventDefault()
        runCommand((s) => wrap(s, '**', '**', t('notes.toolbar.boldPlaceholder')))
        return
      }
      if (key === 'i') {
        event.preventDefault()
        runCommand((s) => wrap(s, '*', '*', t('notes.toolbar.italicPlaceholder')))
        return
      }
    }
    // Tab / Shift+Tab indent by four spaces. Escape first lets the next Tab
    // move the focus out of the editor as usual (keyboard users).
    if (event.key === 'Escape') {
      tabReleasedRef.current = true
      return
    }
    if (event.key === 'Tab' && !mod && !event.altKey && !event.nativeEvent.isComposing) {
      if (tabReleasedRef.current) {
        tabReleasedRef.current = false
        return
      }
      event.preventDefault()
      const state = textState()
      const edit = state ? indent(state, event.shiftKey) : null
      if (edit) applyEdit(edit)
      return
    }
    tabReleasedRef.current = false
  }

  // Ctrl/Cmd+S anywhere in the editor saves right away
  const onEditorKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === 's') {
      event.preventDefault()
      void flush()
    }
  }

  // ---- delete ----

  const doDelete = async () => {
    setDeleting(true)
    window.clearTimeout(timerRef.current)
    deletedRef.current = true
    try {
      // let a save in flight finish first, so it does not answer "not found"
      if (inFlightRef.current) await inFlightRef.current
      await api.deleteNote(novelId, noteId)
    } catch (err) {
      if (errorCode(err) !== ErrorCode.NoteNotFound) {
        deletedRef.current = false
        setDeleting(false)
        onError(t(errorKey(err)))
        return
      }
    }
    goneRef.current = true
    setConfirmDelete(false)
    onDeleted()
  }

  // ---- render ----

  const backButton = compact ? (
    <button type="button" className={styles.backButton} onClick={onBack}>
      <Icon name="back" size={16} />
      {t('notes.back')}
    </button>
  ) : null

  if (load.kind === 'loading') {
    return (
      <div className={styles.editor}>
        {backButton}
        <div className={styles.state} role="status">
          <span className={styles.spinner} aria-hidden="true" />
          {t('notes.editor.loading')}
        </div>
      </div>
    )
  }

  if (load.kind === 'error') {
    return (
      <div className={styles.editor}>
        {backButton}
        <div className={styles.state} role="alert">
          <p className={styles.stateTitle}>{t('notes.editor.loadFailed')}</p>
          <p className={styles.stateText}>{t(load.key)}</p>
          <Button onClick={() => void fetchNote()}>{t('notes.retry')}</Button>
        </div>
      </div>
    )
  }

  const titleLength = runeLength(draft.title.trim())
  const contentLength = runeLength(draft.content)
  const limit = limitError(draft)
  const effectiveView: ViewMode = view === 'split' && (!wide || compact) ? 'edit' : view
  const views: ViewMode[] = wide && !compact ? ['edit', 'preview', 'split'] : ['edit', 'preview']

  let status: { key: TranslationKey; tone: string }
  if (conflict) status = { key: 'notes.status.conflict', tone: styles.statusError }
  else if (saving) status = { key: 'notes.status.saving', tone: styles.statusSaving }
  else if (limit && dirty) status = { key: 'notes.status.failed', tone: styles.statusError }
  else if (saveError) status = { key: 'notes.status.failed', tone: styles.statusError }
  else if (dirty) status = { key: 'notes.status.unsaved', tone: styles.statusDirty }
  else status = { key: 'notes.status.saved', tone: styles.statusSaved }

  const errorMessage = limit
    ? t(limit, { max: limit === 'notes.errors.titleTooLong' ? noteLimits.title : noteLimits.content })
    : saveError
  const displayTitle = draft.title.trim() || t('notes.untitled')

  const editorPane = (
    <div className={styles.writePane}>
      <label htmlFor={contentId} className={styles.srOnly}>{t('notes.editor.content')}</label>
      <textarea
        id={contentId}
        ref={textareaRef}
        className={styles.textarea}
        value={draft.content}
        onChange={(event) => change({ content: event.target.value })}
        onKeyDown={onTextKeyDown}
        onFocus={() => {
          tabReleasedRef.current = false
        }}
        placeholder={t('notes.editor.contentPlaceholder')}
        readOnly={conflict}
        spellCheck
        aria-invalid={contentLength > noteLimits.content}
      />
    </div>
  )

  const previewPane = (
    <div className={styles.previewPane} aria-label={t('notes.view.preview')} role="region">
      <div className={styles.previewInner}>
        <MarkdownPreview
          content={draft.content}
          emptyText={t('notes.editor.previewEmpty')}
          tocLabel={t('notes.toc.label')}
          tocEmptyText={t('notes.toc.empty')}
        />
      </div>
    </div>
  )

  return (
    <div className={styles.editor} onKeyDown={onEditorKeyDown}>
      <div className={styles.topBar}>
        {backButton}
        <div className={styles.titleRow}>
          <label htmlFor={titleId} className={styles.srOnly}>{t('notes.editor.title')}</label>
          <input
            id={titleId}
            ref={titleRef}
            className={styles.titleInput}
            value={draft.title}
            onChange={(event) => change({ title: event.target.value })}
            onKeyDown={(event) => {
              // Enter moves on to the text
              if (event.key === 'Enter' && !event.nativeEvent.isComposing) {
                event.preventDefault()
                textareaRef.current?.focus()
              }
            }}
            placeholder={t('notes.untitled')}
            readOnly={conflict}
            autoComplete="off"
            aria-invalid={titleLength > noteLimits.title}
          />
          <span
            className={`${styles.counter} ${titleLength > noteLimits.title ? styles.counterOver : ''}`}
            aria-live="polite"
          >
            {t('notes.editor.counter', { count: titleLength, max: noteLimits.title })}
          </span>
        </div>
        <div className={styles.actions}>
          <span className={`${styles.status} ${status.tone}`} role="status" aria-live="polite">
            <span className={styles.statusDot} aria-hidden="true" />
            {t(status.key)}
          </span>
          <button
            type="button"
            className={`${styles.iconButton} ${draft.pinned ? styles.iconButtonActive : ''}`}
            onClick={() => change({ pinned: !draft.pinned }, 0)}
            aria-pressed={draft.pinned}
            title={t('notes.editor.pinHint')}
            disabled={conflict}
          >
            <Icon name="pin" size={16} filled={draft.pinned} />
            <span className={styles.srOnly}>{draft.pinned ? t('notes.editor.unpin') : t('notes.editor.pin')}</span>
          </button>
          <button
            type="button"
            className={`${styles.iconButton} ${styles.dangerButton}`}
            onClick={() => setConfirmDelete(true)}
            title={t('notes.editor.delete')}
          >
            <Icon name="trash" size={16} />
            <span className={styles.srOnly}>{t('notes.editor.delete')}</span>
          </button>
        </div>
      </div>

      {aiPending && (
        <div className={styles.aiRow}>
          <AiReviewChip
            target="note"
            targetId={noteId}
            onSeen={() => {
              setAiPending(false)
              onReviewed(noteId)
            }}
            onError={onError}
          />
        </div>
      )}

      {aiChanged && !conflict && (
        <div className={styles.aiChanged} role="alert">
          <div className={styles.bannerText}>
            <strong>{t('ai.changed.noteTitle')}</strong>
            <span>{t('ai.changed.noteBody')}</span>
          </div>
          <Button variant="secondary" onClick={() => void fetchNote()}>{t('ai.changed.reload')}</Button>
        </div>
      )}

      {conflict && (
        <div className={styles.conflict} role="alert">
          <div className={styles.bannerText}>
            <strong>{t('notes.conflict.title')}</strong>
            <span>{t('notes.conflict.body')}</span>
            <span className={styles.bannerNote}>{t('notes.conflict.discard')}</span>
          </div>
          <Button onClick={() => void fetchNote()}>{t('notes.conflict.reload')}</Button>
        </div>
      )}

      {errorMessage && !conflict && (
        <div className={styles.saveError} role="alert">
          <div className={styles.bannerText}>
            <strong>{t('notes.status.failedTitle')}</strong>
            <span>{errorMessage}</span>
          </div>
          {!limit && (
            <Button variant="secondary" onClick={() => void flush()} disabled={saving}>
              {t('notes.status.retry')}
            </Button>
          )}
        </div>
      )}

      <div className={styles.toolRow}>
        {effectiveView !== 'preview' ? (
          <div className={styles.toolbar} role="toolbar" aria-label={t('notes.toolbar.label')}>
            {commands.map((command) => (
              <button
                key={command.icon}
                type="button"
                className={styles.toolButton}
                // keep the textarea's selection when clicking
                onMouseDown={(event) => event.preventDefault()}
                onClick={() => runCommand(command.make)}
                title={t(command.label)}
                aria-label={t(command.label)}
                disabled={conflict}
              >
                <Icon name={command.icon} size={16} />
              </button>
            ))}
          </div>
        ) : (
          <span className={styles.toolbarSpacer} />
        )}
        <div className={styles.viewSwitch} role="group" aria-label={t('notes.view.label')}>
          {views.map((mode) => (
            <button
              key={mode}
              type="button"
              className={`${styles.viewButton} ${effectiveView === mode ? styles.viewButtonActive : ''}`}
              aria-pressed={effectiveView === mode}
              onClick={() => onViewChange(mode)}
            >
              {t(`notes.view.${mode}`)}
            </button>
          ))}
        </div>
      </div>

      <div className={`${styles.body} ${effectiveView === 'split' ? styles.bodySplit : ''}`}>
        {effectiveView !== 'preview' && editorPane}
        {effectiveView !== 'edit' && previewPane}
      </div>

      <div className={styles.footer}>
        <span className={styles.meta}>
          {createdAt ? t('notes.editor.createdAt', { date: formatDate(createdAt, locale) }) : ''}
        </span>
        <span
          className={`${styles.counter} ${contentLength > noteLimits.content ? styles.counterOver : ''}`}
        >
          {t('notes.editor.characters', { count: contentLength, max: noteLimits.content })}
        </span>
      </div>

      <Modal
        isOpen={confirmDelete}
        onClose={() => {
          if (!deleting) setConfirmDelete(false)
        }}
        title={t('notes.deleteModal.title')}
        actions={
          <Button variant="danger" onClick={() => void doDelete()} disabled={deleting}>
            {t('notes.deleteModal.confirm')}
          </Button>
        }
      >
        <p className={styles.modalText}>{t('notes.deleteModal.body', { title: displayTitle })}</p>
      </Modal>
    </div>
  )
}
