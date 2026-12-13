// copyText puts text on the clipboard. navigator.clipboard exists only in
// secure contexts (HTTPS or localhost); the app is also opened over plain
// HTTP on a LAN, so fall back to a hidden textarea and execCommand there.
export async function copyText(text: string): Promise<boolean> {
  if (navigator.clipboard && window.isSecureContext) {
    try {
      await navigator.clipboard.writeText(text)
      return true
    } catch {
      // blocked (permissions): try the fallback
    }
  }
  const area = document.createElement('textarea')
  area.value = text
  area.setAttribute('readonly', '')
  area.style.position = 'fixed'
  area.style.top = '-1000px'
  area.style.opacity = '0'
  const active = document.activeElement instanceof HTMLElement ? document.activeElement : null
  document.body.appendChild(area)
  area.select()
  let ok: boolean
  try {
    ok = document.execCommand('copy')
  } catch {
    ok = false
  }
  document.body.removeChild(area)
  active?.focus()
  return ok
}
