import { useI18n } from '../../i18n/useI18n'
import { toolGroups } from './tools'
import styles from './mcp-page.module.css'

// ToolsReference: every tool the AI gets, with one line on what it does
export default function ToolsReference() {
  const { t } = useI18n()
  return (
    <div className={styles.toolGroups}>
      {toolGroups.map((group) => (
        <div key={group.title} className={styles.toolGroup}>
          <h4 className={styles.toolGroupTitle}>{t(group.title)}</h4>
          <dl className={styles.toolList}>
            {group.tools.map((tool) => (
              <div key={tool.name} className={styles.tool}>
                <dt><code className={styles.toolName}>{tool.name}</code></dt>
                <dd>{t(tool.description)}</dd>
              </div>
            ))}
          </dl>
        </div>
      ))}
    </div>
  )
}
