import type { Novel } from '../../api'
import type { CoverSource } from '../../novel/coverCache'
import { useCover } from '../../novel/useCover'
import styles from './novel-cover.module.css'

type CoverNovel = Pick<Novel, 'id' | 'title' | 'hasCover' | 'coverUpdatedAt'>

interface NovelCoverProps {
  novel: CoverNovel
  // how large the placeholder's title is set: thumbnails only show a mark
  size?: 'xs' | 'sm' | 'md' | 'lg'
  className?: string
  // accessible name of the image; leave out where the title is shown next
  // to it anyway (the cover is then decorative)
  alt?: string
  // which endpoint the image comes from: the author's own novel (default),
  // a listed novel (readers) or a review submission (reviewers)
  source?: CoverSource
  // the id for that endpoint when it is not the novel's (the submission id)
  sourceId?: string
}

const tones = 6

// a stable tone per title, so each placeholder looks a little different
function toneOf(title: string): number {
  let hash = 0
  for (const ch of title) hash = (hash * 31 + (ch.codePointAt(0) ?? 0)) >>> 0
  return hash % tones
}

// NovelCover is a novel's cover at 2:3: the uploaded image (fetched with
// the token and cached, see useCover), or a generated placeholder with the
// title on a soft gradient while there is none or it is still loading.
export default function NovelCover({ novel, size = 'md', className, alt, source = 'own', sourceId }: NovelCoverProps) {
  const cover = useCover(sourceId ?? novel.id, novel.hasCover, novel.coverUpdatedAt, source)
  const classes = `${styles.cover} ${styles[size]} ${className ?? ''}`

  if (cover.status === 'ready') {
    return (
      <span className={classes}>
        <img className={styles.image} src={cover.url} alt={alt ?? ''} draggable={false} />
      </span>
    )
  }

  const decorative = alt === undefined
  return (
    <span
      className={`${classes} ${styles.placeholder} ${styles[`tone${toneOf(novel.title)}`]} ${
        cover.status === 'loading' && novel.hasCover ? styles.loading : ''
      }`}
      role={decorative ? undefined : 'img'}
      aria-label={decorative ? undefined : alt}
      aria-hidden={decorative ? true : undefined}
    >
      <span className={styles.inner}>
        <span className={styles.moon} />
        {size !== 'xs' && <span className={styles.title}>{novel.title}</span>}
      </span>
    </span>
  )
}
