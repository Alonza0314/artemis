import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { useParams } from 'react-router-dom'
import {
  applyEdgeChanges,
  applyNodeChanges,
  Background,
  BackgroundVariant,
  ConnectionMode,
  Controls,
  MiniMap,
  Panel,
  ReactFlow,
  ReactFlowProvider,
  useReactFlow,
  type Connection,
  type EdgeChange,
  type EdgeTypes,
  type IsValidConnection,
  type NodeChange,
  type NodeTypes,
} from '@xyflow/react'
import '@xyflow/react/dist/style.css'
import type { Character, Outline, OutlineEdge, OutlineEdgeKind, OutlineNode, OutlineNodeKind } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import AiReviewChip from '../../components/aiBadge/AiReviewChip'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { aiTouched, useNovelEvents } from '../../novel/useNovel'
import { useMaintenanceEnd } from '../../maintenance/useMaintenance'
import {
  characterOfNode,
  limits,
  newId,
  newNode,
  nodeKindColor,
  nodeKindKey,
  nodeSize,
  toFlowEdge,
  toFlowNode,
  toInput,
  type FlowEdge,
  type FlowNode,
} from './model'
import { characterColor, OutlineContext } from './outlineContext'
import OutlineNodeCard from './nodes/OutlineNodeCard'
import OutlineEdgeLine from './edges/OutlineEdgeLine'
import KindIcon from './nodes/KindIcon'
import Toolbar from './panels/Toolbar'
import Legend from './panels/Legend'
import Inspector from './panels/Inspector'
import styles from './novel-outline-page.module.css'

const nodeTypes: NodeTypes = {
  event: OutlineNodeCard,
  world: OutlineNodeCard,
  character: OutlineNodeCard,
  note: OutlineNodeCard,
}
const edgeTypes: EdgeTypes = { outline: OutlineEdgeLine }

const saveDelay = 1000
const deleteKeys = ['Delete', 'Backspace']
const allVisible: Record<OutlineEdgeKind, boolean> = { timeline: true, branch: true, character: true, relation: true }

// freeSpot finds where a new card can go without covering another one: the
// wanted spot if it is free, else the nearest free cell of a card-sized grid
// around it, searched ring by ring (right, below, left, above first).
function freeSpot(wantX: number, wantY: number, existing: { position: { x: number, y: number }, measured?: { width?: number, height?: number } }[]): { x: number, y: number } {
  const gap = 32
  const w = nodeSize.width
  const h = nodeSize.height
  const overlaps = (x: number, y: number) => existing.some((n) => {
    const nw = n.measured?.width ?? w
    const nh = n.measured?.height ?? h
    return x < n.position.x + nw + gap && x + w + gap > n.position.x
      && y < n.position.y + nh + gap && y + h + gap > n.position.y
  })
  const stepX = w + gap
  const stepY = h + gap
  for (let ring = 0; ring <= 12; ring++) {
    for (let dy = -ring; dy <= ring; dy++) {
      for (let dx = -ring; dx <= ring; dx++) {
        if (Math.max(Math.abs(dx), Math.abs(dy)) !== ring) continue
        const x = wantX + dx * stepX
        const y = wantY + dy * stepY
        if (!overlaps(x, y)) return { x: Math.round(x), y: Math.round(y) }
      }
    }
  }
  return { x: Math.round(wantX), y: Math.round(wantY) }
}

type LoadState = { kind: 'loading' } | { kind: 'error'; key: TranslationKey } | { kind: 'ready' }

// the outline tab of a novel's workspace: an n8n-style canvas of events,
// world settings, characters and notes joined by timeline / branch /
// character / relation lines, saved automatically
export default function NovelOutlinePage() {
  return (
    <ReactFlowProvider>
      <OutlineEditor />
    </ReactFlowProvider>
  )
}

function OutlineEditor() {
  const { t } = useI18n()
  const { novelId = '' } = useParams()
  const reactFlow = useReactFlow<FlowNode, FlowEdge>()
  const { errors, successes, addError, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ kind: 'loading' })
  const [characters, setCharacters] = useState<Character[]>([])
  const [nodes, setNodes] = useState<FlowNode[]>([])
  const [edges, setEdges] = useState<FlowEdge[]>([])
  const [lineKind, setLineKind] = useState<OutlineEdgeKind>('timeline')
  const [lineCharacterId, setLineCharacterId] = useState('')
  const [visible, setVisible] = useState(allVisible)

  // save state shown to the user
  const [dirty, setDirty] = useState(false)
  const [saving, setSaving] = useState(false)
  const [saveError, setSaveError] = useState<string | null>(null)
  const [conflict, setConflict] = useState(false)
  // nodes with an AI mark, and whether the AI changed the outline while it
  // had unsaved edits here
  const [aiPendingNodeIds, setAiPendingNodeIds] = useState<string[]>([])
  const [aiChanged, setAiChanged] = useState(false)

  // the save loop works on refs, so timers and in-flight requests always see
  // the latest graph. revision counts edits; savedRevision is the last one
  // the server has. generation changes on every (re)load, so answers to
  // requests of an older load are ignored.
  const nodesRef = useRef(nodes)
  const edgesRef = useRef(edges)
  const charactersRef = useRef(characters)
  const versionRef = useRef(0)
  const revisionRef = useRef(0)
  const savedRevisionRef = useRef(0)
  const savingRef = useRef(false)
  const conflictRef = useRef(false)
  const generationRef = useRef(0)
  const timerRef = useRef<number | undefined>(undefined)
  const flushRef = useRef<() => Promise<void>>(async () => {})
  const wrapperRef = useRef<HTMLDivElement>(null)

  useEffect(() => {
    nodesRef.current = nodes
  }, [nodes])
  useEffect(() => {
    edgesRef.current = edges
  }, [edges])
  useEffect(() => {
    charactersRef.current = characters
  }, [characters])

  const charactersById = useMemo(() => new Map(characters.map((c) => [c.id, c])), [characters])
  const aiPendingIds = useMemo(() => new Set(aiPendingNodeIds), [aiPendingNodeIds])
  const context = useMemo(() => ({ charactersById, aiPendingIds }), [charactersById, aiPendingIds])

  // ---- loading ----

  // applyLoaded replaces the editor state with a freshly fetched outline;
  // `keepSelection` keeps what was selected (a quiet reload after an AI change)
  const applyLoaded = useCallback((outline: Outline, characterList: Character[], keepSelection: boolean) => {
    const selectedNodes = new Set(keepSelection ? nodesRef.current.filter((n) => n.selected).map((n) => n.id) : [])
    const selectedEdges = new Set(keepSelection ? edgesRef.current.filter((e) => e.selected).map((e) => e.id) : [])
    const flowNodes = outline.nodes.map((n) => {
      const flow = toFlowNode(n)
      return selectedNodes.has(n.id) ? { ...flow, selected: true } : flow
    })
    const flowEdges = outline.edges.map((e) => {
      const flow = toFlowEdge(e)
      return selectedEdges.has(e.id) ? { ...flow, selected: true } : flow
    })
    versionRef.current = outline.version
    revisionRef.current = 0
    savedRevisionRef.current = 0
    savingRef.current = false
    conflictRef.current = false
    nodesRef.current = flowNodes
    edgesRef.current = flowEdges
    charactersRef.current = characterList
    setCharacters(characterList)
    setNodes(flowNodes)
    setEdges(flowEdges)
    setLineCharacterId((current) =>
      characterList.some((c) => c.id === current) ? current : (characterList[0]?.id ?? ''),
    )
    setLineKind((current) => (current === 'character' && characterList.length === 0 ? 'timeline' : current))
    setDirty(false)
    setSaving(false)
    setSaveError(null)
    setConflict(false)
    setAiPendingNodeIds(outline.aiPendingNodeIds ?? [])
    setAiChanged(false)
  }, [])

  const loadAll = useCallback(async () => {
    const generation = ++generationRef.current
    window.clearTimeout(timerRef.current)
    setLoad({ kind: 'loading' })
    try {
      const [outline, list] = await Promise.all([api.getOutline(novelId), api.listCharacters(novelId)])
      if (generation !== generationRef.current) return
      applyLoaded(outline.data, list.data, false)
      setLoad({ kind: 'ready' })
    } catch (err) {
      if (generation !== generationRef.current) return
      setLoad({ kind: 'error', key: errorKey(err) })
    }
  }, [applyLoaded, novelId])

  // pending edits that a reload would throw away
  const hasUnsaved = useCallback(
    () => savingRef.current || revisionRef.current !== savedRevisionRef.current,
    [],
  )

  // reloadQuietly fetches the outline again without the loading state, so
  // the canvas keeps its viewport (after an AI change, or to discard edits
  // when the AI changed the outline meanwhile). Edits made while it loads
  // win: then the banner offers the reload instead.
  // A save in flight is not cut off while this loads; only applying the
  // result starts a new generation (answers to older requests are ignored).
  const reloadQuietly = useCallback(async (discard: boolean) => {
    const generation = generationRef.current
    try {
      const [outline, list] = await Promise.all([api.getOutline(novelId), api.listCharacters(novelId)])
      if (generation !== generationRef.current) return
      if (!discard && (hasUnsaved() || conflictRef.current)) {
        if (!conflictRef.current) setAiChanged(true)
        return
      }
      generationRef.current += 1
      window.clearTimeout(timerRef.current)
      applyLoaded(outline.data, list.data, true)
    } catch (err) {
      if (generation !== generationRef.current) return
      if (discard) addError(t(errorKey(err)))
    }
  }, [addError, applyLoaded, hasUnsaved, novelId, t])

  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      setAiPendingNodeIds([])
      return
    }
    if (load.kind !== 'ready') return
    if (aiTouched(event, 'outline')) {
      if (conflictRef.current) return
      if (hasUnsaved()) setAiChanged(true)
      else void reloadQuietly(false)
    } else if (aiTouched(event, 'character')) {
      // names and colors on the cards
      api.listCharacters(novelId)
        .then((response) => {
          charactersRef.current = response.data
          setCharacters(response.data)
        })
        .catch(() => {})
    }
  })

  useEffect(() => {
    // fetching on mount / novel change is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadAll()
  }, [loadAll])

  // ---- saving ----

  const schedule = useCallback((delay: number = saveDelay) => {
    if (conflictRef.current) return
    window.clearTimeout(timerRef.current)
    timerRef.current = window.setTimeout(() => void flushRef.current(), delay)
  }, [])

  const flush = useCallback(async () => {
    window.clearTimeout(timerRef.current)
    if (conflictRef.current || savingRef.current) return
    if (revisionRef.current === savedRevisionRef.current) return
    const generation = generationRef.current
    const revision = revisionRef.current
    const body = toInput(versionRef.current, nodesRef.current, edgesRef.current, charactersRef.current)
    savingRef.current = true
    setSaving(true)
    setSaveError(null)
    let failed = false
    try {
      const response = await api.updateOutline(novelId, body)
      if (generation !== generationRef.current) return
      versionRef.current = response.data.version
      // the server clears the marks of the nodes the author changed
      setAiPendingNodeIds(response.data.aiPendingNodeIds ?? [])
      savedRevisionRef.current = revision
    } catch (err) {
      if (generation !== generationRef.current) return
      failed = true
      if (errorCode(err) === 'OUTLINE_CONFLICT') {
        conflictRef.current = true
        setConflict(true)
      } else {
        const message = t(errorKey(err))
        const field = errorField(err)
        setSaveError(field ? t('outline.status.errorField', { message, field }) : message)
      }
    } finally {
      if (generation === generationRef.current) {
        savingRef.current = false
        setSaving(false)
        const pending = revisionRef.current !== savedRevisionRef.current
        setDirty(pending)
        // edits made while saving go out right after; a failed save waits
        // for the next edit or the retry button
        if (pending && !failed) schedule(300)
      }
    }
  }, [novelId, schedule, t])

  useEffect(() => {
    flushRef.current = flush
  }, [flush])

  // a save refused by a maintenance lock (503) keeps the edits; they go out
  // as soon as the platform is unlocked
  useMaintenanceEnd(() => {
    if (revisionRef.current !== savedRevisionRef.current) schedule(0)
  })

  const markDirty = useCallback(() => {
    if (conflictRef.current) return
    revisionRef.current += 1
    setDirty(true)
    schedule()
  }, [schedule])

  // leaving the page: warn while edits are not saved yet
  const unsaved = (dirty || saving) && !conflict
  useEffect(() => {
    if (!unsaved) return
    function onBeforeUnload(event: BeforeUnloadEvent) {
      event.preventDefault()
      event.returnValue = ''
    }
    window.addEventListener('beforeunload', onBeforeUnload)
    return () => window.removeEventListener('beforeunload', onBeforeUnload)
  }, [unsaved])

  // leaving the tab inside the app: send pending edits once, best effort
  useEffect(() => {
    return () => {
      window.clearTimeout(timerRef.current)
      if (
        !conflictRef.current &&
        !savingRef.current &&
        revisionRef.current !== savedRevisionRef.current
      ) {
        const body = toInput(versionRef.current, nodesRef.current, edgesRef.current, charactersRef.current)
        api.updateOutline(novelId, body).catch(() => {})
      }
      generationRef.current += 1
    }
  }, [novelId])

  // ---- canvas events ----

  const onNodesChange = useCallback(
    (changes: NodeChange<FlowNode>[]) => {
      setNodes((current) => applyNodeChanges(changes, current))
      const removed = new Set(changes.flatMap((c) => (c.type === 'remove' ? [c.id] : [])))
      if (removed.size > 0) {
        setEdges((current) => current.filter((e) => !removed.has(e.source) && !removed.has(e.target)))
      }
      if (removed.size > 0 || changes.some((c) => c.type === 'position' && c.dragging === false)) {
        markDirty()
      }
    },
    [markDirty],
  )

  const onEdgesChange = useCallback(
    (changes: EdgeChange<FlowEdge>[]) => {
      setEdges((current) => applyEdgeChanges(changes, current))
      if (changes.some((c) => c.type === 'remove')) markDirty()
    },
    [markDirty],
  )

  const isValidConnection: IsValidConnection<FlowEdge> = useCallback(
    (connection) => connection.source !== connection.target,
    [],
  )

  const onConnect = useCallback(
    (connection: Connection) => {
      const { source, target } = connection
      if (!source || !target || source === target || conflictRef.current) return
      if (edgesRef.current.length >= limits.edges) {
        addError(t('outline.errors.tooManyEdges', { max: limits.edges }))
        return
      }
      let characterId: string | undefined
      if (lineKind === 'character') {
        const byId = new Map(nodesRef.current.map((n) => [n.id, n]))
        const candidates = [
          characterOfNode(byId.get(source)),
          characterOfNode(byId.get(target)),
          lineCharacterId,
        ]
        characterId = candidates.find((id) => id && charactersById.has(id))
        if (!characterId) {
          addError(t('outline.errors.noCharacterForLine'))
          return
        }
      }
      const edge: OutlineEdge = { id: newId(), source, target, kind: lineKind, label: '', characterId }
      setEdges((current) => [...current, toFlowEdge(edge)])
      markDirty()
    },
    [addError, charactersById, lineCharacterId, lineKind, markDirty, t],
  )

  // ---- toolbar / inspector actions ----

  const addNode = useCallback(
    (kind: OutlineNodeKind, characterId?: string) => {
      if (conflictRef.current) return
      if (nodesRef.current.length >= limits.nodes) {
        addError(t('outline.errors.tooManyNodes', { max: limits.nodes }))
        return
      }
      if (kind === 'character' && (!characterId || !charactersById.has(characterId))) return
      // the center of what is on screen, nudged until it is not on top of
      // another card
      const rect = wrapperRef.current?.getBoundingClientRect()
      const center = rect
        ? reactFlow.screenToFlowPosition({ x: rect.left + rect.width / 2, y: rect.top + rect.height / 2 })
        : { x: 0, y: 0 }
      const { x, y } = freeSpot(
        center.x - nodeSize.width / 2,
        center.y - nodeSize.height / 2,
        nodesRef.current,
      )
      const node = newNode(kind, x, y, characterId)
      setNodes((current) => [
        ...current.map((n) => (n.selected ? { ...n, selected: false } : n)),
        { ...toFlowNode(node), selected: true },
      ])
      setEdges((current) => current.map((e) => (e.selected ? { ...e, selected: false } : e)))
      markDirty()
    },
    [addError, charactersById, markDirty, reactFlow, t],
  )

  const updateNode = useCallback(
    (id: string, patch: Partial<OutlineNode>) => {
      setNodes((current) =>
        current.map((n) => (n.id === id ? { ...n, data: { node: { ...n.data.node, ...patch } } } : n)),
      )
      markDirty()
    },
    [markDirty],
  )

  const updateEdge = useCallback(
    (id: string, patch: Partial<OutlineEdge>) => {
      setEdges((current) =>
        current.map((e) => (e.id === id && e.data ? { ...e, data: { edge: { ...e.data.edge, ...patch } } } : e)),
      )
      markDirty()
    },
    [markDirty],
  )

  const selectedNodes = useMemo(() => nodes.filter((n) => n.selected), [nodes])
  const selectedEdges = useMemo(() => edges.filter((e) => e.selected), [edges])

  const deleteSelected = useCallback(() => {
    void reactFlow.deleteElements({ nodes: selectedNodes, edges: selectedEdges })
  }, [reactFlow, selectedEdges, selectedNodes])

  const clearSelection = useCallback(() => {
    setNodes((current) => current.map((n) => (n.selected ? { ...n, selected: false } : n)))
    setEdges((current) => current.map((e) => (e.selected ? { ...e, selected: false } : e)))
  }, [])

  const toggleKind = useCallback((kind: OutlineEdgeKind) => {
    setVisible((current) => ({ ...current, [kind]: !current[kind] }))
    // a line that disappears shouldn't stay selected
    setEdges((current) =>
      current.map((e) => (e.selected && e.data?.edge.kind === kind ? { ...e, selected: false } : e)),
    )
  }, [])

  const nodeTitle = useCallback(
    (id: string) => {
      const node = nodes.find((n) => n.id === id)?.data.node
      if (!node) return '—'
      if (node.kind === 'character') {
        const c = node.characterId ? charactersById.get(node.characterId) : undefined
        return c ? c.name : t('outline.node.deletedCharacter')
      }
      return node.title.trim() || t(nodeKindKey[node.kind])
    },
    [charactersById, nodes, t],
  )

  const edgeDefaultCharacter = useCallback(
    (edge: FlowEdge) => {
      const byId = new Map(nodes.map((n) => [n.id, n]))
      return [characterOfNode(byId.get(edge.source)), characterOfNode(byId.get(edge.target)), characters[0]?.id].find(
        (id) => id && charactersById.has(id),
      )
    },
    [characters, charactersById, nodes],
  )

  // hidden kinds stay in the state (and are saved); they just aren't drawn
  const shownEdges = useMemo(
    () => edges.map((e) => {
      const hidden = !visible[e.data?.edge.kind ?? 'timeline']
      return e.hidden === hidden ? e : { ...e, hidden }
    }),
    [edges, visible],
  )

  const counts = useMemo(() => {
    const result: Record<OutlineEdgeKind, number> = { timeline: 0, branch: 0, character: 0, relation: 0 }
    for (const e of edges) if (e.data) result[e.data.edge.kind] += 1
    return result
  }, [edges])

  const miniMapColor = useCallback(
    (node: FlowNode) => {
      const data = node.data.node
      if (data.kind === 'character') {
        return characterColor(data.characterId ? charactersById.get(data.characterId) : undefined)
      }
      return nodeKindColor[data.kind]
    },
    [charactersById],
  )

  // ---- render ----

  if (load.kind === 'loading') {
    return (
      <div className={styles.page}>
        <div className={styles.state} role="status">
          <span className={styles.spinner} aria-hidden="true" />
          {t('outline.loading')}
        </div>
      </div>
    )
  }

  if (load.kind === 'error') {
    return (
      <div className={styles.page}>
        <div className={styles.state} role="alert">
          <p className={styles.stateTitle}>{t('outline.loadFailed')}</p>
          <p className={styles.stateText}>{t(load.key)}</p>
          <button type="button" className={styles.primaryButton} onClick={() => void loadAll()}>
            {t('outline.retry')}
          </button>
        </div>
      </div>
    )
  }

  let status: { key: TranslationKey; tone: string }
  if (conflict) status = { key: 'outline.status.conflict', tone: styles.statusError }
  else if (saving) status = { key: 'outline.status.saving', tone: styles.statusSaving }
  else if (saveError) status = { key: 'outline.status.failed', tone: styles.statusError }
  else if (dirty) status = { key: 'outline.status.unsaved', tone: styles.statusDirty }
  else status = { key: 'outline.status.saved', tone: styles.statusSaved }

  const statusView = (
    <span className={styles.statusWrap}>
      <span className={`${styles.status} ${status.tone}`} role="status" aria-live="polite">
        <span className={styles.statusDot} aria-hidden="true" />
        {t(status.key)}
      </span>
      {saveError && !saving && !conflict && (
        <button type="button" className={styles.retryButton} onClick={() => void flush()}>
          {t('outline.status.retry')}
        </button>
      )}
    </span>
  )

  const selectionCount = selectedNodes.length + selectedEdges.length

  return (
    <OutlineContext.Provider value={context}>
      <div className={styles.page}>
        <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

        <Toolbar
          characters={characters}
          disabled={conflict}
          lineKind={lineKind}
          lineCharacterId={lineCharacterId}
          onLineKind={setLineKind}
          onLineCharacter={setLineCharacterId}
          onAdd={addNode}
          onFitView={() => void reactFlow.fitView({ padding: 0.2, duration: 300 })}
          status={statusView}
        />

        {conflict && (
          <div className={styles.conflict} role="alert">
            <div className={styles.bannerText}>
              <strong>{t('outline.conflict.title')}</strong>
              <span>{t('outline.conflict.body')}</span>
              <span className={styles.bannerNote}>{t('outline.conflict.discard')}</span>
            </div>
            <button type="button" className={styles.primaryButton} onClick={() => void loadAll()}>
              {t('outline.conflict.reload')}
            </button>
          </div>
        )}

        {aiChanged && !conflict && (
          <div className={styles.aiChanged} role="alert">
            <div className={styles.bannerText}>
              <strong>{t('ai.changed.outlineTitle')}</strong>
              <span>{t('ai.changed.outlineBody')}</span>
            </div>
            <button type="button" className={styles.secondaryButton} onClick={() => void reloadQuietly(true)}>
              {t('ai.changed.reload')}
            </button>
          </div>
        )}

        {saveError && !conflict && (
          <div className={styles.saveError} role="alert">
            <div className={styles.bannerText}>
              <strong>{t('outline.status.failedTitle')}</strong>
              <span>{saveError}</span>
            </div>
            <button type="button" className={styles.secondaryButton} onClick={() => void flush()} disabled={saving}>
              {t('outline.status.retry')}
            </button>
          </div>
        )}

        <div className={styles.body}>
          <div className={styles.canvas} ref={wrapperRef}>
            <ReactFlow<FlowNode, FlowEdge>
              nodes={nodes}
              edges={shownEdges}
              nodeTypes={nodeTypes}
              edgeTypes={edgeTypes}
              onNodesChange={onNodesChange}
              onEdgesChange={onEdgesChange}
              onConnect={onConnect}
              isValidConnection={isValidConnection}
              connectionMode={ConnectionMode.Loose}
              connectionRadius={36}
              deleteKeyCode={conflict ? null : deleteKeys}
              nodesDraggable={!conflict}
              nodesConnectable={!conflict}
              fitView
              fitViewOptions={{ padding: 0.2, maxZoom: 1 }}
              minZoom={0.2}
              maxZoom={2}
              aria-label={t('outline.canvas')}
            >
              <Background variant={BackgroundVariant.Dots} gap={22} size={1.6} />
              <Controls showInteractive={false} />
              <MiniMap<FlowNode>
                pannable
                zoomable
                nodeColor={miniMapColor}
                nodeBorderRadius={6}
                className={styles.minimap}
                style={{ width: 168, height: 116 }}
                ariaLabel={t('outline.minimap')}
              />
              <Panel position="top-left">
                <Legend visible={visible} counts={counts} onToggle={toggleKind} />
              </Panel>
            </ReactFlow>

            {nodes.length === 0 && (
              <div className={styles.empty}>
                <div className={styles.emptyCard}>
                  <h2 className={styles.emptyTitle}>{t('outline.empty.title')}</h2>
                  <p className={styles.emptyText}>{t('outline.empty.body')}</p>
                  <div className={styles.emptyActions}>
                    <button
                      type="button"
                      className={styles.primaryButton}
                      onClick={() => addNode('event')}
                      disabled={conflict}
                    >
                      <KindIcon kind="event" size={15} />
                      {t('outline.empty.addEvent')}
                    </button>
                    <button
                      type="button"
                      className={styles.secondaryButton}
                      onClick={() => addNode('world')}
                      disabled={conflict}
                    >
                      <KindIcon kind="world" size={15} />
                      {t('outline.empty.addWorld')}
                    </button>
                  </div>
                </div>
              </div>
            )}
          </div>

          <Inspector
            node={selectedNodes.length === 1 && selectedEdges.length === 0 ? selectedNodes[0] : undefined}
            edge={selectedEdges.length === 1 && selectedNodes.length === 0 ? selectedEdges[0] : undefined}
            selectionCount={selectionCount}
            characters={characters}
            charactersById={charactersById}
            nodeTitle={nodeTitle}
            edgeDefaultCharacter={edgeDefaultCharacter}
            disabled={conflict}
            onNodeChange={updateNode}
            onEdgeChange={updateEdge}
            onDelete={deleteSelected}
            onClose={clearSelection}
            nodeNotice={
              selectedNodes.length === 1 && selectedEdges.length === 0 && aiPendingIds.has(selectedNodes[0].id) ? (
                <AiReviewChip
                  target="outline"
                  targetId={selectedNodes[0].id}
                  onSeen={() => {
                    const id = selectedNodes[0].id
                    setAiPendingNodeIds((current) => current.filter((x) => x !== id))
                  }}
                  onError={addError}
                />
              ) : undefined
            }
          />
        </div>
      </div>
    </OutlineContext.Provider>
  )
}

