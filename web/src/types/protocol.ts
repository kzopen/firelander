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
  seats: Array<{ uid: number; nickname: string; seat: number }>
  mode: number
}

export interface DealState {
  landlordSeat: number
  cards: number[]
  handCounts: number[]
}

export interface TurnState {
  seat: number
  thinkTimeSec: number
}

export interface PlayState {
  seat: number
  cards: number[]
  remain: number
}
