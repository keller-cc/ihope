export const CARD_INFO: Record<string, { name: string; effect: string; tone: string }> = {
  pass: {
    name: '这锅你的',
    effect: '把自己 1 件尚未到期的坏账交给另一名玩家。对方不能拒绝。由接账玩家从牌库抽 1 张手牌。剩余回合不变，改由对方倒数。',
    tone: 'pass',
  },
  help: {
    name: '我来接盘',
    effect: '把别人 1 件尚未到期的坏账或好账接到自己面前。对方不能拒绝。接下坏账：你获得 1 人情，并从牌库抽 1 张手牌。接好账：到期由你收钱，原主获得 2 现金，不获得人情，也不抽牌。',
    tone: 'help',
  },
  force: {
    name: '倒计时加速',
    effect: '指定场上任意 1 件尚未到期的后账，剩余回合减 2。减到 0 或更低，立刻进入到期。',
    tone: 'force',
  },
  fast: {
    name: '开了疾跑',
    effect: '本次骰点加 2。',
    tone: 'fast',
  },
  slow: {
    name: '导航让你绕',
    effect: '本次可以少走，最少走 1 步，停在你选的格子。',
    tone: 'slow',
  },
  swap: {
    name: '重新抽卡',
    effect: '你弃 1 张自己的手牌，再从牌库抽 2 张手牌。',
    tone: 'swap',
  },
}

export const IND_NAME: Record<string, string> = {
  food: '餐饮',
  house: '房产',
  tech: '科技',
  show: '文娱',
}

export function tileHint(tile: {
  type: string
  street?: string
  industry?: string
  cash?: number
  renqing?: number
  draw?: number
}) {
  if (tile.type === 'gate') return '过路或停留拿 4 现金'
  if (tile.type === 'event') return `${IND_NAME[tile.street || ''] || ''}事件，二选一`
  if (tile.type === 'buy') return `可买 1 份${IND_NAME[tile.industry || ''] || ''}`
  if (tile.type === 'renqing') return `获得 ${tile.renqing || 1} 人情`
  if (tile.type === 'swap') return '可弃 1 张，从牌库抽 2 张'
  if (tile.type === 'bank') return '买卖 1 份，或结算自己 1 件后账'
  if (tile.type === 'cash') return `获得 ${tile.cash || 2} 现金`
  if (tile.type === 'risk') return '风险牌，可花人情跳过'
  if (tile.type === 'draw') return `从牌库抽 ${tile.draw || 1} 张`
  if (tile.type === 'renqing_draw') return `+${tile.renqing || 1} 人情，牌库抽 ${tile.draw || 1} 张`
  return tile.type
}

export const SEAT_TONES = ['#f97316', '#38bdf8', '#a78bfa', '#f43f5e', '#84cc16', '#facc15']
