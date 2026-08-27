import assert from 'node:assert/strict'
import test from 'node:test'

import { createSessionStorage, resolveTabStorage } from '../assets/scripts/sessionStorage.ts'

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
    return Array.from(this.values.keys())[index] ?? null
  }

  removeItem(key: string): void {
    this.values.delete(key)
  }

  setItem(key: string, value: string): void {
    this.values.set(key, value)
  }
}

test('keeps auth tokens isolated between browser tabs', () => {
  const firstTab = createSessionStorage(new MemoryStorage())
  const secondTab = createSessionStorage(new MemoryStorage())

  firstTab.writeToken('first-token')

  assert.equal(firstTab.readToken(), 'first-token')
  assert.equal(secondTab.readToken(), '')
})

test('preserves and clears auth token within one tab storage', () => {
  const storage = new MemoryStorage()
  const firstLoad = createSessionStorage(storage)

  firstLoad.writeToken('reload-token')

  const afterReload = createSessionStorage(storage)
  assert.equal(afterReload.readToken(), 'reload-token')

  afterReload.clearToken()
  assert.equal(firstLoad.readToken(), '')
})

test('prefers browser sessionStorage when it is available', () => {
  const browserTab = new MemoryStorage()
  const fallback = new MemoryStorage()
  const original = Object.getOwnPropertyDescriptor(globalThis, 'sessionStorage')

  Object.defineProperty(globalThis, 'sessionStorage', {
    configurable: true,
    value: browserTab,
  })

  try {
    const storage = createSessionStorage(resolveTabStorage(fallback))
    storage.writeToken('browser-tab-token')

    assert.equal(browserTab.getItem('fireland.session_token'), 'browser-tab-token')
    assert.equal(fallback.getItem('fireland.session_token'), null)
  } finally {
    if (original) Object.defineProperty(globalThis, 'sessionStorage', original)
    else delete (globalThis as { sessionStorage?: Storage }).sessionStorage
  }
})
