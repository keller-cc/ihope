const ADMIN_TOKEN_KEY = 'ihope_game_admin_token'

export function getAdminToken(): string | null {
  return sessionStorage.getItem(ADMIN_TOKEN_KEY)
}

export function setAdminToken(token: string | null) {
  if (token) sessionStorage.setItem(ADMIN_TOKEN_KEY, token)
  else sessionStorage.removeItem(ADMIN_TOKEN_KEY)
}

async function adminRequest<T>(path: string, init: RequestInit = {}): Promise<T> {
  const headers = new Headers(init.headers)
  if (!headers.has('Content-Type') && init.body) {
    headers.set('Content-Type', 'application/json')
  }
  const token = getAdminToken()
  if (token) headers.set('Authorization', `Bearer ${token}`)
  const res = await fetch(path, { ...init, headers })
  const data = await res.json().catch(() => ({}))
  if (!res.ok) {
    throw new Error((data as { error?: string }).error || res.statusText)
  }
  return data as T
}

export type AdminRoom = {
  id: string
  code: string
  status: string
  hostUsername: string
  maxPlayers: number
  rounds?: number
  memberCount: number
  members: string[]
  phase?: string
  voyage?: number
  ageSeconds: number
}

export type AdminManilaResult = {
  id: string
  roomCode: string
  finishedAt: string
  players: { username: string; rank: number; fortune: number }[]
}

export type AdminHouzhangResult = {
  id: string
  roomCode: string
  finishedAt: string
  players: { username: string; rank: number; score: number }[]
}

export type AdminDinoScore = {
  rank: number
  userId: string
  username: string
  score: number
  createdAt: string
}

function gamePath(game: string, suffix: string) {
  return `/api/admin/games/${game}${suffix}`
}

export const adminApi = {
  publicConfig: () =>
    fetch('/api/public/config').then(async (res) => {
      const data = await res.json().catch(() => ({}))
      if (!res.ok) throw new Error((data as { error?: string }).error || res.statusText)
      return data as { turnstile: { enabled: boolean; siteKey: string } }
    }),
  createSession: async (adminToken: string, turnstileToken = '') => {
    const headers = new Headers({
      'Content-Type': 'application/json',
      Authorization: `Bearer ${adminToken}`,
    })
    const res = await fetch('/api/admin/session', {
      method: 'POST',
      headers,
      body: JSON.stringify({ turnstileToken }),
    })
    const data = await res.json().catch(() => ({}))
    if (!res.ok) {
      const err = new Error((data as { error?: string }).error || res.statusText) as Error & {
        code?: string
      }
      err.code = (data as { error?: string }).error
      throw err
    }
    return data as { message: string }
  },
  listRooms: (game: 'manila' | 'houzhang') =>
    adminRequest<{ rooms: AdminRoom[]; maxAge: string }>(gamePath(game, '/rooms')),
  endRoom: (game: 'manila' | 'houzhang', id: string) =>
    adminRequest<{ message: string }>(gamePath(game, `/rooms/${id}/end`), { method: 'POST' }),
  listManilaResults: (limit = 50) =>
    adminRequest<{ results: AdminManilaResult[] }>(gamePath('manila', `/results?limit=${limit}`)),
  listHouzhangResults: (limit = 50) =>
    adminRequest<{ results: AdminHouzhangResult[] }>(gamePath('houzhang', `/results?limit=${limit}`)),
  listDinoLeaderboard: (limit = 100) =>
    adminRequest<{ scores: AdminDinoScore[] }>(gamePath('dino', `/leaderboard?limit=${limit}`)),
  setDinoScore: (userId: string, score: number) =>
    adminRequest<{ message: string; score: number }>(gamePath('dino', `/scores/${encodeURIComponent(userId)}`), {
      method: 'PUT',
      body: JSON.stringify({ score }),
    }),
  deleteDinoScores: (userId: string) =>
    adminRequest<{ message: string; deleted: number }>(gamePath('dino', `/scores/${encodeURIComponent(userId)}`), {
      method: 'DELETE',
    }),
}
