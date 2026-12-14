import { useCallback, useEffect, useRef, useState, type FormEvent } from 'react'
import {
  CalendarClock,
  CircleCheck,
  Download,
  Lock,
  LoaderCircle,
  LockOpen,
  RotateCw,
  Activity,
  X,
  type LucideIcon,
} from 'lucide-react'
import type { MaintenanceStatus, VersionInfo } from '../../api'
import { api, blobErrorKey, errorField, errorKey, filenameFromDisposition } from '../../apiClient'
import Button from '../../components/button/button'
import Card from '../../components/card/Card'
import CodeBlock from '../../components/codeBlock/CodeBlock'
import Icon from '../../components/icon/Icon'
import Modal from '../../components/modal/modal'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import PageHeader from '../../components/pageHeader/PageHeader'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import { applyMaintenanceStatus } from '../../maintenance/maintenanceStore'
import { useMaintenance, useNow } from '../../maintenance/useMaintenance'
import { formatClock, formatCountdown, formatDateTime, formatElapsed } from '../../maintenance/time'
import { saveBlob } from '../../saveBlob'
import form from '../../components/form/form.module.css'
import styles from './maintenance-page.module.css'

const maxMessage = 300
const maxLeadMs = 30 * 24 * 60 * 60 * 1000
// a lock time closer than this locks now (as on the server)
const lockNowWithinMs = 30 * 1000
const fallbackFilename = 'artemis-backup.zip'

// the deploy commands, run in the folder of docker-compose.yaml: pull the new
// image from Docker Hub, then recreate the container (the database stays in
// its volume)
const deployCommands = 'docker compose pull\ndocker compose up -d'

type PageState = MaintenanceStatus['state']

function pad(value: number): string {
  return String(value).padStart(2, '0')
}

// toLocalInput is a datetime-local value (local time, minutes)
function toLocalInput(ms: number): string {
  const d = new Date(ms)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}

// minutesFromNow is now + minutes, rounded up to the next whole minute
function minutesFromNow(minutes: number): number {
  const at = Date.now() + minutes * 60_000
  return Math.ceil(at / 60_000) * 60_000
}

function runeCount(text: string): number {
  return Array.from(text).length
}

const stateIcons: Record<PageState, LucideIcon> = {
  none: Activity,
  scheduled: CalendarClock,
  locking: LoaderCircle,
  locked: CircleCheck,
}

// platform area: lock the platform for a version update, follow the lock
// until it is complete, then unlock it (managers only). Works while the
// platform is locked: its routes are exempt from the lock.
export default function MaintenancePage() {
  const { t, locale } = useI18n()
  const { status, clockOffset, checkedAt } = useMaintenance()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()

  const [version, setVersion] = useState<VersionInfo | null>(null)
  const [versionError, setVersionError] = useState(false)

  const [time, setTime] = useState('')
  const [message, setMessage] = useState('')
  const [timeError, setTimeError] = useState<string | null>(null)
  const [messageError, setMessageError] = useState<string | null>(null)
  const [busy, setBusy] = useState(false)
  const [lockNowOpen, setLockNowOpen] = useState(false)
  const [unlockOpen, setUnlockOpen] = useState(false)
  const [downloading, setDownloading] = useState(false)
  // the schedule the form was filled from, so a poll does not overwrite edits
  const filledFromRef = useRef<string | null>(null)

  const state: PageState = status?.state ?? 'none'
  const active = state === 'locking' || state === 'locked'

  // ---- loading ----

  const refreshStatus = useCallback(async () => {
    try {
      const response = await api.getMaintenance()
      applyMaintenanceStatus(response.data)
    } catch {
      // the server may be restarting (deploy): the next poll tries again
    }
  }, [])

  const loadVersion = useCallback(async () => {
    try {
      const response = await api.getVersion()
      setVersion(response.data)
      setVersionError(false)
    } catch {
      setVersionError(true)
    }
  }, [])

  useEffect(() => {
    // loading on mount is what this effect is for
    // eslint-disable-next-line react-hooks/set-state-in-effect
    void loadVersion()
  }, [loadVersion])

  // every 3 s while locking (to see the lock complete), else every 15 s
  const interval = state === 'locking' ? 3_000 : 15_000
  useEffect(() => {
    void refreshStatus()
    const timer = window.setInterval(() => void refreshStatus(), interval)
    return () => window.clearInterval(timer)
  }, [refreshStatus, interval])

  // a scheduled lock fills the form once, so "Change time" starts from it
  useEffect(() => {
    if (state !== 'scheduled' || !status?.startsAt) {
      if (state === 'none') filledFromRef.current = null
      return
    }
    const key = `${status.startsAt}|${status.updatedAt ?? ''}`
    if (filledFromRef.current === key) return
    filledFromRef.current = key
    // syncing the form with a schedule set here or elsewhere
    setTime(toLocalInput(Date.parse(status.startsAt)))
    setMessage(status.message ?? '')
  }, [state, status?.startsAt, status?.updatedAt, status?.message])

  // this browser's clock (the form's local time) and the server's (status)
  const tick = useNow(1000)
  const now = tick + clockOffset

  // ---- actions ----

  function fieldErrors(error: unknown) {
    const field = errorField(error)
    const text = t(errorKey(error))
    if (field === 'startsAt') setTimeError(text)
    if (field === 'message') setMessageError(text)
    addError(text)
  }

  async function schedule(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (busy) return
    setTimeError(null)
    setMessageError(null)
    const at = time ? new Date(time).getTime() : NaN
    if (Number.isNaN(at)) {
      setTimeError(t('admin.maintenance.form.timeRequired'))
      return
    }
    if (at - Date.now() > maxLeadMs) {
      setTimeError(t('admin.maintenance.form.timeTooFar'))
      return
    }
    // a time that is (almost) now locks at once: confirm like "Lock now"
    if (at - Date.now() < lockNowWithinMs) {
      setLockNowOpen(true)
      return
    }
    setBusy(true)
    try {
      const response = await api.scheduleMaintenance({ startsAt: new Date(at).toISOString(), message })
      applyMaintenanceStatus(response.data)
      addSuccess(t('admin.maintenance.form.scheduled', { time: formatDateTime(at, locale) }))
    } catch (error: unknown) {
      fieldErrors(error)
    } finally {
      setBusy(false)
    }
  }

  async function lockNow() {
    if (busy) return
    setBusy(true)
    try {
      const response = await api.lockMaintenance({ message })
      applyMaintenanceStatus(response.data)
      setLockNowOpen(false)
      addSuccess(t('admin.maintenance.lockNow.done'))
    } catch (error: unknown) {
      setLockNowOpen(false)
      fieldErrors(error)
    } finally {
      setBusy(false)
    }
  }

  async function cancel(unlocking: boolean) {
    if (busy) return
    setBusy(true)
    try {
      const response = await api.cancelMaintenance()
      applyMaintenanceStatus(response.data)
      setUnlockOpen(false)
      setTime('')
      setMessage('')
      addSuccess(t(unlocking ? 'admin.maintenance.unlock.done' : 'admin.maintenance.form.cancelled'))
    } catch (error: unknown) {
      addError(t(errorKey(error)))
    } finally {
      setBusy(false)
    }
  }

  async function downloadBackup() {
    if (downloading) return
    setDownloading(true)
    try {
      const response = await api.downloadBackup({ responseType: 'blob' })
      const filename = filenameFromDisposition(response.headers['content-disposition']) ?? fallbackFilename
      saveBlob(response.data, filename)
      addSuccess(t('admin.maintenance.runbook.downloaded', { filename }))
    } catch (error: unknown) {
      addError(t(await blobErrorKey(error)))
    } finally {
      setDownloading(false)
    }
  }

  // ---- status ----

  const startsAtMs = status?.startsAt ? Date.parse(status.startsAt) : NaN
  const lockedAtMs = status?.lockedAt ? Date.parse(status.lockedAt) : NaN
  const statusMessage = status?.message?.trim()

  let headline: string
  let body: string
  switch (state) {
    case 'scheduled':
      headline = t('admin.maintenance.status.scheduled', { time: formatDateTime(startsAtMs, locale) })
      body = t('admin.maintenance.status.scheduledBody')
      break
    case 'locking':
      headline = t('admin.maintenance.status.locking')
      body = t('admin.maintenance.status.lockingBody', { count: status?.inFlight ?? 0 })
      break
    case 'locked':
      headline = t('admin.maintenance.status.locked')
      body = t('admin.maintenance.status.lockedBody')
      break
    default:
      headline = t('admin.maintenance.status.none')
      body = t('admin.maintenance.status.noneBody')
  }

  const messageLength = runeCount(message)

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />

      <PageHeader title={t('admin.maintenance.title')} description={t('admin.maintenance.subtitle')} />

      <section className={`${styles.status} ${styles[state]}`} aria-labelledby="maintenance-status-title" data-state={state}>
        <h2 id="maintenance-status-title" className={styles.visuallyHidden}>{t('admin.maintenance.status.title')}</h2>
        <div className={styles.statusIcon} aria-hidden="true">
          <Icon icon={stateIcons[state]} size={28} className={state === 'locking' ? styles.spin : undefined} />
        </div>
        <div className={styles.statusMain}>
          <p className={styles.headline} aria-live="polite" data-maintenance-headline>{headline}</p>
          <p className={styles.statusBody}>{body}</p>
          {state === 'scheduled' && !Number.isNaN(startsAtMs) && (
            <p className={styles.countdown}>
              {t('admin.maintenance.status.countdown', { time: formatCountdown(startsAtMs - now, t) })}
            </p>
          )}
          {active && !Number.isNaN(lockedAtMs) && (
            <p className={styles.meta}>
              {t('admin.maintenance.status.lockedSince', {
                time: formatDateTime(lockedAtMs, locale),
                elapsed: formatElapsed(now - lockedAtMs, t),
              })}
            </p>
          )}
          {state !== 'none' && statusMessage && (
            <p className={styles.meta}>{t('admin.maintenance.status.message', { message: statusMessage })}</p>
          )}
          {state !== 'none' && status?.scheduledBy && (
            <p className={styles.meta}>{t('admin.maintenance.status.scheduledBy', { name: status.scheduledBy })}</p>
          )}
          {checkedAt !== null && (
            <p className={styles.checked}>{t('admin.maintenance.status.checked', { time: formatClock(checkedAt, locale) })}</p>
          )}
        </div>
        {active && (
          <div className={styles.statusAction}>
            <Button icon={LockOpen} onClick={() => setUnlockOpen(true)} disabled={busy}>
              {t('admin.maintenance.unlock.button')}
            </Button>
          </div>
        )}
      </section>

      <div className={styles.columns}>
        {!active && (
          <Card
            title={t(state === 'scheduled' ? 'admin.maintenance.form.editTitle' : 'admin.maintenance.form.title')}
            description={t('admin.maintenance.form.description')}
            titleId="maintenance-form-title"
          >
            <form className={styles.form} onSubmit={(event) => void schedule(event)} noValidate>
              <div className={form.field}>
                <label className={form.label} htmlFor="maintenance-time">{t('admin.maintenance.form.time')}</label>
                <input
                  id="maintenance-time"
                  type="datetime-local"
                  className={form.input}
                  value={time}
                  min={toLocalInput(tick)}
                  onChange={(event) => {
                    setTime(event.target.value)
                    setTimeError(null)
                  }}
                  aria-invalid={timeError ? 'true' : undefined}
                  aria-describedby="maintenance-time-hint"
                />
                <p id="maintenance-time-hint" className={timeError ? form.fieldError : form.hint}>
                  {timeError ?? t('admin.maintenance.form.timeHint', { zone: Intl.DateTimeFormat().resolvedOptions().timeZone })}
                </p>
              </div>

              <div className={styles.quickPicks} role="group" aria-label={t('admin.maintenance.form.quickPicks')}>
                {([5, 15, 60] as const).map((minutes) => (
                  <Button
                    key={minutes}
                    variant="secondary"
                    size="sm"
                    onClick={() => {
                      setTime(toLocalInput(minutesFromNow(minutes)))
                      setTimeError(null)
                    }}
                  >
                    {t(minutes === 5 ? 'admin.maintenance.form.in5' : minutes === 15 ? 'admin.maintenance.form.in15' : 'admin.maintenance.form.in60')}
                  </Button>
                ))}
              </div>

              <div className={form.field}>
                <label className={form.label} htmlFor="maintenance-message">{t('admin.maintenance.form.message')}</label>
                <textarea
                  id="maintenance-message"
                  className={`${form.input} ${styles.textarea}`}
                  value={message}
                  rows={3}
                  placeholder={t('admin.maintenance.form.messagePlaceholder')}
                  onChange={(event) => {
                    setMessage(event.target.value)
                    setMessageError(null)
                  }}
                  aria-invalid={messageError || messageLength > maxMessage ? 'true' : undefined}
                  aria-describedby="maintenance-message-count"
                />
                <p id="maintenance-message-count" className={messageLength > maxMessage ? form.fieldError : `${form.hint} ${styles.count}`}>
                  {messageError ?? t('admin.maintenance.form.messageCount', { count: messageLength, max: maxMessage })}
                </p>
              </div>

              <div className={styles.formActions}>
                {state === 'scheduled' && (
                  <Button variant="ghost" icon={X} onClick={() => void cancel(false)} disabled={busy}>
                    {t('admin.maintenance.form.cancelSchedule')}
                  </Button>
                )}
                <Button variant="secondary" icon={Lock} onClick={() => setLockNowOpen(true)} disabled={busy || messageLength > maxMessage}>
                  {t('admin.maintenance.form.lockNow')}
                </Button>
                <Button type="submit" icon={CalendarClock} disabled={busy || messageLength > maxMessage}>
                  {t(state === 'scheduled' ? 'admin.maintenance.form.reschedule' : 'admin.maintenance.form.schedule')}
                </Button>
              </div>
            </form>
          </Card>
        )}

        <Card
          title={t('admin.maintenance.version.title')}
          description={t('admin.maintenance.version.description')}
          actions={<Button variant="ghost" size="sm" icon={RotateCw} ariaLabel={t('admin.maintenance.runbook.reload')} title={t('admin.maintenance.runbook.reload')} onClick={() => void loadVersion()} />}
        >
          {versionError && !version && <p className={styles.error}>{t('admin.maintenance.version.loadFailed')}</p>}
          {version && (
            <dl className={styles.facts} data-maintenance-version>
              <div>
                <dt>{t('admin.maintenance.version.version')}</dt>
                <dd className={styles.mono}>{version.version}</dd>
              </div>
              <div>
                <dt>{t('admin.maintenance.version.commit')}</dt>
                <dd className={styles.mono}>{version.commit}</dd>
              </div>
              <div>
                <dt>{t('admin.maintenance.version.buildTime')}</dt>
                <dd>{Number.isNaN(Date.parse(version.buildTime)) ? version.buildTime : formatDateTime(version.buildTime, locale)}</dd>
              </div>
              <div>
                <dt>{t('admin.maintenance.version.startedAt')}</dt>
                <dd>{formatDateTime(version.startedAt, locale)}</dd>
              </div>
            </dl>
          )}
        </Card>
      </div>

      <Card title={t('admin.maintenance.runbook.title')} description={t('admin.maintenance.runbook.description')}>
        <ol className={styles.steps}>
          <li>{t('admin.maintenance.runbook.step1')}</li>
          <li>{t('admin.maintenance.runbook.step2')}</li>
          <li>
            <span>{t('admin.maintenance.runbook.step3')}</span>
            <div className={styles.stepAction}>
              <Button variant="secondary" size="sm" icon={Download} onClick={() => void downloadBackup()} disabled={downloading}>
                {t(downloading ? 'admin.maintenance.runbook.downloading' : 'admin.maintenance.runbook.download')}
              </Button>
            </div>
          </li>
          <li>
            <span>{t('admin.maintenance.runbook.step4')}</span>
            <div className={styles.stepAction}>
              <CodeBlock
                code={deployCommands}
                caption={t('admin.maintenance.runbook.commandsCaption')}
                copyLabel={t('admin.maintenance.runbook.copyCommands')}
              />
            </div>
          </li>
          <li>
            <span>{t('admin.maintenance.runbook.step5')}</span>
            <div className={styles.stepAction}>
              <Button variant="secondary" size="sm" icon={RotateCw} onClick={() => window.location.reload()}>
                {t('admin.maintenance.runbook.reload')}
              </Button>
            </div>
          </li>
          <li>{t('admin.maintenance.runbook.step6')}</li>
        </ol>
      </Card>

      <Modal
        isOpen={lockNowOpen}
        onClose={() => setLockNowOpen(false)}
        title={t('admin.maintenance.lockNow.title')}
        onSubmit={() => void lockNow()}
        submitLabel={t('admin.maintenance.lockNow.submit')}
        submitVariant="danger"
        submitDisabled={busy}
        size="sm"
      >
        <p className={styles.modalText}>{t('admin.maintenance.lockNow.body')}</p>
      </Modal>

      <Modal
        isOpen={unlockOpen}
        onClose={() => setUnlockOpen(false)}
        title={t('admin.maintenance.unlock.title')}
        onSubmit={() => void cancel(true)}
        submitLabel={t('admin.maintenance.unlock.submit')}
        submitDisabled={busy}
        size="sm"
      >
        <p className={styles.modalText}>{t('admin.maintenance.unlock.body')}</p>
        {version && (
          <p className={styles.modalMeta}>
            {t('admin.maintenance.version.version')}: <span className={styles.mono}>{version.version}</span>
          </p>
        )}
      </Modal>
    </div>
  )
}
