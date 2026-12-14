import { useId, useRef, useState, type KeyboardEvent } from 'react'
import { CircleCheck, Info } from 'lucide-react'
import Icon from '../../components/icon/Icon'
import CodeBlock from '../../components/codeBlock/CodeBlock'
import CopyButton from '../../components/codeBlock/CopyButton'
import { useI18n } from '../../i18n/useI18n'
import type { TranslationKey } from '../../i18n/types'
import {
  authHeader,
  claudeCodeCommand,
  claudeDesktopConfig,
  clients,
  cursorConfig,
  mcpUrl,
  type ClientId,
} from './snippets'
import styles from './mcp-page.module.css'

const tabLabel: Record<ClientId, TranslationKey> = {
  claudeCode: 'mcp.connect.clients.claudeCode',
  claudeDesktop: 'mcp.connect.clients.claudeDesktop',
  cursor: 'mcp.connect.clients.cursor',
  other: 'mcp.connect.clients.other',
}

interface ConnectSectionProps {
  // the secret of a token created on this page, if any
  secret: string | null
}

// ConnectSection: the endpoint and, per client, what to paste where
export default function ConnectSection({ secret }: ConnectSectionProps) {
  const { t } = useI18n()
  const uid = useId()
  const [client, setClient] = useState<ClientId>('claudeCode')
  const tabRefs = useRef<Partial<Record<ClientId, HTMLButtonElement | null>>>({})
  const token = secret ?? t('mcp.connect.placeholder')

  // arrow keys move between the tabs (WAI-ARIA tabs pattern)
  function onTabKey(event: KeyboardEvent<HTMLButtonElement>) {
    const index = clients.indexOf(client)
    let next = -1
    if (event.key === 'ArrowRight') next = (index + 1) % clients.length
    else if (event.key === 'ArrowLeft') next = (index - 1 + clients.length) % clients.length
    else if (event.key === 'Home') next = 0
    else if (event.key === 'End') next = clients.length - 1
    if (next < 0) return
    event.preventDefault()
    const id = clients[next]
    setClient(id)
    tabRefs.current[id]?.focus()
  }

  let panel
  switch (client) {
    case 'claudeCode':
      panel = (
        <>
          <p className={styles.panelText}>{t('mcp.connect.claudeCode.intro')}</p>
          <CodeBlock code={claudeCodeCommand(mcpUrl, token)} caption={t('mcp.connect.claudeCode.caption')} copyLabel={t('mcp.connect.copyCommand')} />
          <p className={styles.panelHint}>{t('mcp.connect.claudeCode.after')}</p>
        </>
      )
      break
    case 'claudeDesktop':
      panel = (
        <>
          <p className={styles.panelText}>{t('mcp.connect.claudeDesktop.intro')}</p>
          <CodeBlock code={claudeDesktopConfig(mcpUrl, token)} caption="claude_desktop_config.json" copyLabel={t('mcp.connect.copyConfig')} />
          <p className={styles.panelHint}>{t('mcp.connect.claudeDesktop.after')}</p>
        </>
      )
      break
    case 'cursor':
      panel = (
        <>
          <p className={styles.panelText}>{t('mcp.connect.cursor.intro')}</p>
          <CodeBlock code={cursorConfig(mcpUrl, token)} caption=".cursor/mcp.json" copyLabel={t('mcp.connect.copyConfig')} />
          <p className={styles.panelHint}>{t('mcp.connect.cursor.after')}</p>
        </>
      )
      break
    case 'other':
      panel = (
        <>
          <p className={styles.panelText}>{t('mcp.connect.other.intro')}</p>
          <dl className={styles.settings}>
            <div>
              <dt>{t('mcp.connect.other.transport')}</dt>
              <dd><code className={styles.inlineCode}>Streamable HTTP</code></dd>
            </div>
            <div>
              <dt>{t('mcp.connect.other.url')}</dt>
              <dd>
                <code className={styles.inlineCode}>{mcpUrl}</code>
                <CopyButton text={mcpUrl} ariaLabel={t('mcp.connect.copyUrl')} subtle />
              </dd>
            </div>
            <div>
              <dt>{t('mcp.connect.other.header')}</dt>
              <dd>
                <code className={styles.inlineCode}>{authHeader(token)}</code>
                <CopyButton text={authHeader(token)} ariaLabel={t('mcp.connect.copyHeader')} subtle />
              </dd>
            </div>
          </dl>
        </>
      )
      break
  }

  return (
    <div className={styles.connect}>
      <div className={styles.endpoint}>
        <span className={styles.endpointLabel}>{t('mcp.connect.endpoint')}</span>
        <code className={styles.endpointUrl}>{mcpUrl}</code>
        <CopyButton text={mcpUrl} ariaLabel={t('mcp.connect.copyUrl')} />
      </div>

      <p className={secret ? styles.secretReady : styles.secretMissing}>
        <Icon icon={secret ? CircleCheck : Info} size={14} className={styles.secretStateIcon} />
        <span>{secret ? t('mcp.connect.secretFilled') : t('mcp.connect.secretMissing')}</span>
      </p>

      <div className={styles.tabs} role="tablist" aria-label={t('mcp.connect.clientsLabel')}>
        {clients.map((id) => (
          <button
            key={id}
            ref={(el) => {
              tabRefs.current[id] = el
            }}
            type="button"
            role="tab"
            id={`${uid}-tab-${id}`}
            aria-selected={client === id}
            aria-controls={`${uid}-panel`}
            tabIndex={client === id ? 0 : -1}
            className={`${styles.tab} ${client === id ? styles.tabActive : ''}`}
            onClick={() => setClient(id)}
            onKeyDown={onTabKey}
          >
            {t(tabLabel[id])}
          </button>
        ))}
      </div>
      <div id={`${uid}-panel`} role="tabpanel" aria-labelledby={`${uid}-tab-${client}`} className={styles.panel}>
        {panel}
      </div>
    </div>
  )
}
