import { useMemo, useState } from 'react'
import { CircleCheck, Globe, History, Send } from 'lucide-react'
import type { ManuscriptVolume, Submission } from '../../api'
import Button from '../../components/button/button'
import Icon from '../../components/icon/Icon'
import Modal from '../../components/modal/modal'
import { formatDate, formatNumber } from '../../i18n/format'
import { useI18n } from '../../i18n/useI18n'
import {
  decisionKey,
  firstBatchSize,
  isSubmittable,
  maxSubmission,
  publishPlan,
  statusCounts,
  submitPlan,
} from '../../novel/publishing'
import ChapterPickList from './ChapterPickList'
import styles from './publishing.module.css'

interface PublishingPanelProps {
  volumes: ManuscriptVolume[]
  // the novel is listed in Explore (its first chapters are published)
  listed: boolean
  submissions: Submission[]
  busy: boolean
  // each answers whether it worked (the dialog then closes)
  onSubmit: (chapterIds: string[]) => Promise<boolean>
  onPublish: (chapterIds: string[]) => Promise<boolean>
  onWithdraw: (submission: Submission) => void
}

type Dialog = 'submit' | 'publish' | 'history' | null

function toggled(set: ReadonlySet<string>, id: string): Set<string> {
  const next = new Set(set)
  if (next.has(id)) next.delete(id)
  else next.add(id)
  return next
}

// PublishingPanel sits on top of the table of contents: where the novel
// stands (listed or not, chapters in review / rejected / approved) and the
// 送審 / 發布 / 送審紀錄 buttons with their dialogs. Before the novel is
// listed the first 10 chapters are sent and published together; after,
// the author picks chapters.
export default function PublishingPanel({ volumes, listed, submissions, busy, onSubmit, onPublish, onWithdraw }: PublishingPanelProps) {
  const { t, locale } = useI18n()
  const [dialog, setDialog] = useState<Dialog>(null)
  const [picked, setPicked] = useState<ReadonlySet<string>>(() => new Set())

  const counts = useMemo(() => statusCounts(volumes), [volumes])
  const submit = useMemo(() => submitPlan(volumes, listed), [volumes, listed])
  const publish = useMemo(() => publishPlan(volumes, listed), [volumes, listed])
  const openSubmissions = submissions.filter((s) => s.status === 'pending').length

  const close = () => {
    if (!busy) setDialog(null)
  }

  const openSubmit = () => {
    setPicked(new Set())
    setDialog('submit')
  }

  const openPublish = () => {
    // every approved chapter is picked to start with
    setPicked(new Set(publish.kind === 'free' ? publish.candidates.map((p) => p.chapter.id) : []))
    setDialog('publish')
  }

  const run = async (action: Promise<boolean>) => {
    if (await action) setDialog(null)
  }

  // ---- 送審 ----

  let submitBody
  let submitIds: string[] = []
  if (submit.kind === 'first') {
    submitIds = submit.problem ? [] : submit.send.map((p) => p.chapter.id)
    submitBody = (
      <>
        <p className={styles.text}>{t('manuscript.submit.firstIntro', { count: firstBatchSize })}</p>
        {submit.problem && <p className={styles.problem} role="alert">{t(submit.problem.key, submit.problem.params)}</p>}
        {submit.first.length > 0 && (
          <ChapterPickList
            label={t('manuscript.submit.firstList', { count: firstBatchSize })}
            places={submit.first}
            disabledReason={(p) => (p.chapter.wordCount === 0 ? t('manuscript.submit.noText') : null)}
            note={(p) => (submit.send.includes(p) ? null : <span className={styles.note}>{t('manuscript.submit.notSent')}</span>)}
          />
        )}
      </>
    )
  } else {
    submitIds = submit.candidates.filter((p) => picked.has(p.chapter.id)).map((p) => p.chapter.id)
    const pickable = submit.candidates.filter((p) => isSubmittable(p.chapter))
    const allPicked = pickable.length > 0 && pickable.every((p) => picked.has(p.chapter.id))
    submitBody = (
      <>
        <p className={styles.text}>{t('manuscript.submit.freeIntro', { max: maxSubmission })}</p>
        {submit.candidates.length === 0 ? (
          <p className={styles.problem}>{t('manuscript.submit.nothing')}</p>
        ) : (
          <>
            <div className={styles.pickHead}>
              <span className={styles.pickCount}>{t('manuscript.submit.picked', { count: submitIds.length })}</span>
              <button
                type="button"
                className={styles.linkButton}
                onClick={() => setPicked(allPicked ? new Set() : new Set(pickable.slice(0, maxSubmission).map((p) => p.chapter.id)))}
                disabled={pickable.length === 0}
              >
                {allPicked ? t('manuscript.submit.pickNone') : t('manuscript.submit.pickAll')}
              </button>
            </div>
            <ChapterPickList
              label={t('manuscript.submit.freeList')}
              places={submit.candidates}
              selected={picked}
              onToggle={(id) => setPicked((prev) => toggled(prev, id))}
              disabledReason={(p) => {
                if (p.chapter.wordCount === 0) return t('manuscript.submit.noText')
                if (!picked.has(p.chapter.id) && submitIds.length >= maxSubmission) return t('manuscript.submit.tooMany', { max: maxSubmission })
                return null
              }}
            />
          </>
        )}
      </>
    )
  }

  // ---- 發布 ----

  let publishBody
  let publishIds: string[] = []
  if (publish.kind === 'first') {
    publishIds = publish.problem ? [] : publish.send.map((p) => p.chapter.id)
    publishBody = (
      <>
        <p className={styles.text}>{t('manuscript.publish.firstIntro', { count: firstBatchSize })}</p>
        {publish.problem && <p className={styles.problem} role="alert">{t(publish.problem.key, publish.problem.params)}</p>}
        {publish.first.length > 0 && (
          <ChapterPickList label={t('manuscript.publish.list')} places={publish.first} />
        )}
      </>
    )
  } else {
    publishIds = publish.candidates.filter((p) => picked.has(p.chapter.id)).map((p) => p.chapter.id)
    publishBody = (
      <>
        <p className={styles.text}>{t('manuscript.publish.freeIntro')}</p>
        {publish.candidates.length === 0 ? (
          <p className={styles.problem}>{t('manuscript.publish.nothing')}</p>
        ) : (
          <ChapterPickList
            label={t('manuscript.publish.list')}
            places={publish.candidates}
            selected={picked}
            onToggle={(id) => setPicked((prev) => toggled(prev, id))}
          />
        )}
      </>
    )
  }

  const canPublish = counts.approved > 0

  return (
    <section className={styles.panel} aria-label={t('manuscript.publishing.label')}>
      <p className={styles.state}>
        {listed ? (
          <span className={styles.listed}><Icon icon={CircleCheck} size={12} />{t('manuscript.publishing.listed')}</span>
        ) : (
          <span className={styles.unlisted}>{t('manuscript.publishing.unlisted', { count: firstBatchSize })}</span>
        )}
      </p>
      {(counts.pending > 0 || counts.rejected > 0 || counts.approved > 0 || counts.published > 0) && (
        <ul className={styles.counts}>
          {counts.pending > 0 && <li className={styles.count_pending}>{t('manuscript.publishing.pending', { count: counts.pending })}</li>}
          {counts.rejected > 0 && <li className={styles.count_rejected}>{t('manuscript.publishing.rejected', { count: counts.rejected })}</li>}
          {counts.approved > 0 && <li className={styles.count_approved}>{t('manuscript.publishing.approved', { count: counts.approved })}</li>}
          {counts.published > 0 && <li className={styles.count_published}>{t('manuscript.publishing.published', { count: counts.published })}</li>}
        </ul>
      )}
      <div className={styles.buttons}>
        <Button size="sm" icon={Send} onClick={openSubmit} disabled={busy}>
          {t('manuscript.publishing.submit')}
        </Button>
        <Button size="sm" variant="secondary" icon={Globe} onClick={openPublish} disabled={busy || !canPublish}>
          {t('manuscript.publishing.publish')}
        </Button>
        <Button size="sm" variant="ghost" icon={History} onClick={() => setDialog('history')} disabled={busy}>
          {openSubmissions > 0
            ? t('manuscript.publishing.historyOpen', { count: openSubmissions })
            : t('manuscript.publishing.history')}
        </Button>
      </div>

      <Modal
        isOpen={dialog === 'submit'}
        onClose={close}
        title={t('manuscript.submit.title')}
        onSubmit={() => void run(onSubmit(submitIds))}
        submitLabel={busy ? t('manuscript.submit.sending') : t('manuscript.submit.confirm', { count: submitIds.length })}
        submitDisabled={busy || submitIds.length === 0}
      >
        <div className={styles.dialog}>{submitBody}</div>
      </Modal>

      <Modal
        isOpen={dialog === 'publish'}
        onClose={close}
        title={t('manuscript.publish.title')}
        onSubmit={() => void run(onPublish(publishIds))}
        submitLabel={busy ? t('manuscript.publish.publishing') : t('manuscript.publish.confirm', { count: publishIds.length })}
        submitDisabled={busy || publishIds.length === 0}
      >
        <div className={styles.dialog}>{publishBody}</div>
      </Modal>

      <Modal
        isOpen={dialog === 'history'}
        onClose={close}
        title={t('manuscript.submissions.title')}
        cancelLabel={t('manuscript.submissions.close')}
      >
        <div className={styles.dialog}>
          {submissions.length === 0 ? (
            <p className={styles.text}>{t('manuscript.submissions.empty')}</p>
          ) : (
            <ol className={styles.submissions}>
              {submissions.map((submission) => (
                <li key={submission.id} className={styles.submission}>
                  <div className={styles.submissionHead}>
                    <span className={styles.submissionDate}>
                      {t('manuscript.submissions.sentAt', { date: formatDate(submission.createdAt, locale) })}
                    </span>
                    <span className={`${styles.pill} ${submission.status === 'pending' ? styles.pill_pending : ''}`}>
                      {submission.status === 'pending' ? t('manuscript.submissions.open') : t('manuscript.submissions.closed')}
                    </span>
                    {submission.status === 'pending' && (
                      <Button
                        variant="secondary"
                        size="sm"
                        onClick={() => {
                          setDialog(null)
                          onWithdraw(submission)
                        }}
                        disabled={busy}
                      >
                        {t('manuscript.review.withdraw')}
                      </Button>
                    )}
                  </div>
                  <ul className={styles.items}>
                    {submission.items.map((item) => (
                      <li key={item.chapterId} className={styles.item}>
                        <div className={styles.itemHead}>
                          <span className={styles.itemTitle}>{item.chapterTitle || t('manuscript.untitled')}</span>
                          <span className={styles.itemWords}>{t('manuscript.toc.words', { count: formatNumber(item.wordCount, locale) })}</span>
                          <span className={`${styles.pill} ${styles[`decision_${item.decision}`] ?? ''}`}>{t(decisionKey(item.decision))}</span>
                        </div>
                        {item.feedback && <p className={styles.itemFeedback}>{item.feedback}</p>}
                        {item.decidedAt && (
                          <p className={styles.itemBy}>
                            {t('manuscript.review.by', { name: item.reviewerName || t('common.unnamedMember'), date: formatDate(item.decidedAt, locale) })}
                          </p>
                        )}
                      </li>
                    ))}
                  </ul>
                </li>
              ))}
            </ol>
          )}
        </div>
      </Modal>
    </section>
  )
}
