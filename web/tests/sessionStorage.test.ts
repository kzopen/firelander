import assert from 'node:assert/strict'
import test from 'node:test'
import { createSessionStorage, type SessionState } from '../src/stores/sessionStorage.ts'

class MemoryStorage implements Storage {
  private readonly values = new Map<string, string>()

  get length(): number {
    return this.values.size
  }

  clear(): void {
    this.values.clear()
  }

  getItem(key: string): string | null {
    return this.values.get(key) ?? null
  }

  key(index: number): string | null {
    return [...this.values.keys()][index] ?? null
  }

  removeItem(key: string): void {
    this.values.delete(key)
  }

  setItem(key: string, value: string): void {
    this.values.set(key, value)
  }
}

test('keeps auth state isolated between tab storage objects', () => {
  const firstTab = createSessionStorage(new MemoryStorage())
  const secondTab = createSessionStorage(new MemoryStorage())
  const firstState: SessionState = { uid: 7, token: 'token-a', nickname: 'Alice' }

  firstTab.write(firstState)

  assert.deepEqual(firstTab.read(), firstState)
  assert.deepEqual(secondTab.read(), { uid: 0, token: '', nickname: '' })
})

test('clears only the current tab state', () => {
  const storage = new MemoryStorage()
  const tab = createSessionStorage(storage)
  const state: SessionState = { uid: 8, token: 'token-b', nickname: 'Bob' }

  tab.write(state)
  tab.clear()

  assert.deepEqual(tab.read(), { uid: 0, token: '', nickname: '' })
})
