export type User = {
  id: string
  username: string
  avatarUrl?: string | null
}

export type DinoScoreRow = {
  rank: number
  userId: string
  username: string
  avatarUrl?: string | null
  score: number
  createdAt: string
}

export type ManilaMatchResult = {
  id: string
  roomId?: string
  roomCode: string
  finishedAt: string
  myRank?: number
  myFortune?: number
  players: { userId: string; username: string; rank: number; fortune: number }[]
}

export type ManilaWare = 'nutmeg' | 'silk' | 'ginseng' | 'jade'

export type ManilaPlayer = {
  userId: string
  username: string
  seat: number
  cash: number
  shares?: Partial<Record<ManilaWare, number>>
  publicShares?: Partial<Record<ManilaWare, number>>
  secretShares?: Partial<Record<ManilaWare, number>>
  secretCount?: number
  encumbered: Partial<Record<ManilaWare, number>>
  accomplicesLeft: number
  passedPlacement: boolean
  ready: boolean
  isHost: boolean
  connected: boolean
  fortune?: number
  rank?: number
}

export type ManilaRoom = {
  id: string
  code: string
  hostUserId: string
  status: string
  maxPlayers: number
  isPrivate: boolean
  members: ManilaPlayer[]
  firstSeat?: number
  match?: ManilaMatch | null
  joined?: boolean
}

export type ManilaMatch = {
  phase: string
  voyage: number
  players: ManilaPlayer[]
  harborMasterId?: string
  auctionHighBid: number
  auctionHighBidder?: string
  auctionPassed: string[]
  auctionTurnUserId?: string
  turnUserId?: string
  market: Partial<Record<ManilaWare, number>>
  shareSupply: Partial<Record<ManilaWare, number>>
  punts: {
    index: number
    ware: ManilaWare
    position: number
    arrived: boolean
    berth?: string
    plundered?: boolean
    die?: number
  }[]
  occupied: { slotId: string; userId: string; cost: number }[]
  placeRound: number
  moveRound: number
  maxPlaceRounds: number
  events: string[]
  pirateBoardQueue?: string[]
  pirateBoardPunts?: number[]
  pilotTurn?: string
  plunderPunts?: number[]
  settlement?: {
    userId: string
    amount: number
    kind: string
    slotId?: string
    label?: string
  }[]
  winnerUserId?: string
  version: number
  slots?: {
    id: string
    kind: string
    cost: number
    payout: number
    label: string
    puntIndex?: number
    seatIndex?: number
    ware?: ManilaWare
    pilotSize?: string
    berth?: string
    pirateRank?: number
  }[]
}

export type HouzhangMember = {
  userId: string
  username: string
  seat: number
  ready: boolean
  isHost: boolean
  connected?: boolean
}

export type HouzhangRoom = {
  id: string
  code: string
  status: string
  isPrivate: boolean
  hostUserId: string
  maxPlayers: number
  rounds: number
  members: HouzhangMember[]
  match?: Record<string, unknown>
}

export type HouzhangHistory = {
  id: string
  roomCode: string
  finishedAt: string
  myRank?: number
  myScore?: number
  players: { userId: string; username: string; rank: number; score: number; cash: number; renqing: number }[]
}
