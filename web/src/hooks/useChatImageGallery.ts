import { useCallback, useEffect, useMemo, useRef, useState } from 'react'
import { api, type Message } from '@/api'
import { parseImageBody } from '@/lib/chatFormat'
import type { ViewerImage } from '@/components/chat/ImageViewer'

type Item = ViewerImage & { id: string; createdAt: string }

type Gallery = {
  items: Item[]
  index: number
  hasMoreOlder: boolean
  hasMoreNewer: boolean
}

function toItem(m: Message): Item | null {
  if (m.recalled || m.type !== 'image') return null
  const img = parseImageBody(m.body)
  if (!img) return null
  return {
    id: m.id,
    createdAt: m.createdAt,
    thumbUrl: img.thumbUrl,
    originalUrl: img.url,
  }
}

function mapItems(list: Message[]) {
  return list.map(toItem).filter((x): x is Item => !!x)
}

/** Conversation image album with bidirectional paging. */
export function useChatImageGallery(conversationId: string | undefined) {
  const [gallery, setGallery] = useState<Gallery | null>(null)
  const [oneshot, setOneshot] = useState<ViewerImage[] | null>(null)
  const [edgeBusy, setEdgeBusy] = useState(false)
  const galleryRef = useRef(gallery)
  galleryRef.current = gallery
  const busyRef = useRef(false)
  const genRef = useRef(0)

  const reset = useCallback(() => {
    genRef.current += 1
    busyRef.current = false
    setGallery(null)
    setOneshot(null)
    setEdgeBusy(false)
  }, [])

  useEffect(() => {
    reset()
  }, [conversationId, reset])

  const openOneshot = useCallback((images: ViewerImage[]) => {
    genRef.current += 1
    busyRef.current = false
    setGallery(null)
    setEdgeBusy(false)
    setOneshot(images.length ? images : null)
  }, [])

  const openFromMessage = useCallback(
    async (m: Message) => {
      if (!conversationId) return
      const seed = toItem(m)
      if (!seed) return
      const gen = ++genRef.current
      setOneshot(null)
      setGallery({ items: [seed], index: 0, hasMoreOlder: true, hasMoreNewer: true })
      busyRef.current = true
      try {
        const [olderRes, newerRes] = await Promise.all([
          api.listMessages(conversationId, { type: 'image', before: m.createdAt }),
          api.listMessages(conversationId, { type: 'image', after: m.createdAt }),
        ])
        if (gen !== genRef.current) return
        const older = mapItems(olderRes.messages)
        const newer = mapItems(newerRes.messages)
        setGallery({
          items: [...older, seed, ...newer],
          index: older.length,
          hasMoreOlder: olderRes.hasMore,
          hasMoreNewer: newerRes.hasMore,
        })
      } catch {
        if (gen !== genRef.current) return
        setGallery({ items: [seed], index: 0, hasMoreOlder: false, hasMoreNewer: false })
      } finally {
        if (gen === genRef.current) busyRef.current = false
      }
    },
    [conversationId],
  )

  const setIndex = useCallback((i: number) => {
    setGallery((g) => (g && i >= 0 && i < g.items.length ? { ...g, index: i } : g))
  }, [])

  const loadEdge = useCallback(
    async (side: 'older' | 'newer') => {
      const g0 = galleryRef.current
      if (!conversationId || !g0?.items.length || busyRef.current) return
      if (side === 'older' ? !g0.hasMoreOlder : !g0.hasMoreNewer) return
      const cursor =
        side === 'older' ? g0.items[0].createdAt : g0.items[g0.items.length - 1].createdAt
      const gen = genRef.current
      busyRef.current = true
      setEdgeBusy(true)
      try {
        const res = await api.listMessages(conversationId, {
          type: 'image',
          ...(side === 'older' ? { before: cursor } : { after: cursor }),
        })
        if (gen !== genRef.current) return
        const page = mapItems(res.messages)
        setGallery((g) => {
          if (!g) return g
          if (!page.length) {
            return side === 'older' ? { ...g, hasMoreOlder: false } : { ...g, hasMoreNewer: false }
          }
          const seen = new Set(g.items.map((x) => x.id))
          const fresh = page.filter((x) => !seen.has(x.id))
          if (!fresh.length) {
            return side === 'older'
              ? { ...g, hasMoreOlder: res.hasMore }
              : { ...g, hasMoreNewer: res.hasMore }
          }
          return side === 'older'
            ? {
                items: [...fresh, ...g.items],
                index: fresh.length - 1,
                hasMoreOlder: res.hasMore,
                hasMoreNewer: g.hasMoreNewer,
              }
            : {
                items: [...g.items, ...fresh],
                index: g.index + 1,
                hasMoreOlder: g.hasMoreOlder,
                hasMoreNewer: res.hasMore,
              }
        })
      } catch {
        /* keep window */
      } finally {
        if (gen === genRef.current) {
          busyRef.current = false
          setEdgeBusy(false)
        }
      }
    },
    [conversationId],
  )

  const images = useMemo<ViewerImage[]>(() => {
    if (oneshot) return oneshot
    return gallery?.items.map(({ thumbUrl, originalUrl }) => ({ thumbUrl, originalUrl })) ?? []
  }, [oneshot, gallery])

  return {
    open: !!oneshot || !!gallery,
    images,
    index: oneshot ? 0 : (gallery?.index ?? 0),
    hasMorePrev: !oneshot && !!gallery?.hasMoreOlder,
    hasMoreNext: !oneshot && !!gallery?.hasMoreNewer,
    edgeBusy,
    openFromMessage,
    openOneshot,
    setIndex,
    loadOlder: () => {
      void loadEdge('older')
    },
    loadNewer: () => {
      void loadEdge('newer')
    },
    close: reset,
  }
}
