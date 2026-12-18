import { useState } from 'react'
import { notifications } from '@mantine/notifications'
import { errorMessage } from './format'

/** Appends download=1 so the server responds with Content-Disposition: attachment. */
export function withDownload(src: string): string {
  const join = src.includes('?') ? '&' : '?'
  return `${src}${join}download=1`
}

/**
 * True when running as an installed iOS/iPadOS home-screen PWA (standalone mode).
 * In that mode, navigating to an attachment URL or clicking <a download> often opens
 * the file full-screen and traps the user with no back navigation.
 */
export function isIosStandalone(): boolean {
  if (typeof window === 'undefined' || typeof navigator === 'undefined') return false
  const ios =
    /iPad|iPhone|iPod/.test(navigator.userAgent) ||
    ((navigator.platform === 'MacIntel' || /Macintosh/.test(navigator.userAgent)) && navigator.maxTouchPoints > 1)
  if (!ios) return false
  const nav = navigator as Navigator & { standalone?: boolean }
  return (
    nav.standalone === true ||
    window.matchMedia('(display-mode: standalone)').matches ||
    window.matchMedia('(display-mode: fullscreen)').matches
  )
}

function filenameFromDisposition(header: string | null): string | null {
  if (!header) return null
  const star = /filename\*=(?:UTF-8''|utf-8'')([^;\n]+)/i.exec(header)
  if (star) {
    try {
      return decodeURIComponent(star[1].trim().replace(/^"|"$/g, ''))
    } catch {
      // fall through to plain filename
    }
  }
  const plain = /filename="?([^";\n]+)"?/i.exec(header)
  return plain ? plain[1].trim() : null
}

/**
 * Fetches a file and hands it to the native iOS Share Sheet ("Save to Files", etc.).
 */
export async function shareDownload(
  url: string,
  options: { filename?: string; mime?: string } = {},
): Promise<void> {
  const res = await fetch(url, { credentials: 'same-origin' })
  if (!res.ok) {
    throw new Error(`Download failed (${res.status})`)
  }
  const blob = await res.blob()
  const name = options.filename || filenameFromDisposition(res.headers.get('Content-Disposition')) || 'document'
  const type = options.mime || blob.type || 'application/octet-stream'
  const file = new File([blob], name, { type })

  try {
    await navigator.share({ files: [file] })
  } catch (err) {
    // Dismissing the Share Sheet rejects with AbortError; that is not a failure.
    if (err instanceof DOMException && err.name === 'AbortError') return
    throw err
  }
}

/**
 * Download helper for document actions. In an iOS standalone PWA (with Web Share available),
 * callers should render a <button> wired to `triggerShare` so iOS never follows an <a href>
 * into a full-screen document view. Everywhere else, render a normal <a href>.
 */
export function useFileDownload(url: string, options: { filename?: string; mime?: string } = {}) {
  const [downloading, setDownloading] = useState(false)
  const useShare = isIosStandalone() && typeof navigator.share === 'function'

  const triggerShare = () => {
    if (downloading) return
    setDownloading(true)
    shareDownload(url, options)
      .catch((err) => {
        notifications.show({
          color: 'red',
          title: "Couldn't download the file",
          message: errorMessage(err),
        })
      })
      .finally(() => setDownloading(false))
  }

  return { useShare, downloading, triggerShare }
}
