import { defineStore } from 'pinia'
import { PomeloClient } from '../net/pomelo'
import { normalizeAuthResult, type AuthResult, type Envelope, type LegacyAuthResult } from '../types/protocol'

export const client = new PomeloClient()

export const useSessionStore = defineStore('session', {
  state: () => ({
    uid: Number(localStorage.getItem('fireland.uid') || 0),
    token: localStorage.getItem('fireland.token') || '',
    nickname: localStorage.getItem('fireland.nickname') || '',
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
        localStorage.setItem('fireland.uid', String(this.uid))
        localStorage.setItem('fireland.token', this.token)
        localStorage.setItem('fireland.nickname', this.nickname)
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
      localStorage.removeItem('fireland.uid')
      localStorage.removeItem('fireland.token')
      localStorage.removeItem('fireland.nickname')
      client.disconnect()
    },
  },
})

export type AuthEnvelope = Envelope<AuthResult>
