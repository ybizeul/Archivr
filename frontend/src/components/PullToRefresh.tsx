import { useEffect, useRef, useState, type ReactNode } from 'react'
import { Loader, Text } from '@mantine/core'
import { IconArrowDown } from '@tabler/icons-react'

interface PullToRefreshProps {
  enabled: boolean
  onRefresh: () => Promise<unknown>
  children: ReactNode
}

type Phase = 'idle' | 'pulling' | 'armed' | 'refreshing'

const THRESHOLD = 68
const MAX_PULL = 108
const REFRESH_HEIGHT = 48
const MIN_REFRESH_MS = 350

function triggerHaptic(duration = 10) {
  try {
    if (typeof navigator !== 'undefined' && typeof navigator.vibrate === 'function') {
      navigator.vibrate(duration)
    }
  } catch {
    // Ignore browsers that block vibration without user activation.
  }
}

function hasScrolledParent(target: EventTarget | null, root: HTMLElement): boolean {
  let el = target instanceof HTMLElement ? target : null
  while (el && el !== root) {
    if (el.scrollTop > 0 && el.scrollHeight > el.clientHeight) {
      return true
    }
    el = el.parentElement
  }
  return false
}

/** Mobile pull-to-refresh wrapper: swipe down from the top to trigger a refresh with animation and subtle haptic feedback. */
export function PullToRefresh({ enabled, onRefresh, children }: PullToRefreshProps) {
  const containerRef = useRef<HTMLDivElement>(null)
  const onRefreshRef = useRef(onRefresh)
  useEffect(() => {
    onRefreshRef.current = onRefresh
  }, [onRefresh])

  const [phase, setPhase] = useState<Phase>('idle')
  const [pullDistance, setPullDistance] = useState(0)

  const stateRef = useRef({
    tracking: false,
    pulling: false,
    armed: false,
    refreshing: false,
    startX: 0,
    startY: 0,
  })

  useEffect(() => {
    const el = containerRef.current
    if (!enabled || !el) return

    const s = stateRef.current
    let resetTimer: number | undefined

    const onTouchStart = (e: TouchEvent) => {
      if (s.refreshing || e.touches.length !== 1) return
      if (window.scrollY > 0 || hasScrolledParent(e.target, el)) return
      const touch = e.touches[0]
      s.tracking = true
      s.pulling = false
      s.armed = false
      s.startX = touch.clientX
      s.startY = touch.clientY
    }

    const onTouchMove = (e: TouchEvent) => {
      if (!s.tracking || s.refreshing || e.touches.length !== 1) return
      const touch = e.touches[0]
      const dx = touch.clientX - s.startX
      const dy = touch.clientY - s.startY

      if (!s.pulling) {
        if (Math.hypot(dx, dy) < 8) return
        // Only engage on a clear downward pull while at the top of the page.
        if (dy > 0 && dy > Math.abs(dx) && window.scrollY <= 0) {
          s.pulling = true
        } else {
          s.tracking = false
          return
        }
      }

      if (dy <= 0) {
        s.armed = false
        setPullDistance(0)
        setPhase('idle')
        return
      }

      // Prevent native browser overscroll / full-page reload while pulling.
      if (e.cancelable) e.preventDefault()

      // Smooth rubber-band resistance.
      const distance = Math.min(MAX_PULL, MAX_PULL * (1 - Math.exp(-dy / 160)))
      const isArmed = distance >= THRESHOLD

      if (isArmed && !s.armed) {
        triggerHaptic(10)
      }

      s.armed = isArmed
      setPullDistance(distance)
      setPhase(isArmed ? 'armed' : 'pulling')
    }

    const onTouchEnd = () => {
      if (!s.tracking) return
      const shouldRefresh = s.pulling && s.armed && !s.refreshing
      s.tracking = false
      s.pulling = false
      s.armed = false

      if (!shouldRefresh) {
        setPullDistance(0)
        setPhase('idle')
        return
      }

      s.refreshing = true
      setPullDistance(REFRESH_HEIGHT)
      setPhase('refreshing')

      const started = Date.now()
      Promise.resolve(onRefreshRef.current())
        .catch(() => {
          // Query errors are handled by TanStack Query / UI.
        })
        .finally(() => {
          const remaining = Math.max(0, MIN_REFRESH_MS - (Date.now() - started))
          resetTimer = window.setTimeout(() => {
            s.refreshing = false
            setPullDistance(0)
            setPhase('idle')
          }, remaining)
        })
    }

    el.addEventListener('touchstart', onTouchStart, { passive: true })
    el.addEventListener('touchmove', onTouchMove, { passive: false })
    el.addEventListener('touchend', onTouchEnd, { passive: true })
    el.addEventListener('touchcancel', onTouchEnd, { passive: true })

    return () => {
      if (resetTimer !== undefined) window.clearTimeout(resetTimer)
      el.removeEventListener('touchstart', onTouchStart)
      el.removeEventListener('touchmove', onTouchMove)
      el.removeEventListener('touchend', onTouchEnd)
      el.removeEventListener('touchcancel', onTouchEnd)
    }
  }, [enabled])

  if (!enabled) {
    return <>{children}</>
  }

  const progress = Math.min(1, pullDistance / THRESHOLD)
  const isDragging = phase === 'pulling' || phase === 'armed'
  const indicatorHeight = phase === 'refreshing' ? REFRESH_HEIGHT : pullDistance

  return (
    <div ref={containerRef} className="ax-ptr">
      <div
        className={`ax-ptr-indicator${isDragging ? ' dragging' : ''}${phase === 'armed' ? ' armed' : ''}${phase === 'refreshing' ? ' refreshing' : ''}`}
        style={{
          height: indicatorHeight,
          opacity: phase === 'refreshing' ? 1 : progress,
        }}
        role="status"
        aria-live="polite"
      >
        <div className="ax-ptr-pill">
          {phase === 'refreshing' ? (
            <>
              <Loader size={14} color="prussian" />
              <Text size="xs" fw={500}>
                Updating…
              </Text>
            </>
          ) : (
            <>
              <IconArrowDown
                size={15}
                stroke={1.8}
                className="ax-ptr-arrow"
                style={{
                  transform: `rotate(${phase === 'armed' ? 180 : Math.round(progress * 180)}deg)`,
                }}
              />
              <Text size="xs" fw={500}>
                {phase === 'armed' ? 'Release to refresh' : 'Pull to refresh'}
              </Text>
            </>
          )}
        </div>
      </div>
      {children}
    </div>
  )
}
