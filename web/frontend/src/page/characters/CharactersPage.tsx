import { useCallback, useEffect, useMemo, useState } from 'react'
import { Plus, Search, UserPlus, Users } from 'lucide-react'
import { type Character, type CharacterRole } from '../../api'
import AiBadge from '../../components/aiBadge/AiBadge'
import Badge from '../../components/badge/Badge'
import Button from '../../components/button/button'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import PageHeader from '../../components/pageHeader/PageHeader'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { api, errorKey } from '../../apiClient'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { characterColorVar } from '../../novel/characterColors'
import { allRoles, initialOf, matchesSearch, roleKey } from '../../novel/character'
import { aiTouched, useNovel, useNovelEvents } from '../../novel/useNovel'
import CharacterEditor from './CharacterEditor'
import form from '../../components/form/form.module.css'
import styles from './characters-page.module.css'

type LoadState =
  | { status: 'loading' }
  | { status: 'failed', error: TranslationKey }
  | { status: 'ready', characters: Character[] }

// which character the editor shows: none (closed), a new one, or an existing
// one. `opened` changes when the editor is reopened with a newer version;
// aiChanged: the AI changed the character while the editor was open.
type EditorState =
  | { open: false }
  | { open: true, character: Character | null, opened: number, aiChanged: boolean }

let lastOpened = 0
function openEditor(character: Character | null): EditorState {
  lastOpened += 1
  return { open: true, character, opened: lastOpened, aiChanged: false }
}

// 角色 tab: the novel's character database
export default function CharactersPage() {
  const { t } = useI18n()
  const { novel, setNovel } = useNovel()
  const novelId = novel.id
  const { errors: toastErrors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [load, setLoad] = useState<LoadState>({ status: 'loading' })
  const [query, setQuery] = useState('')
  const [roleFilter, setRoleFilter] = useState<CharacterRole | ''>('')
  const [editor, setEditor] = useState<EditorState>({ open: false })

  // keep the shared novel's characterCount in step with the list
  const setCharacters = useCallback((update: (prev: Character[]) => Character[]) => {
    setLoad((prev) => {
      if (prev.status !== 'ready') return prev
      return { status: 'ready', characters: update(prev.characters) }
    })
  }, [])

  const applyList = useCallback((list: Character[]) => {
    setLoad({ status: 'ready', characters: list })
    setNovel((prev) => (prev.characterCount === list.length ? prev : { ...prev, characterCount: list.length }))
  }, [setNovel])

  useEffect(() => {
    let cancelled = false
    api.listCharacters(novelId)
      .then((response) => {
        if (!cancelled) applyList(response.data)
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoad({ status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [novelId, applyList])

  // fetch the list again (retry, or after a character vanished)
  async function fetchCharacters() {
    try {
      const response = await api.listCharacters(novelId)
      applyList(response.data)
    } catch (error: unknown) {
      setLoad({ status: 'failed', error: errorKey(error) })
    }
  }

  // the AI changed characters: refresh the list quietly, and tell an open
  // editor when its character was one of them
  useNovelEvents((event) => {
    if (event.kind === 'allSeen') {
      setCharacters((prev) => prev.map((c) => (c.aiPending ? { ...c, aiPending: false } : c)))
      return
    }
    if (!aiTouched(event, 'character') || load.status !== 'ready') return
    api.listCharacters(novelId)
      .then((response) => applyList(response.data))
      .catch(() => {
        // the next AI update or a reload tries again
      })
    setEditor((prev) => {
      if (!prev.open || !prev.character || !aiTouched(event, 'character', prev.character.id)) return prev
      return { ...prev, aiChanged: true }
    })
  })

  function clearAiMark(characterId: string) {
    setCharacters((prev) => prev.map((c) => (c.id === characterId ? { ...c, aiPending: false } : c)))
  }

  // reopen the editor with the latest version of its character
  function reloadEditor(characterId: string) {
    const latest = load.status === 'ready' ? load.characters.find((c) => c.id === characterId) : undefined
    if (latest) {
      setEditor(openEditor(latest))
    } else {
      setEditor({ open: false })
      addError(t('ai.changed.characterGone'))
    }
  }

  const characters = useMemo(() => (load.status === 'ready' ? load.characters : []), [load])
  const visible = useMemo(
    () => characters.filter((character) => matchesSearch(character, query) && (roleFilter === '' || character.role === roleFilter)),
    [characters, query, roleFilter],
  )

  function handleSaved(character: Character, created: boolean) {
    setEditor({ open: false })
    if (created) {
      setCharacters((prev) => [...prev, character])
      setNovel((prev) => ({ ...prev, characterCount: prev.characterCount + 1, updatedAt: character.updatedAt }))
      addSuccess(t('characters.created', { name: character.name }))
    } else {
      setCharacters((prev) => prev.map((c) => (c.id === character.id ? character : c)))
      setNovel((prev) => ({ ...prev, updatedAt: character.updatedAt }))
      addSuccess(t('characters.saved', { name: character.name }))
    }
  }

  function handleDeleted(characterId: string) {
    const name = characters.find((c) => c.id === characterId)?.name ?? ''
    setEditor({ open: false })
    setCharacters((prev) => prev.filter((c) => c.id !== characterId))
    setNovel((prev) => ({ ...prev, characterCount: Math.max(0, prev.characterCount - 1) }))
    addSuccess(t('characters.deleted', { name }))
  }

  function handleMissing() {
    setEditor({ open: false })
    void fetchCharacters()
  }

  const filtering = query.trim() !== '' || roleFilter !== ''

  return (
    <div className={styles.page}>
      <NotificationContainer errors={toastErrors} successes={successes} onClose={removeNotification} />

      <PageHeader
        breadcrumb={novel.title}
        title={t('novel.tabs.characters')}
        description={load.status === 'ready' ? (
          <span aria-live="polite">
            {filtering
              ? t('characters.summaryFiltered', { shown: visible.length, total: characters.length })
              : t('characters.summary', { total: characters.length })}
          </span>
        ) : undefined}
        actions={(
          <Button icon={Plus} onClick={() => setEditor(openEditor(null))} disabled={load.status !== 'ready'}>
            {t('characters.add')}
          </Button>
        )}
      />

      <div className={styles.toolbar}>
        <div className={`${form.field} ${styles.search}`}>
          <Icon icon={Search} size={14} className={styles.searchIcon} />
          <label className={styles.visuallyHidden} htmlFor="character-search">{t('characters.search.label')}</label>
          <input
            id="character-search"
            type="search"
            className={`${form.input} ${styles.searchInput}`}
            value={query}
            onChange={(event) => setQuery(event.target.value)}
            placeholder={t('characters.search.placeholder')}
            autoComplete="off"
          />
        </div>
        <div className={`${form.field} ${styles.filter}`}>
          <label className={styles.visuallyHidden} htmlFor="character-role-filter">{t('characters.filter.label')}</label>
          <select
            id="character-role-filter"
            className={form.select}
            value={roleFilter}
            onChange={(event) => setRoleFilter(event.target.value as CharacterRole | '')}
          >
            <option value="">{t('characters.filter.all')}</option>
            {allRoles.map((role) => (
              <option key={role} value={role}>{t(roleKey(role))}</option>
            ))}
          </select>
        </div>
      </div>

      {load.status === 'loading' && <p className={styles.message} role="status">{t('common.loading')}</p>}

      {load.status === 'failed' && (
        <div className={styles.error} role="alert">
          <p className={styles.errorText}>{t(load.error)}</p>
          <Button variant="secondary" onClick={() => {
            setLoad({ status: 'loading' })
            void fetchCharacters()
          }}
          >
            {t('characters.retry')}
          </Button>
        </div>
      )}

      {load.status === 'ready' && (
        <>
          {characters.length === 0 && (
            <EmptyState
              icon={Users}
              title={t('characters.empty.title')}
              description={t('characters.empty.body')}
              action={<Button icon={UserPlus} onClick={() => setEditor(openEditor(null))}>{t('characters.empty.action')}</Button>}
            />
          )}

          {characters.length > 0 && visible.length === 0 && (
            <EmptyState icon={Search} title={t('characters.noMatches')} size="sm" />
          )}

          {visible.length > 0 && (
            <div className={styles.list}>
              {/* column labels; each row's button carries its own text */}
              <div className={styles.listHead} aria-hidden="true">
                <span />
                <span>{t('characters.list.name')}</span>
                <span>{t('characters.list.role')}</span>
                <span>{t('characters.list.facts')}</span>
                <span>{t('characters.list.personality')}</span>
                <span />
              </div>
              <ul className={styles.rows}>
                {visible.map((character) => {
                  const facts = [character.gender, character.age].filter(Boolean).join(' · ')
                  return (
                    <li key={character.id} className={styles.item}>
                      <button
                        type="button"
                        className={styles.row}
                        onClick={() => setEditor(openEditor(character))}
                      >
                        <span
                          className={styles.avatar}
                          style={{ background: characterColorVar[character.color] }}
                          aria-hidden="true"
                        >
                          {initialOf(character.name)}
                        </span>
                        <span className={styles.identity}>
                          <span className={styles.name}>{character.name}</span>
                          {character.aliases.length > 0 && (
                            <span className={styles.aliases}>{character.aliases.join(t('characters.card.aliasSeparator'))}</span>
                          )}
                        </span>
                        <span className={styles.role}>
                          <Badge tone={character.role === 'protagonist' ? 'accent' : character.role === 'antagonist' ? 'danger' : 'neutral'}>
                            {t(roleKey(character.role))}
                          </Badge>
                        </span>
                        <span className={facts ? styles.facts : `${styles.facts} ${styles.muted}`}>
                          {facts && (
                            <span className={styles.visuallyHidden}>
                              {[
                                character.gender && t('characters.card.gender', { value: character.gender }),
                                character.age && t('characters.card.age', { value: character.age }),
                              ].filter(Boolean).join(' ')}
                            </span>
                          )}
                          <span aria-hidden={facts ? 'true' : undefined}>{facts || '—'}</span>
                        </span>
                        <span className={character.personality ? styles.excerpt : `${styles.excerpt} ${styles.muted}`}>
                          {character.personality || t('characters.card.noPersonality')}
                        </span>
                        <span className={styles.mark}>{character.aiPending && <AiBadge size="sm" />}</span>
                      </button>
                    </li>
                  )
                })}
              </ul>
            </div>
          )}
        </>
      )}

      {editor.open && (
        <CharacterEditor
          key={`${editor.character?.id ?? 'new'}-${editor.opened}`}
          novelId={novelId}
          character={editor.character}
          existingCount={characters.length}
          onClose={() => setEditor({ open: false })}
          onSaved={handleSaved}
          onDeleted={handleDeleted}
          onMissing={handleMissing}
          addError={addError}
          aiPending={editor.character ? characters.some((c) => c.id === editor.character?.id && c.aiPending) : false}
          onReviewed={() => {
            if (editor.character) clearAiMark(editor.character.id)
          }}
          aiChanged={editor.aiChanged}
          onReload={() => {
            if (editor.character) reloadEditor(editor.character.id)
          }}
        />
      )}
    </div>
  )
}
