import { useCallback, useEffect, useMemo, useState } from 'react'
import { Link, useNavigate, useParams } from 'react-router-dom'
import { MessagePlugin } from 'tdesign-react'
import { api, getToken, isUnauthorizedError, toastApiError, type HouzhangRoom } from '@/api'
import { goChatLogin } from '@/lib/sso'
import { CARD_INFO, IND_NAME, SEAT_TONES, tileHint } from './cards'
import { useHouzhangSocket } from './useHouzhangSocket'
import './houzhang.css'

type Account = {
  id: number
  owner: number
  good: boolean
  cash: number
  renqing: number
  remain: number
  name: string
  due?: boolean
}

type MatchPlayer = {
  userId: string
  username: string
  seat: number
  cash: number
  renqing: number
  pos: number
  handN: number
  hand: string[]
  shares: Record<string, number>
  accounts: Account[]
  debt: number
  score?: number
  rank?: number
}

type MatchView = {
  players: MatchPlayer[]
  prices: Record<string, number>
  round: number
  rounds?: number
  turnSeat: number
  phase: string
  await?: { kind: string; seat: number; prompt: string; options?: Record<string, unknown> } | null
  log: string[]
  tiles: Array<{
    id: number
    name: string
    type: string
    street?: string
    industry?: string
    cash?: number
    renqing?: number
    draw?: number
  }>
  winnerSeat: number
}

const BOARD_POS: Array<{ col: number; row: number }> = [
  { col: 1, row: 1 },
  { col: 2, row: 1 },
  { col: 3, row: 1 },
  { col: 4, row: 1 },
  { col: 5, row: 1 },
  { col: 6, row: 1 },
  { col: 6, row: 2 },
  { col: 6, row: 3 },
  { col: 6, row: 4 },
  { col: 6, row: 5 },
  { col: 6, row: 6 },
  { col: 5, row: 6 },
  { col: 4, row: 6 },
  { col: 3, row: 6 },
  { col: 2, row: 6 },
  { col: 1, row: 6 },
  { col: 1, row: 5 },
  { col: 1, row: 4 },
  { col: 1, row: 3 },
  { col: 1, row: 2 },
]

function cardInfo(id: string) {
  return CARD_INFO[id] || { name: id, effect: '效果未登记', tone: 'plain' }
}

export function HouzhangRoomPage() {
  const { code = '' } = useParams()
  const navigate = useNavigate()
  const [room, setRoom] = useState<HouzhangRoom | null>(null)
  const [meId, setMeId] = useState('')
  const [pick, setPick] = useState('')
  const [discards, setDiscards] = useState<string[]>([])
  const [swapGive, setSwapGive] = useState('')
  const [pickIndex, setPickIndex] = useState(-1)
  const [swapIndex, setSwapIndex] = useState(-1)
  const [toSeat, setToSeat] = useState(-1)
  const [accountId, setAccountId] = useState(0)
  const [offerCash, setOfferCash] = useState(0)
  const [wantCash, setWantCash] = useState(0)
  const [offerRQ, setOfferRQ] = useState(0)
  const [wantRQ, setWantRQ] = useState(0)

  useEffect(() => {
    if (!getToken()) {
      goChatLogin(`/houzhang/r/${code}`)
      return
    }
    void api.me().then((u) => setMeId(u.id)).catch(() => goChatLogin(`/houzhang/r/${code}`))
  }, [code])

  useEffect(() => {
    if (!code || !getToken()) return
    void api.houzhangJoinRoom(code).then(setRoom).catch(async (e) => {
      if (isUnauthorizedError(e)) {
        goChatLogin(`/houzhang/r/${code}`)
        return
      }
      try {
        setRoom(await api.houzhangGetRoom(code))
      } catch (e2) {
        if (isUnauthorizedError(e2)) goChatLogin(`/houzhang/r/${code}`)
        else {
          toastApiError(e, '无法进入房间')
          navigate('/houzhang')
        }
      }
    })
  }, [code, navigate])

  const onState = useCallback((r: HouzhangRoom) => setRoom(r), [])
  const { connected, lastError, send } = useHouzhangSocket(room?.id, onState)

  useEffect(() => {
    if (lastError) MessagePlugin.warning(lastError)
  }, [lastError])

  const match = room?.match as MatchView | undefined
  const me = match?.players.find((p) => p.userId === meId)
  const awaitingMe = !!match?.await && match.players[match.await.seat]?.userId === meId
  const isHost = room?.hostUserId === meId
  const myMember = room?.members.find((m) => m.userId === meId)

  useEffect(() => {
    if (!room || !meId) return
    const seated = room.members.some((m) => m.userId === meId)
    if (room.status === 'closed' && room.status !== undefined && !room.match) {
      navigate('/houzhang')
      return
    }
    if (!seated && room.status === 'open') navigate('/houzhang')
  }, [room, meId, navigate])

  const accounts = useMemo(() => {
    const out: Account[] = []
    match?.players.forEach((p) => out.push(...(p.accounts || [])))
    return out
  }, [match])

  if (!room) return <div className="hz-shell"><p>进入房间…</p></div>

  if (room.status === 'open' || !match) {
    const maxPlayers = room.maxPlayers || 4
    const leaveRoom = () => {
      send({ type: 'leave' })
      navigate('/houzhang')
    }
    return (
      <div className="hz-shell hz-shell--lobby hz-shell--wait">
        <header className="hz-head">
          <div>
            <p className="hz-eyebrow">房间 {room.code}</p>
            <h1>候场大厅</h1>
          </div>
          <div className="hz-head-actions">
            <span>{connected ? '已同步' : '连接中…'}</span>
            <Link className="hz-link" to="/houzhang/rules">规则</Link>
            <button type="button" className="hz-link" onClick={leaveRoom}>离开</button>
          </div>
        </header>
        <section className="hz-waiting">
          <div className="hz-waiting-meta">
            <span>{room.members.length}/{maxPlayers} 人</span>
            <span>{room.rounds || 10} 轮</span>
            <span>{room.isPrivate ? '私密房' : '公开房'}</span>
          </div>
          <div className="hz-seat-stage" aria-label="座位">
            {Array.from({ length: maxPlayers }, (_, seat) => {
              const m = room.members.find((x) => x.seat === seat)
              const isMe = m?.userId === meId
              return (
                <div
                  key={seat}
                  className={`hz-pad-seat${m ? ' is-filled' : ' is-empty'}${isMe ? ' is-me' : ''}${m && m.connected === false ? ' is-away' : ''}`}
                >
                  <span className="hz-pad-seat__idx">{seat + 1}</span>
                  {m ? (
                    <>
                      <i className="hz-pad-seat__avatar" style={{ background: SEAT_TONES[seat] || '#94a3b8' }}>
                        {m.username.slice(0, 1)}
                      </i>
                      <strong className="hz-pad-seat__name">{m.username}</strong>
                      <span className="hz-pad-seat__meta">
                        {m.isHost ? '房主' : m.ready ? '已准备' : '未准备'}
                        {m.connected === false ? ' · 离线' : ''}
                      </span>
                      <div className="hz-pad-seat__acts">
                        {!isMe && myMember ? (
                          <button type="button" className="hz-text-btn" onClick={() => send({ type: 'swap_seat', seat })}>
                            交换座位
                          </button>
                        ) : null}
                        {isHost && m.userId !== meId ? (
                          <button type="button" className="hz-text-btn" onClick={() => send({ type: 'kick', userId: m.userId })}>
                            踢出
                          </button>
                        ) : null}
                      </div>
                    </>
                  ) : (
                    <button
                      type="button"
                      className="hz-pad-seat__sit"
                      disabled={!myMember}
                      onClick={() => send({ type: 'claim_seat', seat })}
                    >
                      入座
                    </button>
                  )}
                </div>
              )
            })}
          </div>
          <p className="hz-muted">空位点「入座」，他人座位点「交换座位」。房主可以改人数、轮数、公开状态，并踢出玩家。离开后若房间没人，房间会关闭。</p>
          <div className="hz-waiting-actions">
            {isHost && (
              <div className="hz-waiting-settings">
                <label className="hz-field">
                  人数上限
                  <select
                    value={maxPlayers}
                    onChange={(e) => send({ type: 'settings', maxPlayers: Number(e.target.value) })}
                  >
                    {[2, 3, 4, 5, 6].map((n) => (
                      <option key={n} value={n} disabled={n < room.members.length}>
                        {n} 人
                      </option>
                    ))}
                  </select>
                </label>
                <label className="hz-field">
                  轮数
                  <input
                    type="number"
                    min={5}
                    max={20}
                    defaultValue={room.rounds || 10}
                    key={room.rounds || 10}
                    onBlur={(e) => {
                      const n = Math.min(20, Math.max(5, Number(e.target.value) || 10))
                      e.target.value = String(n)
                      if (n !== room.rounds) send({ type: 'settings', rounds: n })
                    }}
                  />
                </label>
                <label className="hz-check">
                  <input
                    type="checkbox"
                    checked={!!room.isPrivate}
                    onChange={(e) => send({ type: 'settings', private: e.target.checked })}
                  />
                  私密房（不出现在公开列表）
                </label>
              </div>
            )}
            {!isHost && (
              <button type="button" className="hz-btn" onClick={() => send({ type: 'ready', ready: !myMember?.ready })}>
                {myMember?.ready ? '取消准备' : '准备'}
              </button>
            )}
            {isHost && (
              <button type="button" className="hz-btn" onClick={() => send({ type: 'start' })}>
                开始游戏（需满 {maxPlayers} 人，其他人已准备）
              </button>
            )}
            <p className="hz-muted">分享房间码：{room.code}</p>
          </div>
        </section>
      </div>
    )
  }

  const act = (payload: Record<string, unknown>) => send(payload)
  const others = match.players.filter((p) => p.userId !== meId)
  const playableAccounts = accounts.filter((a) => {
    if (pick === 'pass') return !a.good && !a.due && a.owner === me?.seat
    if (pick === 'help') return !a.due && a.owner !== me?.seat
    if (pick === 'force') return !a.due
    return false
  })
  const canPlay =
    !!pick &&
    ((pick === 'fast' || pick === 'slow') ||
      (pick === 'swap' && !!swapGive && swapGive !== 'swap') ||
      (pick === 'force' && accountId > 0) ||
      (pick === 'help' && accountId > 0) ||
      (pick === 'pass' && accountId > 0 && toSeat >= 0 && toSeat !== me?.seat))

  return (
    <div className="hz-shell hz-shell--play">
      <header className="hz-head">
        <div>
          <p className="hz-eyebrow">第 {match.round} / {match.rounds || room.rounds || 10} 轮 · 房间 {room.code}</p>
          <h1>后账</h1>
        </div>
        <div className="hz-head-actions">
          <span>{connected ? '已同步' : '连接中…'}</span>
          <Link className="hz-link" to="/houzhang/rules">规则</Link>
          <Link className="hz-link" to="/houzhang">大厅</Link>
        </div>
      </header>

      <div className="hz-prices">
        {Object.entries(match.prices).map(([k, v]) => (
          <span key={k}>{IND_NAME[k] || k} {v}</span>
        ))}
      </div>

      <div className="hz-play-main">
      <div className="hz-table">
        <div className="hz-table__center">
          <p>当前行动</p>
          <strong>{match.players[match.turnSeat]?.username || '—'}</strong>
          <span>{match.await?.prompt || '等待下一步'}</span>
        </div>
        <ol className="hz-board">
          {(match.tiles || []).map((t) => {
            const pos = BOARD_POS[t.id] || { col: 1, row: 1 }
            const here = match.players.filter((p) => p.pos === t.id)
            return (
              <li
                key={t.id}
                className={`hz-tile hz-tile--${t.type}${here.length ? ' is-occ' : ''}`}
                style={{ gridColumn: pos.col, gridRow: pos.row }}
              >
                <span className="hz-tile__id">{t.id}</span>
                <strong>{t.name}</strong>
                <em>{tileHint(t)}</em>
                <div className="hz-tile__pawns">
                  {here.map((p) => (
                    <span key={p.userId} style={{ background: SEAT_TONES[p.seat] || '#fff' }} title={p.username}>
                      {p.username.slice(0, 1)}
                    </span>
                  ))}
                </div>
              </li>
            )
          })}
        </ol>
      </div>

      <div className="hz-players">
        {match.players.map((p) => (
          <article key={p.userId} className={p.seat === match.turnSeat ? 'is-turn' : ''}>
            <h3>
              <i style={{ background: SEAT_TONES[p.seat] || '#94a3b8' }} />
              {p.username}
              {p.userId === meId ? ' · 我' : ''}
              {p.rank ? ` · 第${p.rank}名 ${p.score}分` : ''}
            </h3>
            <p className="hz-stats">
              <span>现金 {p.cash}</span>
              <span>人情 {p.renqing}</span>
              <span>手牌 {p.handN}</span>
              <span>欠账 {p.debt}</span>
            </p>
            <p className="hz-stats">
              <span>餐 {p.shares.food || 0}</span>
              <span>房 {p.shares.house || 0}</span>
              <span>科 {p.shares.tech || 0}</span>
              <span>娱 {p.shares.show || 0}</span>
            </p>
            <ul>
              {(p.accounts || []).map((a) => (
                <li key={a.id} className={a.good ? 'is-good' : 'is-bad'}>
                  {a.good ? '好账' : '坏账'} {a.name} · 剩 {a.remain}
                </li>
              ))}
            </ul>
          </article>
        ))}
      </div>
      </div>

      {me && (
        <section className="hz-hand">
          <h2>我的手牌</h2>
          <div className="hz-cards">
            {(me.hand || []).map((c, i) => {
              const info = cardInfo(c)
              const key = `${c}:${i}`
              const on = match.phase === 'discard' ? discards.includes(key) : pickIndex === i || swapIndex === i
              return (
                <button
                  key={key}
                  type="button"
                  className={`hz-card hz-card--${info.tone}${on ? ' is-on' : ''}`}
                  onClick={() => {
                    if (match.phase === 'discard') {
                      setDiscards((prev) => (prev.includes(key) ? prev.filter((x) => x !== key) : [...prev, key]))
                      return
                    }
                    if (pick === 'swap' && c !== 'swap') {
                      setSwapGive(c)
                      setSwapIndex(i)
                      return
                    }
                    setPick(c)
                    setPickIndex(i)
                    setSwapGive('')
                    setSwapIndex(-1)
                    setAccountId(0)
                  }}
                >
                  <span className="hz-card__kicker">手牌</span>
                  <strong>{info.name}</strong>
                  <p>{info.effect}</p>
                </button>
              )
            })}
          </div>
        </section>
      )}

      {match.await && (
        <section className="hz-await">
          <p>{match.await.prompt}</p>
          {awaitingMe && match.phase === 'discard' && (
            <button
              type="button"
              onClick={() =>
                act({
                  type: 'discard',
                  cards: discards.map((k) => k.slice(0, k.lastIndexOf(':'))),
                })
              }
            >
              弃所选牌（需弃到 5 张）
            </button>
          )}
          {awaitingMe && match.phase === 'play' && (
            <div className="hz-play">
              <button type="button" onClick={() => act({ type: 'skip_play' })}>不出牌</button>
              {pick === 'swap' && <p className="hz-muted">再点一张手牌作为弃牌。</p>}
              {(pick === 'pass' || pick === 'help' || pick === 'force') && (
                <div className="hz-choice">
                  {playableAccounts.length === 0 ? (
                    <p className="hz-muted">现在没有可指定的后账。</p>
                  ) : (
                    playableAccounts.map((a) => (
                      <button
                        key={a.id}
                        type="button"
                        className={accountId === a.id ? 'is-on' : ''}
                        onClick={() => setAccountId(a.id)}
                      >
                        {a.good ? '好账' : '坏账'} {a.name} · 剩 {a.remain}
                      </button>
                    ))
                  )}
                </div>
              )}
              {pick === 'pass' && (
                <div className="hz-choice">
                  {others.map((p) => (
                    <button
                      key={p.userId}
                      type="button"
                      className={toSeat === p.seat ? 'is-on' : ''}
                      onClick={() => setToSeat(p.seat)}
                    >
                      交给 {p.username}
                    </button>
                  ))}
                </div>
              )}
              <button
                type="button"
                disabled={!canPlay}
                onClick={() =>
                  act({
                    type: 'play',
                    card: pick,
                    discard: swapGive,
                    accountId,
                    toSeat,
                  })
                }
              >
                打出{pick ? `「${cardInfo(pick).name}」` : ''}
              </button>
            </div>
          )}
          {awaitingMe && match.phase === 'roll' && (
            <>
              <button type="button" onClick={() => act({ type: 'roll' })}>掷骰</button>
              {typeof match.await.options?.max === 'number'
                ? Array.from({ length: Number(match.await.options.max) }, (_, i) => i + 1).map((n) => (
                    <button key={n} type="button" onClick={() => act({ type: 'roll', steps: n })}>
                      走 {n} 步
                    </button>
                  ))
                : (
                  <button type="button" onClick={() => act({ type: 'roll', steps: 1 })}>只走 1 步</button>
                )}
            </>
          )}
          {awaitingMe && match.phase === 'event' && (
            <>
              <button type="button" onClick={() => act({ type: 'event', side: 'a' })}>{String(match.await.options?.a || 'A')}</button>
              <button type="button" onClick={() => act({ type: 'event', side: 'b' })}>{String(match.await.options?.b || 'B')}</button>
            </>
          )}
          {awaitingMe && match.phase === 'risk' && (
            <>
              <button type="button" onClick={() => act({ type: 'risk', skip: true })}>花人情跳过</button>
              <button type="button" onClick={() => act({ type: 'risk', card: pick })}>结算风险</button>
            </>
          )}
          {awaitingMe && (match.phase === 'buy' || match.phase === 'bank' || match.phase === 'extra_buy' || match.phase === 'force_sell' || match.phase === 'swing') && (
            <>
              {['food', 'house', 'tech', 'show'].map((ind) => (
                <button key={ind} type="button" onClick={() => act({ type: match.phase === 'force_sell' ? 'force_sell' : match.phase === 'swing' ? 'swing' : match.phase === 'extra_buy' ? 'extra_buy' : 'buy', industry: ind })}>
                  {IND_NAME[ind]}
                </button>
              ))}
              {match.phase === 'bank' && ['food', 'house', 'tech', 'show'].map((ind) => (
                <button key={`s-${ind}`} type="button" onClick={() => act({ type: 'sell', industry: ind })}>卖{IND_NAME[ind]}</button>
              ))}
              {match.phase === 'bank' && me?.accounts.map((a) => (
                <button key={a.id} type="button" onClick={() => act({ type: 'bank_due', accountId: a.id })}>到期 {a.name}</button>
              ))}
              {match.phase !== 'force_sell' && <button type="button" onClick={() => act({ type: 'skip' })}>跳过</button>}
            </>
          )}
          {awaitingMe && match.phase === 'swap_tile' && (
            <>
              <button type="button" onClick={() => act({ type: 'swap_tile', card: pick })}>弃 1 张手牌，再从牌库抽 2 张</button>
              <button type="button" onClick={() => act({ type: 'skip' })}>跳过</button>
            </>
          )}
          {awaitingMe && match.phase === 'same_tile' && (match.await.options?.seats as number[] | undefined)?.map((s) => (
            <button key={s} type="button" onClick={() => act({ type: 'same_tile', toSeat: s })}>
              与 {match.players[s]?.username || `座位 ${s}`} 各从牌库抽 1 张手牌
            </button>
          ))}
          {awaitingMe && match.phase === 'trade' && (
            <>
              <div className="hz-choice">
                {others.map((p) => (
                  <button
                    key={p.userId}
                    type="button"
                    className={toSeat === p.seat ? 'is-on' : ''}
                    onClick={() => setToSeat(p.seat)}
                  >
                    向 {p.username} 交易
                  </button>
                ))}
              </div>
              <label>给出现金 <input type="number" value={offerCash} onChange={(e) => setOfferCash(Number(e.target.value))} /></label>
              <label>索取现金 <input type="number" value={wantCash} onChange={(e) => setWantCash(Number(e.target.value))} /></label>
              <label>给出人情 <input type="number" value={offerRQ} onChange={(e) => setOfferRQ(Number(e.target.value))} /></label>
              <label>索取人情 <input type="number" value={wantRQ} onChange={(e) => setWantRQ(Number(e.target.value))} /></label>
              <button
                type="button"
                disabled={toSeat < 0 || toSeat === me?.seat}
                onClick={() =>
                  act({
                    type: 'trade',
                    toSeat,
                    offer: { cash: offerCash, renqing: offerRQ },
                    want: { cash: wantCash, renqing: wantRQ },
                  })
                }
              >
                提出交易
              </button>
              <button type="button" onClick={() => act({ type: 'skip' })}>跳过</button>
            </>
          )}
          {awaitingMe && match.phase === 'trade_reply' && (
            <>
              <button type="button" onClick={() => act({ type: 'trade_reply', accept: true })}>接受</button>
              <button type="button" onClick={() => act({ type: 'trade_reply', accept: false })}>拒绝</button>
            </>
          )}
          {awaitingMe && match.phase === 'due' && (
            <>
              <button type="button" onClick={() => act({ type: 'due', choice: 'settle' })}>立刻结算</button>
              {match.await.options?.canDelay !== false && (
                <button type="button" onClick={() => act({ type: 'due', choice: 'delay' })}>花人情拖延</button>
              )}
            </>
          )}
        </section>
      )}

      {match.phase === 'ended' && <p className="hz-end">对局结束</p>}

      <ol className="hz-log">
        {(match.log || []).slice().reverse().map((line, i) => <li key={i}>{line}</li>)}
      </ol>
    </div>
  )
}
