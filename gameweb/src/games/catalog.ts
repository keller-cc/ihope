/** Independent game catalog — not part of IM/chat. */
export type GameInfo = {
  id: string
  title: string
  subtitle: string
  description: string
  path: string
  status: 'playable' | 'coming'
  cover: string
}

export const GAMES: GameInfo[] = [
  {
    id: 'dinodasher',
    title: '恐龙冲刺',
    subtitle: 'Chrome 经典彩蛋',
    description:
      '控制像素风小恐龙在沙漠中奔跑，跳过仙人掌、闪避翼龙，挑战更高分。',
    path: '/dinodasher',
    status: 'playable',
    cover: 'dino',
  },
  {
    id: 'manila',
    title: '马尼拉',
    subtitle: '港口投机桌游',
    description:
      '竞拍港主、投资股份与共犯，三艘货船驶向马尼拉——骰子、海盗与保险共同决定谁成为最富有的商人。',
    path: '/manila',
    status: 'playable',
    cover: 'manila',
  },
  {
    id: 'houzhang',
    title: '后账',
    subtitle: '回合制桌游',
    description:
      '绕城走路，遇事二选一，把没完的部分挂成后账。买卖行业、转让坏账，终局按现金、份额和人情计分。',
    path: '/houzhang',
    status: 'playable',
    cover: 'houzhang',
  },
]
