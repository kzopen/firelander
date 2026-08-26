export interface TablePlay {
  seat: number
  cards: number[]
  remain: number
}

export interface TablePass {
  seat: number
  cleared: boolean
}

export interface TableHand {
  cards: number[]
  landlordSeat: number
}

export type RoundPlays = Record<number, TablePlay>

export function seatPosition(seat: number, currentSeat: number): 0 | 1 | 2 {
  if (seat === currentSeat) return 2
  return (seat - currentSeat + 3) % 3 === 1 ? 0 : 1
}

export function applyPass(previous: TablePlay | null, pass: TablePass): TablePlay | null {
  return pass.cleared ? null : previous
}

export function applyHand(_previous: TableHand, updated: TableHand): TableHand {
  return updated
}

export function applyPlay(previous: RoundPlays, play: TablePlay): RoundPlays {
  return { ...previous, [play.seat]: play }
}

export function clearRoundPlays(_previous: RoundPlays): RoundPlays {
  return {}
}

export function toggleCardSelection(selected: number[], index: number): number[] {
  return selected.includes(index)
    ? selected.filter((value) => value !== index)
    : [...selected, index]
}

export function removePlayedCards(hand: number[], played: number[]): number[] {
  const remaining = new Map<number, number>()
  played.forEach((card) => remaining.set(card, (remaining.get(card) ?? 0) + 1))
  return hand.filter((card) => {
    const count = remaining.get(card) ?? 0
    if (count === 0) return true
    remaining.set(card, count - 1)
    return false
  })
}
