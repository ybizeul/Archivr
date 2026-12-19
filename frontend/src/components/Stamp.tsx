import { useEffect, useState } from 'react'
import { useReducedMotion } from '@mantine/hooks'

interface StampProps {
  /** Change this value to play the stamp again. Zero means never filed, so nothing shows. */
  run: number
  label: string
}

/**
 * The carmine "Filed" stamp. It lands after 300 ms and clears at 2900 ms.
 * Under reduced motion it fades in without the scale-down.
 */
export function Stamp({ run, label }: StampProps) {
  if (run === 0) return null
  // Keyed by run, so every filing starts the stamp from hidden.
  return <StampFace key={run} label={label} />
}

/**
 * A persistent carmine stamp overlayed on a document or its thumbnail when its stamp field is set.
 */
export function DocumentStamp({ label, size = 'doc' }: { label: string; size?: 'doc' | 'thumb' | 'mini' }) {
  const text = label.trim()
  if (!text) return null
  // Rotate around top-right so a counter-clockwise tilt tilts the left side down
  // instead of lifting the right side above the top edge of the document.
  const base = {
    opacity: 0.92,
    transform: 'rotate(-8deg)',
    transformOrigin: 'top right',
    overflow: 'hidden',
    textOverflow: 'ellipsis',
    whiteSpace: 'nowrap' as const,
  }
  const style =
    size === 'thumb'
      ? {
          ...base,
          top: 8,
          left: 8,
          fontSize: 8,
          padding: '2px 5px',
          borderWidth: 1.5,
          letterSpacing: '0.1em',
          maxWidth: 'calc(100% - 20px)',
        }
      : size === 'mini'
        ? {
            ...base,
            top: 4,
            left: 4,
            fontSize: 6.5,
            padding: '1px 3px',
            borderWidth: 1,
            letterSpacing: '0.08em',
            maxWidth: 'calc(100% - 10px)',
          }
        : {
            ...base,
            top: 16,
            left: 16,
            fontSize: 9.6,
            padding: '3px 8px',
            borderWidth: 1.6,
            letterSpacing: '0.12em',
            maxWidth: 'calc(100% - 36px)',
          }
  return (
    <div className="ax-stamp" aria-label={`Stamp: ${text}`} style={style}>
      {text}
    </div>
  )
}

function StampFace({ label }: { label: string }) {
  const reduced = useReducedMotion()
  const [on, setOn] = useState(false)

  useEffect(() => {
    const show = window.setTimeout(() => setOn(true), 300)
    const hide = window.setTimeout(() => setOn(false), 2900)
    return () => {
      window.clearTimeout(show)
      window.clearTimeout(hide)
    }
  }, [])

  const hidden = reduced ? 'rotate(-8deg) scale(1)' : 'rotate(-8deg) scale(1.5)'
  return (
    <div
      className="ax-stamp"
      aria-hidden="true"
      style={{
        opacity: on ? 0.92 : 0,
        transform: on ? 'rotate(-8deg) scale(1)' : hidden,
        transition: reduced
          ? 'opacity 180ms ease-out'
          : 'transform 180ms cubic-bezier(0.2, 0.8, 0.2, 1), opacity 180ms ease-out',
      }}
    >
      {label}
    </div>
  )
}
