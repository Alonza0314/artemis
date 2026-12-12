import type { OutlineNodeKind } from '../../../api'

// small line icon per node kind, drawn with currentColor
export default function KindIcon({ kind, size = 16 }: { kind: OutlineNodeKind; size?: number }) {
  const common = {
    width: size,
    height: size,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 2,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    'aria-hidden': true,
  }
  switch (kind) {
    case 'event':
      // a flag: something happens here
      return (
        <svg {...common}>
          <path d="M5 21V4" />
          <path d="M5 4h11l-2 4 2 4H5" />
        </svg>
      )
    case 'world':
      // a globe
      return (
        <svg {...common}>
          <circle cx="12" cy="12" r="9" />
          <path d="M3 12h18" />
          <path d="M12 3a14 14 0 0 1 0 18a14 14 0 0 1 0-18" />
        </svg>
      )
    case 'character':
      // a person
      return (
        <svg {...common}>
          <circle cx="12" cy="8" r="4" />
          <path d="M4 21a8 8 0 0 1 16 0" />
        </svg>
      )
    case 'note':
      // a sticky note with a folded corner
      return (
        <svg {...common}>
          <path d="M4 4h16v10l-6 6H4z" />
          <path d="M14 20v-6h6" />
        </svg>
      )
  }
}
