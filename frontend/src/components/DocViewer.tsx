import { lazy, Suspense, useState, type CSSProperties } from 'react'
import { ActionIcon, Box, Group, Loader, Text, Tooltip } from '@mantine/core'
import { useElementSize } from '@mantine/hooks'
import { notifications } from '@mantine/notifications'
import { IconDownload, IconRotate, IconRotateClockwise, IconZoomIn, IconZoomOut } from '@tabler/icons-react'
import { usePatchDocument } from '../api/queries'
import { useFileDownload, withDownload } from '../lib/download'
import { errorMessage } from '../lib/format'
import { DocumentStamp } from './Stamp'

/** pdf.js is large, so it loads only when a PDF is shown. */
const PdfStage = lazy(() => import('./PdfStage').then((m) => ({ default: m.PdfStage })))
/** docx-preview loads only when a Word document is shown. */
const DocxStage = lazy(() => import('./DocxStage').then((m) => ({ default: m.DocxStage })))

const DOC_MIME = 'application/msword'
const DOCX_MIME = 'application/vnd.openxmlformats-officedocument.wordprocessingml.document'

interface DocViewerProps {
  /** The document to show. Not needed when `src` is given. */
  id?: number
  /** Where the file comes from. Defaults to the signed-in file route for `id`. */
  src?: string
  mime: string
  title: string
  /** Stored filename, used when saving through the native Share Sheet on iOS PWAs. */
  filename?: string
  /** Degrees clockwise, as stored on the document. */
  rotation?: number
  /** Optional stamp text overlaid on the document, scrolling with it. */
  stamp?: string
  /** Turn the view only, without saving the rotation. Used where the viewer is not signed in. */
  readOnly?: boolean
}

const normalise = (deg: number) => ((deg % 360) + 360) % 360

/**
 * Shows the stored file: PDFs drawn with pdf.js, images with a click-to-zoom.
 * Download sits on the left of the tool row. The rotate buttons turn the view and remember
 * the turn on the document. The file itself is never changed: rotation is only a hint for
 * how the browser draws it.
 */
export function DocViewer({ id, src: srcProp, mime, title, filename, rotation = 0, stamp, readOnly = false }: DocViewerProps) {
  const src = srcProp ?? `/api/v1/documents/${id}/file`
  const downloadUrl = withDownload(src)
  const { useShare, downloading, triggerShare } = useFileDownload(downloadUrl, { filename, mime })
  const isPdf = mime === 'application/pdf'
  const isDoc = mime === DOC_MIME
  const isDocx = mime === DOCX_MIME
  const [zoomed, setZoomed] = useState(false)
  const [turn, setTurn] = useState(normalise(rotation))
  const patch = usePatchDocument()

  const rotate = (delta: number) => {
    const previous = turn
    const next = normalise(previous + delta)
    setTurn(next)
    if (readOnly || id === undefined) return
    patch.mutate(
      { id, patch: { rotation: next } },
      {
        onError: (err) => {
          setTurn(previous)
          notifications.show({ color: 'red', title: "Couldn't save the rotation", message: errorMessage(err) })
        },
      },
    )
  }

  return (
    <Box className="ax-viewer">
      <Group className="ax-viewer-tools" gap={6} justify="space-between" wrap="nowrap">
        <Tooltip label="Download">
          {useShare ? (
            <ActionIcon
              type="button"
              onClick={triggerShare}
              loading={downloading}
              variant="default"
              size="lg"
              aria-label="Download"
            >
              <IconDownload size={18} stroke={1.6} />
            </ActionIcon>
          ) : (
            <ActionIcon
              component="a"
              href={downloadUrl}
              variant="default"
              size="lg"
              aria-label="Download"
            >
              <IconDownload size={18} stroke={1.6} />
            </ActionIcon>
          )}
        </Tooltip>
        {!isDocx && !isDoc && (
          <Group gap={6} wrap="nowrap">
            <Tooltip label="Rotate left">
              <ActionIcon variant="default" size="lg" aria-label="Rotate left" onClick={() => rotate(-90)}>
                <IconRotate size={18} stroke={1.6} />
              </ActionIcon>
            </Tooltip>
            <Tooltip label="Rotate right">
              <ActionIcon variant="default" size="lg" aria-label="Rotate right" onClick={() => rotate(90)}>
                <IconRotateClockwise size={18} stroke={1.6} />
              </ActionIcon>
            </Tooltip>
            {!isPdf && (
              <Tooltip label={zoomed ? 'Fit to sheet' : 'Zoom in'}>
                <ActionIcon
                  variant="default"
                  size="lg"
                  aria-label={zoomed ? 'Fit to sheet' : 'Zoom in'}
                  onClick={() => setZoomed((z) => !z)}
                >
                  {zoomed ? <IconZoomOut size={18} stroke={1.6} /> : <IconZoomIn size={18} stroke={1.6} />}
                </ActionIcon>
              </Tooltip>
            )}
          </Group>
        )}
      </Group>
      {isPdf ? (
        <Suspense fallback={<Loader size="sm" m={12} />}>
          <PdfStage src={src} title={id === undefined ? title : `Document ${id}: ${title}`} turn={turn} stamp={stamp} />
        </Suspense>
      ) : isDocx ? (
        <Suspense fallback={<Loader size="sm" m={12} />}>
          <DocxStage key={src} src={src} title={id === undefined ? title : `Document ${id}: ${title}`} stamp={stamp} />
        </Suspense>
      ) : isDoc ? (
        <Text c="dimmed" p={12}>
          Word 97–2003 (.doc) files cannot be previewed in the browser. Use Download above to open it.
        </Text>
      ) : (
        <ImageStage src={src} title={title} turn={turn} stamp={stamp} zoomed={zoomed} onToggleZoom={() => setZoomed((z) => !z)} />
      )}
    </Box>
  )
}

/**
 * An image turned with CSS. The turned image keeps its layout box, so the box is sized by hand:
 * a quarter turn swaps its width and height, and the scroll area follows the turned shape.
 */
function ImageStage({
  src,
  title,
  turn,
  stamp,
  zoomed,
  onToggleZoom,
}: {
  src: string
  title: string
  turn: number
  stamp?: string
  zoomed: boolean
  onToggleZoom: () => void
}) {
  const { ref, width: available } = useElementSize<HTMLDivElement>()
  const [natural, setNatural] = useState<{ w: number; h: number } | null>(null)
  const sideways = turn === 90 || turn === 270

  let box: CSSProperties | undefined
  let img: CSSProperties | undefined
  if (natural && available > 0) {
    // The width the turned image shows at: the sheet width, never past its natural size, or 180% when zoomed.
    const naturalShown = sideways ? natural.h : natural.w
    const shown = zoomed ? available * 1.8 : Math.min(available, naturalShown)
    const scale = shown / naturalShown
    const w = natural.w * scale
    const h = natural.h * scale
    box = { position: 'relative', overflow: 'hidden', width: sideways ? h : w, height: sideways ? w : h, margin: '0 auto' }
    img = {
      position: 'absolute',
      top: '50%',
      left: '50%',
      width: w,
      height: h,
      maxWidth: 'none',
      transform: `translate(-50%, -50%) rotate(${turn}deg)`,
    }
  }

  return (
    <Box className="ax-viewer-image">
      <div ref={ref}>
        <div style={box ?? { position: 'relative' }}>
          <img
            src={src}
            alt={title}
            className={zoomed ? 'ax-image zoomed' : 'ax-image'}
            style={img}
            onLoad={(e) => setNatural({ w: e.currentTarget.naturalWidth, h: e.currentTarget.naturalHeight })}
            onClick={onToggleZoom}
          />
          {stamp && <DocumentStamp label={stamp} />}
        </div>
      </div>
    </Box>
  )
}
