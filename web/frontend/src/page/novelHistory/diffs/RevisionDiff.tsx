import type { CharacterColor, CharacterRole, Genre, NovelStatus, Revision } from '../../../api'
import { allGenres, genreKey } from '../../../author/genres'
import { useI18n } from '../../../i18n/useI18n'
import { allRoles, colorKey, roleKey } from '../../../novel/character'
import { characterColors } from '../../../novel/characterColors'
import { allStatuses, statusKey } from '../../../novel/novelInfo'
import styles from '../revision-diff.module.css'
import FieldsDiff, { type FieldChange } from './FieldsDiff'
import ManuscriptDiff from './ManuscriptDiff'
import OutlineDiff from './OutlineDiff'
import { ChapterDiff, VolumeDiff } from './ManuscriptItemDiffs'
import TextDiff from './TextDiff'
import { asSnapshot, bool, str, strList, type Snapshot } from './snapshot'

interface RevisionDiffProps {
  revision: Revision
  characterNames: Map<string, string>
  tocNames: Map<string, string>
}

// RevisionDiff shows what one revision changed, readable per kind of item
export default function RevisionDiff({ revision, characterNames, tocNames }: RevisionDiffProps) {
  const before = asSnapshot(revision.before)
  const after = asSnapshot(revision.after)
  const mode = !before ? 'created' : !after ? 'deleted' : 'change'

  switch (revision.target) {
    case 'note':
      return <NoteDiff before={before} after={after} />
    case 'character':
      return <CharacterDiff before={before} after={after} mode={mode} />
    case 'novel':
      return <NovelDiff before={before} after={after} mode={mode} />
    case 'outline':
      return <OutlineDiff before={before} after={after} characterNames={characterNames} />
    case 'volume':
      return <VolumeDiff before={before} after={after} mode={mode} />
    case 'chapter':
      return <ChapterDiff before={before} after={after} />
    case 'manuscript':
      return <ManuscriptDiff before={before} after={after} tocNames={tocNames} />
  }
}

interface SidesProps {
  before?: Snapshot
  after?: Snapshot
}

function NoteDiff({ before, after }: SidesProps) {
  const { t } = useI18n()
  const oldTitle = str(before, 'title')
  const newTitle = str(after, 'title')
  const titleChanged = before !== undefined && after !== undefined && oldTitle !== newTitle
  const pinChanged = before !== undefined && after !== undefined && bool(before, 'pinned') !== bool(after, 'pinned')
  const shownTitle = (after ? newTitle : oldTitle).trim() || t('history.untitled')

  return (
    <div className={styles.note}>
      {titleChanged ? (
        <p className={styles.noteTitle}>
          <span className={styles.fieldLabel}>{t('history.diff.title')}</span>
          <span className={styles.before}>{oldTitle || t('history.untitled')}</span>
          <span className={styles.arrow} aria-hidden="true">→</span>
          <span className={styles.after}>{newTitle || t('history.untitled')}</span>
        </p>
      ) : (
        <p className={styles.noteTitle}>
          <span className={styles.fieldLabel}>{t('history.diff.title')}</span>
          <span>{shownTitle}</span>
        </p>
      )}
      {pinChanged && (
        <p className={styles.muted}>{bool(after, 'pinned') ? t('history.diff.pinned') : t('history.diff.unpinned')}</p>
      )}
      <TextDiff before={str(before, 'content')} after={str(after, 'content')} />
    </div>
  )
}

interface ModeProps extends SidesProps {
  mode: 'change' | 'created' | 'deleted'
}

function CharacterDiff({ before, after, mode }: ModeProps) {
  const { t } = useI18n()
  const role = (s?: Snapshot) => {
    const value = str(s, 'role')
    return (allRoles as string[]).includes(value) ? t(roleKey(value as CharacterRole)) : value
  }
  const color = (s?: Snapshot) => {
    const value = str(s, 'color')
    return (characterColors as string[]).includes(value) ? t(colorKey(value as CharacterColor)) : value
  }
  const aliases = (s?: Snapshot) => strList(s, 'aliases').join(t('characters.card.aliasSeparator'))
  const text = (key: string) => ({ before: str(before, key), after: str(after, key) })

  const fields: FieldChange[] = [
    { key: 'name', label: t('characters.fields.name'), ...text('name') },
    { key: 'aliases', label: t('characters.fields.aliases'), before: aliases(before), after: aliases(after) },
    { key: 'role', label: t('characters.fields.role'), before: role(before), after: role(after) },
    { key: 'gender', label: t('characters.fields.gender'), ...text('gender') },
    { key: 'age', label: t('characters.fields.age'), ...text('age') },
    { key: 'color', label: t('characters.fields.color'), before: color(before), after: color(after) },
    { key: 'appearance', label: t('characters.fields.appearance'), ...text('appearance'), long: true },
    { key: 'personality', label: t('characters.fields.personality'), ...text('personality'), long: true },
    { key: 'background', label: t('characters.fields.background'), ...text('background'), long: true },
    { key: 'notes', label: t('characters.fields.notes'), ...text('notes'), long: true },
  ]
  return <FieldsDiff fields={fields} mode={mode} />
}

function NovelDiff({ before, after, mode }: ModeProps) {
  const { t } = useI18n()
  const genres = (s?: Snapshot) => strList(s, 'genres')
    .map((g) => ((allGenres as string[]).includes(g) ? t(genreKey(g as Genre)) : g))
    .join(t('history.listSeparator'))
  const status = (s?: Snapshot) => {
    const value = str(s, 'status')
    return (allStatuses as string[]).includes(value) ? t(statusKey(value as NovelStatus)) : value
  }
  const tags = (s?: Snapshot) => strList(s, 'tags').join(t('history.listSeparator'))

  const fields: FieldChange[] = [
    { key: 'title', label: t('novelInfo.title.label'), before: str(before, 'title'), after: str(after, 'title') },
    { key: 'synopsis', label: t('novelInfo.synopsis.label'), before: str(before, 'synopsis'), after: str(after, 'synopsis'), long: true },
    { key: 'genres', label: t('novelInfo.genres.label'), before: genres(before), after: genres(after) },
    { key: 'tags', label: t('novelInfo.tags.label'), before: tags(before), after: tags(after) },
    { key: 'status', label: t('novelInfo.status.label'), before: status(before), after: status(after) },
  ]
  return <FieldsDiff fields={fields} mode={mode} />
}
