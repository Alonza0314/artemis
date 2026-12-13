import type { TranslationKey } from '../i18n/types'

// what the backend accepts as a cover (see putCover in openapi.yaml)
export const coverLimits = {
  bytes: 2 * 1024 * 1024,
  side: 5000,
  types: ['image/jpeg', 'image/png', 'image/webp'],
} as const

export const coverAccept = coverLimits.types.join(',')

export interface CoverProblem {
  key: TranslationKey
  params?: Record<string, string | number>
}

function imageSize(file: File): Promise<{ width: number, height: number } | null> {
  return new Promise((resolve) => {
    const url = URL.createObjectURL(file)
    const image = new Image()
    image.onload = () => {
      resolve({ width: image.naturalWidth, height: image.naturalHeight })
      URL.revokeObjectURL(url)
    }
    image.onerror = () => {
      resolve(null)
      URL.revokeObjectURL(url)
    }
    image.src = url
  })
}

// checkCover looks at a picked file before it is uploaded: type, size and
// pixel dimensions. It returns the problem to show, or null when it is fine
// (the server checks again).
export async function checkCover(file: File): Promise<CoverProblem | null> {
  if (!(coverLimits.types as readonly string[]).includes(file.type)) return { key: 'cover.errors.type' }
  if (file.size > coverLimits.bytes) return { key: 'cover.errors.size', params: { max: 2 } }
  const size = await imageSize(file)
  if (!size) return { key: 'cover.errors.unreadable' }
  if (size.width > coverLimits.side || size.height > coverLimits.side) {
    return { key: 'cover.errors.dimensions', params: { max: coverLimits.side } }
  }
  return null
}
