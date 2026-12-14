import { useCallback, useEffect, useMemo, useState } from 'react'
import { createPortal } from 'react-dom'
import { Link, NavLink, Outlet, useMatch, useParams } from 'react-router-dom'
import { ArrowLeft, BookX, FileText, History, Info, Network, StickyNote, Users, type LucideIcon } from 'lucide-react'
import { ErrorCode, type Novel, type RevisionSummary } from '../../api'
import Badge from '../../components/badge/Badge'
import { buttonClassName } from '../../components/button/buttonClass'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import { useSidebarSlot } from '../../components/layout/sidebarSlot'
import NovelCover from '../../components/cover/NovelCover'
import { api, errorCode, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { statusKey, statusTone } from '../../novel/novelInfo'
import type { NovelContextValue, NovelEvent, NovelEventListener } from '../../novel/useNovel'
import AiLiveNotice, { type LiveNotice } from './AiLiveNotice'
import AiPendingBar from './AiPendingBar'
import { describeAiUpdate } from './aiSummary'
import { useAiPolling } from './useAiPolling'
import styles from './novel-layout.module.css'
import legacyTheme from './outline-legacy-theme.module.css'

type LoadState =
  | { status: 'loading' }
  | { status: 'notFound' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', novel: Novel }

const tabs: { to: string, label: TranslationKey, icon: LucideIcon }[] = [
  { to: 'info', label: 'novel.tabs.info', icon: Info },
  { to: 'manuscript', label: 'novel.tabs.manuscript', icon: FileText },
  { to: 'notes', label: 'novel.tabs.notes', icon: StickyNote },
  { to: 'outline', label: 'novel.tabs.outline', icon: Network },
  { to: 'characters', label: 'novel.tabs.characters', icon: Users },
  { to: 'history', label: 'novel.tabs.history', icon: History },
]

function tabClassName({ isActive }: { isActive: boolean }): string {
  return `${styles.subNavItem} ${isActive ? styles.subNavItemActive : ''}`
}

// NovelLayout is the workspace of one novel (/works/:novelId/*): the routed
// tab page, with the novel's title and tabs as a secondary navigation in the
// sidebar under "My works" (rendered there through a portal), so the page
// keeps the whole height. It loads the novel once
// and shares it with the tabs through the outlet context (see useNovel).
// While it is open it also watches for changes made by the AI (useAiPolling):
// the novel is reloaded, a small notice says what changed, and the open tab
// is told through a NovelEvent so it can refresh.
export default function NovelLayout() {
  const { t } = useI18n()
  const { novelId = '' } = useParams()
  const sidebarSlot = useSidebarSlot()
  // the load result is tagged with its novel id, so switching novels shows
  // the loading state without resetting state in an effect
  const [loaded, setLoaded] = useState<{ id: string, state: LoadState } | null>(null)
  const load: LoadState = loaded?.id === novelId ? loaded.state : { status: 'loading' }
  // the outline, notes and manuscript tabs get a fixed, viewport-high workspace (see the CSS)
  const onOutline = useMatch('/works/:novelId/outline') !== null
  const onNotes = useMatch({ path: '/works/:novelId/notes', end: false }) !== null
  const onManuscript = useMatch({ path: '/works/:novelId/manuscript', end: false }) !== null

  const fetchNovel = useCallback(async (id: string): Promise<LoadState> => {
    try {
      const response = await api.getMyNovel(id)
      return { status: 'ready', novel: response.data }
    } catch (error: unknown) {
      if (errorCode(error) === ErrorCode.NovelNotFound) return { status: 'notFound' }
      return { status: 'failed', error: errorKey(error) }
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    fetchNovel(novelId).then((next) => {
      if (!cancelled) setLoaded({ id: novelId, state: next })
    })
    return () => {
      cancelled = true
    }
  }, [novelId, fetchNovel])

  const setNovel = useCallback<NovelContextValue['setNovel']>((action) => {
    setLoaded((prev) => {
      if (!prev || prev.state.status !== 'ready') return prev
      const novel = typeof action === 'function' ? action(prev.state.novel) : action
      return { id: prev.id, state: { status: 'ready', novel } }
    })
  }, [])

  // a background reload keeps the tabs mounted; only a vanished novel
  // replaces them with the not-found state
  const reload = useCallback(async () => {
    const next = await fetchNovel(novelId)
    if (next.status === 'ready' || next.status === 'notFound') setLoaded({ id: novelId, state: next })
  }, [novelId, fetchNovel])

  // ---- workspace events for the tabs ----

  // a stable set of the tabs' listeners (mutated, never replaced)
  const [listeners] = useState(() => new Set<NovelEventListener>())
  const subscribe = useCallback((listener: NovelEventListener) => {
    listeners.add(listener)
    return () => {
      listeners.delete(listener)
    }
  }, [listeners])
  const emit = useCallback((event: NovelEvent) => {
    for (const listener of [...listeners]) listener(event)
  }, [listeners])

  // ---- live AI updates ----

  const [notice, setNotice] = useState<LiveNotice | null>(null)
  const closeNotice = useCallback(() => setNotice(null), [])

  const onAiRevisions = useCallback((revisions: RevisionSummary[]) => {
    void reload()
    setNotice((prev) => ({ id: (prev?.id ?? 0) + 1, items: describeAiUpdate(revisions, t) }))
    emit({ kind: 'ai', revisions })
  }, [emit, reload, t])

  useAiPolling(novelId, load.status === 'ready', onAiRevisions)

  const onAllSeen = useCallback(() => {
    void reload()
    emit({ kind: 'allSeen' })
  }, [emit, reload])

  const novel = load.status === 'ready' ? load.novel : null
  const context = useMemo<NovelContextValue | null>(
    () => (novel ? { novel, setNovel, reload, subscribe } : null),
    [novel, setNovel, reload, subscribe],
  )

  const backLink = (
    <Link to="/works" className={styles.back}>
      <Icon icon={ArrowLeft} size={14} />
      {t('novel.back')}
    </Link>
  )

  if (load.status === 'loading') {
    return (
      <div className={styles.workspace}>
        {backLink}
        <p className={styles.message} role="status">{t('common.loading')}</p>
      </div>
    )
  }

  if (load.status === 'notFound') {
    return (
      <div className={styles.workspace}>
        {backLink}
        <section className={styles.notFound}>
          <EmptyState
            icon={BookX}
            title={t('novel.notFound.title')}
            description={t('novel.notFound.body')}
            action={<Link to="/works" className={buttonClassName({ variant: 'secondary' })}>{t('novel.notFound.action')}</Link>}
          />
        </section>
      </div>
    )
  }

  if (load.status === 'failed' || !context) {
    return (
      <div className={styles.workspace}>
        {backLink}
        <p className={styles.error} role="alert">{t(load.status === 'failed' ? load.error : 'errors.generic')}</p>
      </div>
    )
  }

  const subNav = (
    <div className={styles.subNav}>
      <div className={styles.subNavHead}>
        <NovelCover novel={load.novel} size="xs" className={styles.headerCover} />
        <div className={styles.subNavTitleBox}>
          <p className={styles.subNavTitle} title={load.novel.title}>{load.novel.title}</p>
          <Badge tone={statusTone(load.novel.status)}>{t(statusKey(load.novel.status))}</Badge>
        </div>
      </div>
      {load.novel.aiPendingCount > 0 && (
        <AiPendingBar novelId={load.novel.id} count={load.novel.aiPendingCount} onAllSeen={onAllSeen} />
      )}
      <nav className={styles.subNavLinks} aria-label={t('novel.tabs.label')}>
        {tabs.map((tab) => (
          <NavLink key={tab.to} to={tab.to} className={tabClassName}>
            <Icon icon={tab.icon} size={14} className={styles.subNavIcon} />
            {t(tab.label)}
          </NavLink>
        ))}
      </nav>
    </div>
  )

  return (
    <div className={`${styles.workspace} ${onOutline || onNotes || onManuscript ? styles.workspaceFill : ''}`}>
      {/* the sidebar slot exists for every author; inline only as a fallback */}
      {sidebarSlot ? createPortal(subNav, sidebarSlot) : subNav}

      {/* see .tabContent in the CSS for the height contract; the outline
          keeps its previous look (see outline-legacy-theme.module.css) */}
      <div className={`${styles.tabContent} ${onOutline ? legacyTheme.legacy : ''}`}>
        <Outlet context={context} />
      </div>

      <AiLiveNotice notice={notice} onClose={closeNotice} />
    </div>
  )
}
