import type en from './locales/en'

// every locale has exactly the keys of the English dictionary, all strings
type DeepStringify<T> = { [K in keyof T]: T[K] extends string ? string : DeepStringify<T[K]> }
export type Dictionary = DeepStringify<typeof en>

// "login.title", "sidebar.nav.home", ...: every leaf key, dot-joined
type Leaves<T, Prefix extends string = ''> = {
  [K in keyof T & string]: T[K] extends string ? `${Prefix}${K}` : Leaves<T[K], `${Prefix}${K}.`>
}[keyof T & string]
export type TranslationKey = Leaves<Dictionary>

export type TranslationParams = Record<string, string | number>

export type TFunction = (key: TranslationKey, params?: TranslationParams) => string
