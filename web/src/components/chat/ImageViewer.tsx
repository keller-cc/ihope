import { useEffect, useLayoutEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'
import { ZoomInIcon, ZoomOutIcon } from 'tdesign-icons-react'
import { loadOriginalImage, peekCachedOriginal } from '@/lib/imageCache'
import { useIsMobile } from '@/hooks/useIsMobile'

function RotateArrowIcon({ mirrored }: { mirrored?: boolean }) {
  return (
    <svg
      width="22"
      height="22"
      viewBox="0 0 24 24"
      fill="none"
      aria-hidden
      style={mirrored ? { transform: 'scaleX(-1)' } : undefined}
    >
      <path
        d="M20 10a8 8 0 1 0 1.7 6.5"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
      />
      <path
        d="M20 4v6h-6"
        stroke="currentColor"
        strokeWidth="2"
        strokeLinecap="round"
        strokeLinejoin="round"
      />
    </svg>
  )
}

export type ViewerImage = {
  thumbUrl: string
  originalUrl: string
}

type Props = {
  open: boolean
  images: ViewerImage[]
  index: number
  onIndex: (i: number) => void
  onClose: () => void
  hasMorePrev?: boolean
  hasMoreNext?: boolean
  edgeBusy?: boolean
  onNeedPrev?: () => void
  onNeedNext?: () => void
}

const MIN_ZOOM = 1
const MAX_ZOOM = 4
const SWIPE_PX = 88
/** Only treat as 长图/宽图 when aspect is clearly extreme. */
const LONG_ASPECT = 2.4
const CHROME_MS = 2800

type ScrollIntent = { kind: 'center' } | { kind: 'abs'; left: number; top: number }

function clamp(n: number, lo: number, hi: number) {
  return Math.min(hi, Math.max(lo, n))
}

function isSideways(rotation: number) {
  const r = ((rotation % 360) + 360) % 360
  return r === 90 || r === 270
}

/** Size the image as it appears after rotation (visual box). */
function fitVisual(
  nw: number,
  nh: number,
  stageW: number,
  stageH: number,
  zoom: number,
  mobile: boolean,
  rotation: number,
) {
  if (nw <= 0 || nh <= 0 || stageW <= 0 || stageH <= 0) return { w: 0, h: 0 }
  const swap = isSideways(rotation)
  const aw = swap ? nh : nw
  const ah = swap ? nw : nh

  let vw: number
  let vh: number
  if (mobile) {
    if (aw / ah >= LONG_ASPECT) {
      const base = stageH / ah
      vw = aw * base * zoom
      vh = stageH * zoom
    } else {
      const base = stageW / aw
      vw = stageW * zoom
      vh = ah * base * zoom
    }
  } else {
    const maxW = Math.min(stageW * 0.72, 960)
    const maxH = stageH * 0.88
    const fitW = maxW / aw
    const fitH = maxH / ah
    let base = Math.min(fitW, fitH)
    if (ah / aw >= LONG_ASPECT && ah * fitW > maxH) base = fitW
    else if (aw / ah >= LONG_ASPECT && aw * fitH > maxW) base = fitH
    vw = aw * base * zoom
    vh = ah * base * zoom
  }

  // Layout box is pre-rotate; CSS rotate maps it to the visual size above.
  return swap ? { w: vh, h: vw } : { w: vw, h: vh }
}

function centerScroll(stageW: number, stageH: number, sizeW: number, sizeH: number) {
  return {
    left: Math.max(0, (Math.max(stageW, sizeW) - stageW) / 2),
    top: Math.max(0, (Math.max(stageH, sizeH) - stageH) / 2),
  }
}

export function ImageViewer({
  open,
  images,
  index,
  onIndex,
  onClose,
  hasMorePrev = false,
  hasMoreNext = false,
  edgeBusy = false,
  onNeedPrev,
  onNeedNext,
}: Props) {
  const isMobile = useIsMobile()
  const safeIndex = images.length ? clamp(index, 0, images.length - 1) : 0
  const current = images[safeIndex]
  const thumbUrl = current?.thumbUrl || ''
  const originalUrl = current?.originalUrl || ''
  const canPrev = safeIndex > 0 || hasMorePrev
  const canNext = safeIndex < images.length - 1 || hasMoreNext

  const scrollerRef = useRef<HTMLDivElement>(null)
  const dragRef = useRef<{ x: number; y: number; sx: number; sy: number } | null>(null)
  const chromeTimer = useRef(0)
  const zoomRef = useRef(1)
  const scrollIntent = useRef<ScrollIntent | null>({ kind: 'center' })
  const metaRef = useRef({ nw: 0, nh: 0, sw: 0, sh: 0, mobile: isMobile, rotation: 0 })

  const [src, setSrc] = useState(() => peekCachedOriginal(originalUrl) || thumbUrl)
  const [loading, setLoading] = useState(!peekCachedOriginal(originalUrl))
  const [error, setError] = useState('')
  const [natural, setNatural] = useState({ w: 0, h: 0 })
  const [stage, setStage] = useState({ w: 0, h: 0 })
  const [rotation, setRotation] = useState(0)
  const [zoom, setZoom] = useState(1)
  const [chrome, setChrome] = useState(false)

  zoomRef.current = zoom
  metaRef.current = {
    nw: natural.w,
    nh: natural.h,
    sw: stage.w,
    sh: stage.h,
    mobile: isMobile,
    rotation,
  }

  const navRef = useRef({
    canPrev,
    canNext,
    edgeBusy,
    safeIndex,
    imagesLen: images.length,
    hasMorePrev,
    hasMoreNext,
    onIndex,
    onClose,
    onNeedPrev,
    onNeedNext,
  })
  navRef.current = {
    canPrev,
    canNext,
    edgeBusy,
    safeIndex,
    imagesLen: images.length,
    hasMorePrev,
    hasMoreNext,
    onIndex,
    onClose,
    onNeedPrev,
    onNeedNext,
  }

  const pulseChrome = () => {
    setChrome(true)
    window.clearTimeout(chromeTimer.current)
    chromeTimer.current = window.setTimeout(() => setChrome(false), CHROME_MS)
  }

  const go = (next: number) => {
    const n = navRef.current
    if (n.edgeBusy) return
    if (next < 0) {
      if (n.hasMorePrev) n.onNeedPrev?.()
      return
    }
    if (next >= n.imagesLen) {
      if (n.hasMoreNext) n.onNeedNext?.()
      return
    }
    n.onIndex(next)
  }

  const resetView = () => {
    setRotation(0)
    setZoom(1)
    zoomRef.current = 1
    scrollIntent.current = { kind: 'center' }
  }

  const rotateBy = (delta: number) => {
    pulseChrome()
    scrollIntent.current = { kind: 'center' }
    setRotation((d) => (d + delta) % 360)
  }

  /** Keep focal point fixed while zooming (viewport center or pointer). */
  const zoomAt = (nextZoom: number, clientX?: number, clientY?: number) => {
    const el = scrollerRef.current
    const prev = zoomRef.current
    const next = clamp(nextZoom, MIN_ZOOM, MAX_ZOOM)
    if (Math.abs(next - prev) < 0.001) return

    const { nw, nh, sw, sh, mobile, rotation: rot } = metaRef.current
    const prevSize = fitVisual(nw, nh, sw, sh, prev, mobile, rot)
    const nextSize = fitVisual(nw, nh, sw, sh, next, mobile, rot)
    const prevBox = { w: Math.max(sw, prevSize.w), h: Math.max(sh, prevSize.h) }
    const nextBox = { w: Math.max(sw, nextSize.w), h: Math.max(sh, nextSize.h) }
    const prevOx = (prevBox.w - prevSize.w) / 2
    const prevOy = (prevBox.h - prevSize.h) / 2

    let fracX = 0.5
    let fracY = 0.5
    let vx = sw / 2
    let vy = sh / 2
    if (el && prevSize.w > 0 && prevSize.h > 0) {
      const rect = el.getBoundingClientRect()
      vx = clientX != null ? clientX - rect.left : el.clientWidth / 2
      vy = clientY != null ? clientY - rect.top : el.clientHeight / 2
      fracX = clamp((el.scrollLeft + vx - prevOx) / prevSize.w, 0, 1)
      fracY = clamp((el.scrollTop + vy - prevOy) / prevSize.h, 0, 1)
    }

    scrollIntent.current = {
      kind: 'abs',
      left: (nextBox.w - nextSize.w) / 2 + fracX * nextSize.w - vx,
      top: (nextBox.h - nextSize.h) / 2 + fracY * nextSize.h - vy,
    }
    setZoom(next)
    zoomRef.current = next
  }

  useLayoutEffect(() => {
    const el = scrollerRef.current
    const intent = scrollIntent.current
    if (!el || !intent || !stage.w || !stage.h) return

    if (intent.kind === 'abs') {
      scrollIntent.current = null
      el.scrollLeft = intent.left
      el.scrollTop = intent.top
      return
    }

    if (!natural.w || !natural.h) return
    const size = fitVisual(natural.w, natural.h, stage.w, stage.h, zoom, isMobile, rotation)
    const pos = centerScroll(stage.w, stage.h, size.w, size.h)
    el.scrollLeft = pos.left
    el.scrollTop = pos.top
    scrollIntent.current = null
  }, [zoom, natural, stage, isMobile, rotation])

  useEffect(() => () => window.clearTimeout(chromeTimer.current), [])

  useEffect(() => {
    if (!open) return
    const el = scrollerRef.current
    if (!el) return
    const measure = () => {
      // Stage has no padding; client* is the content box used for fit/center.
      const w = el.clientWidth
      const h = el.clientHeight
      if (w > 0 && h > 0) setStage((prev) => (prev.w === w && prev.h === h ? prev : { w, h }))
    }
    measure()
    const ro = new ResizeObserver(measure)
    ro.observe(el)
    return () => ro.disconnect()
  }, [open])

  useEffect(() => {
    if (!open || !originalUrl) return
    resetView()
    setNatural({ w: 0, h: 0 })
    setChrome(false)
    const cached = peekCachedOriginal(originalUrl)
    if (cached) {
      setSrc(cached)
      setLoading(false)
      setError('')
      return
    }
    setSrc(thumbUrl)
    setLoading(true)
    setError('')
    let cancelled = false
    void loadOriginalImage(originalUrl)
      .then((u) => {
        if (!cancelled) {
          setSrc(u)
          setLoading(false)
        }
      })
      .catch(() => {
        if (!cancelled) {
          setLoading(false)
          setError('原图加载失败')
        }
      })
    return () => {
      cancelled = true
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [open, originalUrl, thumbUrl])

  useEffect(() => {
    if (!open) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const onKey = (e: KeyboardEvent) => {
      const n = navRef.current
      if (e.key === 'Escape') {
        n.onClose()
        return
      }
      if (e.key === 'ArrowLeft' && n.canPrev && !n.edgeBusy) {
        e.preventDefault()
        go(n.safeIndex - 1)
        return
      }
      if (e.key === 'ArrowRight' && n.canNext && !n.edgeBusy) {
        e.preventDefault()
        go(n.safeIndex + 1)
        return
      }
      if (e.key === '+' || e.key === '=') {
        e.preventDefault()
        zoomAt(zoomRef.current * 1.25)
      } else if (e.key === '-' || e.key === '_') {
        e.preventDefault()
        zoomAt(zoomRef.current / 1.25)
      } else if (e.key === '0') {
        e.preventDefault()
        resetView()
      }
    }
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', onKey)
    }
  }, [open])

  if (!open || !current) return null

  const size = fitVisual(natural.w, natural.h, stage.w, stage.h, zoom, isMobile, rotation)
  const boxW = Math.max(stage.w, size.w)
  const boxH = Math.max(stage.h, size.h)
  const overflowY = size.h > stage.h + 2
  const overflowX = size.w > stage.w + 2

  const onPointerDown = (e: React.PointerEvent) => {
    if (e.button !== 0) return
    const el = scrollerRef.current
    if (!el) return
    dragRef.current = { x: e.clientX, y: e.clientY, sx: el.scrollLeft, sy: el.scrollTop }
    e.currentTarget.setPointerCapture(e.pointerId)
  }

  const onPointerMove = (e: React.PointerEvent) => {
    const start = dragRef.current
    const el = scrollerRef.current
    if (!start || !el) return
    const dx = e.clientX - start.x
    const dy = e.clientY - start.y
    if (overflowY && Math.abs(dy) >= Math.abs(dx)) el.scrollTop = start.sy - dy
    else if (overflowX && Math.abs(dx) > Math.abs(dy)) el.scrollLeft = start.sx - dx
  }

  const onPointerUp = (e: React.PointerEvent) => {
    const start = dragRef.current
    const el = scrollerRef.current
    dragRef.current = null
    if (!start) return
    const dx = e.clientX - start.x
    const dy = e.clientY - start.y
    if (Math.hypot(dx, dy) < 12) {
      if (chrome) {
        setChrome(false)
        window.clearTimeout(chromeTimer.current)
      } else {
        pulseChrome()
      }
      return
    }
    if (zoom > 1.01) return
    if (el && (Math.abs(el.scrollTop - start.sy) > 8 || Math.abs(el.scrollLeft - start.sx) > 8)) {
      return
    }
    if (Math.abs(dx) < SWIPE_PX || Math.abs(dx) < Math.abs(dy) * 1.6) return
    go(dx > 0 ? safeIndex - 1 : safeIndex + 1)
  }

  return createPortal(
    <div
      className={chrome ? 'im-img-viewer im-img-viewer--chrome' : 'im-img-viewer'}
      role="dialog"
      aria-modal
      aria-label="图片查看"
      onClick={onClose}
      onMouseMove={() => {
        if (!isMobile) pulseChrome()
      }}
    >
      <button type="button" className="im-img-viewer__close" onClick={onClose} aria-label="关闭">
        ✕
      </button>
      {(loading || edgeBusy) && (
        <div className="im-img-viewer__hint">{edgeBusy ? '加载更多图片…' : '加载原图…'}</div>
      )}
      {error && <div className="im-img-viewer__hint">{error}</div>}

      {canPrev && (
        <button
          type="button"
          className="im-img-viewer__nav im-img-viewer__nav--prev"
          aria-label="上一张"
          onClick={(e) => {
            e.stopPropagation()
            pulseChrome()
            go(safeIndex - 1)
          }}
        >
          ‹
        </button>
      )}
      {canNext && (
        <button
          type="button"
          className="im-img-viewer__nav im-img-viewer__nav--next"
          aria-label="下一张"
          onClick={(e) => {
            e.stopPropagation()
            pulseChrome()
            go(safeIndex + 1)
          }}
        >
          ›
        </button>
      )}

      <div
        ref={scrollerRef}
        className="im-img-viewer__stage"
        onClick={(e) => e.stopPropagation()}
        onPointerDown={onPointerDown}
        onPointerMove={onPointerMove}
        onPointerUp={onPointerUp}
        onPointerCancel={() => {
          dragRef.current = null
        }}
        onDoubleClick={(e) => {
          e.stopPropagation()
          zoomAt(zoomRef.current > 1.05 ? 1 : 2.5, e.clientX, e.clientY)
        }}
        onWheel={(e) => {
          if (!e.ctrlKey) return
          e.preventDefault()
          zoomAt(zoomRef.current * (e.deltaY < 0 ? 1.12 : 1 / 1.12), e.clientX, e.clientY)
        }}
      >
        <div
          className="im-img-viewer__frame"
          style={stage.w ? { width: boxW || stage.w, height: boxH || stage.h } : undefined}
        >
          <img
            className="im-img-viewer__img"
            src={src}
            alt=""
            draggable={false}
            onLoad={(e) => {
              const { naturalWidth: nw, naturalHeight: nh } = e.currentTarget
              setNatural({ w: nw, h: nh })
            }}
            style={{
              width: size.w || 'auto',
              height: size.h || 'auto',
              transform: rotation ? `rotate(${rotation}deg)` : undefined,
            }}
          />
        </div>
      </div>

      <div
        className="im-img-viewer__dock"
        onClick={(e) => {
          e.stopPropagation()
          pulseChrome()
        }}
      >
        <button
          type="button"
          className="im-img-viewer__dock-btn"
          title="缩小"
          aria-label="缩小"
          disabled={zoom <= MIN_ZOOM}
          onClick={() => {
            pulseChrome()
            zoomAt(zoomRef.current / 1.25)
          }}
        >
          <ZoomOutIcon size={22} />
        </button>
        <button
          type="button"
          className="im-img-viewer__dock-btn"
          title="放大"
          aria-label="放大"
          disabled={zoom >= MAX_ZOOM}
          onClick={() => {
            pulseChrome()
            zoomAt(zoomRef.current * 1.25)
          }}
        >
          <ZoomInIcon size={22} />
        </button>
        <button
          type="button"
          className="im-img-viewer__dock-btn"
          title="逆时针"
          aria-label="逆时针"
          onClick={() => rotateBy(270)}
        >
          <RotateArrowIcon mirrored />
        </button>
        <button
          type="button"
          className="im-img-viewer__dock-btn"
          title="顺时针"
          aria-label="顺时针"
          onClick={() => rotateBy(90)}
        >
          <RotateArrowIcon />
        </button>
      </div>
    </div>,
    document.body,
  )
}
