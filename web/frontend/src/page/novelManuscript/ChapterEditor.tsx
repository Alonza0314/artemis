import {
  useCallback,
  useEffect,
  useId,
  useImperativeHandle,
  useLayoutEffect,
  useMemo,
  useRef,
  useState,
  type KeyboardEvent as ReactKeyboardEvent,
  type RefObject,
} from 'react'
import type { Chapter } from '../../api'
import AiReviewChip from '../../components/aiBadge/AiReviewChip'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { chapterStatusKey, countWords, manuscriptLimits, runeLength } from '../../novel/manuscript'
import type { TextEdit } from '../novelNotes/markdownEdit'
import { indentParagraphs } from './chapterEdit'
import ChapterNav, { type NavTarget } from './ChapterNav'
import Icon from './icons'
import { limitError, useChapterDraft, type FlushResult } from './useChapterDraft'
import styles from './chapter-editor.module.css'

// what the manuscript page can ask of the open editor
export interface ChapterEditorHandle {
  // send pending edits now and wait for them (also for a save in flight)
  flush: () => Promise<FlushResult>
  // fetch the chapter again in the background (its review status changed)
  reload: () => Promise<void>
}

export type FocusTarget = 'title' | 'text'

interface ChapterEditorProps {
  novelId: string
  chapterId: string
  initialChapter?: Chapter
  // where the keyboard focus goes once the chapter is shown
  focusOnOpen?: FocusTarget
  compact: boolean
  // "Chapter 3" when it has no title; the volume it is in
  fallbackTitle: string
  volumeName: string
  prev?: NavTarget
  next?: NavTarget
  onNavigate: (chapterId: string) => void
  focusMode: boolean
  onFocusModeChange: (on: boolean) => void
  controller: RefObject<ChapterEditorHandle | null>
  onSaved: (chapter: Chapter) => void
  onLoaded?: (chapter: Chapter) => void
  onReviewed: (chapterId: string) => void
  onGone: () => void
  onDeleted: () => void
  onBack: () => void
  onError: (message: string) => void
  // withdraw the review submission this chapter is in (the page asks
  // first); shown while the chapter is in review
  onWithdraw?: () => void
}

// ChapterEditor edits one chapter (the page mounts it with
// key={chapterId}): the title, the text on a book-like page, its review
// status (with the reviewer's feedback, and read-only while in review),
// previous / next, delete, and a focus mode that covers the whole window.
// Saving is automatic (see useChapterDraft).
export default function ChapterEditor({
  novelId,
  chapterId,
  initialChapter,
  focusOnOpen,
  compact,
  fallbackTitle,
  volumeName,
  prev,
  next,
  onNavigate,
  focusMode,
  onFocusModeChange,
  controller,
  onSaved,
  onLoaded,
  onReviewed,
  onGone,
  onDeleted,
  onBack,
  onError,
  onWithdraw,
}: ChapterEditorProps) {
  const { t, locale } = useI18n()
  const titleId = useId()
  const contentId = useId()
  const {
    load,
    draft,
    meta,
    reloadSilently,
    conflictReason,
    change,
    flush,
    fetchChapter,
    saving,
    dirty,
    saveError,
    conflict,
    aiPending,
    setAiPending,
    aiChanged,
    remove,
  } = useChapterDraft({ novelId, chapterId, initialChapter, onSaved, onLoaded, onGone })
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)

  const rootRef = useRef<HTMLDivElement>(null)
  const titleRef = useRef<HTMLInputElement>(null)
  const textareaRef = useRef<HTMLTextAreaElement>(null)
  const focusButtonRef = useRef<HTMLButtonElement>(null)
  const pendingSelectionRef = useRef<[number, number] | null>(null)
  // set by Escape: the next Tab leaves the text instead of indenting
  const tabReleasedRef = useRef(false)

  useImperativeHandle(controller, () => ({ flush, reload: reloadSilently }), [flush, reloadSilently])

  // in review the chapter is locked: shown, not edited
  const inReview = meta.status === 'pending'
  const readOnly = conflict || inReview

  const words = useMemo(() => countWords(draft.content), [draft.content])

  // the keyboard focus moves into the chapter once it is shown
  useEffect(() => {
    if (load.kind !== 'ready' || !focusOnOpen) return
    if (focusOnOpen === 'title') titleRef.current?.focus()
    else textareaRef.current?.focus({ preventScroll: true })
  }, [focusOnOpen, load.kind])

  // ---- focus mode: no page scrolling, Tab stays inside ----

  useEffect(() => {
    if (!focusMode) return
    const previous = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    return () => {
      document.body.style.overflow = previous
    }
  }, [focusMode])

  const setFocus = useCallback((on: boolean) => {
    onFocusModeChange(on)
    if (on) textareaRef.current?.focus({ preventScroll: true })
    else focusButtonRef.current?.focus()
  }, [onFocusModeChange])

  // ---- text editing ----

  useLayoutEffect(() => {
    const selection = pendingSelectionRef.current
    const el = textareaRef.current
    if (!selection || !el) return
    pendingSelectionRef.current = null
    el.setSelectionRange(selection[0], selection[1])
  }, [draft.content])

  // applyEdit keeps the browser's undo history with execCommand where it
  // works, else sets the text through state (see the note editor)
  const applyEdit = useCallback((edit: TextEdit) => {
    const el = textareaRef.current
    if (!el || readOnly) return
    const before = el.value
    const expected = before.slice(0, edit.from) + edit.insert + before.slice(edit.to)
    el.focus()
    el.setSelectionRange(edit.from, edit.to)
    let applied: boolean
    try {
      applied = edit.insert === ''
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
  }, [change, readOnly])

  const onTextKeyDown = (event: ReactKeyboardEvent<HTMLTextAreaElement>) => {
    const mod = event.ctrlKey || event.metaKey
    // Tab / Shift+Tab add or remove the paragraph indent (two full-width spaces). Escape
    // first lets the next Tab move the focus on as usual.
    if (event.key === 'Escape') {
      tabReleasedRef.current = true
      return
    }
    if (event.key === 'Tab' && !mod && !event.altKey && !event.nativeEvent.isComposing && !readOnly) {
      if (tabReleasedRef.current) {
        tabReleasedRef.current = false
        return
      }
      event.preventDefault()
      const el = textareaRef.current
      const edit = el ? indentParagraphs({ value: el.value, start: el.selectionStart, end: el.selectionEnd }, event.shiftKey) : null
      if (edit) applyEdit(edit)
      return
    }
    tabReleasedRef.current = false
  }

  const onEditorKeyDown = (event: ReactKeyboardEvent<HTMLDivElement>) => {
    // Ctrl/Cmd+S anywhere in the editor saves right away
    if ((event.ctrlKey || event.metaKey) && !event.altKey && event.key.toLowerCase() === 's') {
      event.preventDefault()
      void flush()
      return
    }
    if (!focusMode || confirmDelete) return
    if (event.key === 'Escape') {
      event.preventDefault()
      onFocusModeChange(false)
      return
    }
    // keep Tab inside the focus mode overlay
    if (event.key === 'Tab' && !event.defaultPrevented) {
      const focusable = [...(rootRef.current?.querySelectorAll<HTMLElement>(
        'button:not(:disabled), input:not(:disabled), textarea, a[href]',
      ) ?? [])].filter((el) => el.offsetParent !== null)
      const first = focusable[0]
      const last = focusable[focusable.length - 1]
      if (event.shiftKey && document.activeElement === first) {
        event.preventDefault()
        last?.focus()
      } else if (!event.shiftKey && document.activeElement === last) {
        event.preventDefault()
        first?.focus()
      }
    }
  }

  // ---- delete ----

  const doDelete = async () => {
    setDeleting(true)
    const problem = await remove()
    if (problem) {
      setDeleting(false)
      onError(problem)
      return
    }
    setConfirmDelete(false)
    if (focusMode) onFocusModeChange(false)
    onDeleted()
  }

  // ---- render ----

  const backButton = compact ? (
    <button type="button" className={styles.backButton} onClick={onBack}>
      <Icon name="back" size={16} />
      {t('manuscript.back')}
    </button>
  ) : null

  if (load.kind !== 'ready') {
    return (
      <div className={`${styles.editor} ${focusMode ? styles.focusMode : ''}`}>
        {backButton}
        {load.kind === 'loading' ? (
          <div className={styles.state} role="status">
            <span className={styles.spinner} aria-hidden="true" />
            {t('manuscript.editor.loading')}
          </div>
        ) : (
          <div className={styles.state} role="alert">
            <p className={styles.stateTitle}>{t('manuscript.editor.loadFailed')}</p>
            <p className={styles.stateText}>{t(load.key)}</p>
            <Button onClick={() => void fetchChapter()}>{t('manuscript.retry')}</Button>
          </div>
        )}
      </div>
    )
  }

  const titleLength = runeLength(draft.title.trim())
  const contentLength = runeLength(draft.content)
  const limit = limitError(draft)

  let status: { key: TranslationKey, tone: string }
  if (conflict) status = { key: 'manuscript.status.conflict', tone: styles.statusError }
  else if (saving) status = { key: 'manuscript.status.saving', tone: styles.statusSaving }
  else if ((limit && dirty) || saveError) status = { key: 'manuscript.status.failed', tone: styles.statusError }
  else if (dirty) status = { key: 'manuscript.status.unsaved', tone: styles.statusDirty }
  else status = { key: 'manuscript.status.saved', tone: styles.statusSaved }

  const errorMessage = limit
    ? t(limit, { max: limit === 'manuscript.errors.titleTooLong' ? manuscriptLimits.title : formatNumber(manuscriptLimits.content, locale) })
    : saveError
  const displayTitle = draft.title.trim() || fallbackTitle

  // what the review workflow means for this chapter right now
  const review = meta.review
  const reviewer = review ? (
    <span className={styles.bannerNote}>
      {t('manuscript.review.by', { name: review.reviewerName || t('common.unnamedMember'), date: formatDate(review.decidedAt, locale) })}
    </span>
  ) : null
  let workflowBanner = null
  if (inReview) {
    workflowBanner = (
      <div className={`${styles.workflow} ${styles.workflowPending}`} role="status">
        <div className={styles.bannerText}>
          <strong>{t('manuscript.review.pendingTitle')}</strong>
          <span>{t('manuscript.review.pendingBody')}</span>
        </div>
        {onWithdraw && (
          <Button variant="secondary" onClick={onWithdraw}>{t('manuscript.review.withdraw')}</Button>
        )}
      </div>
    )
  } else if (meta.status === 'rejected' && review) {
    workflowBanner = (
      <div className={`${styles.workflow} ${styles.workflowRejected}`} role="note">
        <div className={styles.bannerText}>
          <strong>{t('manuscript.review.rejectedTitle')}</strong>
          <span>{t('manuscript.review.rejectedBody')}</span>
          <blockquote className={styles.feedback}>{review.feedback}</blockquote>
          {reviewer}
        </div>
      </div>
    )
  } else if (meta.status === 'approved') {
    workflowBanner = (
      <div className={`${styles.workflow} ${styles.workflowApproved}`} role="note">
        <div className={styles.bannerText}>
          <strong>{t('manuscript.review.approvedTitle')}</strong>
          <span>{t('manuscript.review.approvedBody')}</span>
          {review?.feedback && <blockquote className={styles.feedback}>{review.feedback}</blockquote>}
          {review && reviewer}
        </div>
      </div>
    )
  } else if (meta.status === 'published') {
    workflowBanner = (
      <div className={`${styles.workflow} ${styles.workflowPublished}`} role="note">
        <div className={styles.bannerText}>
          <strong>
            {meta.publishedAt
              ? t('manuscript.review.publishedTitleDate', { date: formatDate(meta.publishedAt, locale) })
              : t('manuscript.review.publishedTitle')}
          </strong>
          <span>{t('manuscript.review.publishedBody')}</span>
        </div>
      </div>
    )
  } else if (meta.hasUnpublishedChanges) {
    workflowBanner = (
      <div className={`${styles.workflow} ${styles.workflowChanged}`} role="note">
        <div className={styles.bannerText}>
          <strong>{t('manuscript.review.changedTitle')}</strong>
          <span>{t('manuscript.review.changedBody')}</span>
        </div>
      </div>
    )
  }

  return (
    <div
      ref={rootRef}
      className={`${styles.editor} ${focusMode ? styles.focusMode : ''}`}
      onKeyDown={onEditorKeyDown}
      role={focusMode ? 'dialog' : undefined}
      aria-modal={focusMode ? true : undefined}
      aria-label={focusMode ? t('manuscript.focus.label', { title: displayTitle }) : undefined}
    >
      <div className={styles.topBar}>
        {backButton}
        <span className={styles.crumb}>{volumeName}</span>
        <div className={styles.actions}>
          <span className={`${styles.status} ${status.tone}`} role="status" aria-live="polite">
            <span className={styles.statusDot} aria-hidden="true" />
            {t(status.key)}
          </span>
          <span
            className={`${styles.reviewStatus} ${styles[`review_${meta.status}`] ?? ''}`}
            title={t('manuscript.editor.statusLabel')}
          >
            <span className={styles.srOnly}>{t('manuscript.editor.statusLabel')}: </span>
            {t(chapterStatusKey(meta.status))}
          </span>
          <button
            ref={focusButtonRef}
            type="button"
            className={styles.iconButton}
            onClick={() => setFocus(!focusMode)}
            aria-pressed={focusMode}
            title={focusMode ? t('manuscript.focus.exitHint') : t('manuscript.focus.enterHint')}
          >
            <Icon name={focusMode ? 'exitFocus' : 'focus'} size={16} />
            <span className={styles.srOnly}>{focusMode ? t('manuscript.focus.exit') : t('manuscript.focus.enter')}</span>
          </button>
          <button
            type="button"
            className={`${styles.iconButton} ${styles.dangerButton} ${styles.hideInFocus}`}
            onClick={() => setConfirmDelete(true)}
            disabled={inReview}
            title={inReview ? t('manuscript.review.deleteLocked') : t('manuscript.editor.delete')}
          >
            <Icon name="trash" size={16} />
            <span className={styles.srOnly}>{t('manuscript.editor.delete')}</span>
          </button>
        </div>
      </div>

      {aiPending && (
        <div className={styles.aiRow}>
          <AiReviewChip
            target="chapter"
            targetId={chapterId}
            onSeen={() => {
              setAiPending(false)
              onReviewed(chapterId)
            }}
            onError={onError}
          />
        </div>
      )}

      {aiChanged && !conflict && (
        <div className={styles.aiChanged} role="alert">
          <div className={styles.bannerText}>
            <strong>{t('ai.changed.chapterTitle')}</strong>
            <span>{t('ai.changed.chapterBody')}</span>
          </div>
          <Button variant="secondary" onClick={() => void fetchChapter()}>{t('ai.changed.reload')}</Button>
        </div>
      )}

      {conflict && (
        <div className={styles.conflict} role="alert">
          <div className={styles.bannerText}>
            <strong>{conflictReason === 'review' ? t('manuscript.conflict.reviewTitle') : t('manuscript.conflict.title')}</strong>
            <span>{conflictReason === 'review' ? t('manuscript.conflict.reviewBody') : t('manuscript.conflict.body')}</span>
            <span className={styles.bannerNote}>{t('manuscript.conflict.discard')}</span>
          </div>
          <Button onClick={() => void fetchChapter()}>{t('manuscript.conflict.reload')}</Button>
        </div>
      )}

      {!conflict && workflowBanner}

      {errorMessage && !conflict && (
        <div className={styles.saveError} role="alert">
          <div className={styles.bannerText}>
            <strong>{t('manuscript.status.failedTitle')}</strong>
            <span>{errorMessage}</span>
          </div>
          {!limit && (
            <Button variant="secondary" onClick={() => void flush()} disabled={saving}>
              {t('manuscript.status.retry')}
            </Button>
          )}
        </div>
      )}

      <div className={styles.paper}>
        <div className={styles.page}>
          <label htmlFor={titleId} className={styles.srOnly}>{t('manuscript.editor.title')}</label>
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
            placeholder={fallbackTitle}
            readOnly={readOnly}
            autoComplete="off"
            aria-invalid={titleLength > manuscriptLimits.title}
          />
          {titleLength > manuscriptLimits.title * 0.8 && (
            <span className={`${styles.counter} ${titleLength > manuscriptLimits.title ? styles.counterOver : ''}`}>
              {t('manuscript.editor.counter', { count: titleLength, max: manuscriptLimits.title })}
            </span>
          )}
          <label htmlFor={contentId} className={styles.srOnly}>{t('manuscript.editor.content')}</label>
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
            placeholder={t('manuscript.editor.contentPlaceholder')}
            readOnly={readOnly}
            spellCheck={false}
            aria-invalid={contentLength > manuscriptLimits.content}
            aria-describedby={`${contentId}-hint`}
          />
          <span id={`${contentId}-hint`} className={styles.srOnly}>{t('manuscript.editor.tabHint')}</span>
        </div>
      </div>

      <div className={styles.footer}>
        <span className={styles.words} aria-live="off">
          {t('manuscript.editor.words', { count: formatNumber(words, locale) })}
          {contentLength > manuscriptLimits.content * 0.9 && (
            <span className={`${styles.counter} ${contentLength > manuscriptLimits.content ? styles.counterOver : ''}`}>
              {' · '}
              {t('manuscript.editor.characters', {
                count: formatNumber(contentLength, locale),
                max: formatNumber(manuscriptLimits.content, locale),
              })}
            </span>
          )}
        </span>
        <ChapterNav prev={prev} next={next} onNavigate={onNavigate} className={styles.hideInFocus} />
      </div>

      <Modal
        isOpen={confirmDelete}
        onClose={() => {
          if (!deleting) setConfirmDelete(false)
        }}
        title={t('manuscript.deleteChapter.title')}
        actions={(
          <Button variant="danger" onClick={() => void doDelete()} disabled={deleting}>
            {deleting ? t('manuscript.deleteChapter.deleting') : t('manuscript.deleteChapter.confirm')}
          </Button>
        )}
      >
        <p className={styles.modalText}>{t('manuscript.deleteChapter.body', { title: displayTitle })}</p>
      </Modal>
    </div>
  )
}
