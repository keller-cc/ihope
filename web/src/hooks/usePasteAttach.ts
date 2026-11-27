import { useCallback, useEffect, useRef, useState } from 'react'
import { MessagePlugin } from 'tdesign-react'

export type PendingPasteImage = {
  id: string
  file: File
  url: string
}

const IMAGE_MAX_BYTES = 10 * 1024 * 1024
const FILE_MAX_BYTES = 20 * 1024 * 1024

type PasteState = {
  images: PendingPasteImage[]
  file: File | null
  galleryIndex: number | null
}

const EMPTY: PasteState = { images: [], file: null, galleryIndex: null }

function isImageFile(f: File) {
  return f.type.startsWith('image/') || /\.(png|jpe?g|gif|webp|bmp|heic)$/i.test(f.name)
}

function revokeAll(list: PendingPasteImage[]) {
  for (const item of list) URL.revokeObjectURL(item.url)
}

function readClipboardFiles(dt: DataTransfer): File[] {
  const out: File[] = []
  if (dt.items?.length) {
    for (const item of Array.from(dt.items)) {
      if (item.kind !== 'file') continue
      const f = item.getAsFile()
      if (f && f.size > 0) out.push(f)
    }
  }
  if (!out.length && dt.files?.length) {
    for (const f of Array.from(dt.files)) {
      if (f.size > 0) out.push(f)
    }
  }
  return out
}

function galleryAfterRemove(cur: number | null, removedIdx: number, nextLen: number) {
  if (cur == null) return cur
  if (nextLen === 0) return null
  if (cur === removedIdx) return Math.min(removedIdx, nextLen - 1)
  if (cur > removedIdx) return cur - 1
  return cur
}

/** Composer paste queue: preview before send; cleared on conversation switch. */
export function usePasteAttach(conversationId: string | undefined) {
  const [state, setState] = useState<PasteState>(EMPTY)
  const [flushing, setFlushing] = useState(false)
  const stateRef = useRef(state)
  stateRef.current = state

  useEffect(() => {
    setState((prev) => {
      revokeAll(prev.images)
      return EMPTY
    })
  }, [conversationId])

  useEffect(() => {
    return () => revokeAll(stateRef.current.images)
  }, [])

  const clearAll = useCallback(() => {
    setState((prev) => {
      revokeAll(prev.images)
      return EMPTY
    })
  }, [])

  const removeImage = useCallback((id: string) => {
    setState((prev) => {
      const idx = prev.images.findIndex((x) => x.id === id)
      if (idx < 0) return prev
      URL.revokeObjectURL(prev.images[idx].url)
      const images = prev.images.filter((x) => x.id !== id)
      return {
        ...prev,
        images,
        galleryIndex: galleryAfterRemove(prev.galleryIndex, idx, images.length),
      }
    })
  }, [])

  const removeFile = useCallback(() => {
    setState((prev) => (prev.file ? { ...prev, file: null } : prev))
  }, [])

  const setImages = useCallback((next: PendingPasteImage[] | ((prev: PendingPasteImage[]) => PendingPasteImage[])) => {
    setState((prev) => ({
      ...prev,
      images: typeof next === 'function' ? next(prev.images) : next,
    }))
  }, [])

  const setGalleryIndex = useCallback((next: number | null | ((cur: number | null) => number | null)) => {
    setState((prev) => ({
      ...prev,
      galleryIndex: typeof next === 'function' ? next(prev.galleryIndex) : next,
    }))
  }, [])

  const handlePaste = useCallback((e: React.ClipboardEvent, blocked: boolean) => {
    if (blocked) return
    const dt = e.clipboardData
    if (!dt) return
    const files = readClipboardFiles(dt)
    if (!files.length) return

    e.preventDefault()
    let oversizedImage = false
    const accepted: PendingPasteImage[] = []
    for (const f of files) {
      if (!isImageFile(f)) continue
      if (f.size > IMAGE_MAX_BYTES) {
        oversizedImage = true
        continue
      }
      accepted.push({ id: crypto.randomUUID(), file: f, url: URL.createObjectURL(f) })
    }
    if (oversizedImage) MessagePlugin.warning('图片过大（最大 10MB）')

    const nonImage = files.find((f) => !isImageFile(f))
    let nextFile: File | null | undefined
    if (nonImage) {
      if (nonImage.size > FILE_MAX_BYTES) {
        MessagePlugin.warning('文件过大（最大 20MB）')
      } else {
        nextFile = nonImage
      }
    }

    if (!accepted.length && nextFile === undefined) return
    setState((prev) => ({
      images: accepted.length ? [...prev.images, ...accepted] : prev.images,
      file: nextFile !== undefined ? nextFile : prev.file,
      galleryIndex: prev.galleryIndex,
    }))
  }, [])

  const flush = useCallback(
    async (
      sendImage: (file: File) => void | Promise<void>,
      sendFile: (file: File) => void | Promise<void>,
    ) => {
      const { images, file } = stateRef.current
      if (!images.length && !file) return false

      setFlushing(true)
      setState(EMPTY)
      try {
        for (const item of images) {
          try {
            await sendImage(item.file)
          } finally {
            URL.revokeObjectURL(item.url)
          }
        }
        if (file) await sendFile(file)
      } finally {
        setFlushing(false)
      }
      return true
    },
    [],
  )

  return {
    images: state.images,
    file: state.file,
    galleryIndex: state.galleryIndex,
    setGalleryIndex,
    flushing,
    setImages,
    removeImage,
    removeFile,
    clearAll,
    handlePaste,
    flush,
    hasPending: state.images.length > 0 || !!state.file,
  }
}
