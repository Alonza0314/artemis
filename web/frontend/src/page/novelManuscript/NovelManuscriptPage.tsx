import { useCallback, useEffect, useLayoutEffect, useMemo, useRef, useState, type MouseEvent } from 'react'
import { useLocation, useNavigate, useParams } from 'react-router-dom'
import { ErrorCode, type Chapter, type ManuscriptVolume, type Submission } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import Button from '../../components/button/button'
import Modal from '../../components/modal/modal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { chapterLabel, findChapter, flatChapters, manuscriptLimits, summaryOfChapter, volumeLabel } from '../../novel/manuscript'
import { pendingSubmissionOf } from '../../novel/publishing'
import { aiTouched, useNovel, useNovelEvents } from '../../novel/useNovel'
import ChapterEditor, { type ChapterEditorHandle, type FocusTarget } from './ChapterEditor'
import Icon from './icons'
import ManuscriptToc from './ManuscriptToc'
import PublishingPanel from './PublishingPanel'
import { useManuscript } from './useManuscript'
import styles from './manuscript-page.module.css'

// below this page width the table of contents and the editor take turns
const compactWidth = 760
// the novel's word / chapter counts are refreshed this long after saves
const novelRefreshDelay = 4000

interface LocationState {
  focus?: FocusTarget
}

// a plain click navigates inside the app; ctrl/cmd/shift/middle clicks keep
// the browser's "open in a new tab / window"
function isPlainClick(event: MouseEvent): boolean {
  return event.button === 0 && !event.metaKey && !event.ctrlKey && !event.shiftKey && !event.altKey
}

// NovelManuscriptPage is the 正文 tab (/works/:novelId/manuscript and
// /manuscript/:chapterId): the table of contents (volumes and chapters) and
// the editor of the open chapter, which lives in the URL. Before switching
// chapters (or creating one) the editor's pending edits are saved and
// awaited; when that fails the author stays on the chapter. On top of the
// contents the publishing panel sends chapters to review, publishes
// approved ones and withdraws submissions; after each the contents, the
// submissions, the novel and the open chapter are loaded again.
export default function NovelManuscriptPage() {
  const { t } = useI18n()
  const { novelId = '', chapterId } = useParams()
  const navigate = useNavigate()
  const location = useLocation()
  const focusOnOpen = (location.state as LocationState | null)?.focus
  const { novel, reload: reloadNovel } = useNovel()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const onReorderError = useCallback((key: TranslationKey) => addError(t(key)), [addError, t])
  const { load, volumes, update, loadToc, refresh, reorder } = useManuscript(novelId, onReorderError)

  const [width, setWidth] = useState<number | null>(null)
  const [adding, setAdding] = useState(false)
  const [renamingId, setRenamingId] = useState<string | null>(null)
  const [focusMode, setFocusMode] = useState(false)
  const [created, setCreated] = useState<Chapter | null>(null)
  const [pendingLeave, setPendingLeave] = useState<(() => void) | null>(null)
  const [deleteVolume, setDeleteVolume] = useState<{ volume: ManuscriptVolume, index: number } | null>(null)
  const [deletingVolume, setDeletingVolume] = useState(false)
  const [submissions, setSubmissions] = useState<Submission[]>([])
  const [workflowBusy, setWorkflowBusy] = useState(false)
  const [withdrawTarget, setWithdrawTarget] = useState<Submission | null>(null)

  const rootRef = useRef<HTMLDivElement>(null)
  const editorRef = useRef<ChapterEditorHandle | null>(null)
  const switchingRef = useRef(false)
  const novelTimerRef = useRef<number | undefined>(undefined)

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

  // ---- the novel's counts ----

  const refreshNovelSoon = useCallback(() => {
    window.clearTimeout(novelTimerRef.current)
    novelTimerRef.current = window.setTimeout(() => void reloadNovel(), novelRefreshDelay)
  }, [reloadNovel])

  useEffect(() => () => window.clearTimeout(novelTimerRef.current), [])

  // ---- AI updates ----

  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      update((current) => current.map((v) => ({
        ...v,
        aiPending: false,
        chapters: v.chapters.map((c) => (c.aiPending ? { ...c, aiPending: false } : c)),
      })))
    } else if (
      load.kind === 'ready'
      && (aiTouched(event, 'volume') || aiTouched(event, 'chapter') || aiTouched(event, 'manuscript'))
    ) {
      void refresh()
    }
  })

  // ---- paths ----

  const listPath = `/works/${novelId}/manuscript`
  const chapterPath = useCallback(
    (id: string) => `/works/${novelId}/manuscript/${encodeURIComponent(id)}`,
    [novelId],
  )

  // ---- leaving the open chapter ----

  // guarded runs `action` once the open chapter's edits are saved. A failed
  // save keeps the author on the chapter; a conflict asks before discarding.
  const guarded = useCallback(async (action: () => void | Promise<void>) => {
    if (switchingRef.current) return
    switchingRef.current = true
    try {
      const editor = editorRef.current
      const result = editor ? await editor.flush() : 'ok'
      if (result === 'failed') {
        addError(t('manuscript.errors.unsavedStay'))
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
  }, [addError, t])

  const goTo = useCallback((id: string, focus?: FocusTarget) => {
    void guarded(() => navigate(chapterPath(id), { state: { focus } satisfies LocationState }))
  }, [chapterPath, guarded, navigate])

  const onOpenChapter = useCallback((id: string) => (event: MouseEvent<HTMLAnchorElement>) => {
    if (!isPlainClick(event)) return
    event.preventDefault()
    if (id === chapterId) return
    // on a phone the list goes away: the focus moves into the chapter
    goTo(id, compact ? 'title' : undefined)
  }, [chapterId, compact, goTo])

  const backToList = () => {
    setFocusMode(false)
    void guarded(() => navigate(listPath))
  }

  // ---- review and publishing ----

  const loadSubmissions = useCallback(async () => {
    try {
      const response = await api.listSubmissions(novelId)
      setSubmissions(response.data)
    } catch {
      // the panel works without the history; the next action loads it again
    }
  }, [novelId])

  useEffect(() => {
    // fetching on mount / novel change is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadSubmissions()
  }, [loadSubmissions])

  // after a workflow step everything that shows a chapter's status reloads
  const afterWorkflow = useCallback(async () => {
    await Promise.all([refresh(), loadSubmissions(), reloadNovel()])
    void editorRef.current?.reload()
  }, [loadSubmissions, refresh, reloadNovel])

  // workflowError names the chapter the server pointed at, if any
  const workflowError = useCallback((err: unknown) => {
    const message = t(errorKey(err))
    const code = errorCode(err)
    const field = errorField(err)
    const place = field && (code === ErrorCode.ChapterNotSubmittable || code === ErrorCode.ChapterNotApproved)
      ? findChapter(volumes, field)
      : undefined
    addError(place ? t('manuscript.workflow.chapterError', { message, title: chapterLabel(place.chapter.title, place.index, t) }) : message)
  }, [addError, t, volumes])

  // runWorkflow saves the open chapter first, then runs the step; it answers
  // whether the step worked
  const runWorkflow = useCallback(async (step: () => Promise<unknown>, success: string): Promise<boolean> => {
    let ok = false
    setWorkflowBusy(true)
    await guarded(async () => {
      try {
        await step()
        ok = true
        addSuccess(success)
      } catch (err) {
        workflowError(err)
      }
      await afterWorkflow()
    })
    setWorkflowBusy(false)
    return ok
  }, [addSuccess, afterWorkflow, guarded, workflowError])

  const submitChapters = useCallback((chapterIds: string[]) => runWorkflow(
    () => api.createSubmission(novelId, { chapterIds }),
    t('manuscript.submit.done', { count: chapterIds.length }),
  ), [novelId, runWorkflow, t])

  const publishChapters = useCallback((chapterIds: string[]) => runWorkflow(
    () => api.publishChapters(novelId, { chapterIds }),
    novel.listedAt ? t('manuscript.publish.done', { count: chapterIds.length }) : t('manuscript.publish.doneListed'),
  ), [novel.listedAt, novelId, runWorkflow, t])

  // withdrawChapter asks to withdraw the submission a chapter waits in; it
  // may have been sent from another window, so an unknown one is looked up
  const withdrawChapter = async (id: string) => {
    let target = pendingSubmissionOf(submissions, id)
    if (!target) {
      try {
        const response = await api.listSubmissions(novelId)
        setSubmissions(response.data)
        target = pendingSubmissionOf(response.data, id)
      } catch (err) {
        addError(t(errorKey(err)))
        return
      }
    }
    if (target) {
      setWithdrawTarget(target)
    } else {
      addError(t('errors.codes.SUBMISSION_NOT_FOUND'))
      void afterWorkflow()
    }
  }

  const doWithdraw = async () => {
    const target = withdrawTarget
    if (!target) return
    await runWorkflow(
      () => api.withdrawSubmission(novelId, target.id),
      t('manuscript.withdraw.done'),
    )
    setWithdrawTarget(null)
  }

  // ---- creating ----

  const chapterTotal = volumes.reduce((sum, v) => sum + v.chapters.length, 0)

  const createChapter = async (volumeId: string) => {
    if (chapterTotal >= manuscriptLimits.chapters) {
      addError(t('manuscript.errors.tooManyChapters', { max: manuscriptLimits.chapters }))
      return
    }
    setAdding(true)
    try {
      const response = await api.createChapter(novelId, { volumeId, title: '', content: '' })
      const chapter = response.data
      setCreated(chapter)
      update((current) => current.map((v) => (
        v.id === chapter.volumeId ? { ...v, chapters: [...v.chapters.filter((c) => c.id !== chapter.id), summaryOfChapter(chapter)] } : v
      )))
      void reloadNovel()
      navigate(chapterPath(chapter.id), { state: { focus: 'title' } satisfies LocationState })
    } catch (err) {
      if (errorCode(err) === ErrorCode.InvalidChapter && errorField(err) === 'novel') {
        addError(t('manuscript.errors.tooManyChapters', { max: manuscriptLimits.chapters }))
      } else {
        addError(t(errorKey(err)))
        if (errorCode(err) === ErrorCode.InvalidChapter) void refresh()
      }
    } finally {
      setAdding(false)
    }
  }

  const onAddChapter = (volumeId: string) => {
    if (adding) return
    void guarded(() => createChapter(volumeId))
  }

  const createVolume = async (title: string): Promise<ManuscriptVolume | null> => {
    if (volumes.length >= manuscriptLimits.volumes) {
      addError(t('manuscript.errors.tooManyVolumes', { max: manuscriptLimits.volumes }))
      return null
    }
    try {
      const response = await api.createVolume(novelId, { title })
      const volume: ManuscriptVolume = { ...response.data, chapters: [], wordCount: 0 }
      update((current) => [...current.filter((v) => v.id !== volume.id), volume])
      return volume
    } catch (err) {
      if (errorCode(err) === ErrorCode.InvalidVolume && errorField(err) === 'novel') {
        addError(t('manuscript.errors.tooManyVolumes', { max: manuscriptLimits.volumes }))
      } else {
        addError(t(errorKey(err)))
      }
      return null
    }
  }

  const onAddVolume = async () => {
    if (adding) return
    setAdding(true)
    const volume = await createVolume('')
    setAdding(false)
    // a new volume starts with its title in edit mode
    if (volume) setRenamingId(volume.id)
  }

  // the empty state: a first volume with the default title, then chapter one
  const startWriting = async () => {
    if (adding) return
    setAdding(true)
    const volume = volumes[0] ?? await createVolume(t('manuscript.defaultVolumeTitle'))
    setAdding(false)
    if (volume) await createChapter(volume.id)
  }

  // ---- volumes ----

  const renameVolume = async (volumeId: string, title: string): Promise<boolean> => {
    try {
      const response = await api.updateVolume(novelId, volumeId, { title })
      const hadAiMark = volumes.find((v) => v.id === volumeId)?.aiPending === true
      update((current) => current.map((v) => (v.id === volumeId ? { ...v, ...response.data, chapters: v.chapters, wordCount: v.wordCount } : v)))
      // an author edit may clear the volume's AI mark: refresh the count
      if (hadAiMark) void reloadNovel()
      return true
    } catch (err) {
      addError(t(errorKey(err)))
      if (errorCode(err) === ErrorCode.VolumeNotFound) {
        void refresh()
        return true
      }
      return false
    }
  }

  const askDeleteVolume = (volume: ManuscriptVolume, index: number) => {
    if (volume.chapters.length > 0) {
      addError(t('errors.codes.VOLUME_NOT_EMPTY'))
      return
    }
    setDeleteVolume({ volume, index })
  }

  const doDeleteVolume = async () => {
    if (!deleteVolume) return
    const { volume } = deleteVolume
    setDeletingVolume(true)
    try {
      await api.deleteVolume(novelId, volume.id)
    } catch (err) {
      if (errorCode(err) !== ErrorCode.VolumeNotFound) {
        addError(t(errorKey(err)))
        setDeletingVolume(false)
        setDeleteVolume(null)
        if (errorCode(err) === ErrorCode.VolumeNotEmpty) void refresh()
        return
      }
    }
    update((current) => current.filter((v) => v.id !== volume.id))
    setDeletingVolume(false)
    setDeleteVolume(null)
    addSuccess(t('manuscript.volume.deleted'))
    void reloadNovel()
  }

  const markVolumeSeen = async (volume: ManuscriptVolume) => {
    try {
      await api.reviewAiChanges(novelId, { target: 'volume', targetId: volume.id })
      update((current) => current.map((v) => (v.id === volume.id ? { ...v, aiPending: false } : v)))
      void reloadNovel()
    } catch (err) {
      addError(t(errorKey(err)))
    }
  }

  // ---- the open chapter ----

  const onSaved = useCallback((chapter: Chapter) => {
    update((current) => current.map((v) => ({
      ...v,
      chapters: v.chapters.map((c) => (c.id === chapter.id ? { ...summaryOfChapter(chapter), volumeId: c.volumeId } : c)),
    })))
    refreshNovelSoon()
  }, [refreshNovelSoon, update])

  // a (re)loaded chapter may have a newer status than the contents show
  const onLoaded = useCallback((chapter: Chapter) => {
    update((current) => current.map((v) => ({
      ...v,
      chapters: v.chapters.map((c) => (c.id === chapter.id ? { ...summaryOfChapter(chapter), volumeId: c.volumeId } : c)),
    })))
  }, [update])

  const onReviewed = useCallback((id: string) => {
    update((current) => current.map((v) => ({
      ...v,
      chapters: v.chapters.map((c) => (c.id === id ? { ...c, aiPending: false } : c)),
    })))
  }, [update])

  const removeChapter = useCallback((id: string) => {
    update((current) => current.map((v) => ({ ...v, chapters: v.chapters.filter((c) => c.id !== id) })))
  }, [update])

  const onGone = useCallback(() => {
    if (!chapterId) return
    addError(t('manuscript.errors.gone'))
    removeChapter(chapterId)
    setFocusMode(false)
    navigate(listPath, { replace: true })
    void refresh()
  }, [addError, chapterId, listPath, navigate, refresh, removeChapter, t])

  const onDeleted = useCallback(() => {
    if (!chapterId) return
    // open the next chapter (else the previous one) in its place
    const flat = flatChapters(volumes)
    const at = flat.findIndex((p) => p.chapter.id === chapterId)
    const neighbor = flat[at + 1] ?? flat[at - 1]
    addSuccess(t('manuscript.chapter.deleted'))
    removeChapter(chapterId)
    editorRef.current = null
    navigate(neighbor && at >= 0 ? chapterPath(neighbor.chapter.id) : listPath, { replace: true })
    void reloadNovel()
  }, [addSuccess, chapterId, chapterPath, listPath, navigate, reloadNovel, removeChapter, t, volumes])

  const tocActions = {
    chapterHref: chapterPath,
    onOpenChapter,
    onAddVolume: () => void onAddVolume(),
    onAddChapter,
    onRenameVolume: renameVolume,
    onDeleteVolume: askDeleteVolume,
    onMarkVolumeSeen: (volume: ManuscriptVolume) => void markVolumeSeen(volume),
    onReorder: reorder,
  }

  // where the open chapter is, and its neighbors in reading order
  const nav = useMemo(() => {
    if (!chapterId) return null
    const flat = flatChapters(volumes)
    const at = flat.findIndex((p) => p.chapter.id === chapterId)
    const place = at >= 0 ? flat[at] : undefined
    const target = (i: number) => {
      const p = flat[i]
      return p ? { id: p.chapter.id, label: chapterLabel(p.chapter.title, p.index, t) } : undefined
    }
    return {
      fallbackTitle: place ? chapterLabel('', place.index, t) : t('manuscript.untitled'),
      volumeName: place ? volumeLabel(place.volume.title, place.volumeIndex, t) : '',
      prev: at >= 0 ? target(at - 1) : undefined,
      next: at >= 0 ? target(at + 1) : undefined,
    }
  }, [chapterId, t, volumes])

  // the chapter written last, for "continue writing"
  const latest = useMemo(() => {
    let best: { id: string, label: string, updatedAt: number } | null = null
    for (const p of flatChapters(volumes)) {
      const at = Date.parse(p.chapter.updatedAt)
      if (!best || at > best.updatedAt) best = { id: p.chapter.id, label: chapterLabel(p.chapter.title, p.index, t), updatedAt: at }
    }
    return best
  }, [t, volumes])

  // ---- render ----

  const notifications = (
    <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
  )

  const leaveModal = (
    <Modal
      isOpen={pendingLeave !== null}
      onClose={() => setPendingLeave(null)}
      title={t('manuscript.leave.title')}
      actions={(
        <Button
          variant="danger"
          onClick={() => {
            const action = pendingLeave
            setPendingLeave(null)
            editorRef.current = null
            if (action) void action()
          }}
        >
          {t('manuscript.leave.confirm')}
        </Button>
      )}
    >
      <p className={styles.modalText}>{t('manuscript.leave.body')}</p>
    </Modal>
  )

  const deleteVolumeModal = (
    <Modal
      isOpen={deleteVolume !== null}
      onClose={() => {
        if (!deletingVolume) setDeleteVolume(null)
      }}
      title={t('manuscript.volume.deleteTitle')}
      actions={(
        <Button variant="danger" onClick={() => void doDeleteVolume()} disabled={deletingVolume}>
          {deletingVolume ? t('manuscript.volume.deleting') : t('manuscript.volume.deleteConfirm')}
        </Button>
      )}
    >
      <p className={styles.modalText}>
        {deleteVolume && t('manuscript.volume.deleteBody', { title: volumeLabel(deleteVolume.volume.title, deleteVolume.index, t) })}
      </p>
    </Modal>
  )

  const withdrawCount = withdrawTarget?.items.filter((item) => item.decision === 'pending').length ?? 0
  const withdrawModal = (
    <Modal
      isOpen={withdrawTarget !== null}
      onClose={() => {
        if (!workflowBusy) setWithdrawTarget(null)
      }}
      title={t('manuscript.withdraw.title')}
      actions={(
        <Button variant="danger" onClick={() => void doWithdraw()} disabled={workflowBusy}>
          {workflowBusy ? t('manuscript.withdraw.withdrawing') : t('manuscript.withdraw.confirm')}
        </Button>
      )}
    >
      <p className={styles.modalText}>{t('manuscript.withdraw.body', { count: withdrawCount })}</p>
    </Modal>
  )

  let content
  if (load.kind === 'loading') {
    content = (
      <div className={styles.state} role="status">
        <span className={styles.spinner} aria-hidden="true" />
        {t('manuscript.loading')}
      </div>
    )
  } else if (load.kind === 'error') {
    content = (
      <div className={styles.state} role="alert">
        <p className={styles.stateTitle}>{t('manuscript.loadFailed')}</p>
        <p className={styles.stateText}>{t(load.key)}</p>
        <Button onClick={() => void loadToc()}>{t('manuscript.retry')}</Button>
      </div>
    )
  } else if (volumes.length === 0 && !chapterId) {
    content = (
      <div className={styles.state}>
        <span className={styles.emptyIcon} aria-hidden="true">
          <Icon name="book" size={30} />
        </span>
        <h3 className={styles.stateTitle}>{t('manuscript.empty.title')}</h3>
        <p className={styles.emptyText}>{t('manuscript.empty.body')}</p>
        <Button onClick={() => void startWriting()} disabled={adding}>
          {adding ? t('manuscript.adding') : t('manuscript.empty.action')}
        </Button>
      </div>
    )
  } else {
    const showList = !compact || !chapterId
    const showEditor = !compact || Boolean(chapterId)
    const initialChapter = chapterId && created?.id === chapterId ? created : undefined

    content = (
      <div className={`${styles.body} ${compact ? styles.bodyCompact : ''}`}>
        {showList && (
          <ManuscriptToc
            volumes={volumes}
            activeChapterId={chapterId}
            adding={adding}
            renamingId={renamingId}
            onRenamingChange={setRenamingId}
            canDrag={!compact}
            panel={(
              <PublishingPanel
                volumes={volumes}
                listed={Boolean(novel.listedAt)}
                submissions={submissions}
                busy={workflowBusy}
                onSubmit={submitChapters}
                onPublish={publishChapters}
                onWithdraw={setWithdrawTarget}
              />
            )}
            {...tocActions}
          />
        )}

        {showEditor && (
          <section className={styles.editorPane} aria-label={t('manuscript.editor.label')}>
            {chapterId && nav ? (
              <ChapterEditor
                key={chapterId}
                novelId={novelId}
                chapterId={chapterId}
                initialChapter={initialChapter}
                focusOnOpen={focusOnOpen}
                compact={compact}
                fallbackTitle={nav.fallbackTitle}
                volumeName={nav.volumeName}
                prev={nav.prev}
                next={nav.next}
                onNavigate={(id) => goTo(id, 'text')}
                focusMode={focusMode}
                onFocusModeChange={setFocusMode}
                controller={editorRef}
                onSaved={onSaved}
                onLoaded={onLoaded}
                onReviewed={onReviewed}
                onGone={onGone}
                onDeleted={onDeleted}
                onBack={backToList}
                onError={addError}
                onWithdraw={() => void withdrawChapter(chapterId)}
              />
            ) : (
              <div className={styles.noSelection}>
                <span className={styles.emptyIcon} aria-hidden="true">
                  <Icon name="book" size={28} />
                </span>
                <h3 className={styles.stateTitle}>{t('manuscript.noSelection.title')}</h3>
                <p className={styles.emptyText}>
                  {latest ? t('manuscript.noSelection.body') : t('manuscript.noSelection.bodyEmpty')}
                </p>
                {latest ? (
                  <Button onClick={() => goTo(latest.id, 'text')}>
                    {t('manuscript.noSelection.continue', { title: latest.label })}
                  </Button>
                ) : (
                  volumes[0] && (
                    <Button onClick={() => onAddChapter(volumes[0].id)} disabled={adding}>
                      {adding ? t('manuscript.adding') : t('manuscript.noSelection.addFirst')}
                    </Button>
                  )
                )}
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
      {deleteVolumeModal}
      {withdrawModal}
    </div>
  )
}
