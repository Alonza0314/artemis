import { useOutletContext } from 'react-router-dom'
import type { Dispatch, SetStateAction } from 'react'
import type { Novel } from '../api'

// What the novel workspace layout (page/novel/NovelLayout.tsx) shares with
// its tab pages (/works/:novelId/info, /outline, /characters) through the
// router's outlet context. The layout loads the novel once and only renders
// the tabs after it loaded, so `novel` is never null here.
export interface NovelContextValue {
  novel: Novel
  // replace or patch the shared novel after a change (e.g. a saved info
  // form, or characterCount after adding a character)
  setNovel: Dispatch<SetStateAction<Novel>>
  // fetch the novel again in the background (the tabs stay mounted)
  reload: () => Promise<void>
}

// useNovel is for pages rendered directly under the workspace layout.
export function useNovel(): NovelContextValue {
  return useOutletContext<NovelContextValue>()
}
