// saveBlob hands a downloaded file to the browser through a temporary link
export function saveBlob(blob: Blob, filename: string) {
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = filename
  document.body.appendChild(link)
  link.click()
  link.remove()
  // some browsers start reading the URL only after click() returns
  window.setTimeout(() => URL.revokeObjectURL(url), 1000)
}
