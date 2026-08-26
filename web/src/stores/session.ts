import { defineStore } from 'pinia'
import { PomeloClient } from '../net/pomelo'
import { normalizeAuthResult, type AuthResult, type Envelope, type LegacyAuthResult } from '../types/protocol'
import { createSessionStorage } from './sessionStorage'

export const client = new PomeloClient()
const tabStorage = createSessionStorage(sessionStorage)
const initialSession = tabStorage.read()

export const useSessionStore = defineStore('session', {
  state: () => ({
    uid: initialSession.uid,
    token: initialSession.token,
    nickname: initialSession.nickname,
    connected: false,
    busy: false,
    error: '',
  }),
  getters: {
    authenticated: (state) => Boolean(state.uid && state.token),
  },
  actions: {
    async login(account: string, password: string): Promise<boolean> {
      return this.authenticate('auth.login', { account, password })
    },
    async register(account: string, password: string, nickname: string): Promise<boolean> {
      return this.authenticate('auth.register', { account, password, nickname })
    },
    async guest(): Promise<boolean> {
      return this.authenticate('auth.guest', {})
    },
    async resume(): Promise<boolean> {
      if (!this.uid || !this.token) return false
      this.busy = true
      this.error = ''
      try {
        const result = await client.request<AuthResult & LegacyAuthResult>('auth.resume', { token: this.token })
        this.connected = client.connected
        if (result.code !== 0 || !result.data) {
          this.error = result.msg || '登录已失效'
          if (result.code === 1002) {
            this.uid = 0
            this.token = ''
            this.nickname = ''
            tabStorage.clear()
            client.disconnect()
          }
          return false
        }
        const auth = normalizeAuthResult(result.data)
        this.uid = auth.uid
        this.token = auth.token
        this.nickname = auth.nickname
        tabStorage.write({ uid: this.uid, token: this.token, nickname: this.nickname })
        return true
      } catch (error) {
        this.connected = false
        this.error = error instanceof Error ? error.message : '网络连接失败'
        return false
      } finally {
        this.busy = false
      }
    },
    async authenticate(route: string, payload: unknown): Promise<boolean> {
      this.busy = true
      this.error = ''
      try {
        const result = await client.request<AuthResult & LegacyAuthResult>(route, payload)
        this.connected = client.connected
        if (result.code !== 0 || !result.data) {
          this.error = result.msg || '登录失败'
          return false
        }
        const auth = normalizeAuthResult(result.data)
        this.uid = auth.uid
        this.token = auth.token
        this.nickname = auth.nickname
        tabStorage.write({ uid: this.uid, token: this.token, nickname: this.nickname })
        return true
      } catch (error) {
        this.connected = false
        this.error = error instanceof Error ? error.message : '网络连接失败'
        return false
      } finally {
        this.busy = false
      }
    },
    async logout(): Promise<void> {
      try {
        await client.request<unknown>('auth.logout', {})
      } catch {
        // Local state still needs to be cleared if the connection is gone.
      }
      this.uid = 0
      this.token = ''
      this.nickname = ''
      tabStorage.clear()
      client.disconnect()
    },
  },
})

export type AuthEnvelope = Envelope<AuthResult>
