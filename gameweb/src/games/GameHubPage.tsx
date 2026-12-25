import { useEffect, useState } from 'react'
import { Link } from 'react-router-dom'
import { AUTH_UNAUTHORIZED_EVENT, api, getToken, setToken, toastApiError, type User } from '@/api'
import { GAMES, type GameInfo } from '@/games/catalog'
import { loginHref, markSwitchAccount } from '@/lib/sso'
import '@/games/game-shell.css'

function DinoCoverArt() {
  return (
    <div className="dino-cover" aria-hidden>
      <span className="dino-cover__cloud dino-cover__cloud--a" />
      <span className="dino-cover__cloud dino-cover__cloud--b" />
      <span className="dino-cover__ground" />
      <span className="dino-cover__cactus" />
      <span className="dino-cover__trex" />
    </div>
  )
}

function ManilaCoverArt() {
  return (
    <div className="manila-cover" aria-hidden>
      <svg className="manila-cover__art" viewBox="0 0 320 160" preserveAspectRatio="xMidYMid slice">
        <defs>
          <linearGradient id="manilaCoverSea" x1="0" y1="0" x2="0" y2="1">
            <stop offset="0%" stopColor="#0e7490" stopOpacity="0" />
            <stop offset="35%" stopColor="#0f766e" stopOpacity="0.55" />
            <stop offset="100%" stopColor="#134e4a" />
          </linearGradient>
          <radialGradient id="manilaCoverSun" cx="78%" cy="28%" r="35%">
            <stop offset="0%" stopColor="#fbbf24" stopOpacity="0.55" />
            <stop offset="100%" stopColor="#fbbf24" stopOpacity="0" />
          </radialGradient>
        </defs>
        <rect width="320" height="160" fill="url(#manilaCoverSun)" />
        <rect y="78" width="320" height="82" fill="url(#manilaCoverSea)" />
        <g fill="#78350f" opacity="0.92">
          <rect x="248" y="96" width="64" height="10" rx="1" />
          <rect x="256" y="106" width="6" height="28" />
          <rect x="278" y="106" width="6" height="34" />
          <rect x="298" y="106" width="6" height="24" />
        </g>
        <g className="manila-cover__boat manila-cover__boat--a" fill="#fef3c7">
          <path d="M48 108c8-2 28-4 52-2l8 6H42l6-4z" />
          <path d="M72 90v16h6V94l18-2v-4l-24 2z" fill="#fde68a" />
        </g>
        <g className="manila-cover__boat manila-cover__boat--b" fill="#fde68a" opacity="0.88">
          <path d="M150 98c6-1 20-3 38-1l5 4h-46l3-3z" />
          <path d="M168 86v12h4V88l12-1v-3l-16 2z" fill="#fef3c7" />
        </g>
        <path d="M0 90h320" stroke="rgba(255,255,255,0.12)" strokeWidth="1" fill="none" />
      </svg>
    </div>
  )
}

function GameCard({ game }: { game: GameInfo }) {
  const playable = game.status === 'playable'
  const body = (
    <>
      <div className={`game-card__cover game-card__cover--${game.cover}`}>
        {game.cover === 'dino' ? (
          <DinoCoverArt />
        ) : game.cover === 'manila' ? (
          <ManilaCoverArt />
        ) : (
          <div className={`game-card__cover-art game-card__cover-art--${game.cover}`} />
        )}
        {!playable && <span className="game-card__badge">即将上线</span>}
      </div>
      <div className="game-card__body">
        <p className="game-card__subtitle">{game.subtitle}</p>
        <h2>{game.title}</h2>
        <p className="game-card__desc">{game.description}</p>
      </div>
      <div className="game-card__footer">
        <span className={`game-card__cta${playable ? '' : ' game-card__cta--disabled'}`}>
          {playable ? '开始游玩' : '敬请期待'}
        </span>
      </div>
    </>
  )

  if (playable) {
    return (
      <Link className="game-card" to={game.path}>
        {body}
      </Link>
    )
  }

  return <div className="game-card game-card--disabled">{body}</div>
}

export function GameHubPage() {
  const [loggedIn, setLoggedIn] = useState(() => !!getToken())
  const [me, setMe] = useState<User | null>(null)
  const [editing, setEditing] = useState(false)
  const [username, setUsername] = useState('')
  const [busy, setBusy] = useState(false)
  const loginUrl = loginHref('/')

  useEffect(() => {
    setLoggedIn(!!getToken())
    const onUnauth = () => {
      setLoggedIn(false)
      setMe(null)
      setEditing(false)
    }
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
    return () => window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
  }, [])

  useEffect(() => {
    if (!getToken()) return
    void api.me().then(setMe).catch(() => setMe(null))
  }, [loggedIn])

  const openEditor = () => {
    if (!me) return
    setUsername(me.username)
    setEditing(true)
  }

  const saveName = async () => {
    setBusy(true)
    try {
      const next = await api.patchMe({ username })
      setMe(next)
      setEditing(false)
    } catch (e) {
      toastApiError(e, '保存失败')
    } finally {
      setBusy(false)
    }
  }

  const saveAvatar = async (file: File | undefined) => {
    if (!file) return
    setBusy(true)
    try {
      setMe(await api.uploadAvatar(file))
    } catch (e) {
      toastApiError(e, '头像上传失败')
    } finally {
      setBusy(false)
    }
  }

  const logout = () => {
    setToken(null)
    setMe(null)
    setLoggedIn(false)
    setEditing(false)
    markSwitchAccount()
  }

  return (
    <div className="game-shell">
      <header className="game-shell__head">
        <h1>游戏</h1>
        <div className="game-shell__head-actions">
          {loggedIn && me ? (
            <div className="game-shell__account">
              <button type="button" className="game-shell__user" onClick={openEditor}>
                {me.avatarUrl ? (
                  <img src={me.avatarUrl} alt="" />
                ) : (
                  <span className="game-shell__user-fallback">{me.username.slice(0, 1)}</span>
                )}
                <span className="game-shell__user-name">{me.username}</span>
              </button>
              <button type="button" className="game-shell__link" onClick={logout}>
                退出登录
              </button>
            </div>
          ) : (
            <a className="game-shell__link game-shell__link--accent" href={loginUrl}>
              使用 IHope 登录
            </a>
          )}
        </div>
      </header>

      <ul className="game-grid">
        {GAMES.map((g) => (
          <li key={g.id}>
            <GameCard game={g} />
          </li>
        ))}
      </ul>

      {editing && me ? (
        <div className="game-profile" role="dialog" aria-modal="true" aria-labelledby="game-profile-title">
          <div className="game-profile__card">
            <h2 id="game-profile-title">游戏资料</h2>
            <label className="game-profile__avatar">
              {me.avatarUrl ? <img src={me.avatarUrl} alt="" /> : <span>{me.username.slice(0, 1)}</span>}
              <input
                type="file"
                accept="image/png,image/jpeg,image/webp,image/gif"
                disabled={busy}
                onChange={(e) => void saveAvatar(e.target.files?.[0])}
              />
              更换头像
            </label>
            <label className="game-profile__field">
              昵称
              <input value={username} maxLength={24} onChange={(e) => setUsername(e.target.value)} />
            </label>
            <div className="game-profile__actions">
              <button type="button" className="game-shell__link" onClick={() => setEditing(false)}>
                取消
              </button>
              <button type="button" className="game-shell__link game-shell__link--accent" disabled={busy} onClick={() => void saveName()}>
                保存
              </button>
            </div>
          </div>
        </div>
      ) : null}
    </div>
  )
}
