import { memo, type CSSProperties } from 'react'
import {
  BaseEdge,
  EdgeLabelRenderer,
  getBezierPath,
  Position,
  useInternalNode,
  type EdgeProps,
  type InternalNode,
} from '@xyflow/react'
import { characterColor, useOutlineContext } from '../outlineContext'
import { edgeKindColor, type FlowEdge, type FlowNode } from '../model'
import styles from './outline-edge.module.css'

interface Anchor {
  x: number
  y: number
  position: Position
}

// the API stores no handle ids, so a line is "floating": it leaves and enters
// the side of each card that faces the other card
function anchors(source: InternalNode<FlowNode>, target: InternalNode<FlowNode>): [Anchor, Anchor] {
  const sw = source.measured.width ?? 0
  const sh = source.measured.height ?? 0
  const tw = target.measured.width ?? 0
  const th = target.measured.height ?? 0
  const sp = source.internals.positionAbsolute
  const tp = target.internals.positionAbsolute
  const sc = { x: sp.x + sw / 2, y: sp.y + sh / 2 }
  const tc = { x: tp.x + tw / 2, y: tp.y + th / 2 }
  const dx = tc.x - sc.x
  const dy = tc.y - sc.y

  if (Math.abs(dx) >= Math.abs(dy)) {
    const right = dx >= 0
    return [
      { x: right ? sp.x + sw : sp.x, y: sc.y, position: right ? Position.Right : Position.Left },
      { x: right ? tp.x : tp.x + tw, y: tc.y, position: right ? Position.Left : Position.Right },
    ]
  }
  const down = dy >= 0
  return [
    { x: sc.x, y: down ? sp.y + sh : sp.y, position: down ? Position.Bottom : Position.Top },
    { x: tc.x, y: down ? tp.y : tp.y + th, position: down ? Position.Top : Position.Bottom },
  ]
}

const strokeWidth = { timeline: 3, branch: 2, character: 2.4, relation: 1.8 } as const
const dash = { timeline: undefined, branch: '8 6', character: undefined, relation: '1 6' } as const

function OutlineEdgeLine({ id, source, target, data, selected }: EdgeProps<FlowEdge>) {
  const { charactersById } = useOutlineContext()
  const sourceNode = useInternalNode<FlowNode>(source)
  const targetNode = useInternalNode<FlowNode>(target)
  const edge = data?.edge
  if (!sourceNode || !targetNode || !edge) return null

  const [s, tg] = anchors(sourceNode, targetNode)
  const [path, labelX, labelY] = getBezierPath({
    sourceX: s.x,
    sourceY: s.y,
    sourcePosition: s.position,
    targetX: tg.x,
    targetY: tg.y,
    targetPosition: tg.position,
  })

  const color =
    edge.kind === 'character'
      ? characterColor(edge.characterId ? charactersById.get(edge.characterId) : undefined)
      : edgeKindColor[edge.kind]
  const width = strokeWidth[edge.kind] + (selected ? 1.2 : 0)
  const markerId = `outline-arrow-${id}`
  // relation lines are plain associations: no arrow
  const arrow = edge.kind !== 'relation'

  return (
    <>
      {arrow && (
        <defs>
          <marker
            id={markerId}
            viewBox="0 0 10 10"
            refX="8"
            refY="5"
            markerWidth="5"
            markerHeight="5"
            markerUnits="strokeWidth"
            orient="auto-start-reverse"
          >
            <path d="M0 0 L10 5 L0 10 z" style={{ fill: color }} />
          </marker>
        </defs>
      )}
      {selected && (
        <path
          d={path}
          className={styles.halo}
          style={{ stroke: color, strokeWidth: width + 7 }}
        />
      )}
      <BaseEdge
        id={id}
        path={path}
        markerEnd={arrow ? `url(#${markerId})` : undefined}
        interactionWidth={18}
        style={{
          stroke: color,
          strokeWidth: width,
          strokeDasharray: dash[edge.kind],
          strokeLinecap: edge.kind === 'relation' ? 'round' : 'butt',
        }}
      />
      {edge.label.trim() !== '' && (
        <EdgeLabelRenderer>
          <div
            className={`${styles.label} ${selected ? styles.labelSelected : ''} nodrag nopan`}
            style={
              {
                transform: `translate(-50%, -50%) translate(${labelX}px, ${labelY}px)`,
                '--edge-color': color,
              } as CSSProperties
            }
          >
            {edge.label}
          </div>
        </EdgeLabelRenderer>
      )}
    </>
  )
}

export default memo(OutlineEdgeLine)
