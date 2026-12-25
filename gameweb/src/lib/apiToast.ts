import { MessagePlugin } from 'tdesign-react'
import { apiErrorMessage, isUnauthorizedError } from '@/api/client'

/**
 * Show API failure toast, but skip session-expiry: AuthSessionWatcher already
 * warns once via AUTH_UNAUTHORIZED_EVENT (avoids duplicate「请重新登录」).
 */
export function toastApiError(e: unknown, fallback: string) {
  if (isUnauthorizedError(e)) return
  MessagePlugin.error(apiErrorMessage(e, fallback))
}
