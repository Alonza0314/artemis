import { useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import NotificationContainer from '../../components/notifications/NotificationContainer'
import PageHeader from '../../components/pageHeader/PageHeader'
import { useNotifications } from '../../hooks/useNotifications'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import ConnectSection from './ConnectSection'
import ExamplesSection from './ExamplesSection'
import TokenSection from './TokenSection'
import ToolsReference from './ToolsReference'
import styles from './mcp-page.module.css'

const canDo: TranslationKey[] = [
  'mcp.intro.can.read',
  'mcp.intro.can.manuscript',
  'mcp.intro.can.outline',
  'mcp.intro.can.characters',
  'mcp.intro.can.info',
  'mcp.intro.can.notes',
]

const cannotDo: TranslationKey[] = [
  'mcp.intro.cannot.account',
  'mcp.intro.cannot.profile',
  'mcp.intro.cannot.admin',
  'mcp.intro.cannot.tokens',
  'mcp.intro.cannot.deleteNovel',
]

const safety: TranslationKey[] = [
  'mcp.safety.history',
  'mcp.safety.marks',
  'mcp.safety.revoke',
  'mcp.safety.author',
  'mcp.safety.scope',
]

function Step({ number, id, title, lead, children }: { number: number, id: string, title: string, lead: string, children: ReactNode }) {
  return (
    <section className={styles.step} aria-labelledby={id}>
      <div className={styles.stepHead}>
        <span className={styles.stepNumber} aria-hidden="true">{number}</span>
        <div className={styles.stepHeadText}>
          <h3 id={id} className={styles.stepTitle}>{title}</h3>
          <p className={styles.stepLead}>{lead}</p>
        </div>
      </div>
      <div className={styles.stepBody}>{children}</div>
    </section>
  )
}

// McpPage (/author/mcp): what connecting an AI agent through MCP means, the
// AI tokens, how to connect common clients, what to ask, the tools and the
// safety net (history, undo, AI marks).
export default function McpPage() {
  const { t } = useI18n()
  const { errors, successes, addError, addSuccess, removeNotification } = useNotifications()
  // the secret of a token created while the page is open, for the snippets
  const [secret, setSecret] = useState<string | null>(null)
  const insecure = !window.isSecureContext

  return (
    <div className={styles.page}>
      <NotificationContainer errors={errors} successes={successes} onClose={removeNotification} />
      <PageHeader kicker={t('sidebar.groups.author')} title={t('mcp.title')} subtitle={t('mcp.subtitle')} />

      <section className={styles.intro} aria-labelledby="mcp-intro-title">
        <div className={styles.introText}>
          <h3 id="mcp-intro-title" className={styles.introTitle}>{t('mcp.intro.title')}</h3>
          <p>{t('mcp.intro.what')}</p>
          <p>{t('mcp.intro.assistant')}</p>
          <p className={styles.introControl}>{t('mcp.intro.control')}</p>
        </div>
        <div className={styles.canGrid}>
          <div className={styles.canCard}>
            <h4 className={styles.canTitle}>{t('mcp.intro.canTitle')}</h4>
            <ul className={`${styles.canList} ${styles.canYes}`}>
              {canDo.map((key) => <li key={key}>{t(key)}</li>)}
            </ul>
          </div>
          <div className={`${styles.canCard} ${styles.cannotCard}`}>
            <h4 className={styles.canTitle}>{t('mcp.intro.cannotTitle')}</h4>
            <ul className={`${styles.canList} ${styles.canNo}`}>
              {cannotDo.map((key) => <li key={key}>{t(key)}</li>)}
            </ul>
          </div>
        </div>
      </section>

      {insecure && (
        <div className={styles.warning} role="note">
          <strong>{t('mcp.insecure.title')}</strong>
          <span>{t('mcp.insecure.body')}</span>
        </div>
      )}

      <Step number={1} id="mcp-step-token" title={t('mcp.steps.token.title')} lead={t('mcp.steps.token.lead')}>
        <TokenSection onSecret={setSecret} addError={addError} addSuccess={addSuccess} />
      </Step>

      <Step number={2} id="mcp-step-connect" title={t('mcp.steps.connect.title')} lead={t('mcp.steps.connect.lead')}>
        <ConnectSection secret={secret} />
      </Step>

      <Step number={3} id="mcp-step-ask" title={t('mcp.steps.ask.title')} lead={t('mcp.steps.ask.lead')}>
        <ExamplesSection />
      </Step>

      <section className={styles.card} aria-labelledby="mcp-tools-title">
        <h3 id="mcp-tools-title" className={styles.cardTitle}>{t('mcp.tools.title')}</h3>
        <p className={styles.cardLead}>{t('mcp.tools.lead')}</p>
        <ToolsReference />
      </section>

      <section className={`${styles.card} ${styles.safetyCard}`} aria-labelledby="mcp-safety-title">
        <h3 id="mcp-safety-title" className={styles.cardTitle}>{t('mcp.safety.title')}</h3>
        <ul className={styles.safetyList}>
          {safety.map((key) => <li key={key}>{t(key)}</li>)}
        </ul>
        <p className={styles.cardLead}>
          {t('mcp.safety.worksLead')} <Link to="/works">{t('mcp.safety.worksLink')}</Link>
        </p>
      </section>
    </div>
  )
}
