import type {
  DinoScoreRow,
  HouzhangHistory,
  HouzhangRoom,
  ManilaMatchResult,
  ManilaRoom,
  User,
} from './types'

const DEFAULT_TOKEN_KEY = 'ihope_game_token'
const SLOT_SESSION_KEY = 'ihope_game_slot'
export const AUTH_UNAUTHORIZED_EVENT = 'ihope:unauthorized'

let unauthNotifyLocked = false

function notifyUnauthorized() {
  setToken(null)
  const toast = !unauthNotifyLocked
  if (toast) {
    unauthNotifyLocked = true
    window.setTimeout(() => {
      unauthNotifyLocked = false
    }, 2500)
  }
  window.dispatchEvent(new CustomEvent(AUTH_UNAUTHORIZED_EVENT, { detail: { toast } }))
}

export function isUnauthorizedError(e: unknown): boolean {
  if (!(e instanceof Error)) return false
  const code = ((e as Error & { code?: string }).code || e.message || '').trim()
  return code === 'unauthorized'
}

function throwApiError(res: Response, data: unknown): never {
  const body = data as { error?: string }
  const err = new Error(body.error || res.statusText) as Error & { code?: string }
  err.code = body.error
  if (err.code === 'unauthorized') notifyUnauthorized()
  throw err
}

/** 多开测试：?slot=a 与 ?slot=b 使用不同登录态；同一 slot 刷新仍保持。 */
export function getSessionSlot(): string {
  try {
    const fromUrl = new URLSearchParams(window.location.search).get('slot')?.trim()
    if (fromUrl) {
      sessionStorage.setItem(SLOT_SESSION_KEY, fromUrl)
      return fromUrl
    }
    return sessionStorage.getItem(SLOT_SESSION_KEY) || ''
  } catch {
    return ''
  }
}

export function adoptSessionSlot(path: string) {
  try {
    const slot = new URL(path, window.location.origin).searchParams.get('slot')?.trim()
    if (slot) sessionStorage.setItem(SLOT_SESSION_KEY, slot)
  } catch {
    /* ignore */
  }
}

function tokenKey(): string {
  const slot = getSessionSlot()
  return slot ? `${DEFAULT_TOKEN_KEY}__${slot}` : DEFAULT_TOKEN_KEY
}

export function getToken(): string | null {
  return localStorage.getItem(tokenKey())
}

export function setToken(token: string | null) {
  const key = tokenKey()
  if (token) localStorage.setItem(key, token)
  else localStorage.removeItem(key)
}

async function request<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  if (!headers.has('Content-Type') && init.body) headers.set('Content-Type', 'application/json')
  const token = getToken()
  if (token) headers.set('Authorization', `Bearer ${token}`)
  const res = await fetch(path, { ...init, headers })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) throwApiError(res, data)
  return data as T
}

export function apiErrorMessage(e: unknown, fallback: string): string {
  if (e instanceof Error) {
    const code = ((e as Error & { code?: string }).code || e.message || '').trim()
    if (code === 'unauthorized') return '请重新登录'
    if (code) return code
  }
  return fallback
}

export const api = {
  me: () => request<User>('/api/me'),
  patchMe: (body: { username: string }) =>
    request<User>('/api/me', {
      method: 'PATCH',
      body: JSON.stringify(body),
    }),
  uploadAvatar: async (file: File) => {
    const fd = new FormData()
    fd.append('file', file)
    const headers = new Headers()
    const token = getToken()
    if (token) headers.set('Authorization', `Bearer ${token}`)
    const res = await fetch('/api/me/avatar', { method: 'POST', headers, body: fd })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) throwApiError(res, data)
    return data as User
  },
  loginWithIHope: (ticket: string) =>
    request<{ user: User; token: string }>('/api/auth/ihope', {
      method: 'POST',
      body: JSON.stringify({ ticket }),
    }),
  dinoLeaderboard: () => request<{ scores: DinoScoreRow[] }>('/api/games/dino/leaderboard'),
  dinoSubmitScore: (score: number) =>
    request<{ best: number; improved: boolean; score: number }>('/api/games/dino/score', {
      method: 'POST',
      body: JSON.stringify({ score }),
    }),
  dinoMyBest: () => request<{ best: number }>('/api/games/dino/me'),
  manilaCreateRoom: (body?: { maxPlayers?: number; private?: boolean }) =>
    request<ManilaRoom>('/api/games/manila/rooms', {
      method: 'POST',
      body: JSON.stringify(body || {}),
    }),
  manilaListRooms: () => request<{ rooms: ManilaRoom[] }>('/api/games/manila/rooms'),
  manilaJoinRoom: (code: string) =>
    request<ManilaRoom>(`/api/games/manila/rooms/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      body: '{}',
    }),
  manilaGetRoom: (code: string) =>
    request<ManilaRoom>(`/api/games/manila/rooms/${encodeURIComponent(code)}`),
  manilaMyHistory: (limit = 30) =>
    request<{ results: ManilaMatchResult[] }>(`/api/games/manila/history?limit=${limit}`),
  houzhangCreateRoom: (body?: { private?: boolean; maxPlayers?: number; rounds?: number }) =>
    request<HouzhangRoom>('/api/games/houzhang/rooms', {
      method: 'POST',
      body: JSON.stringify(body || {}),
    }),
  houzhangListRooms: () => request<{ rooms: HouzhangRoom[] }>('/api/games/houzhang/rooms'),
  houzhangJoinRoom: (code: string) =>
    request<HouzhangRoom>(`/api/games/houzhang/rooms/${encodeURIComponent(code)}/join`, {
      method: 'POST',
      body: '{}',
    }),
  houzhangGetRoom: (code: string) =>
    request<HouzhangRoom>(`/api/games/houzhang/rooms/${encodeURIComponent(code)}`),
  houzhangMyHistory: (limit = 30) =>
    request<{ results: HouzhangHistory[] }>(`/api/games/houzhang/history?limit=${limit}`),
}
