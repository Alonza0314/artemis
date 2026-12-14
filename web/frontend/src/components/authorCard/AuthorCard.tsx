import type { AuthorLink, Genre, LevelSummary } from '../../api'
import Badge from '../badge/Badge'
import LevelBadge from '../moonLevel/LevelBadge'
import { useI18n } from '../../i18n/useI18n'
import { formatDate } from '../../i18n/format'
import { genreKey } from '../../author/genres'
import { isHttpUrl } from '../../author/profile'
import styles from './author-card.module.css'

export interface AuthorCardData {
  penName: string
  bio: string
  genres: Genre[]
  announcement: string
  contactEmail: string
  links: AuthorLink[]
  // the public page shows when the author joined; the preview has no date
  memberSince?: string
  // the public page shows the author's level; the preview has none
  authorLevel?: LevelSummary
}

interface AuthorCardProps {
  author: AuthorCardData
  // preview mode (the editor): empty fields show soft placeholders instead
  // of disappearing, so the author sees where each part goes
  preview?: boolean
}

// AuthorCard is how readers see an author: the public author page and the
// live preview on the author profile editor both render it.
export default function AuthorCard({ author, preview = false }: AuthorCardProps) {
  const { t, locale } = useI18n()

  const penName = author.penName.trim()
  const bio = author.bio.trim()
  const announcement = author.announcement.trim()
  const contactEmail = author.contactEmail.trim()
  // only well-formed http(s) links ever become anchors
  const links = author.links
    .map((link) => ({ label: link.label.trim(), url: link.url.trim() }))
    .filter((link) => link.label !== '' && isHttpUrl(link.url))

  const initial = penName ? [...penName][0].toUpperCase() : ''
  const hasContact = contactEmail !== '' || links.length > 0

  return (
    <article className={styles.card}>
      <header className={styles.header}>
        <span className={styles.avatar} aria-hidden="true">{initial}</span>
        <div className={styles.identity}>
          <h3 className={`${styles.penName} ${penName ? '' : styles.placeholder}`}>
            {penName || t('authorCard.penNamePlaceholder')}
          </h3>
          <div className={styles.meta}>
            <Badge tone="accent">{t('roles.author')}</Badge>
            {author.authorLevel && <LevelBadge level={author.authorLevel} track="author" size="md" />}
            {author.memberSince && (
              <span className={styles.memberSince}>
                {t('authorCard.memberSince')}{' '}
                <time dateTime={author.memberSince}>{formatDate(author.memberSince, locale)}</time>
              </span>
            )}
          </div>
        </div>
      </header>

      {author.genres.length > 0 && (
        <ul className={styles.genres} aria-label={t('authorCard.genres')}>
          {author.genres.map((genre) => (
            <li key={genre}><Badge tone="neutral">{t(genreKey(genre))}</Badge></li>
          ))}
        </ul>
      )}

      {announcement && (
        <aside className={styles.notice} aria-label={t('authorCard.announcement')}>
          <p className={styles.noticeLabel}>{t('authorCard.announcement')}</p>
          <p className={styles.noticeText}>{announcement}</p>
        </aside>
      )}

      {(bio || preview) && (
        <section className={styles.section}>
          <h4 className={styles.sectionTitle}>{t('authorCard.bio')}</h4>
          {bio ? (
            <p className={styles.bio}>{bio}</p>
          ) : (
            <p className={styles.placeholder}>{t('authorCard.bioPlaceholder')}</p>
          )}
        </section>
      )}

      {hasContact && (
        <section className={styles.section}>
          <h4 className={styles.sectionTitle}>{t('authorCard.contact')}</h4>
          <ul className={styles.contactList}>
            {contactEmail && (
              <li>
                <span className={styles.contactKind}>{t('authorCard.email')}</span>
                <a className={styles.contactLink} href={`mailto:${contactEmail}`}>{contactEmail}</a>
              </li>
            )}
            {links.map((link, index) => (
              <li key={`${index}-${link.url}`}>
                <span className={styles.contactKind}>{link.label}</span>
                <a className={styles.contactLink} href={link.url} target="_blank" rel="noopener noreferrer">
                  {link.url}
                  <span className={styles.visuallyHidden}>{t('authorCard.opensInNewTab')}</span>
                </a>
              </li>
            ))}
          </ul>
        </section>
      )}
    </article>
  )
}
