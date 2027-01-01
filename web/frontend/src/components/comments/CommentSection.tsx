import { useCallback, useEffect, useId, useState, type FormEvent } from 'react'
import { MessageSquare, Pencil, Reply, Trash2 } from 'lucide-react'
import type { Comment, CommentPage } from '../../api'
import { api, errorKey } from '../../apiClient'
import Button from '../button/button'
import Icon from '../icon/Icon'
import Modal from '../modal/modal'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import styles from './comment-section.module.css'

// the most characters a comment may have (the backend's MaxCommentLen)
export const maxCommentLength = 1000
const pageSize = 20

interface CommentSectionProps {
  novelId: string
  // a published chapter's thread; none: the novel's own
  chapterId?: string
}

type Load =
  | { key: string, status: 'ready', page: CommentPage }
  | { key: string, status: 'failed', error: TranslationKey }

// CommentSection is the comments (評論) of a novel or of one of its
// published chapters: a box to write one, the top-level comments newest
// first with their replies, paged. Members reply to a top-level comment
// (one level), edit their own comments and delete what they may
// (canDelete). See docs/comments.md.
export default function CommentSection({ novelId, chapterId }: CommentSectionProps) {
  const { t, locale } = useI18n()
  const titleId = useId()
  const [page, setPage] = useState(1)
  const [reload, setReload] = useState(0)
  const [load, setLoad] = useState<Load | null>(null)
  const key = `${novelId}/${chapterId ?? ''}/${page}/${reload}`
  // the thread of another novel or chapter starts at its first page
  const thread = `${novelId}/${chapterId ?? ''}`
  const [shownThread, setShownThread] = useState(thread)
  if (shownThread !== thread) {
    setShownThread(thread)
    setPage(1)
  }

  useEffect(() => {
    let cancelled = false
    const request = chapterId
      ? api.listChapterComments(novelId, chapterId, page, pageSize)
      : api.listNovelComments(novelId, page, pageSize)
    request
      .then((response) => {
        if (!cancelled) setLoad({ key, status: 'ready', page: response.data })
      })
      .catch((error: unknown) => {
        if (!cancelled) setLoad({ key, status: 'failed', error: errorKey(error) })
      })
    return () => {
      cancelled = true
    }
  }, [novelId, chapterId, page, key])

  const refresh = useCallback(() => setReload((n) => n + 1), [])
  const current = load?.key === key ? load : null
  const data = current?.status === 'ready' ? current.page : null
  const pages = data ? Math.max(1, Math.ceil(data.total / data.pageSize)) : 1
  const count = data?.commentCount ?? (load?.status === 'ready' ? load.page.commentCount : 0)

  const create = (content: string, parentId?: string) => chapterId
    ? api.createChapterComment(novelId, chapterId, { content, parentId })
    : api.createNovelComment(novelId, { content, parentId })

  return (
    <section className={styles.section} aria-labelledby={titleId}>
      <header className={styles.header}>
        <h2 id={titleId} className={styles.title}>
          <Icon icon={MessageSquare} />
          {chapterId ? t('comments.chapterTitle') : t('comments.novelTitle')}
        </h2>
        <span className={styles.count}>{t('comments.count', { count: formatNumber(count, locale) })}</span>
      </header>

      <Composer
        label={chapterId ? t('comments.placeholderChapter') : t('comments.placeholderNovel')}
        submitLabel={t('comments.post')}
        onSubmit={async (content) => {
          await create(content)
          // a new comment is the newest: show the first page
          setPage(1)
          refresh()
        }}
      />

      {!current && <p className={styles.message} role="status">{t('common.loading')}</p>}
      {current?.status === 'failed' && <p className={styles.error} role="alert">{t(current.error)}</p>}
      {data && data.items.length === 0 && <p className={styles.message}>{t('comments.empty')}</p>}
      {data && data.items.length > 0 && (
        <ol className={styles.list}>
          {data.items.map((comment) => (
            <li key={comment.id} className={styles.thread}>
              <CommentItem
                comment={comment}
                onChanged={refresh}
                onReply={(content) => create(content, comment.id).then(refresh)}
              />
              {comment.replies.length > 0 && (
                <ol className={styles.replies} aria-label={t('comments.replies')}>
                  {comment.replies.map((reply) => (
                    <li key={reply.id}>
                      <CommentItem comment={reply} onChanged={refresh} />
                    </li>
                  ))}
                </ol>
              )}
            </li>
          ))}
        </ol>
      )}
      {data && pages > 1 && (
        <nav className={styles.pager} aria-label={t('comments.pages')}>
          <Button variant="secondary" size="sm" onClick={() => setPage(page - 1)} disabled={page <= 1}>{t('comments.newer')}</Button>
          <span className={styles.pageInfo}>{t('pager.page', { page, pages })}</span>
          <Button variant="secondary" size="sm" onClick={() => setPage(page + 1)} disabled={page >= pages}>{t('comments.older')}</Button>
        </nav>
      )}
    </section>
  )
}

interface ComposerProps {
  label: string
  submitLabel: string
  initial?: string
  autoFocus?: boolean
  onSubmit: (content: string) => Promise<unknown>
  onCancel?: () => void
}

// Composer is the text box of a new comment, a reply or an edit.
function Composer({ label, submitLabel, initial = '', autoFocus = false, onSubmit, onCancel }: ComposerProps) {
  const { t, locale } = useI18n()
  const id = useId()
  const [content, setContent] = useState(initial)
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<TranslationKey | null>(null)
  const length = [...content.trim()].length
  const tooLong = length > maxCommentLength

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (length === 0 || tooLong) return
    setBusy(true)
    setError(null)
    try {
      await onSubmit(content.trim())
      setContent('')
    } catch (err: unknown) {
      setError(errorKey(err))
    } finally {
      setBusy(false)
    }
  }

  return (
    <form className={styles.composer} onSubmit={handleSubmit}>
      <label htmlFor={id} className={styles.srOnly}>{label}</label>
      <textarea
        id={id}
        className={styles.textarea}
        value={content}
        onChange={(event) => setContent(event.target.value)}
        placeholder={label}
        rows={3}
        autoFocus={autoFocus}
        aria-invalid={tooLong || undefined}
        aria-describedby={`${id}-count`}
        onKeyDown={(event) => {
          if (event.key === 'Escape' && onCancel) onCancel()
        }}
      />
      {error && <p className={styles.error} role="alert">{t(error)}</p>}
      <div className={styles.composerRow}>
        <span id={`${id}-count`} className={`${styles.length} ${tooLong ? styles.lengthOver : ''}`}>
          {t('comments.length', { count: formatNumber(length, locale), max: formatNumber(maxCommentLength, locale) })}
        </span>
        <div className={styles.composerActions}>
          {onCancel && <Button variant="ghost" size="sm" onClick={onCancel} disabled={busy}>{t('common.cancel')}</Button>}
          <Button type="submit" size="sm" disabled={busy || length === 0 || tooLong}>
            {busy ? t('comments.posting') : submitLabel}
          </Button>
        </div>
      </div>
    </form>
  )
}

interface CommentItemProps {
  comment: Comment
  onChanged: () => void
  // set on top-level comments: post a reply to it
  onReply?: (content: string) => Promise<unknown>
}

function CommentItem({ comment, onChanged, onReply }: CommentItemProps) {
  const { t, locale } = useI18n()
  const [mode, setMode] = useState<'view' | 'edit' | 'reply'>('view')
  const [confirmDelete, setConfirmDelete] = useState(false)
  const [deleting, setDeleting] = useState(false)
  const [deleteError, setDeleteError] = useState<TranslationKey | null>(null)
  const name = comment.authorName || t('common.unnamedMember')

  async function handleDelete() {
    setDeleting(true)
    setDeleteError(null)
    try {
      await api.deleteComment(comment.id)
      setConfirmDelete(false)
      onChanged()
    } catch (err: unknown) {
      setDeleteError(errorKey(err))
    } finally {
      setDeleting(false)
    }
  }

  return (
    <article className={styles.comment}>
      <header className={styles.meta}>
        <span className={styles.name}>{name}</span>
        {comment.isNovelAuthor && <span className={styles.authorBadge}>{t('comments.authorBadge')}</span>}
        <time className={styles.time} dateTime={comment.createdAt}>{formatDate(comment.createdAt, locale)}</time>
        {comment.editedAt && <span className={styles.time}>{t('comments.edited')}</span>}
      </header>

      {mode === 'edit' ? (
        <Composer
          label={t('comments.editLabel')}
          submitLabel={t('comments.save')}
          initial={comment.content}
          autoFocus
          onCancel={() => setMode('view')}
          onSubmit={async (content) => {
            await api.updateComment(comment.id, { content })
            setMode('view')
            onChanged()
          }}
        />
      ) : (
        <p className={styles.content}>{comment.content}</p>
      )}

      {mode !== 'edit' && (onReply || comment.isMine || comment.canDelete) && (
        <div className={styles.actions}>
          {onReply && (
            <Button variant="ghost" size="sm" icon={Reply} onClick={() => setMode(mode === 'reply' ? 'view' : 'reply')}>
              {t('comments.reply')}
            </Button>
          )}
          {comment.isMine && (
            <Button variant="ghost" size="sm" icon={Pencil} onClick={() => setMode('edit')}>{t('comments.edit')}</Button>
          )}
          {comment.canDelete && (
            <Button variant="ghost" size="sm" icon={Trash2} onClick={() => setConfirmDelete(true)}>{t('comments.delete')}</Button>
          )}
        </div>
      )}

      {mode === 'reply' && onReply && (
        <div className={styles.replyBox}>
          <Composer
            label={t('comments.replyLabel', { name })}
            submitLabel={t('comments.reply')}
            autoFocus
            onCancel={() => setMode('view')}
            onSubmit={async (content) => {
              await onReply(content)
              setMode('view')
            }}
          />
        </div>
      )}

      <Modal
        isOpen={confirmDelete}
        onClose={() => setConfirmDelete(false)}
        title={t('comments.deleteTitle')}
        onSubmit={handleDelete}
        submitLabel={t('comments.delete')}
        submitDisabled={deleting}
        submitVariant="danger"
        size="sm"
      >
        <p className={styles.modalBody}>
          {comment.parentId || comment.replies.length === 0 ? t('comments.deleteBody') : t('comments.deleteWithReplies')}
        </p>
        {deleteError && <p className={styles.error} role="alert">{t(deleteError)}</p>}
      </Modal>
    </article>
  )
}
