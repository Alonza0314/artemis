import {
  BookOpen,
  ChevronLeft,
  ChevronRight,
  Ellipsis,
  GripVertical,
  Maximize2,
  Minimize2,
  Plus,
  Trash2,
  type LucideIcon,
} from 'lucide-react'

// the icons of the manuscript tab, by name, drawn with lucide-react like the
// rest of the app (decorative: the buttons carry the accessible names)

export type IconName =
  | 'plus'
  | 'trash'
  | 'back'
  | 'more'
  | 'grip'
  | 'chevron'
  | 'focus'
  | 'exitFocus'
  | 'prev'
  | 'next'
  | 'book'

const glyphs: Record<IconName, LucideIcon> = {
  plus: Plus,
  trash: Trash2,
  back: ChevronLeft,
  more: Ellipsis,
  grip: GripVertical,
  chevron: ChevronRight,
  focus: Maximize2,
  exitFocus: Minimize2,
  prev: ChevronLeft,
  next: ChevronRight,
  book: BookOpen,
}

interface IconProps {
  name: IconName
  size?: number
}

export default function Icon({ name, size = 16 }: IconProps) {
  const Glyph = glyphs[name]
  return <Glyph size={size} strokeWidth={1.75} aria-hidden="true" focusable="false" />
}
