export interface Envelope<T = unknown> {
  code: number
  msg: string
  data?: T
}

export interface AuthResult {
  uid: number
  token: string
  nickname: string
  avatar?: string
}

export interface MatchResult {
  roomId: string
  seats: Array<{ uid: number; nickname: string; seat: number; score: number }>
  mode: number
}

export interface TurnState {
  seat: number
  thinkTimeSec?: number
  phase?: string
}

export interface PlayState {
  seat: number
  cards: number[]
  remain: number
}

export interface PassState {
  seat: number
  cleared: boolean
}

export interface GameOverState {
  winnerUid: number
  landlordSeat: number
  scoreDelta: number[]
  scores: number[]
}

export interface ReconnectState {
  roomId: string
  state: number
  seat: number
  seats: Array<{ uid: number; nickname: string; seat: number; score: number }>
  landlordSeat: number
  handCards: number[]
  lastPlay?: PlayState
  turnSeat: number
  callSeat: number
  mode: number
}

export function cardLabel(card: number): string {
  if (card === 52) return '小王'
  if (card === 53) return '大王'
  if (card === 11) return 'J'
  if (card === 12) return 'Q'
  if (card === 13) return 'K'
  if (card === 14) return 'A'
  if (card === 15) return '2'
  return String(card)
}
