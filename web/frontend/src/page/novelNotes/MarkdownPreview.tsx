import { memo, useMemo, type MouseEvent } from 'react'
import Markdown, { type Components, type UrlTransform } from 'react-markdown'
import remarkGfm from 'remark-gfm'
import styles from './markdown-preview.module.css'
import remarkToc, { headingIdPrefix, slug, tocClassName, tocEmptyClassName } from './toc'

// Safety: raw HTML in the Markdown is never rendered (no rehype-raw, and
// skipHtml drops HTML nodes outright), and every URL goes through safeUrl, which
// keeps only absolute http(s) links, mailto: and #fragments (links to the
// note's own headings, see toc.ts), and only http(s) images. Anything else
// (javascript:, data:, relative paths) loses its URL and is rendered as
// plain text.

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
  if (key === 'href') {
    const trimmed = url.trim()
    if (trimmed.startsWith('#') && trimmed.length > 1) return trimmed
    return allowed(trimmed, linkProtocols) ? trimmed : null
  }
  return null
}

// scrollToHeading follows a #fragment link inside the preview it is in.
// The fragment is the heading's slug (as the table of contents writes it),
// or heading text typed by hand.
function scrollToHeading(event: MouseEvent<HTMLAnchorElement>, href: string) {
  event.preventDefault()
  const root = event.currentTarget.closest(`.${styles.markdown}`)
  if (!root) return
  let fragment = href.slice(1)
  try {
    fragment = decodeURIComponent(fragment)
  } catch {
    // keep it as written
  }
  for (const id of [fragment, slug(fragment)]) {
    const target = root.querySelector(`[id="${CSS.escape(headingIdPrefix + id)}"]`)
    if (target) {
      target.scrollIntoView({ behavior: 'smooth', block: 'start' })
      return
    }
  }
}

function makeComponents(tocLabel: string, tocEmptyText: string): Components {
  return {
    a({ href, children }) {
      if (!href) return <span className={styles.deadLink}>{children}</span>
      if (href.startsWith('#')) {
        return (
          <a href={href} onClick={(event) => scrollToHeading(event, href)}>
            {children}
          </a>
        )
      }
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
    ul({ className, children }) {
      if (className !== tocClassName) return <ul className={className}>{children}</ul>
      return (
        <nav className={styles.toc} aria-label={tocLabel}>
          <p className={styles.tocTitle}>{tocLabel}</p>
          <ul>{children}</ul>
        </nav>
      )
    },
    p({ className, children }) {
      if (className !== tocEmptyClassName) return <p className={className}>{children}</p>
      return (
        <nav className={styles.toc} aria-label={tocLabel}>
          <p className={styles.tocTitle}>{tocLabel}</p>
          <p className={styles.tocEmpty}>{tocEmptyText}</p>
        </nav>
      )
    },
  }
}

const remarkPlugins = [remarkGfm, remarkToc]

interface MarkdownPreviewProps {
  content: string
  emptyText: string
  // the table of contents' name, and what it says without headings
  tocLabel: string
  tocEmptyText: string
}

// MarkdownPreview renders a note's Markdown (GitHub flavored: tables, task
// lists, strikethrough, autolinks, a [TOC] table of contents) in the calm
// reading style of the app
function MarkdownPreview({ content, emptyText, tocLabel, tocEmptyText }: MarkdownPreviewProps) {
  const components = useMemo(() => makeComponents(tocLabel, tocEmptyText), [tocLabel, tocEmptyText])
  if (content.trim() === '') return <p className={styles.empty}>{emptyText}</p>
  return (
    <div className={styles.markdown}>
      <Markdown remarkPlugins={remarkPlugins} urlTransform={safeUrl} components={components} skipHtml>
        {content}
      </Markdown>
    </div>
  )
}

export default memo(MarkdownPreview)
