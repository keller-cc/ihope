import { useCallback, useEffect, useState, type ReactNode } from 'react'
import { Link } from 'react-router-dom'
import { Button, Dialog, DialogPlugin, Input, MessagePlugin, Table } from 'tdesign-react'
import {
  adminApi,
  getAdminToken,
  setAdminToken,
  type AdminDinoScore,
  type AdminHouzhangResult,
  type AdminManilaResult,
  type AdminRoom,
} from '@/api/admin'
import { TurnstileBox, loadTurnstileConfig } from '@/components/TurnstileBox'

type AdminTab = 'manila' | 'houzhang' | 'dino'

const TAB_ITEMS: { id: AdminTab; label: (n: number) => string }[] = [
  { id: 'manila', label: (n) => `马尼拉 (${n})` },
  { id: 'houzhang', label: (n) => `后账 (${n})` },
  { id: 'dino', label: (n) => `恐龙冲刺 (${n})` },
]

function formatTime(iso?: string | null): string {
  if (!iso) return '—'
  const d = new Date(iso)
  if (Number.isNaN(d.getTime())) return String(iso)
  const p = (n: number) => String(n).padStart(2, '0')
  return `${d.getFullYear()}-${p(d.getMonth() + 1)}-${p(d.getDate())} ${p(d.getHours())}:${p(d.getMinutes())}`
}

function formatDuration(seconds: number): string {
  if (!Number.isFinite(seconds) || seconds < 0) return '—'
  const h = Math.floor(seconds / 3600)
  const m = Math.floor((seconds % 3600) / 60)
  if (h > 0) return `${h}h${m}m`
  if (m > 0) return `${m}m`
  return `${seconds}s`
}

function statusLabel(status: string): string {
  if (status === 'playing') return '游戏中'
  if (status === 'open') return '等待中'
  if (status === 'closed') return '已结束'
  return status
}

function adminErrorMessage(e: unknown, fallback: string) {
  const code = e instanceof Error ? ((e as Error & { code?: string }).code || e.message) : ''
  if (code === 'unauthorized') return '管理口令不正确'
  if (code === 'turnstile required') return '请完成人机验证'
  if (code === 'turnstile failed') return '人机验证失败，请重试'
  if (code === 'rate_limited') return '尝试过于频繁，请稍后再试'
  if (code === 'admin disabled') return '管理入口未启用'
  return e instanceof Error && e.message ? e.message : fallback
}

export function AdminPage() {
  const [tokenInput, setTokenInput] = useState(getAdminToken() || '')
  const [authed, setAuthed] = useState(!!getAdminToken())
  const [turnstileToken, setTurnstileToken] = useState('')
  const [turnstileReset, setTurnstileReset] = useState(0)
  const [turnstileRequired, setTurnstileRequired] = useState(false)
  const [loading, setLoading] = useState(false)
  const [tab, setTab] = useState<AdminTab>('manila')
  const [manilaRooms, setManilaRooms] = useState<AdminRoom[]>([])
  const [manilaResults, setManilaResults] = useState<AdminManilaResult[]>([])
  const [manilaMaxAge, setManilaMaxAge] = useState('1h0m0s')
  const [hzRooms, setHzRooms] = useState<AdminRoom[]>([])
  const [hzResults, setHzResults] = useState<AdminHouzhangResult[]>([])
  const [hzMaxAge, setHzMaxAge] = useState('1h0m0s')
  const [dinoScores, setDinoScores] = useState<AdminDinoScore[]>([])
  const [dinoScoreEdit, setDinoScoreEdit] = useState<{
    userId: string
    username: string
    score: string
  } | null>(null)

  const tabCounts: Record<AdminTab, number> = {
    manila: manilaRooms.length,
    houzhang: hzRooms.length,
    dino: dinoScores.length,
  }

  const load = useCallback(async () => {
    setLoading(true)
    try {
      const [manilaLive, manilaHist, hzLive, hzHist, dinoBoard] = await Promise.all([
        adminApi.listRooms('manila'),
        adminApi.listManilaResults(50),
        adminApi.listRooms('houzhang'),
        adminApi.listHouzhangResults(50),
        adminApi.listDinoLeaderboard(200),
      ])
      setManilaRooms(manilaLive.rooms || [])
      setManilaMaxAge(manilaLive.maxAge || '1h0m0s')
      setManilaResults(manilaHist.results || [])
      setHzRooms(hzLive.rooms || [])
      setHzMaxAge(hzLive.maxAge || '1h0m0s')
      setHzResults(hzHist.results || [])
      setDinoScores(dinoBoard.scores || [])
      setAuthed(true)
    } catch (e) {
      setAuthed(false)
      MessagePlugin.error(adminErrorMessage(e, '鉴权失败或加载失败'))
    } finally {
      setLoading(false)
    }
  }, [])

  useEffect(() => {
    void loadTurnstileConfig().then((c) => setTurnstileRequired(c.enabled && !!c.siteKey))
  }, [])

  useEffect(() => {
    if (getAdminToken()) void load()
  }, [load])

  const unlock = async () => {
    const t = tokenInput.trim()
    if (!t) {
      MessagePlugin.warning('请输入 ADMIN_TOKEN')
      return
    }
    if (turnstileRequired && !turnstileToken) {
      MessagePlugin.warning('请完成人机验证')
      return
    }
    setLoading(true)
    try {
      await adminApi.createSession(t, turnstileToken)
      setAdminToken(t)
      await load()
    } catch (e) {
      setAuthed(false)
      setTurnstileToken('')
      setTurnstileReset((n) => n + 1)
      MessagePlugin.error(adminErrorMessage(e, '鉴权失败'))
    } finally {
      setLoading(false)
    }
  }

  const confirmAction = (opts: {
    header: string
    body: string
    confirm?: string
    danger?: boolean
    onOk: () => Promise<void>
    success?: string
  }) => {
    const d = DialogPlugin.confirm({
      header: opts.header,
      body: opts.body,
      theme: opts.danger ? 'danger' : 'default',
      confirmBtn: {
        content: opts.confirm || '确定',
        theme: opts.danger ? 'danger' : 'primary',
      },
      onConfirm: async () => {
        try {
          await opts.onOk()
          MessagePlugin.success(opts.success || '已完成')
          d.destroy()
          await load()
        } catch (e) {
          MessagePlugin.error(adminErrorMessage(e, '操作失败'))
        }
      },
    })
  }

  const saveDinoScore = async () => {
    if (!dinoScoreEdit) return
    const score = Number(dinoScoreEdit.score)
    if (!Number.isFinite(score) || score < 0 || !Number.isInteger(score) || score > 1_000_000) {
      MessagePlugin.warning('请输入 0–1000000 的整数分数')
      return
    }
    try {
      await adminApi.setDinoScore(dinoScoreEdit.userId, score)
      MessagePlugin.success('成绩已更新')
      setDinoScoreEdit(null)
      await load()
    } catch (e) {
      MessagePlugin.error(adminErrorMessage(e, '改分失败'))
    }
  }

  if (!authed) {
    return (
      <div className="im-auth">
        <div className="im-auth__card">
          <header className="im-auth__brand">
            <img
              className="im-auth__logo"
              src="/mmexport1571484547096.webp"
              alt=""
              width={72}
              height={72}
            />
            <h1 className="im-auth__title">IHope</h1>
          </header>
          <div className="im-auth__panel">
            <h2 className="im-auth__heading">管理入口</h2>
            <p className="im-auth__lead">输入服务器配置的 ADMIN_TOKEN 以进入。</p>
            <div className="im-auth-fields">
              <Input
                type="password"
                size="large"
                placeholder="ADMIN_TOKEN"
                value={tokenInput}
                onChange={(v) => setTokenInput(String(v))}
                onEnter={() => void unlock()}
              />
              <TurnstileBox onToken={setTurnstileToken} resetKey={turnstileReset} />
              <Button theme="primary" size="large" block loading={loading} onClick={() => void unlock()}>
                进入管理
              </Button>
              <Link className="im-auth__link-btn" to="/">
                <Button variant="outline" size="large" block>
                  返回大厅
                </Button>
              </Link>
            </div>
          </div>
        </div>
      </div>
    )
  }

  const roomColumns = (game: 'manila' | 'houzhang', title: string) => [
    { colKey: 'code', title: '房间码', width: 90, cell: ({ row }: { row: AdminRoom }) => <span className="im-admin-mono">{row.code}</span> },
    { colKey: 'status', title: '状态', width: 80, cell: ({ row }: { row: AdminRoom }) => statusLabel(row.status) },
    { colKey: 'hostUsername', title: '房主', width: 110, ellipsis: true },
    {
      colKey: 'members',
      title: '玩家',
      ellipsis: true,
      cell: ({ row }: { row: AdminRoom }) => `${row.memberCount}/${row.maxPlayers} · ${(row.members || []).join('、') || '—'}`,
    },
    ...(game === 'manila'
      ? [{
          colKey: 'phase',
          title: '阶段',
          width: 130,
          cell: ({ row }: { row: AdminRoom }) =>
            row.status === 'playing' ? `${row.phase || '—'}${row.voyage ? ` · 第${row.voyage}航` : ''}` : '—',
        }]
      : [{ colKey: 'rounds', title: '轮数', width: 70 }]),
    { colKey: 'ageSeconds', title: '存活', width: 80, cell: ({ row }: { row: AdminRoom }) => formatDuration(row.ageSeconds) },
    {
      colKey: 'op',
      title: '操作',
      width: 80,
      cell: ({ row }: { row: AdminRoom }) => (
        <div className="im-admin__ops">
          <Button
            size="small"
            theme="danger"
            variant="text"
            onClick={() =>
              confirmAction({
                header: '强制结束',
                body: `确定结束${title}房间「${row.code}」？`,
                confirm: '结束',
                danger: true,
                success: '已结束',
                onOk: () => adminApi.endRoom(game, row.id).then(() => undefined),
              })
            }
          >
            结束
          </Button>
        </div>
      ),
    },
  ]

  let panel: ReactNode = null
  if (tab === 'manila') {
    panel = (
      <>
        <div className="im-admin__toolbar">
          <p className="im-muted im-admin__hint" style={{ margin: 0, flex: 1 }}>
            进行中房间超过 {manilaMaxAge} 会自动结束。
          </p>
        </div>
        <Table
          rowKey="id"
          className="im-admin-table"
          data={manilaRooms}
          loading={loading}
          maxHeight={280}
          resizable
          tableLayout="fixed"
          empty="暂无马尼拉房间"
          columns={roomColumns('manila', '马尼拉')}
        />
        <div className="im-admin__toolbar" style={{ marginTop: 16 }}>
          <p className="im-muted im-admin__hint" style={{ margin: 0, flex: 1 }}>最近战绩</p>
        </div>
        <Table
          rowKey="id"
          className="im-admin-table"
          data={manilaResults}
          loading={loading}
          maxHeight={240}
          resizable
          tableLayout="fixed"
          empty="暂无战绩"
          columns={[
            { colKey: 'roomCode', title: '房间码', width: 90, cell: ({ row }) => <span className="im-admin-mono">{row.roomCode}</span> },
            { colKey: 'finishedAt', title: '结束时间', width: 160, cell: ({ row }) => <span className="im-admin-mono">{formatTime(row.finishedAt)}</span> },
            {
              colKey: 'players',
              title: '排名 / 财富',
              ellipsis: true,
              cell: ({ row }) =>
                (row.players || []).map((p) => `#${p.rank} ${p.username}(${p.fortune})`).join(' · ') || '—',
            },
          ]}
        />
      </>
    )
  } else if (tab === 'houzhang') {
    panel = (
      <>
        <div className="im-admin__toolbar">
          <p className="im-muted im-admin__hint" style={{ margin: 0, flex: 1 }}>
            进行中房间超过 {hzMaxAge} 会自动结束。
          </p>
        </div>
        <Table
          rowKey="id"
          className="im-admin-table"
          data={hzRooms}
          loading={loading}
          maxHeight={280}
          resizable
          tableLayout="fixed"
          empty="暂无后账房间"
          columns={roomColumns('houzhang', '后账')}
        />
        <div className="im-admin__toolbar" style={{ marginTop: 16 }}>
          <p className="im-muted im-admin__hint" style={{ margin: 0, flex: 1 }}>最近战绩</p>
        </div>
        <Table
          rowKey="id"
          className="im-admin-table"
          data={hzResults}
          loading={loading}
          maxHeight={240}
          resizable
          tableLayout="fixed"
          empty="暂无战绩"
          columns={[
            { colKey: 'roomCode', title: '房间码', width: 90, cell: ({ row }) => <span className="im-admin-mono">{row.roomCode}</span> },
            { colKey: 'finishedAt', title: '结束时间', width: 160, cell: ({ row }) => <span className="im-admin-mono">{formatTime(row.finishedAt)}</span> },
            {
              colKey: 'players',
              title: '排名 / 得分',
              ellipsis: true,
              cell: ({ row }) =>
                (row.players || []).map((p) => `#${p.rank} ${p.username}(${p.score})`).join(' · ') || '—',
            },
          ]}
        />
      </>
    )
  } else {
    panel = (
      <>
        <div className="im-admin__toolbar">
          <p className="im-muted im-admin__hint" style={{ margin: 0, flex: 1 }}>
            可修改或清除玩家最高分。
          </p>
        </div>
        <Table
          rowKey="userId"
          className="im-admin-table"
          data={dinoScores}
          loading={loading}
          maxHeight={520}
          resizable
          tableLayout="fixed"
          empty="暂无成绩"
          columns={[
            { colKey: 'rank', title: '名次', width: 70, cell: ({ row }) => `#${row.rank}` },
            { colKey: 'username', title: '用户', width: 140, ellipsis: true },
            { colKey: 'score', title: '最高分', width: 100 },
            { colKey: 'createdAt', title: '达成时间', width: 160, cell: ({ row }) => <span className="im-admin-mono">{formatTime(row.createdAt)}</span> },
            {
              colKey: 'op',
              title: '操作',
              width: 140,
              cell: ({ row }) => (
                <div className="im-admin__ops">
                  <Button
                    size="small"
                    variant="text"
                    theme="primary"
                    onClick={() =>
                      setDinoScoreEdit({ userId: row.userId, username: row.username, score: String(row.score) })
                    }
                  >
                    改分
                  </Button>
                  <Button
                    size="small"
                    theme="danger"
                    variant="text"
                    onClick={() =>
                      confirmAction({
                        header: '清除成绩',
                        body: `确定清除「${row.username}」的全部成绩？`,
                        confirm: '清除',
                        danger: true,
                        success: '已清除',
                        onOk: () => adminApi.deleteDinoScores(row.userId).then(() => undefined),
                      })
                    }
                  >
                    清除
                  </Button>
                </div>
              ),
            },
          ]}
        />
      </>
    )
  }

  return (
    <div className="im-admin">
      <div className="im-admin__frame">
        <header className="im-admin__head">
          <div className="im-admin__brand">
            <img
              className="im-admin__logo"
              src="/mmexport1571484547096.webp"
              alt=""
              width={44}
              height={44}
            />
            <div>
              <h1>管理</h1>
              <p className="im-muted">查看并结束进行中的房间，核对战绩，维护恐龙冲刺成绩。</p>
            </div>
          </div>
          <div className="im-admin__actions">
            <Button variant="outline" loading={loading} onClick={() => void load()}>
              刷新
            </Button>
            <Button
              variant="outline"
              onClick={() => {
                setAdminToken(null)
                setAuthed(false)
                setManilaRooms([])
                setManilaResults([])
                setHzRooms([])
                setHzResults([])
                setDinoScores([])
              }}
            >
              退出管理
            </Button>
            <Link to="/">
              <Button theme="primary" variant="outline">
                返回大厅
              </Button>
            </Link>
          </div>
        </header>

        <nav className="im-admin__tabs" aria-label="管理分区">
          {TAB_ITEMS.map((item) => (
            <button
              key={item.id}
              type="button"
              className={`im-admin__tab${tab === item.id ? ' is-active' : ''}`}
              onClick={() => setTab(item.id)}
            >
              {item.label(tabCounts[item.id])}
            </button>
          ))}
        </nav>

        <div className="im-admin__body">
          <div className="im-card im-admin__panel">{panel}</div>
        </div>
      </div>

      <Dialog
        visible={!!dinoScoreEdit}
        header={dinoScoreEdit ? `修改「${dinoScoreEdit.username}」的成绩` : '修改成绩'}
        onClose={() => setDinoScoreEdit(null)}
        confirmBtn="保存"
        cancelBtn="取消"
        onConfirm={() => void saveDinoScore()}
      >
        {dinoScoreEdit ? (
          <div className="im-admin__form">
            <label>
              最高分
              <Input
                type="number"
                value={dinoScoreEdit.score}
                onChange={(v) => setDinoScoreEdit((p) => (p ? { ...p, score: String(v) } : p))}
                onEnter={() => void saveDinoScore()}
              />
            </label>
          </div>
        ) : null}
      </Dialog>
    </div>
  )
}
