import {
  Bold,
  ChevronLeft,
  Code,
  Heading,
  Italic,
  Link,
  List,
  ListChecks,
  ListOrdered,
  Minus,
  Pin,
  Plus,
  Quote,
  Search,
  StickyNote,
  TableOfContents,
  Trash2,
  type LucideIcon,
} from 'lucide-react'

// the icons of the notes tab, by name, drawn with lucide-react like the rest
// of the app (decorative: the buttons carry the accessible names)

export type IconName =
  | 'pin'
  | 'plus'
  | 'search'
  | 'trash'
  | 'back'
  | 'heading'
  | 'bold'
  | 'italic'
  | 'bullet'
  | 'numbered'
  | 'task'
  | 'quote'
  | 'code'
  | 'link'
  | 'divider'
  | 'toc'
  | 'note'

const glyphs: Record<IconName, LucideIcon> = {
  pin: Pin,
  plus: Plus,
  search: Search,
  trash: Trash2,
  back: ChevronLeft,
  heading: Heading,
  bold: Bold,
  italic: Italic,
  bullet: List,
  numbered: ListOrdered,
  task: ListChecks,
  quote: Quote,
  code: Code,
  link: Link,
  divider: Minus,
  toc: TableOfContents,
  note: StickyNote,
}

interface IconProps {
  name: IconName
  size?: number
  // a solid glyph, e.g. a pinned note's pin
  filled?: boolean
}

export default function Icon({ name, size = 16, filled = false }: IconProps) {
  const Glyph = glyphs[name]
  return (
    <Glyph
      size={size}
      strokeWidth={1.75}
      fill={filled ? 'currentColor' : 'none'}
      aria-hidden="true"
      focusable="false"
    />
  )
}
