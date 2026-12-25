const DEFAULT_GAME_ORIGIN = 'http://localhost:5175'

export function gameOrigin(): string {
  return (import.meta.env.VITE_GAME_ORIGIN || DEFAULT_GAME_ORIGIN).trim().replace(/\/$/, '')
}

export function isAllowedRedirectUri(raw: string): boolean {
  try {
    const u = new URL(raw)
    return u.origin === new URL(gameOrigin()).origin && u.pathname === '/auth/callback' && !u.search && !u.hash
  } catch {
    return false
  }
}

export function safeOAuthState(raw: string | null): string {
  const state = (raw || '/').trim() || '/'
  if (!state.startsWith('/') || state.startsWith('//')) return '/'
  return state
}
