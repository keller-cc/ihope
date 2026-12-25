import { useEffect, useState } from 'react'
import { Button, Loading, MessagePlugin } from 'tdesign-react'
import { useSearchParams } from 'react-router-dom'
import { api, getToken, setToken, type User } from '@/api'
import { Avatar } from '@/components/Avatar'
import { gameOrigin, isAllowedRedirectUri, safeOAuthState } from '@/lib/gameSso'
import { AuthPage } from './AuthPage'

export function OAuthAuthorizePage() {
  const [params, setParams] = useSearchParams()
  const redirectUri = params.get('redirect_uri') || ''
  const state = safeOAuthState(params.get('state'))
  const allowed = isAllowedRedirectUri(redirectUri)
  const [user, setUser] = useState<User | null>(null)
  const [booting, setBooting] = useState(true)
  const [busy, setBusy] = useState(false)

  useEffect(() => {
    if (!allowed) {
      setBooting(false)
      return
    }
    if (params.get('switch') === '1') {
      setToken(null)
      setUser(null)
      const next = new URLSearchParams(params)
      next.delete('switch')
      setParams(next, { replace: true })
      setBooting(false)
      return
    }
    if (!getToken()) {
      setBooting(false)
      return
    }
    void api
      .me()
      .then(setUser)
      .catch(() => {
        setToken(null)
        setUser(null)
      })
      .finally(() => setBooting(false))
  }, [allowed, params, setParams])

  const deny = () => {
    window.location.replace(`${gameOrigin()}${state}`)
  }

  const approve = async () => {
    setBusy(true)
    try {
      const { ticket } = await api.issueGameTicket()
      const dest = new URL(redirectUri)
      dest.searchParams.set('ticket', ticket)
      dest.searchParams.set('state', state)
      window.location.replace(dest.toString())
    } catch {
      MessagePlugin.error('授权失败，请稍后重试')
      setBusy(false)
    }
  }

  const switchAccount = () => {
    setToken(null)
    setUser(null)
  }

  if (!allowed) {
    return (
      <div className="im-auth">
        <div className="im-auth__card">
          <p className="im-auth__lead">授权请求无效</p>
        </div>
      </div>
    )
  }

  if (booting) {
    return (
      <div className="im-auth">
        <div className="im-auth__card">
          <div className="im-auth__loading">
            <Loading text="加载中…" />
          </div>
        </div>
      </div>
    )
  }

  if (!user) {
    return <AuthPage onAuthed={setUser} lead="登录后即可授权 IHope 游戏使用你的昵称和头像" />
  }

  return (
    <div className="im-auth">
      <div className="im-auth__card">
        <header className="im-auth__brand">
          <img className="im-auth__logo" src="/mmexport1571484547096.webp" alt="" width={72} height={72} />
          <h1 className="im-auth__title">IHope</h1>
        </header>
        <div className="im-oauth">
          <h2 className="im-auth__heading">授权 IHope 游戏</h2>
          <div className="im-oauth__account">
            <Avatar name={user.username} src={user.avatarUrl} size="lg" />
            <div>
              <strong>{user.username}</strong>
              <p>使用此账号登录游戏</p>
            </div>
          </div>
          <p className="im-oauth__scope-title">授权后，游戏将获得：</p>
          <ul className="im-oauth__scopes">
            <li>你的昵称</li>
            <li>你的头像</li>
          </ul>
          <Button size="large" theme="primary" block loading={busy} onClick={() => void approve()}>
            授权
          </Button>
          <Button size="large" variant="outline" block disabled={busy} onClick={deny}>
            取消
          </Button>
          <button type="button" className="im-auth__text-link im-oauth__switch" onClick={switchAccount}>
            使用其他账号
          </button>
        </div>
      </div>
    </div>
  )
}
