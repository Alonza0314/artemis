import type { ReactNode } from 'react'

// small stroke icons of the notes tab (decorative: the buttons carry the
// accessible names)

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

const paths: Record<IconName, ReactNode> = {
  pin: (
    <>
      <path d="M9 4h6l-1 6 3 3v1H7v-1l3-3z" />
      <path d="M12 14v6" />
    </>
  ),
  plus: <path d="M12 5v14M5 12h14" />,
  search: (
    <>
      <circle cx="11" cy="11" r="6" />
      <path d="m20 20-4.5-4.5" />
    </>
  ),
  trash: (
    <>
      <path d="M4 7h16M10 11v6M14 11v6" />
      <path d="M6 7l1 12a1 1 0 0 0 1 1h8a1 1 0 0 0 1-1l1-12M9 7V4h6v3" />
    </>
  ),
  back: <path d="M15 5l-7 7 7 7" />,
  heading: <path d="M6 5v14M18 5v14M6 12h12" />,
  bold: <path d="M7 5h6a3.5 3.5 0 0 1 0 7H7zM7 12h7a3.5 3.5 0 0 1 0 7H7z" />,
  italic: <path d="M14 5h-4M14 19h-4M14 5l-4 14M10 5h6M8 19h6" />,
  bullet: (
    <>
      <path d="M10 6h10M10 12h10M10 18h10" />
      <circle cx="5" cy="6" r="1" />
      <circle cx="5" cy="12" r="1" />
      <circle cx="5" cy="18" r="1" />
    </>
  ),
  numbered: <path d="M10 6h10M10 12h10M10 18h10M4 5l1.5-1v5M3.5 13.5a1.5 1.5 0 1 1 2.5 1.2L3.5 17H6.5" />,
  task: (
    <>
      <rect x="3.5" y="4.5" width="5" height="5" rx="1" />
      <path d="m4.5 16 1.5 1.5 3-3.5M12 7h8M12 16h8" />
    </>
  ),
  quote: <path d="M5 7v5h4V7zM5 12c0 3-1 4-2 5M14 7v5h4V7zM14 12c0 3-1 4-2 5" />,
  code: <path d="m9 7-5 5 5 5M15 7l5 5-5 5" />,
  link: (
    <>
      <path d="M10 14a4 4 0 0 0 5.7 0l3-3a4 4 0 0 0-5.7-5.7l-1 1" />
      <path d="M14 10a4 4 0 0 0-5.7 0l-3 3a4 4 0 0 0 5.7 5.7l1-1" />
    </>
  ),
  divider: <path d="M4 12h16M8 6h8M8 18h8" />,
  toc: <path d="M4 6h.01M8 6h12M6 12h.01M10 12h10M6 18h.01M10 18h10" />,
  note: (
    <>
      <path d="M6 3h9l4 4v13a1 1 0 0 1-1 1H6a1 1 0 0 1-1-1V4a1 1 0 0 1 1-1z" />
      <path d="M14 3v5h5M8.5 12.5h7M8.5 16.5h5" />
    </>
  ),
}

interface IconProps {
  name: IconName
  size?: number
  filled?: boolean
}

export default function Icon({ name, size = 18, filled = false }: IconProps) {
  return (
    <svg
      width={size}
      height={size}
      viewBox="0 0 24 24"
      fill={filled ? 'currentColor' : 'none'}
      stroke="currentColor"
      strokeWidth={1.8}
      strokeLinecap="round"
      strokeLinejoin="round"
      aria-hidden="true"
      focusable="false"
    >
      {paths[name]}
    </svg>
  )
}
