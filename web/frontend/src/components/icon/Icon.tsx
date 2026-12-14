import type { LucideIcon } from 'lucide-react'

interface IconProps {
  // a lucide-react icon component, e.g. `Plus`
  icon: LucideIcon
  // px; 16 in buttons, nav and menus, 14 in dense rows and badges
  size?: number
  className?: string
}

// Icon draws a lucide icon the way the app uses them: 1.75 stroke, sized in
// px, and decorative (aria-hidden), since a text label always goes with it.
// Icons are from lucide-react (ISC license).
export default function Icon({ icon: Glyph, size = 16, className }: IconProps) {
  return <Glyph size={size} strokeWidth={1.75} className={className} aria-hidden="true" focusable="false" />
}
