import { useEffect, useState } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import {
  api,
  AUTH_UNAUTHORIZED_EVENT,
  getToken,
  isUnauthorizedError,
  toastApiError,
  type HouzhangHistory,
  type HouzhangRoom,
} from '@/api'
import { goChatLogin, loginHref } from '@/lib/sso'
import './houzhang.css'

const PLAYER_OPTIONS = [2, 3, 4, 5, 6]
const MIN_ROUNDS = 5
const MAX_ROUNDS = 20

function statusLabel(status: string) {
  if (status === 'playing') return '游戏中'
  if (status === 'open') return '等待中'
  return status
}

function formatHistoryTime(iso: string) {
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return iso
  const p = (n: number) => String(n).padStart(2, '0')
  return `${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

export function HouzhangLobbyPage() {
  const navigate = useNavigate()
  const [loggedIn, setLoggedIn] = useState(() => !!getToken())
  const [rooms, setRooms] = useState<HouzhangRoom[]>([])
  const [history, setHistory] = useState<HouzhangHistory[]>([])
  const [code, setCode] = useState('')
  const [maxPlayers, setMaxPlayers] = useState(4)
  const [rounds, setRounds] = useState(10)
  const [isPrivate, setIsPrivate] = useState(false)
  const [busy, setBusy] = useState(false)

  const refresh = async () => {
    if (!getToken()) {
      setLoggedIn(false)
      setRooms([])
      setHistory([])
      return
    }
    try {
      const [roomRes, histRes] = await Promise.all([api.houzhangListRooms(), api.houzhangMyHistory(30)])
      setRooms(roomRes.rooms || [])
      setHistory(histRes.results || [])
      setLoggedIn(true)
    } catch (e) {
      if (isUnauthorizedError(e)) {
        setLoggedIn(false)
        setRooms([])
        setHistory([])
        return
      }
      toastApiError(e, '无法加载大厅数据')
    }
  }

  useEffect(() => {
    setLoggedIn(!!getToken())
    void refresh()
    const t = window.setInterval(() => void refresh(), 8000)
    const onUnauth = () => {
      setLoggedIn(false)
      setRooms([])
      setHistory([])
    }
    window.addEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
    return () => {
      window.clearInterval(t)
      window.removeEventListener(AUTH_UNAUTHORIZED_EVENT, onUnauth)
    }
  }, [])

  const create = async () => {
    if (!getToken()) {
      setLoggedIn(false)
      goChatLogin('/houzhang')
      return
    }
    setBusy(true)
    try {
      const room = await api.houzhangCreateRoom({
        private: isPrivate,
        maxPlayers,
        rounds: Math.min(MAX_ROUNDS, Math.max(MIN_ROUNDS, rounds || 10)),
      })
      navigate(`/houzhang/r/${room.code}`)
    } catch (e) {
      if (isUnauthorizedError(e)) {
        setLoggedIn(false)
        goChatLogin('/houzhang')
        return
      }
      toastApiError(e, '创建失败')
    } finally {
      setBusy(false)
    }
  }

  const join = async (c: string) => {
    if (!getToken()) {
      setLoggedIn(false)
      goChatLogin('/houzhang')
      return
    }
    const trimmed = c.trim().toLowerCase()
    if (!trimmed) return
    setBusy(true)
    try {
      const room = await api.houzhangJoinRoom(trimmed)
      navigate(`/houzhang/r/${room.code}`)
    } catch (e) {
      if (isUnauthorizedError(e)) {
        setLoggedIn(false)
        goChatLogin('/houzhang')
        return
      }
      toastApiError(e, '加入失败')
    } finally {
      setBusy(false)
    }
  }

  const publicRooms = rooms
    .filter((r) => !r.isPrivate)
    .sort((a, b) => {
      if (a.status === b.status) return a.code.localeCompare(b.code)
      if (a.status === 'open') return -1
      if (b.status === 'open') return 1
      return 0
    })

  return (
    <div className="hz-shell hz-shell--lobby">
      <header className="hz-head">
        <div>
          <p className="hz-eyebrow">回合制桌游</p>
          <h1>后账</h1>
        </div>
        <div className="hz-head-actions">
          <Link className="hz-link" to="/houzhang/rules">
            规则
          </Link>
          {!loggedIn && (
            <a className="hz-link hz-link--accent" href={loginHref('/houzhang')}>
              登录
            </a>
          )}
          <Link className="hz-link" to="/">
            返回
          </Link>
        </div>
      </header>

      <main className="hz-lobby">
        <section className="hz-panel hz-panel--create">
          <h2>创建房间</h2>
          <p className="hz-muted">自选人数和轮数，满员且全员准备后由房主开局。</p>
          <label className="hz-field">
            人数
            <select value={maxPlayers} onChange={(e) => setMaxPlayers(Number(e.target.value))}>
              {PLAYER_OPTIONS.map((n) => (
                <option key={n} value={n}>
                  {n} 人
                </option>
              ))}
            </select>
          </label>
          <label className="hz-field">
            轮数
            <input
              type="number"
              min={MIN_ROUNDS}
              max={MAX_ROUNDS}
              step={1}
              value={rounds}
              onChange={(e) => setRounds(Number(e.target.value))}
              onBlur={() => setRounds(Math.min(MAX_ROUNDS, Math.max(MIN_ROUNDS, rounds || 10)))}
            />
            <span className="hz-muted">可填 {MIN_ROUNDS} 到 {MAX_ROUNDS} 的整数</span>
          </label>
          <label className="hz-check">
            <input type="checkbox" checked={isPrivate} onChange={(e) => setIsPrivate(e.target.checked)} />
            私密房（不出现在公开列表）
          </label>
          <button type="button" className="hz-btn" disabled={busy} onClick={() => void create()}>
            创建并进入
          </button>
        </section>

        <section className="hz-panel">
          <h2>加入房间</h2>
          <div className="hz-join">
            <input
              value={code}
              onChange={(e) => setCode(e.target.value)}
              placeholder="房间码"
              maxLength={8}
            />
            <button type="button" className="hz-btn hz-btn--ghost" disabled={busy} onClick={() => void join(code)}>
              加入
            </button>
          </div>
        </section>

        <section className="hz-panel hz-panel--list">
          <div className="hz-list-head">
            <h2>公开房间</h2>
            <button type="button" className="hz-text-btn" onClick={() => void refresh()}>
              刷新
            </button>
          </div>
          {!loggedIn ? (
            <p className="hz-muted">登录后可查看并加入。</p>
          ) : publicRooms.length === 0 ? (
            <p className="hz-muted">暂无公开房间，创建一个吧。</p>
          ) : (
            <ul className="hz-room-list">
              {publicRooms.map((r) => (
                <li key={r.id}>
                  <button type="button" disabled={busy} onClick={() => void join(r.code)}>
                    <span className="hz-room-code">{r.code}</span>
                    <span>
                      {r.members.length}/{r.maxPlayers || 4} 人 · {r.rounds || 10} 轮 · {statusLabel(r.status)}
                    </span>
                  </button>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section className="hz-panel hz-panel--list">
          <div className="hz-list-head">
            <h2>我的战绩</h2>
            <button type="button" className="hz-text-btn" onClick={() => void refresh()}>
              刷新
            </button>
          </div>
          {!loggedIn ? (
            <p className="hz-muted">登录后可查看历史对局。</p>
          ) : history.length === 0 ? (
            <p className="hz-muted">还没有已结束的对局记录。</p>
          ) : (
            <ul className="hz-history-list">
              {history.map((h) => (
                <li key={h.id}>
                  <div className="hz-history-main">
                    <span className="hz-room-code">{h.roomCode || '—'}</span>
                    <span className="hz-muted">
                      {formatHistoryTime(h.finishedAt)}
                      {h.myRank ? ` · 第 ${h.myRank} 名` : ''}
                      {typeof h.myScore === 'number' ? ` · ${h.myScore} 分` : ''}
                    </span>
                  </div>
                  <p className="hz-history-rank">
                    {(h.players || []).map((p) => `#${p.rank} ${p.username}(${p.score})`).join(' · ')}
                  </p>
                </li>
              ))}
            </ul>
          )}
        </section>
      </main>
    </div>
  )
}
