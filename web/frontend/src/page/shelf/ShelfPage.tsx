import { useCallback, useEffect, useMemo, useState, type FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import { BookMarked, Compass, FolderOpen, FolderPlus, Inbox, LayoutGrid, List } from 'lucide-react'
import { ErrorCode, type Shelf, type ShelfGroup, type ShelfItem } from '../../api'
import { api, errorCode, errorKey } from '../../apiClient'
import Button from '../../components/button/button'
import { buttonClassName } from '../../components/button/buttonClass'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import Modal from '../../components/modal/modal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import PageHeader from '../../components/pageHeader/PageHeader'
import { useNotifications } from '../../hooks/useNotifications'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { validateGroupName } from '../../shelf/shelfGroup'
import form from '../../components/form/form.module.css'
import { positionSettled } from '../../reader/position'
import ShelfGroupNav, { type ShelfFilter } from './ShelfGroupNav'
import ShelfItemView from './ShelfItemView'
import styles from './shelf-page.module.css'

type LoadState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', shelf: Shelf }

type View = 'grid' | 'list'
type Sort = 'activity' | 'added' | 'title'

const viewStorageKey = 'artemis.shelf.view'
const sortStorageKey = 'artemis.shelf.sort'

function stored<T extends string>(key: string, allowed: readonly T[], fallback: T): T {
  try {
    const saved = localStorage.getItem(key)
    if (saved && (allowed as readonly string[]).includes(saved)) return saved as T
  } catch {
    // storage unavailable (private mode, blocked): use the default
  }
  return fallback
}

function remember(key: string, value: string) {
  try {
    localStorage.setItem(key, value)
  } catch {
    // not remembered, that is fine
  }
}

type GroupDialog = { mode: 'create' } | { mode: 'rename', group: ShelfGroup }

// reader area: the member's bookshelf (/shelf): groups on the left (tabs on
// phones), the shelved novels with their reading progress on the right
export default function ShelfPage() {
  const { t, locale } = useI18n()
  const [params, setParams] = useSearchParams()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ status: 'loading' })
  const [view, setView] = useState<View>(() => stored(viewStorageKey, ['grid', 'list'], 'grid'))
  const [sort, setSort] = useState<Sort>(() => stored(sortStorageKey, ['activity', 'added', 'title'], 'activity'))

  const [groupDialog, setGroupDialog] = useState<GroupDialog | null>(null)
  const [groupName, setGroupName] = useState('')
  const [groupError, setGroupError] = useState<TranslationKey | null>(null)
  const [deleting, setDeleting] = useState<ShelfGroup | null>(null)
  const [removing, setRemoving] = useState<ShelfItem | null>(null)
  const [busy, setBusy] = useState(false)

  const reload = useCallback(() => {
    return api.getMyShelf()
      .then((response) => setLoad({ status: 'ready', shelf: response.data }))
      .catch((error: unknown) => setLoad({ status: 'failed', error: errorKey(error) }))
  }, [])

  useEffect(() => {
    let cancelled = false
    // after the save of a chapter just left, so 繼續閱讀 points there
    positionSettled()
      .then(() => api.getMyShelf())
      .then((response) => {
        if (!cancelled) setLoad({ status: 'ready', shelf: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoad({ status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [])

  const shelf = load.status === 'ready' ? load.shelf : null
  const groups = useMemo(() => shelf?.groups ?? [], [shelf])
  const entries = useMemo(() => shelf?.entries ?? [], [shelf])

  const requested = params.get('group') ?? 'all'
  const selected: ShelfFilter = requested === 'all' || requested === 'ungrouped' || groups.some((g) => g.id === requested)
    ? requested
    : 'all'

  const counts = useMemo(() => {
    const map = new Map<string, number>()
    for (const e of entries) {
      if (e.groupId) map.set(e.groupId, (map.get(e.groupId) ?? 0) + 1)
    }
    return map
  }, [entries])
  const ungroupedCount = entries.filter((e) => !e.groupId).length

  const shown = useMemo(() => {
    const list = entries.filter((e) => selected === 'all' || (selected === 'ungrouped' ? !e.groupId : e.groupId === selected))
    if (sort === 'added') return [...list].sort((a, b) => b.addedAt.localeCompare(a.addedAt) || a.novelId.localeCompare(b.novelId))
    if (sort === 'title') return [...list].sort((a, b) => a.title.localeCompare(b.title, locale) || a.novelId.localeCompare(b.novelId))
    // the server's order: most recently active first
    return list
  }, [entries, selected, sort, locale])

  function select(filter: ShelfFilter) {
    setParams(filter === 'all' ? {} : { group: filter }, { replace: true })
  }

  function setShelf(update: (s: Shelf) => Shelf) {
    setLoad((prev) => (prev.status === 'ready' ? { status: 'ready', shelf: update(prev.shelf) } : prev))
  }

  function changeView(next: View) {
    setView(next)
    remember(viewStorageKey, next)
  }

  function changeSort(next: Sort) {
    setSort(next)
    remember(sortStorageKey, next)
  }

  // ---- groups ----

  function openCreate() {
    setGroupName('')
    setGroupError(null)
    setGroupDialog({ mode: 'create' })
  }

  function openRename(group: ShelfGroup) {
    setGroupName(group.name)
    setGroupError(null)
    setGroupDialog({ mode: 'rename', group })
  }

  async function saveGroup(event?: FormEvent) {
    event?.preventDefault()
    if (!groupDialog || busy) return
    const invalid = validateGroupName(groupName)
    if (invalid) {
      setGroupError(invalid)
      document.getElementById('shelf-group-name')?.focus()
      return
    }
    setBusy(true)
    try {
      if (groupDialog.mode === 'create') {
        const created = (await api.createShelfGroup({ name: groupName.trim() })).data
        setShelf((s) => ({ ...s, groups: [...s.groups, created] }))
        addSuccess(t('shelf.toast.groupCreated', { name: created.name }))
        select(created.id)
      } else {
        const renamed = (await api.renameShelfGroup(groupDialog.group.id, { name: groupName.trim() })).data
        setShelf((s) => ({ ...s, groups: s.groups.map((g) => (g.id === renamed.id ? renamed : g)) }))
        addSuccess(t('shelf.toast.groupRenamed'))
      }
      setGroupDialog(null)
    } catch (error: unknown) {
      const code = errorCode(error)
      if (code === ErrorCode.ShelfGroupExists || code === ErrorCode.InvalidShelf) {
        setGroupError(errorKey(error))
      } else {
        if (code === ErrorCode.ShelfGroupNotFound) {
          setGroupDialog(null)
          void reload()
        }
        addError(t(errorKey(error)))
      }
    } finally {
      setBusy(false)
    }
  }

  async function confirmDeleteGroup() {
    if (!deleting || busy) return
    const group = deleting
    setBusy(true)
    try {
      await api.deleteShelfGroup(group.id)
      setShelf((s) => ({
        groups: s.groups.filter((g) => g.id !== group.id).map((g, position) => ({ ...g, position })),
        entries: s.entries.map((e) => (e.groupId === group.id ? { ...e, groupId: undefined } : e)),
      }))
      if (selected === group.id) select('all')
      addSuccess(t('shelf.toast.groupDeleted', { name: group.name }))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
      void reload()
    } finally {
      setBusy(false)
      setDeleting(null)
    }
  }

  async function reorder(ids: string[]) {
    const byId = new Map(groups.map((g) => [g.id, g]))
    // show the new order right away; the server's answer confirms it
    setShelf((s) => ({ ...s, groups: ids.map((id, position) => ({ ...byId.get(id)!, position })) }))
    try {
      const response = await api.reorderShelfGroups({ groupIds: ids })
      setShelf((s) => ({ ...s, groups: response.data }))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
      void reload()
    }
  }

  // ---- items ----

  async function moveItem(item: ShelfItem, groupId: string) {
    try {
      const moved = (await api.putShelfNovel(item.novelId, { groupId })).data
      setShelf((s) => ({ ...s, entries: s.entries.map((e) => (e.novelId === moved.novelId ? moved : e)) }))
      const name = groups.find((g) => g.id === groupId)?.name
      addSuccess(name ? t('shelf.toast.moved', { name }) : t('shelf.toast.movedUngrouped'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
      void reload()
    }
  }

  async function confirmRemove() {
    if (!removing || busy) return
    const item = removing
    setBusy(true)
    try {
      await api.removeShelfNovel(item.novelId)
      addSuccess(t('shelf.toast.removed'))
    } catch (error: unknown) {
      if (errorCode(error) !== ErrorCode.ShelfEntryNotFound) {
        addError(t(errorKey(error)))
        setBusy(false)
        setRemoving(null)
        return
      }
    }
    setShelf((s) => ({ ...s, entries: s.entries.filter((e) => e.novelId !== item.novelId) }))
    setBusy(false)
    setRemoving(null)
  }

  // ---- render ----

  const header = (
    <PageHeader
      title={t('shelf.title')}
      description={shelf ? t('shelf.count', { count: formatNumber(entries.length, locale) }) : undefined}
      actions={shelf && <Button icon={FolderPlus} variant="secondary" onClick={openCreate}>{t('shelf.newGroup')}</Button>}
    />
  )
  const notifications = <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

  if (load.status === 'loading') {
    return <div className={styles.page}>{header}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (load.status === 'failed') {
    return (
      <div className={styles.page}>
        {header}
        <EmptyState
          icon={BookMarked}
          title={t('shelf.loadFailed')}
          description={t(load.error)}
          action={<Button variant="secondary" onClick={() => void reload()}>{t('shelf.retry')}</Button>}
        />
      </div>
    )
  }

  const selectedGroup = groups.find((g) => g.id === selected)
  const heading = selected === 'all' ? t('shelf.all') : selected === 'ungrouped' ? t('shelf.ungrouped') : selectedGroup?.name ?? ''

  let content
  if (entries.length === 0) {
    content = (
      <EmptyState
        icon={BookMarked}
        title={t('shelf.empty.title')}
        description={t('shelf.empty.body')}
        action={(
          <Link to="/explore" className={buttonClassName()}>
            <Icon icon={Compass} />
            {t('shelf.empty.action')}
          </Link>
        )}
      />
    )
  } else if (shown.length === 0) {
    content = selected === 'ungrouped'
      ? <EmptyState icon={Inbox} title={t('shelf.empty.ungroupedTitle')} description={t('shelf.empty.ungroupedBody')} />
      : <EmptyState icon={FolderOpen} title={t('shelf.empty.groupTitle')} description={t('shelf.empty.groupBody')} />
  } else {
    content = (
      <ul className={view === 'grid' ? styles.grid : styles.list}>
        {shown.map((item) => (
          <ShelfItemView key={item.novelId} item={item} groups={groups} view={view} onMove={moveItem} onRemove={setRemoving} />
        ))}
      </ul>
    )
  }

  return (
    <div className={styles.page}>
      {header}
      <div className={styles.layout}>
        <ShelfGroupNav
          groups={groups}
          counts={counts}
          total={entries.length}
          ungrouped={ungroupedCount}
          selected={selected}
          onSelect={select}
          onReorder={(ids) => void reorder(ids)}
          onRename={openRename}
          onDelete={setDeleting}
        />
        <section className={styles.content} aria-labelledby="shelf-heading">
          <div className={styles.toolbar}>
            <h2 id="shelf-heading" className={styles.heading}>
              <span className={styles.headingName}>{heading}</span>
              <span className={styles.headingCount}>{t('shelf.groupCount', { count: formatNumber(shown.length, locale) })}</span>
            </h2>
            <div className={styles.controls}>
              <label className={styles.sortLabel} htmlFor="shelf-sort">{t('shelf.sort.label')}</label>
              <select id="shelf-sort" className={`${form.select} ${styles.sort}`} value={sort} onChange={(event) => changeSort(event.target.value as Sort)}>
                <option value="activity">{t('shelf.sort.activity')}</option>
                <option value="added">{t('shelf.sort.added')}</option>
                <option value="title">{t('shelf.sort.title')}</option>
              </select>
              <div className={styles.viewToggle} role="group" aria-label={t('shelf.view.label')}>
                <button type="button" className={styles.viewButton} aria-pressed={view === 'grid'} aria-label={t('shelf.view.grid')} title={t('shelf.view.grid')} onClick={() => changeView('grid')}>
                  <Icon icon={LayoutGrid} />
                </button>
                <button type="button" className={styles.viewButton} aria-pressed={view === 'list'} aria-label={t('shelf.view.list')} title={t('shelf.view.list')} onClick={() => changeView('list')}>
                  <Icon icon={List} />
                </button>
              </div>
            </div>
          </div>
          {content}
        </section>
      </div>

      <Modal
        isOpen={groupDialog !== null}
        onClose={() => !busy && setGroupDialog(null)}
        title={groupDialog?.mode === 'rename' ? t('shelf.groupDialog.renameTitle') : t('shelf.groupDialog.createTitle')}
        onSubmit={() => void saveGroup()}
        submitLabel={groupDialog?.mode === 'rename' ? t('shelf.groupDialog.save') : t('shelf.groupDialog.create')}
        submitDisabled={busy}
        size="sm"
      >
        <form className={form.field} onSubmit={(event) => void saveGroup(event)} noValidate>
          <label className={form.label} htmlFor="shelf-group-name">{t('shelf.groupDialog.name')}</label>
          <input
            id="shelf-group-name"
            className={form.input}
            value={groupName}
            autoFocus
            autoComplete="off"
            aria-invalid={groupError ? true : undefined}
            aria-describedby="shelf-group-name-hint"
            onChange={(event) => {
              setGroupName(event.target.value)
              setGroupError(null)
            }}
          />
          {groupError
            ? <p id="shelf-group-name-hint" className={form.fieldError} role="alert">{t(groupError)}</p>
            : <p id="shelf-group-name-hint" className={form.hint}>{t('shelf.groupDialog.hint')}</p>}
        </form>
      </Modal>

      <Modal
        isOpen={deleting !== null}
        onClose={() => !busy && setDeleting(null)}
        title={t('shelf.deleteDialog.title', { name: deleting?.name ?? '' })}
        onSubmit={() => void confirmDeleteGroup()}
        submitLabel={t('shelf.deleteDialog.confirm')}
        submitVariant="danger"
        submitDisabled={busy}
        size="sm"
      >
        <p className={styles.modalText}>
          {t('shelf.deleteDialog.body', { count: formatNumber(deleting ? counts.get(deleting.id) ?? 0 : 0, locale) })}
        </p>
      </Modal>

      <Modal
        isOpen={removing !== null}
        onClose={() => !busy && setRemoving(null)}
        title={t('shelf.removeDialog.title', { title: removing?.title ?? '' })}
        onSubmit={() => void confirmRemove()}
        submitLabel={t('shelf.removeDialog.confirm')}
        submitVariant="danger"
        submitDisabled={busy}
        size="sm"
      >
        <p className={styles.modalText}>{t('shelf.removeDialog.body')}</p>
      </Modal>
      {notifications}
    </div>
  )
}
