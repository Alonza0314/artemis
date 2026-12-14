import { useCallback, useEffect, useRef, useState } from 'react'
import { ErrorCode, type Chapter } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { manuscriptLimits, runeLength } from '../../novel/manuscript'
import { aiTouched, useNovelEvents } from '../../novel/useNovel'
import { useMaintenanceEnd } from '../../maintenance/useMaintenance'

// what a flush (save everything now) ended with: saved / nothing to save,
// a failed save, a version conflict or a chapter locked in review (cannot be
// saved), or the chapter is gone
export type FlushResult = 'ok' | 'failed' | 'conflict' | 'gone'

export interface Draft {
  title: string
  content: string
}

// the review workflow state of the chapter: changed by the workflow (submit,
// review, publish) and by saves (an approved or published chapter goes back
// to draft); never sent with an edit
export type ChapterMeta = Pick<Chapter, 'status' | 'review' | 'publishedAt' | 'hasUnpublishedChanges'>

// why autosaving stopped: the chapter changed elsewhere (version), or it is
// in review now (sent to review in another window) and locked
export type ConflictReason = 'version' | 'review'

export type DraftLoad = { kind: 'loading' } | { kind: 'error', key: TranslationKey } | { kind: 'ready' }

interface Options {
  novelId: string
  chapterId: string
  // a chapter the page already has (just created), so it is not fetched again
  initialChapter?: Chapter
  onSaved: (chapter: Chapter) => void
  // the chapter was (re)loaded from the server; its status may have changed
  onLoaded?: (chapter: Chapter) => void
  onGone: () => void
}

const saveDelay = 1000

function draftOf(chapter: Chapter): Draft {
  return { title: chapter.title, content: chapter.content }
}

function metaOf(chapter: Chapter): ChapterMeta {
  return {
    status: chapter.status,
    review: chapter.review,
    publishedAt: chapter.publishedAt,
    hasUnpublishedChanges: chapter.hasUnpublishedChanges,
  }
}

const emptyMeta: ChapterMeta = { status: 'draft', hasUnpublishedChanges: false }

// limitError is the translation key when the draft cannot be sent (the
// backend would refuse it), else null
export function limitError(draft: Draft): TranslationKey | null {
  if (runeLength(draft.title.trim()) > manuscriptLimits.title) return 'manuscript.errors.titleTooLong'
  if (runeLength(draft.content) > manuscriptLimits.content) return 'manuscript.errors.contentTooLong'
  return null
}

// useChapterDraft loads one chapter and saves its edits automatically, ~1 s
// after typing stops (the editor mounts it per chapter).
//
// Save loop (as in the note editor): revisionRef counts edits,
// savedRevisionRef is the last one the server has. Only one PUT is in
// flight; edits made meanwhile are sent right after it. A 409
// CHAPTER_CONFLICT (or CHAPTER_IN_REVIEW: the chapter was sent to review
// elsewhere) stops autosaving until the chapter is reloaded. flush()
// waits for everything to be saved; the page calls it before switching
// chapters. Unmounting without a flush sends pending edits once, best effort.
// When the AI changes the chapter it is reloaded silently, or, with unsaved
// edits, `aiChanged` asks the author.
export function useChapterDraft({ novelId, chapterId, initialChapter, onSaved, onLoaded, onGone }: Options) {
  const { t } = useI18n()
  const [load, setLoad] = useState<DraftLoad>(initialChapter ? { kind: 'ready' } : { kind: 'loading' })
  const [draft, setDraft] = useState<Draft>(() =>
    initialChapter ? draftOf(initialChapter) : { title: '', content: '' },
  )
  const [meta, setMeta] = useState<ChapterMeta>(() => (initialChapter ? metaOf(initialChapter) : emptyMeta))
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [conflict, setConflict] = useState(false)
  const [conflictReason, setConflictReason] = useState<ConflictReason>('version')
  const [aiPending, setAiPending] = useState(initialChapter?.aiPending ?? false)
  const [aiChanged, setAiChanged] = useState(false)

  const draftRef = useRef(draft)
  const versionRef = useRef(initialChapter?.version ?? 0)
  const revisionRef = useRef(0)
  const savedRevisionRef = useRef(0)
  const inFlightRef = useRef<Promise<FlushResult> | null>(null)
  const conflictRef = useRef(false)
  const goneRef = useRef(false)
  const deletedRef = useRef(false)
  const disposedRef = useRef(false)
  const generationRef = useRef(0)
  const timerRef = useRef<number | undefined>(undefined)
  const saveOnceRef = useRef<() => Promise<FlushResult>>(() => Promise.resolve('failed'))

  // callbacks from the page, read by timers and the unmount save
  const onSavedRef = useRef(onSaved)
  const onGoneRef = useRef(onGone)
  const onLoadedRef = useRef(onLoaded)
  useEffect(() => {
    onSavedRef.current = onSaved
    onGoneRef.current = onGone
    onLoadedRef.current = onLoaded
  }, [onSaved, onGone, onLoaded])

  // ---- loading ----

  const applyChapter = useCallback((chapter: Chapter) => {
    const next = draftOf(chapter)
    draftRef.current = next
    versionRef.current = chapter.version
    revisionRef.current = 0
    savedRevisionRef.current = 0
    conflictRef.current = false
    setDraft(next)
    setMeta(metaOf(chapter))
    setAiPending(chapter.aiPending)
    setAiChanged(false)
    setDirty(false)
    setSaveError(null)
    setConflict(false)
    onLoadedRef.current?.(chapter)
  }, [])

  const markGone = useCallback(() => {
    goneRef.current = true
    onGoneRef.current()
  }, [])

  const fetchChapter = useCallback(async () => {
    const generation = ++generationRef.current
    window.clearTimeout(timerRef.current)
    setLoad({ kind: 'loading' })
    try {
      const response = await api.getChapter(novelId, chapterId)
      if (generation !== generationRef.current) return
      applyChapter(response.data)
      setLoad({ kind: 'ready' })
    } catch (err) {
      if (generation !== generationRef.current) return
      if (errorCode(err) === ErrorCode.ChapterNotFound) {
        markGone()
        return
      }
      setLoad({ kind: 'error', key: errorKey(err) })
    }
  }, [applyChapter, markGone, novelId, chapterId])

  // reloadSilently fetches the chapter again without the loading state (the
  // AI changed it while there were no unsaved edits). Edits typed meanwhile
  // win: then the banner offers the reload instead.
  const reloadSilently = useCallback(async () => {
    const generation = generationRef.current
    const revision = revisionRef.current
    try {
      const response = await api.getChapter(novelId, chapterId)
      if (generation !== generationRef.current || disposedRef.current) return
      if (revisionRef.current !== revision || inFlightRef.current || conflictRef.current) {
        setAiChanged(true)
        return
      }
      applyChapter(response.data)
    } catch (err) {
      if (generation !== generationRef.current || disposedRef.current) return
      if (errorCode(err) === ErrorCode.ChapterNotFound) markGone()
    }
  }, [applyChapter, markGone, novelId, chapterId])

  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      setAiPending(false)
      return
    }
    if (!aiTouched(event, 'chapter', chapterId) || load.kind !== 'ready' || conflictRef.current) return
    const unsavedEdits = revisionRef.current !== savedRevisionRef.current || inFlightRef.current !== null
    if (unsavedEdits) setAiChanged(true)
    else void reloadSilently()
  })

  useEffect(() => {
    if (initialChapter) return
    // fetching on mount is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void fetchChapter()
    // initialChapter only matters for the first render of this chapter
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [fetchChapter])

  // ---- saving ----

  const schedule = useCallback((delay: number) => {
    window.clearTimeout(timerRef.current)
    if (conflictRef.current || goneRef.current || deletedRef.current || disposedRef.current) return
    timerRef.current = window.setTimeout(() => {
      // a save in flight schedules the next one when it is done
      if (!inFlightRef.current) void saveOnceRef.current()
    }, delay)
  }, [])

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
        const response = await api.updateChapter(novelId, chapterId, { version: versionRef.current, ...body })
        if (generation !== generationRef.current) return 'failed'
        versionRef.current = response.data.version
        savedRevisionRef.current = revision
        setSaveError(null)
        setMeta(metaOf(response.data))
        // an author save clears the chapter's AI mark on the server
        setAiPending(false)
        onSavedRef.current({ ...response.data, aiPending: false })
        result = 'ok'
      } catch (err) {
        if (generation !== generationRef.current) return 'failed'
        const code = errorCode(err)
        if (code === ErrorCode.ChapterConflict || code === ErrorCode.ChapterInReview) {
          conflictRef.current = true
          setConflict(true)
          setConflictReason(code === ErrorCode.ChapterInReview ? 'review' : 'version')
          result = 'conflict'
        } else if (code === ErrorCode.ChapterNotFound) {
          markGone()
          result = 'gone'
        } else {
          const message = t(errorKey(err))
          const field = errorField(err)
          setSaveError(field ? t('manuscript.status.errorField', { message, field }) : message)
        }
      } finally {
        inFlightRef.current = null
        if (generation === generationRef.current && !disposedRef.current) {
          setSaving(false)
          const pending = revisionRef.current !== savedRevisionRef.current
          setDirty(pending)
          if (pending && result === 'ok' && !limitError(draftRef.current)) schedule(300)
        }
      }
      return result
    }
    const promise = run()
    inFlightRef.current = promise
    return promise
  }, [markGone, novelId, chapterId, schedule, t])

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

  const change = useCallback((patch: Partial<Draft>, delay: number = saveDelay) => {
    const next = { ...draftRef.current, ...patch }
    draftRef.current = next
    setDraft(next)
    if (conflictRef.current) return
    revisionRef.current += 1
    setDirty(true)
    if (!limitError(next)) schedule(delay)
    else window.clearTimeout(timerRef.current)
  }, [schedule])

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
          .updateChapter(novelId, chapterId, { version: versionRef.current, ...body })
          .then((response) => onSavedRef.current({ ...response.data, aiPending: false }))
          .catch(() => {})
      }
      if (inFlightRef.current) void inFlightRef.current.then(send)
      else send()
    }
  }, [novelId, chapterId])

  // remove deletes the chapter; it answers the error to show, or null
  const remove = useCallback(async (): Promise<string | null> => {
    window.clearTimeout(timerRef.current)
    deletedRef.current = true
    try {
      // let a save in flight finish first, so it does not answer "not found"
      if (inFlightRef.current) await inFlightRef.current
      await api.deleteChapter(novelId, chapterId)
    } catch (err) {
      if (errorCode(err) !== ErrorCode.ChapterNotFound) {
        deletedRef.current = false
        return t(errorKey(err))
      }
    }
    goneRef.current = true
    return null
  }, [novelId, chapterId, t])

  return {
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
  }
}
