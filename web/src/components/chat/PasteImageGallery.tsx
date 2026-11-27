import { useEffect, useRef, useState } from 'react'
import { createPortal } from 'react-dom'

type Props = {
  open: boolean
  urls: string[]
  index: number
  onIndex: (i: number) => void
  onClose: () => void
}

const SWIPE_PX = 64

/** Full-screen gallery for pending paste images only (not chat history). */
export function PasteImageGallery({ open, urls, index, onIndex, onClose }: Props) {
  const startX = useRef<number | null>(null)
  const dragXRef = useRef(0)
  const [dragX, setDragX] = useState(0)
  const safeIndex = urls.length ? Math.min(Math.max(0, index), urls.length - 1) : 0
  const url = urls[safeIndex] || ''
  const canPrev = safeIndex > 0
  const canNext = safeIndex < urls.length - 1

  useEffect(() => {
    if (!open) return
    const prev = document.body.style.overflow
    document.body.style.overflow = 'hidden'
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'Escape') onClose()
      else if (e.key === 'ArrowLeft' && canPrev) {
        e.preventDefault()
        onIndex(safeIndex - 1)
      } else if (e.key === 'ArrowRight' && canNext) {
        e.preventDefault()
        onIndex(safeIndex + 1)
      }
    }
    window.addEventListener('keydown', onKey)
    return () => {
      document.body.style.overflow = prev
      window.removeEventListener('keydown', onKey)
    }
  }, [open, onClose, onIndex, safeIndex, canPrev, canNext])

  useEffect(() => {
    dragXRef.current = 0
    setDragX(0)
  }, [safeIndex, open])

  if (!open || !url) return null

  const go = (next: number) => {
    if (next < 0 || next >= urls.length) return
    onIndex(next)
  }

  const endSwipe = () => {
    if (startX.current == null) return
    const dx = dragXRef.current
    startX.current = null
    dragXRef.current = 0
    setDragX(0)
    if (dx > SWIPE_PX) go(safeIndex - 1)
    else if (dx < -SWIPE_PX) go(safeIndex + 1)
  }

  return createPortal(
    <div
      className="im-paste-gallery"
      role="dialog"
      aria-modal
      aria-label="粘贴图片预览"
      onClick={onClose}
    >
      <button type="button" className="im-paste-gallery__close" onClick={onClose} aria-label="关闭">
        ✕
      </button>
      {urls.length > 1 && (
        <div className="im-paste-gallery__count" onClick={(e) => e.stopPropagation()}>
          {safeIndex + 1} / {urls.length}
        </div>
      )}
      {canPrev && (
        <button
          type="button"
          className="im-paste-gallery__nav im-paste-gallery__nav--prev"
          aria-label="上一张"
          onClick={(e) => {
            e.stopPropagation()
            go(safeIndex - 1)
          }}
        >
          ‹
        </button>
      )}
      {canNext && (
        <button
          type="button"
          className="im-paste-gallery__nav im-paste-gallery__nav--next"
          aria-label="下一张"
          onClick={(e) => {
            e.stopPropagation()
            go(safeIndex + 1)
          }}
        >
          ›
        </button>
      )}
      <div
        className="im-paste-gallery__stage"
        onClick={(e) => e.stopPropagation()}
        onPointerDown={(e) => {
          if (e.pointerType === 'mouse' && e.button !== 0) return
          startX.current = e.clientX
          dragXRef.current = 0
          setDragX(0)
          e.currentTarget.setPointerCapture(e.pointerId)
        }}
        onPointerMove={(e) => {
          if (startX.current == null) return
          const dx = e.clientX - startX.current
          dragXRef.current = dx
          setDragX(dx)
        }}
        onPointerUp={endSwipe}
        onPointerCancel={endSwipe}
      >
        <img
          className="im-paste-gallery__img"
          src={url}
          alt=""
          draggable={false}
          style={dragX ? { transform: `translateX(${dragX}px)` } : undefined}
        />
      </div>
    </div>,
    document.body,
  )
}
