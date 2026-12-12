import { Genre } from '../api'
import type { TranslationKey } from '../i18n/types'

// dictionary key of each genre's name. Typed as Record<Genre, ...>, so a
// genre added to openapi.yaml fails the build until it is translated here.
const genreKeys: Record<Genre, TranslationKey> = {
  fantasy: 'genres.fantasy',
  scifi: 'genres.scifi',
  wuxia: 'genres.wuxia',
  xianxia: 'genres.xianxia',
  romance: 'genres.romance',
  mystery: 'genres.mystery',
  horror: 'genres.horror',
  history: 'genres.history',
  urban: 'genres.urban',
  campus: 'genres.campus',
  lightnovel: 'genres.lightnovel',
  other: 'genres.other',
}

// every genre, in the order of the spec
export const allGenres: Genre[] = Object.values(Genre)

export function genreKey(genre: Genre): TranslationKey {
  return genreKeys[genre]
}
