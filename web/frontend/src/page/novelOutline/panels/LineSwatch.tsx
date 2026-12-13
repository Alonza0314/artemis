import type { OutlineEdgeKind } from '../../../api'
import { edgeKindColor } from '../model'

const width = { timeline: 3, branch: 2, character: 2.4, relation: 2 } as const
const dash = { timeline: undefined, branch: '5 4', character: undefined, relation: '1 4' } as const

// a short sample of a line kind, for the toolbar and the legend; character
// lines are drawn in the given color (the neutral slate by default)
export default function LineSwatch({ kind, color }: { kind: OutlineEdgeKind; color?: string }) {
  const stroke = color ?? edgeKindColor[kind]
  return (
    <svg width="28" height="10" viewBox="0 0 28 10" aria-hidden="true" style={{ flex: 'none' }}>
      <line
        x1="1"
        y1="5"
        x2={kind === 'relation' ? 27 : 21}
        y2="5"
        style={{ stroke }}
        strokeWidth={width[kind]}
        strokeDasharray={dash[kind]}
        strokeLinecap={kind === 'relation' ? 'round' : 'butt'}
      />
      {kind !== 'relation' && <path d="M20 1 L27 5 L20 9 z" style={{ fill: stroke }} />}
    </svg>
  )
}
