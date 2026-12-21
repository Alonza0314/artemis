import { useCallback, useState } from 'react'

// the reading font sizes, px; readers step through them with A- / A+
export const readingFontSizes = [14, 15, 16, 17, 18, 20, 22, 24, 27] as const
// the size chapters are set in unless the reader chose another
export const defaultReadingFontSize = 17

const storageKey = 'artemis.reader.fontSize'

function storedSize(): number {
  try {
    const saved = Number(localStorage.getItem(storageKey))
    if ((readingFontSizes as readonly number[]).includes(saved)) return saved
  } catch {
    // storage unavailable (private mode, blocked): use the default
  }
  return defaultReadingFontSize
}

// useReadingFontSize is the reader's chosen font size, remembered on this
// device (a phone and a desktop usually want different sizes). step(-1 | 1)
// moves to the next smaller / larger size, reset() goes back to the default.
export function useReadingFontSize() {
  const [size, setSize] = useState(storedSize)
  const choose = useCallback((next: number) => {
    setSize(next)
    try {
      if (next === defaultReadingFontSize) localStorage.removeItem(storageKey)
      else localStorage.setItem(storageKey, String(next))
    } catch {
      // not remembered, still applied
    }
  }, [])
  const index = readingFontSizes.indexOf(size as (typeof readingFontSizes)[number])
  return {
    size,
    canShrink: index > 0,
    canGrow: index < readingFontSizes.length - 1,
    step: (direction: -1 | 1) => {
      const next = readingFontSizes[index + direction]
      if (next !== undefined) choose(next)
    },
    reset: () => choose(defaultReadingFontSize),
  }
}
