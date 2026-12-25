import { useEffect, useState } from 'react'
import { useNavigate, useSearchParams } from 'react-router-dom'
import { adoptSessionSlot, api, setToken } from '@/api'
import { clearSwitchAccount, goChatLogin } from '@/lib/sso'

export function AuthCallbackPage() {
  const [params] = useSearchParams()
  const navigate = useNavigate()
  const [error, setError] = useState('')

  useEffect(() => {
    const ticket = (params.get('ticket') || '').trim()
    const next = (params.get('state') || '/').trim() || '/'
    if (!ticket) {
      setError('缺少登录凭证')
      return
    }
    const dest = next.startsWith('/') && !next.startsWith('//') ? next : '/'
    adoptSessionSlot(dest)
    void api
      .loginWithIHope(ticket)
      .then((res) => {
        setToken(res.token)
        clearSwitchAccount()
        navigate(dest, { replace: true })
      })
      .catch(() => {
        setError('授权失败，请重新登录')
      })
  }, [params, navigate])

  if (error) {
    return (
      <div className="game-shell">
        <p>{error}</p>
        <button type="button" onClick={() => goChatLogin('/')}>
          重新登录
        </button>
      </div>
    )
  }
  return (
    <div className="game-shell">
      <p>正在进入游戏…</p>
    </div>
  )
}
