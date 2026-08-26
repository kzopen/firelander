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

export interface LegacyAuthResult {
  UID?: number
  Token?: string
  Nickname?: string
  Avatar?: string
}

export function normalizeAuthResult(data: Partial<AuthResult> & LegacyAuthResult): AuthResult {
  return {
    uid: data.uid ?? data.UID ?? 0,
    token: data.token ?? data.Token ?? '',
    nickname: data.nickname ?? data.Nickname ?? '',
    avatar: data.avatar ?? data.Avatar,
  }
}

export interface MatchResult {
  roomId: string
  seats: Array<{ uid: number; nickname: string; seat: number; score: number }>
  mode: number
}

export interface DealState {
  landlordSeat: number
  cards: number[]
  handCounts: number[]
}

export interface HandState {
  landlordSeat: number
  cards: number[]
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

export interface PassState {
  seat: number
  cleared: boolean
}

export interface GameOverState {
  roomId: string
  winnerUid: number
  scoreDelta: number[]
  scores: number[]
}

export interface ReconnectState {
  roomId: string
  state: number
  seat: number
  landlordSeat: number
  handCards: number[]
  lastPlay?: PlayState
  turnSeat: number
  callSeat: number
  mode: number
}
