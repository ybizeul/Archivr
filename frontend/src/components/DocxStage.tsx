import { useEffect, useRef, useState } from 'react'
import { Box, Loader, Text } from '@mantine/core'
import { renderAsync } from 'docx-preview'
import { DocumentStamp } from './Stamp'

/**
 * Renders a .docx file in the browser using docx-preview.
 * Loaded lazily from DocViewer so it only ships when a Word document is opened.
 */
export function DocxStage({ src, title, stamp }: { src: string; title: string; stamp?: string }) {
  const hostRef = useRef<HTMLDivElement>(null)
  const [status, setStatus] = useState<'loading' | 'ready' | 'error'>('loading')

  useEffect(() => {
    const controller = new AbortController()
    let cancelled = false

    fetch(src, { signal: controller.signal, credentials: 'same-origin' })
      .then((res) => {
        if (!res.ok) throw new Error(`HTTP ${res.status}`)
        return res.arrayBuffer()
      })
      .then(async (buf) => {
        if (cancelled || !hostRef.current) return
        hostRef.current.innerHTML = ''
        await renderAsync(buf, hostRef.current, undefined, {
          className: 'ax-docx',
          inWrapper: true,
          breakPages: true,
          useBase64URL: true,
        })
        if (!cancelled) setStatus('ready')
      })
      .catch(() => {
        if (!cancelled) setStatus('error')
      })

    return () => {
      cancelled = true
      controller.abort()
    }
  }, [src])

  if (status === 'error') {
    return (
      <Text c="dimmed" p={12}>
        This Word document could not be shown.
      </Text>
    )
  }

  return (
    <Box className="ax-viewer-image" style={{ position: 'relative' }} aria-label={title}>
      {status === 'loading' && <Loader size="sm" m={12} />}
      <div ref={hostRef} style={{ overflowX: 'auto' }} />
      {status === 'ready' && stamp && <DocumentStamp label={stamp} />}
    </Box>
  )
}
