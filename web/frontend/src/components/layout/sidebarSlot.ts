import { createContext, useContext } from 'react'

// SidebarSlotContext holds the element under the sidebar's "My works" link
// where a page can render a secondary navigation through a portal (the novel
// workspace puts its tabs there). Null while the sidebar is not mounted.
export const SidebarSlotContext = createContext<HTMLElement | null>(null)

export function useSidebarSlot(): HTMLElement | null {
  return useContext(SidebarSlotContext)
}
