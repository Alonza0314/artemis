import { useCallback, useEffect, useMemo, useState } from 'react'
import { History, Sparkles } from 'lucide-react'
import type { RevisionActorKind, RevisionSummary } from '../../api'
import { api, errorKey } from '../../apiClient'
import Button from '../../components/button/button'
import EmptyState from '../../components/emptyState/EmptyState'
import Modal from '../../components/modal/modal'
import PageHeader from '../../components/pageHeader/PageHeader'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { chapterLabel, volumeLabel } from '../../novel/manuscript'
import { useNovel, useNovelEvents } from '../../novel/useNovel'
import { dayLabel, describeRevision } from './describe'
import { groupHistory, mergeRevisions } from './grouping'
import RevisionRow from './RevisionRow'
import SessionGroup from './SessionGroup'
import styles from './novel-history-page.module.css'

type Filter = 'all' | 'ai'

type LoadState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', items: RevisionSummary[], hasMore: boolean }

type Confirm =
  | { kind: 'restore', revision: RevisionSummary }
  | { kind: 'undo', sessionId: string, tokenName: string, count: number }

const pageSize = 50

function actorOf(filter: Filter): RevisionActorKind | undefined {
  return filter === 'ai' ? 'ai' : undefined
}

// 紀錄 tab: the novel's change history, newest first, grouped by day, with
// AI sessions shown together. Every change can be expanded to its diff and
// restored; a whole AI session can be undone at once.
export default function NovelHistoryPage() {
  const { t, locale } = useI18n()
  const { novel, reload } = useNovel()
  const novelId = novel.id
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [filter, setFilter] = useState<Filter>('all')
  // the load result is tagged with its filter, so switching filters shows
  // the loading state without resetting state in an effect
  const [loaded, setLoaded] = useState<{ filter: Filter, state: LoadState } | null>(null)
  const load: LoadState = useMemo(
    () => (loaded?.filter === filter ? loaded.state : { status: 'loading' }),
    [loaded, filter],
  )
  const [loadingMore, setLoadingMore] = useState(false)
  const [confirm, setConfirm] = useState<Confirm | null>(null)
  const [busy, setBusy] = useState(false)
  const [characterNames, setCharacterNames] = useState<Map<string, string>>(() => new Map())
  const [tocNames, setTocNames] = useState<Map<string, string>>(() => new Map())
  // bumped to fetch the first page again (after a restore or an undo)
  const [refreshKey, setRefreshKey] = useState(0)

  useEffect(() => {
    let cancelled = false
    api.listRevisions(novelId, undefined, undefined, pageSize, actorOf(filter))
      .then((response) => {
        if (!cancelled) {
          setLoaded({ filter, state: { status: 'ready', items: response.data.items, hasMore: response.data.hasMore } })
        }
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoaded({ filter, state: { status: 'failed', error: errorKey(error) } })
      })
    return () => {
      cancelled = true
    }
  }, [novelId, filter, refreshKey])

  // character names for outline diffs (character cards show their name)
  useEffect(() => {
    let cancelled = false
    api.listCharacters(novelId)
      .then((response) => {
        if (!cancelled) setCharacterNames(new Map(response.data.map((c) => [c.id, c.name])))
      })
      .catch(() => {
        // the diff falls back to "deleted character"
      })
    return () => {
      cancelled = true
    }
  }, [novelId, refreshKey])

  // volume and chapter titles for the manuscript order diffs
  useEffect(() => {
    let cancelled = false
    api.getManuscript(novelId)
      .then((response) => {
        if (cancelled) return
        const names = new Map<string, string>()
        response.data.volumes.forEach((volume, volumeIndex) => {
          names.set(volume.id, volumeLabel(volume.title, volumeIndex, t))
          volume.chapters.forEach((chapter, index) => names.set(chapter.id, chapterLabel(chapter.title, index, t)))
        })
        setTocNames(names)
      })
      .catch(() => {
        // the diff falls back to counts
      })
    return () => {
      cancelled = true
    }
  }, [novelId, refreshKey, t])

  const refresh = useCallback(() => {
    setLoaded(null)
    setRefreshKey((key) => key + 1)
  }, [])

  // new AI revisions arrived while the tab is open: put them on top
  useNovelEvents((event) => {
    if (event.kind !== 'ai' || load.status !== 'ready') return
    const top = load.items[0]?.seq ?? 0
    const currentFilter = filter
    api.listRevisions(novelId, top, undefined, 100, actorOf(currentFilter))
      .then((response) => {
        setLoaded((prev) => {
          if (!prev || prev.filter !== currentFilter || prev.state.status !== 'ready') return prev
          return { filter: currentFilter, state: { ...prev.state, items: mergeRevisions(prev.state.items, response.data.items) } }
        })
      })
      .catch(() => {
        // the next update tries again
      })
  })

  async function loadMore() {
    if (load.status !== 'ready' || !load.hasMore || loadingMore) return
    const last = load.items[load.items.length - 1]
    if (!last) return
    const currentFilter = filter
    setLoadingMore(true)
    try {
      const response = await api.listRevisions(novelId, undefined, last.seq, pageSize, actorOf(currentFilter))
      setLoaded((prev) => {
        if (!prev || prev.filter !== currentFilter || prev.state.status !== 'ready') return prev
        return {
          filter: currentFilter,
          state: { status: 'ready', items: mergeRevisions(prev.state.items, response.data.items), hasMore: response.data.hasMore },
        }
      })
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setLoadingMore(false)
    }
  }

  async function runConfirm() {
    if (!confirm || busy) return
    setBusy(true)
    try {
      if (confirm.kind === 'restore') {
        await api.restoreRevision(novelId, confirm.revision.id)
        addSuccess(t('history.restore.done'))
      } else {
        const response = await api.undoAiSession(novelId, { sessionId: confirm.sessionId })
        const { restored, skipped } = response.data
        addSuccess(skipped > 0
          ? t('history.undo.doneSkipped', { restored, skipped })
          : t('history.undo.done', { restored }))
      }
      setConfirm(null)
      refresh()
      void reload()
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setBusy(false)
    }
  }

  const days = useMemo(() => (load.status === 'ready' ? groupHistory(load.items) : []), [load])

  const onRestore = useCallback((revision: RevisionSummary) => setConfirm({ kind: 'restore', revision }), [])
  const onUndoSession = useCallback(
    (sessionId: string, tokenName: string, count: number) => setConfirm({ kind: 'undo', sessionId, tokenName, count }),
    [],
  )

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <PageHeader
        breadcrumb={novel.title}
        title={t('novel.tabs.history')}
        description={t('history.intro')}
        actions={(
        <div className={styles.filter} role="group" aria-label={t('history.filter.label')}>
          {(['all', 'ai'] as const).map((value) => (
            <button
              key={value}
              type="button"
              className={`${styles.filterButton} ${filter === value ? styles.filterActive : ''}`}
              aria-pressed={filter === value}
              onClick={() => setFilter(value)}
            >
              {t(value === 'all' ? 'history.filter.all' : 'history.filter.ai')}
            </button>
          ))}
        </div>
        )}
      />

      {load.status === 'loading' && <p className={styles.message} role="status">{t('common.loading')}</p>}

      {load.status === 'failed' && (
        <div className={styles.error} role="alert">
          <p className={styles.errorText}>{t(load.error)}</p>
          <Button variant="secondary" onClick={refresh}>{t('history.retry')}</Button>
        </div>
      )}

      {load.status === 'ready' && load.items.length === 0 && (
        <EmptyState
          icon={filter === 'ai' ? Sparkles : History}
          title={t(filter === 'ai' ? 'history.emptyAi.title' : 'history.empty.title')}
          description={t(filter === 'ai' ? 'history.emptyAi.body' : 'history.empty.body')}
        />
      )}

      {days.map((day) => (
        <section key={day.key} className={styles.day} aria-label={dayLabel(day.iso, locale, t)}>
          <h3 className={styles.dayTitle}>{dayLabel(day.iso, locale, t)}</h3>
          <ul className={styles.entries}>
            {day.entries.map((entry) => (entry.kind === 'session' ? (
              <SessionGroup
                key={`${entry.sessionId}-${entry.revisions[0].id}`}
                sessionId={entry.sessionId}
                tokenName={entry.tokenName}
                revisions={entry.revisions}
                characterNames={characterNames}
                tocNames={tocNames}
                onRestore={onRestore}
                onUndoSession={onUndoSession}
              />
            ) : (
              <RevisionRow
                key={entry.revision.id}
                revision={entry.revision}
                inSession={false}
                characterNames={characterNames}
                tocNames={tocNames}
                onRestore={onRestore}
              />
            )))}
          </ul>
        </section>
      ))}

      {load.status === 'ready' && load.hasMore && (
        <div className={styles.more}>
          <Button variant="secondary" onClick={() => void loadMore()} disabled={loadingMore}>
            {loadingMore ? t('common.loading') : t('history.loadMore')}
          </Button>
        </div>
      )}

      <Modal
        isOpen={confirm !== null}
        onClose={() => {
          if (!busy) setConfirm(null)
        }}
        title={confirm?.kind === 'undo' ? t('history.undo.title') : t('history.restore.title')}
        actions={(
          <Button variant="danger" onClick={() => void runConfirm()} disabled={busy}>
            {busy
              ? t('history.working')
              : confirm?.kind === 'undo' ? t('history.undo.confirm') : t('history.restore.confirm')}
          </Button>
        )}
      >
        {confirm?.kind === 'restore' && (
          <div className={styles.modalBody}>
            <p className={styles.modalLead}>{describeRevision(confirm.revision, t)}</p>
            <p>{t('history.restore.body')}</p>
            <p className={styles.modalNote}>{t('history.restore.note')}</p>
          </div>
        )}
        {confirm?.kind === 'undo' && (
          <div className={styles.modalBody}>
            <p>{t('history.undo.body', { name: confirm.tokenName, count: confirm.count })}</p>
            <p className={styles.modalNote}>{t('history.undo.note')}</p>
          </div>
        )}
      </Modal>
    </div>
  )
}
