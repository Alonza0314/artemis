import { memo } from 'react'
import Markdown, { type Components, type UrlTransform } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import styles from './markdown-preview.module.css'

// Safety: raw HTML in the Markdown is never rendered (no rehype-raw, and
// skipHtml drops HTML nodes outright), and every URL goes through safeUrl, which
// keeps only absolute http(s) links and mailto: (and only http(s) images).
// Anything else (javascript:, data:, relative paths, #fragments) loses its
// URL and is rendered as plain text.

const linkProtocols = new Set(['http:', 'https:', 'mailto:'])
const imageProtocols = new Set(['http:', 'https:'])

function allowed(url: string, protocols: Set<string>): boolean {
  try {
    // no base URL: relative URLs throw and are dropped
    return protocols.has(new URL(url.trim()).protocol)
  } catch {
    return false
  }
}

const safeUrl: UrlTransform = (url, key) => {
  if (key === 'src') return allowed(url, imageProtocols) ? url.trim() : null
  if (key === 'href') return allowed(url, linkProtocols) ? url.trim() : null
  return null
}

const components: Components = {
  a({ href, children }) {
    if (!href) return <span className={styles.deadLink}>{children}</span>
    return (
      <a href={href} target="_blank" rel="noopener noreferrer">
        {children}
      </a>
    )
  },
  img({ src, alt, title }) {
    if (typeof src !== 'string' || !src) return alt ? <span className={styles.deadLink}>{alt}</span> : null
    return <img src={src} alt={alt ?? ''} title={title} loading="lazy" referrerPolicy="no-referrer" />
  },
}

interface MarkdownPreviewProps {
  content: string
  emptyText: string
}

// MarkdownPreview renders a note's Markdown (GitHub flavored: tables, task
// lists, strikethrough, autolinks) in the calm reading style of the app
function MarkdownPreview({ content, emptyText }: MarkdownPreviewProps) {
  if (content.trim() === '') return <p className={styles.empty}>{emptyText}</p>
  return (
    <div className={styles.markdown}>
      <Markdown remarkPlugins={[remarkGfm]} urlTransform={safeUrl} components={components} skipHtml>
        {content}
      </Markdown>
    </div>
  )
}

export default memo(MarkdownPreview)
