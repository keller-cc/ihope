import { getSessionSlot } from '@/api'

const DEFAULT_CHAT_ORIGIN = 'http://localhost:5174'

export function chatOrigin(): string {
  return (import.meta.env.VITE_CHAT_ORIGIN || DEFAULT_CHAT_ORIGIN).trim().replace(/\/$/, '')
}

function withSlot(path: string): string {
  const slot = getSessionSlot()
  if (!slot) return path
  const url = new URL(path, window.location.origin)
  url.searchParams.set('slot', slot)
  return `${url.pathname}${url.search}`
}

const SWITCH_KEY = 'ihope_game_switch_account'

export function markSwitchAccount() {
  sessionStorage.setItem(SWITCH_KEY, '1')
}

export function clearSwitchAccount() {
  sessionStorage.removeItem(SWITCH_KEY)
}

export function loginHref(path?: string): string {
  const next = path || `${window.location.pathname}${window.location.search}` || '/'
  const url = new URL('/oauth/authorize', chatOrigin())
  url.searchParams.set('redirect_uri', `${window.location.origin}/auth/callback`)
  url.searchParams.set('state', withSlot(next.startsWith('/') ? next : '/'))
  if (sessionStorage.getItem(SWITCH_KEY) === '1') {
    url.searchParams.set('switch', '1')
  }
  return url.toString()
}

export function goChatLogin(path?: string) {
  window.location.assign(loginHref(path))
}
