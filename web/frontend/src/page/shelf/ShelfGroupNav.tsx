import { useMemo, type CSSProperties } from 'react'
import {
  closestCenter,
  DndContext,
  KeyboardSensor,
  PointerSensor,
  useSensor,
  useSensors,
  type Announcements,
  type DragEndEvent,
  type Modifier,
  type UniqueIdentifier,
} from '@dnd-kit/core'
import { SortableContext, sortableKeyboardCoordinates, useSortable, verticalListSortingStrategy } from '@dnd-kit/sortable'
import { CSS } from '@dnd-kit/utilities'
import { ArrowDown, ArrowUp, GripVertical, Pencil, Trash2 } from 'lucide-react'
import type { ShelfGroup } from '../../api'
import Icon from '../../components/icon/Icon'
import Menu from '../../components/menu/Menu'
import { formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import styles from './shelf-page.module.css'

// groups only move up and down
const verticalOnly: Modifier = ({ transform }) => ({ ...transform, x: 0 })

// the selection: every novel, the ungrouped ones, or one group's id
export type ShelfFilter = 'all' | 'ungrouped' | string

interface ShelfGroupNavProps {
  groups: ShelfGroup[]
  counts: Map<string, number>
  total: number
  ungrouped: number
  selected: ShelfFilter
  onSelect: (filter: ShelfFilter) => void
  onReorder: (ids: string[]) => void
  onRename: (group: ShelfGroup) => void
  onDelete: (group: ShelfGroup) => void
}

// ShelfGroupNav lists 全部, 未分組 and the member's groups with their counts:
// a rail on wide screens, scrolling tabs on phones. Groups are reordered by
// dragging their handle (pointer or keyboard) or from their ⋯ menu.
export default function ShelfGroupNav({ groups, counts, total, ungrouped, selected, onSelect, onReorder, onRename, onDelete }: ShelfGroupNavProps) {
  const { t, locale } = useI18n()
  const sensors = useSensors(
    useSensor(PointerSensor, { activationConstraint: { distance: 4 } }),
    useSensor(KeyboardSensor, { coordinateGetter: sortableKeyboardCoordinates }),
  )
  const names = useMemo(() => new Map(groups.map((g) => [g.id, g.name])), [groups])
  const nameOf = (id: UniqueIdentifier) => names.get(String(id)) ?? ''

  const announcements: Announcements = {
    onDragStart: ({ active }) => t('manuscript.dnd.picked', { item: nameOf(active.id) }),
    onDragOver: ({ active, over }) => (over
      ? t('manuscript.dnd.over', { item: nameOf(active.id), target: nameOf(over.id) })
      : t('manuscript.dnd.outside', { item: nameOf(active.id) })),
    onDragEnd: ({ active, over }) => (over
      ? t('manuscript.dnd.dropped', { item: nameOf(active.id), target: nameOf(over.id) })
      : t('manuscript.dnd.cancelled', { item: nameOf(active.id) })),
    onDragCancel: ({ active }) => t('manuscript.dnd.cancelled', { item: nameOf(active.id) }),
  }

  function onDragEnd({ active, over }: DragEndEvent) {
    if (!over || active.id === over.id) return
    const ids = groups.map((g) => g.id)
    const from = ids.indexOf(String(active.id))
    const to = ids.indexOf(String(over.id))
    if (from < 0 || to < 0) return
    ids.splice(to, 0, ...ids.splice(from, 1))
    onReorder(ids)
  }

  function move(index: number, delta: number) {
    const ids = groups.map((g) => g.id)
    const to = index + delta
    if (to < 0 || to >= ids.length) return
    ;[ids[index], ids[to]] = [ids[to], ids[index]]
    onReorder(ids)
  }

  const fixed = (filter: ShelfFilter, label: string, count: number) => (
    <li className={styles.navItem}>
      <button
        type="button"
        className={styles.navButton}
        aria-current={selected === filter ? 'true' : undefined}
        onClick={() => onSelect(filter)}
      >
        <span className={styles.navName}>{label}</span>
        <span className={styles.navCount}>{formatNumber(count, locale)}</span>
      </button>
    </li>
  )

  return (
    <nav className={styles.nav} aria-label={t('shelf.groups')}>
      <ul className={styles.navList}>
        {fixed('all', t('shelf.all'), total)}
        {fixed('ungrouped', t('shelf.ungrouped'), ungrouped)}
      </ul>
      {groups.length > 0 && (
        <DndContext
          sensors={sensors}
          collisionDetection={closestCenter}
          modifiers={[verticalOnly]}
          onDragEnd={onDragEnd}
          accessibility={{ announcements, screenReaderInstructions: { draggable: t('manuscript.dnd.instructions') } }}
        >
          <SortableContext items={groups.map((g) => g.id)} strategy={verticalListSortingStrategy}>
            <ul className={`${styles.navList} ${styles.navGroups}`}>
              {groups.map((group, index) => (
                <GroupRow
                  key={group.id}
                  group={group}
                  count={counts.get(group.id) ?? 0}
                  selected={selected === group.id}
                  first={index === 0}
                  last={index === groups.length - 1}
                  onSelect={() => onSelect(group.id)}
                  onMoveUp={() => move(index, -1)}
                  onMoveDown={() => move(index, 1)}
                  onRename={() => onRename(group)}
                  onDelete={() => onDelete(group)}
                />
              ))}
            </ul>
          </SortableContext>
        </DndContext>
      )}
    </nav>
  )
}

interface GroupRowProps {
  group: ShelfGroup
  count: number
  selected: boolean
  first: boolean
  last: boolean
  onSelect: () => void
  onMoveUp: () => void
  onMoveDown: () => void
  onRename: () => void
  onDelete: () => void
}

function GroupRow({ group, count, selected, first, last, onSelect, onMoveUp, onMoveDown, onRename, onDelete }: GroupRowProps) {
  const { t, locale } = useI18n()
  const sortable = useSortable({ id: group.id, attributes: { roleDescription: t('manuscript.dnd.roleDescription') } })
  const style: CSSProperties = {
    transform: CSS.Translate.toString(sortable.transform),
    transition: sortable.transition,
  }
  return (
    <li
      ref={(node) => sortable.setNodeRef(node)}
      style={style}
      className={`${styles.navItem} ${styles.navGroup} ${sortable.isDragging ? styles.dragging : ''} ${selected ? styles.navSelected : ''}`}
    >
      <button
        type="button"
        className={styles.handle}
        aria-label={t('shelf.dragGroup', { name: group.name })}
        title={t('shelf.dragGroup', { name: group.name })}
        {...sortable.attributes}
        {...sortable.listeners}
      >
        <Icon icon={GripVertical} size={14} />
      </button>
      <button type="button" className={styles.navButton} aria-current={selected ? 'true' : undefined} onClick={onSelect}>
        <span className={styles.navName}>{group.name}</span>
        <span className={styles.navCount}>{formatNumber(count, locale)}</span>
      </button>
      <Menu
        label={t('shelf.groupMenu', { name: group.name })}
        className={styles.navMenu}
        items={[
          { key: 'rename', label: t('shelf.rename'), icon: Pencil, onSelect: onRename },
          { key: 'up', label: t('shelf.moveUp'), icon: ArrowUp, disabled: first, onSelect: onMoveUp },
          { key: 'down', label: t('shelf.moveDown'), icon: ArrowDown, disabled: last, onSelect: onMoveDown },
          { key: 'delete', label: t('shelf.deleteGroup'), icon: Trash2, danger: true, divider: true, onSelect: onDelete },
        ]}
      />
    </li>
  )
}
