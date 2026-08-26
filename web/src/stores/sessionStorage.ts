export interface SessionState {
  uid: number
  token: string
  nickname: string
}

const UID_KEY = 'fireland.uid'
const TOKEN_KEY = 'fireland.token'
const NICKNAME_KEY = 'fireland.nickname'

export function createSessionStorage(storage: Storage) {
  return {
    read(): SessionState {
      const rawUid = Number(storage.getItem(UID_KEY) || 0)
      return {
        uid: Number.isFinite(rawUid) ? rawUid : 0,
        token: storage.getItem(TOKEN_KEY) || '',
        nickname: storage.getItem(NICKNAME_KEY) || '',
      }
    },
    write(state: SessionState): void {
      storage.setItem(UID_KEY, String(state.uid))
      storage.setItem(TOKEN_KEY, state.token)
      storage.setItem(NICKNAME_KEY, state.nickname)
    },
    clear(): void {
      storage.removeItem(UID_KEY)
      storage.removeItem(TOKEN_KEY)
      storage.removeItem(NICKNAME_KEY)
    },
  }
}
