import assert from 'node:assert/strict'
import test from 'node:test'
import { applyHand, applyPass, applyPlay, clearRoundPlays, removePlayedCards, seatPosition, toggleCardSelection, type TableHand, type TablePlay, type TablePass } from '../src/game/tableState.ts'

test('places the current user at the bottom seat from any server seat', () => {
  assert.equal(seatPosition(0, 0), 2)
  assert.equal(seatPosition(1, 0), 0)
  assert.equal(seatPosition(2, 0), 1)
  assert.equal(seatPosition(0, 2), 0)
  assert.equal(seatPosition(1, 2), 1)
  assert.equal(seatPosition(2, 2), 2)
})

test('clears the displayed play only when a round ends', () => {
  const previous: TablePlay = { seat: 1, cards: [10, 10], remain: 15 }
  const ordinaryPass: TablePass = { seat: 2, cleared: false }
  const roundEndPass: TablePass = { seat: 0, cleared: true }

  assert.deepEqual(applyPass(previous, ordinaryPass), previous)
  assert.equal(applyPass(previous, roundEndPass), null)
})

test("removes the current user's played cards from the hand", () => {
  assert.deepEqual(removePlayedCards([3, 7, 7, 12], [7, 12]), [3, 7])
})

test('replaces the hand after the landlord receives the bottom cards', () => {
  const previous: TableHand = { cards: [3, 4], landlordSeat: -1 }
  const updated: TableHand = { cards: [3, 4, 52, 53], landlordSeat: 0 }

  assert.deepEqual(applyHand(previous, updated), updated)
})

test('selects duplicate cards by hand position, not by card value', () => {
  const hand = [7, 7, 12]
  const once = toggleCardSelection([], 0)
  const twice = toggleCardSelection(once, 1)
  const deselected = toggleCardSelection(twice, 0)

  assert.deepEqual(once.map((index) => hand[index]), [7])
  assert.deepEqual(twice.map((index) => hand[index]), [7, 7])
  assert.deepEqual(deselected.map((index) => hand[index]), [7])
})

test('keeps each seat\'s played cards until the round is cleared', () => {
  const first: TablePlay = { seat: 0, cards: [8], remain: 16 }
  const second: TablePlay = { seat: 1, cards: [10, 10], remain: 15 }
  const plays = applyPlay(applyPlay({}, first), second)

  assert.deepEqual(plays, { 0: first, 1: second })
  assert.deepEqual(clearRoundPlays(plays), {})
})
