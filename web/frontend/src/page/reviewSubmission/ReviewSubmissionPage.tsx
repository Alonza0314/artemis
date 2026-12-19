import { useCallback, useEffect, useState } from 'react'
import { Link, useParams } from 'react-router-dom'
import { ErrorCode, type SubmissionItemDecision, type ReviewDecision, type ReviewDecisionInput, type ReviewSubmission } from '../../api'
import { api, errorCode, errorField, errorKey } from '../../apiClient'
import { useAuth } from '../../auth/useAuth'
import { genreKey } from '../../author/genres'
import { Check, CheckCheck, ChevronLeft, CircleCheck, Hourglass, Info, SearchX, Send, X } from 'lucide-react'
import Badge, { type BadgeTone } from '../../components/badge/Badge'
import EmptyState from '../../components/emptyState/EmptyState'
import Icon from '../../components/icon/Icon'
import PageHeader from '../../components/pageHeader/PageHeader'
import form from '../../components/form/form.module.css'
import Button from '../../components/button/button'
import ChapterText from '../../components/chapterText/ChapterText'
import NovelCover from '../../components/cover/NovelCover'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import { useNotifications } from '../../hooks/useNotifications'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import { runeLength } from '../../novel/manuscript'
import { statusKey, statusTone } from '../../novel/novelInfo'
import { decisionKey } from '../../novel/publishing'
import styles from './review-submission-page.module.css'

// at most this many characters of feedback (see ReviewDecisionInput)
const feedbackMax = 2000

const decisionTone: Record<SubmissionItemDecision, BadgeTone> = {
  pending: 'warning',
  approved: 'success',
  rejected: 'danger',
  withdrawn: 'muted',
}

type Result =
  | { id: string, status: 'ready', submission: ReviewSubmission }
  | { id: string, status: 'notFound' }
  | { id: string, status: 'failed', error: TranslationKey }

interface Choice {
  decision?: ReviewDecision
  feedback: string
}

// the reviewer's choices per chapter id (pending chapters only)
type Choices = Record<string, Choice>

const noChoice: Choice = { feedback: '' }

// platform area: one chapter submission (/admin/review/:submissionId): the
// novel, then each chapter's text with approve / reject (feedback required
// to reject); the decisions are sent together. A reviewer cannot decide on
// their own novel. Closed submissions are shown read-only.
export default function ReviewSubmissionPage() {
  const { t, locale } = useI18n()
  const { canManage } = useAuth()
  const { submissionId = '' } = useParams()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  const [result, setResult] = useState<Result | null>(null)
  const [choices, setChoices] = useState<Choices>({})
  const [sending, setSending] = useState(false)
  const [tried, setTried] = useState(false)

  const load = useCallback(async (id: string): Promise<Result> => {
    try {
      const response = await api.getReviewSubmission(id)
      return { id, status: 'ready', submission: response.data }
    } catch (error: unknown) {
      if (errorCode(error) === ErrorCode.SubmissionNotFound) return { id, status: 'notFound' }
      return { id, status: 'failed', error: errorKey(error) }
    }
  }, [])

  useEffect(() => {
    let cancelled = false
    load(submissionId).then((next) => {
      if (!cancelled) setResult(next)
    })
    return () => {
      cancelled = true
    }
  }, [load, submissionId])

  const current = result?.id === submissionId ? result : null
  const back = (
    <Link to="/admin/review" className={styles.back}>
      <Icon icon={ChevronLeft} size={14} />
      {t('admin.review.back')}
    </Link>
  )
  const notifications = <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

  if (!current) {
    return <div className={styles.page}>{back}<p className={styles.message} role="status">{t('common.loading')}</p></div>
  }
  if (current.status === 'notFound') {
    return (
      <div className={styles.page}>
        {back}
        <EmptyState icon={SearchX} title={t('admin.review.notFoundTitle')} description={t('errors.codes.SUBMISSION_NOT_FOUND')} />
      </div>
    )
  }
  if (current.status === 'failed') {
    return <div className={styles.page}>{back}<p className={styles.error} role="alert">{t(current.error)}</p></div>
  }

  const { submission } = current
  const { novel } = submission
  // reviewers cannot decide on their own novels; managers can
  const blockedAsOwn = submission.ownNovel && !canManage
  const canDecide = !blockedAsOwn && submission.status === 'pending'
  const pendingItems = submission.items.filter((item) => item.decision === 'pending')
  const choiceOf = (chapterId: string) => choices[chapterId] ?? noChoice
  const setChoice = (chapterId: string, patch: Partial<Choice>) => {
    setChoices((prev) => ({ ...prev, [chapterId]: { ...(prev[chapterId] ?? noChoice), ...patch } }))
  }

  // a choice that cannot be sent: rejection without feedback, or too long
  const feedbackProblem = (choice: Choice): TranslationKey | null => {
    const length = runeLength(choice.feedback.trim())
    if (length > feedbackMax) return 'admin.review.feedbackTooLong'
    if (choice.decision === 'rejected' && length === 0) return 'admin.review.feedbackRequired'
    return null
  }

  const decided = pendingItems.filter((item) => choiceOf(item.chapterId).decision)
  const invalid = decided.some((item) => feedbackProblem(choiceOf(item.chapterId)) !== null)

  const approveRest = () => {
    setChoices((prev) => {
      const next = { ...prev }
      for (const item of pendingItems) {
        if (!next[item.chapterId]?.decision) next[item.chapterId] = { ...(next[item.chapterId] ?? noChoice), decision: 'approved' }
      }
      return next
    })
  }

  const send = async () => {
    setTried(true)
    if (decided.length === 0 || invalid || sending) return
    const decisions: ReviewDecisionInput[] = decided.map((item) => {
      const choice = choiceOf(item.chapterId)
      const feedback = choice.feedback.trim()
      return { chapterId: item.chapterId, decision: choice.decision as ReviewDecision, ...(feedback ? { feedback } : {}) }
    })
    setSending(true)
    try {
      const response = await api.decideReviewSubmission(submission.id, { decisions })
      setResult({ id: submission.id, status: 'ready', submission: response.data })
      setChoices({})
      setTried(false)
      addSuccess(t('admin.review.sent', { count: decisions.length }))
      window.scrollTo({ top: 0 })
    } catch (error: unknown) {
      const code = errorCode(error)
      if (code === ErrorCode.InvalidReview && errorField(error) === 'feedback') {
        addError(t('admin.review.feedbackRequired'))
      } else {
        addError(t(errorKey(error)))
      }
      if (code === ErrorCode.ReviewItemDecided || code === ErrorCode.SubmissionNotFound || code === ErrorCode.InvalidReview) {
        setResult(await load(submission.id))
      }
    } finally {
      setSending(false)
    }
  }

  return (
    <div className={styles.page}>
      {notifications}

      <PageHeader
        breadcrumb={back}
        title={novel.title}
        description={(
          <>
            {t('admin.review.submissionKicker')}
            {' · '}
            {t('admin.review.byAuthor', { name: novel.authorName || t('common.unnamedMember') })}
            {' · '}
            {t('admin.review.submittedAt', { date: formatDate(submission.createdAt, locale) })}
          </>
        )}
        actions={(
          <Badge tone={submission.status === 'pending' ? 'warning' : 'muted'} icon={submission.status === 'pending' ? Hourglass : CircleCheck}>
            {submission.status === 'pending' ? t('admin.review.open') : t('admin.review.closed')}
          </Badge>
        )}
      />

      <section className={styles.novel} aria-label={t('admin.review.novelLabel')}>
        <NovelCover
          novel={novel}
          size="sm"
          className={styles.cover}
          source="review"
          sourceId={submission.id}
          alt={t('cover.alt', { title: novel.title })}
        />
        <div className={styles.novelInfo}>
          <div className={styles.badges}>
            <Badge tone={statusTone(novel.status)}>{t(statusKey(novel.status))}</Badge>
            <Badge tone={novel.listedAt ? 'accent' : 'info'}>
              {novel.listedAt ? t('admin.review.listed') : t('admin.review.firstListing')}
            </Badge>
            {novel.genres.map((genre) => (
              <Badge key={genre} tone="neutral">{t(genreKey(genre))}</Badge>
            ))}
          </div>
          {novel.synopsis && <p className={styles.synopsis}>{novel.synopsis}</p>}
          {novel.tags.length > 0 && (
            <p className={styles.tags}>{novel.tags.map((tag) => `#${tag}`).join(' ')}</p>
          )}
        </div>
      </section>

      {blockedAsOwn && submission.status === 'pending' && (
        <p className={styles.notice} role="note"><Icon icon={Info} className={styles.noticeIcon} /><span>{t('admin.review.ownNovelNote')}</span></p>
      )}
      {submission.status === 'closed' && (
        <p className={styles.noticeDone} role="status"><Icon icon={CircleCheck} className={styles.noticeIcon} /><span>{t('admin.review.closedNote')}</span></p>
      )}

      {canDecide && pendingItems.length > 1 && (
        <div className={styles.bulk}>
          <span>{t('admin.review.pendingCount', { count: pendingItems.length })}</span>
          <Button variant="secondary" size="sm" icon={CheckCheck} onClick={approveRest}>{t('admin.review.approveRest')}</Button>
        </div>
      )}

      <ol className={styles.items}>
        {submission.items.map((item, index) => {
          const choice = choiceOf(item.chapterId)
          const problem = feedbackProblem(choice)
          const feedbackId = `feedback-${item.chapterId}`
          const title = (item.chapterExists ? item.title : item.chapterTitle).trim() || t('manuscript.untitled')
          const isPending = item.decision === 'pending'
          return (
            <li key={item.chapterId} className={styles.item}>
              <header className={styles.itemHead}>
                <span className={styles.itemIndex}>{index + 1}</span>
                <div className={styles.itemHeading}>
                  {item.volumeTitle && <p className={styles.itemVolume}>{item.volumeTitle}</p>}
                  <h3 className={styles.itemTitle}>{title}</h3>
                  <p className={styles.itemMeta}>{t('manuscript.toc.words', { count: formatNumber(item.wordCount, locale) })}</p>
                </div>
                <Badge tone={decisionTone[item.decision]}>{t(decisionKey(item.decision))}</Badge>
              </header>

              {item.chapterExists ? (
                <div className={styles.text}>
                  <ChapterText content={item.content} />
                </div>
              ) : (
                <p className={styles.deleted}>{t('admin.review.chapterDeleted')}</p>
              )}

              {!isPending && (item.feedback || item.decidedAt) && (
                <div className={styles.past}>
                  {item.feedback && <p className={styles.pastFeedback}>{item.feedback}</p>}
                  {item.decidedAt && (
                    <p className={styles.pastBy}>
                      {t('manuscript.review.by', { name: item.reviewerName || t('common.unnamedMember'), date: formatDate(item.decidedAt, locale) })}
                    </p>
                  )}
                </div>
              )}

              {isPending && canDecide && (
                <fieldset className={styles.decide}>
                  <legend className={styles.legend}>{t('admin.review.decisionFor', { title })}</legend>
                  <div className={styles.choices}>
                    <label className={`${styles.choice} ${choice.decision === 'approved' ? styles.choiceApprove : ''}`}>
                      <input
                        type="radio"
                        name={`decision-${item.chapterId}`}
                        checked={choice.decision === 'approved'}
                        onChange={() => setChoice(item.chapterId, { decision: 'approved' })}
                      />
                      <Icon icon={Check} size={14} />
                      {t('admin.review.approve')}
                    </label>
                    <label className={`${styles.choice} ${choice.decision === 'rejected' ? styles.choiceReject : ''}`}>
                      <input
                        type="radio"
                        name={`decision-${item.chapterId}`}
                        checked={choice.decision === 'rejected'}
                        onChange={() => setChoice(item.chapterId, { decision: 'rejected' })}
                      />
                      <Icon icon={X} size={14} />
                      {t('admin.review.reject')}
                    </label>
                    {choice.decision && (
                      <button type="button" className={styles.clear} onClick={() => setChoice(item.chapterId, { decision: undefined })}>
                        {t('admin.review.clear')}
                      </button>
                    )}
                  </div>
                  <label className={styles.feedbackLabel} htmlFor={feedbackId}>
                    {choice.decision === 'rejected' ? t('admin.review.feedbackRejectLabel') : t('admin.review.feedbackLabel')}
                  </label>
                  <textarea
                    id={feedbackId}
                    className={`${form.input} ${styles.feedback}`}
                    value={choice.feedback}
                    onChange={(event) => setChoice(item.chapterId, { feedback: event.target.value })}
                    placeholder={t('admin.review.feedbackPlaceholder')}
                    rows={3}
                    aria-invalid={(tried || choice.feedback !== '') && problem !== null}
                    aria-describedby={`${feedbackId}-count`}
                  />
                  <div className={styles.feedbackFoot}>
                    {(tried || runeLength(choice.feedback) > feedbackMax) && problem
                      ? <span className={styles.feedbackError}>{t(problem, { max: feedbackMax })}</span>
                      : <span />}
                    <span id={`${feedbackId}-count`} className={styles.counter}>
                      {t('manuscript.editor.counter', { count: runeLength(choice.feedback.trim()), max: feedbackMax })}
                    </span>
                  </div>
                </fieldset>
              )}
            </li>
          )
        })}
      </ol>

      {canDecide && pendingItems.length > 0 && (
        <div className={styles.footer}>
          <span className={styles.footerText}>
            {t('admin.review.decidedCount', { count: decided.length, total: pendingItems.length })}
          </span>
          <Button icon={Send} onClick={() => void send()} disabled={sending || decided.length === 0}>
            {sending ? t('admin.review.sending') : t('admin.review.send', { count: decided.length })}
          </Button>
        </div>
      )}
    </div>
  )
}
