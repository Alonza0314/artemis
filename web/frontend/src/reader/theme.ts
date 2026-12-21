import { useCallback, useState } from 'react'

// the reading backgrounds; 'default' is the app's own paper. The colors are
// in index.css (main:has([data-reading-theme=...]))
export const readingThemes = ['default', 'sepia', 'green', 'gray', 'pink', 'night'] as const
export type ReadingTheme = (typeof readingThemes)[number]

const storageKey = 'artemis.reader.theme'

function storedTheme(): ReadingTheme {
  try {
    const saved = localStorage.getItem(storageKey)
    if (saved && (readingThemes as readonly string[]).includes(saved)) return saved as ReadingTheme
  } catch {
    // storage unavailable (private mode, blocked): use the default
  }
  return 'default'
}

// useReadingTheme is the reader's chosen background, remembered on this
// device like the font size.
export function useReadingTheme() {
  const [theme, setTheme] = useState(storedTheme)
  const choose = useCallback((next: ReadingTheme) => {
    setTheme(next)
    try {
      if (next === 'default') localStorage.removeItem(storageKey)
      else localStorage.setItem(storageKey, next)
    } catch {
      // not remembered, still applied
    }
  }, [])
  return { theme, choose }
}
