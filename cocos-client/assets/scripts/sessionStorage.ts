export interface StringStorage {
  getItem(key: string): string | null
  setItem(key: string, value: string): void
  removeItem(key: string): void
}

const TOKEN_KEY = 'fireland.session_token'

export function createSessionStorage(storage: StringStorage) {
  return {
    readToken(): string {
      return storage.getItem(TOKEN_KEY) || ''
    },
    writeToken(token: string): void {
      storage.setItem(TOKEN_KEY, token)
    },
    clearToken(): void {
      storage.removeItem(TOKEN_KEY)
    },
  }
}

export function resolveTabStorage(fallbackStorage: StringStorage): StringStorage {
  const candidate = (globalThis as { sessionStorage?: StringStorage }).sessionStorage
  return candidate ?? fallbackStorage
}
