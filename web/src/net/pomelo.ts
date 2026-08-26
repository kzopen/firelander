import type { Envelope } from '../types/protocol'

const PACKAGE_HANDSHAKE = 1
const PACKAGE_HANDSHAKE_ACK = 2
const PACKAGE_HEARTBEAT = 3
const PACKAGE_DATA = 4
const PACKAGE_KICK = 5
const MESSAGE_REQUEST = 0
const MESSAGE_NOTIFY = 1
const MESSAGE_RESPONSE = 2
const MESSAGE_PUSH = 3
const MESSAGE_TYPE_MASK = 0x07
const MESSAGE_DATA_COMPRESSED = 0x10

interface PendingRequest {
  resolve: (value: Envelope) => void
  reject: (reason: Error) => void
  timer: number
}

export type PushHandler = (payload: unknown) => void
export type ConnectionHandler = (connected: boolean) => void

export class PomeloClient {
  private socket: WebSocket | null = null
  private connecting: Promise<void> | null = null
  private handshakeResolve: (() => void) | null = null
  private handshakeReject: ((reason: Error) => void) | null = null
  private requestId = 0
  private readonly pending = new Map<number, PendingRequest>()
  private readonly handlers = new Map<string, Set<PushHandler>>()
  private readonly connectionHandlers = new Set<ConnectionHandler>()
  private heartbeatTimer: number | undefined
  private readonly endpoint: string

  constructor(endpoint = import.meta.env.VITE_SERVER_URL || 'ws://127.0.0.1:3250') {
    this.endpoint = endpoint
  }

  get connected(): boolean {
    return this.socket?.readyState === WebSocket.OPEN
  }

  connect(): Promise<void> {
    if (this.connected) return Promise.resolve()
    if (this.connecting) return this.connecting
    this.connecting = new Promise((resolve, reject) => {
      this.handshakeResolve = () => {
        this.connecting = null
        this.handshakeResolve = null
        this.handshakeReject = null
        this.connectionHandlers.forEach((handler) => handler(true))
        resolve()
      }
      this.handshakeReject = (reason) => {
        this.connecting = null
        this.handshakeResolve = null
        this.handshakeReject = null
        reject(reason)
      }
      const socket = new WebSocket(this.endpoint)
      socket.binaryType = 'arraybuffer'
      this.socket = socket
      // The Pomelo protocol starts with a client handshake request.
      socket.onopen = () => {
        console.debug('[FireLand][ws] open', this.endpoint)
        const handshake = new TextEncoder().encode(JSON.stringify({
          sys: { platform: 'web', libVersion: 'fireland-web', buildNumber: '1', version: '1.0' },
          user: {},
        }))
        this.sendPackage(PACKAGE_HANDSHAKE, handshake)
      }
      socket.onerror = (event) => {
        console.error('[FireLand][ws] error', event)
        this.handshakeReject?.(new Error('无法连接游戏服务器'))
      }
      socket.onclose = (event) => {
        console.warn('[FireLand][ws] close', event.code, event.reason)
        this.cleanup(new Error('连接已断开'))
        this.connectionHandlers.forEach((handler) => handler(false))
      }
      socket.onmessage = (event) => {
        console.debug('[FireLand][ws] message', event.data instanceof ArrayBuffer ? event.data.byteLength : 'non-arraybuffer')
        void this.handlePacket(event.data).catch((error) => console.error('[FireLand][ws] packet error', error))
      }
    })
    return this.connecting
  }

  disconnect(): void {
    this.socket?.close()
    this.socket = null
    this.cleanup(new Error('客户端主动断开'))
  }

  on(route: string, handler: PushHandler): () => void {
    const handlers = this.handlers.get(route) ?? new Set<PushHandler>()
    handlers.add(handler)
    this.handlers.set(route, handlers)
    return () => handlers.delete(handler)
  }

  onConnectionChange(handler: ConnectionHandler): () => void {
    this.connectionHandlers.add(handler)
    return () => this.connectionHandlers.delete(handler)
  }

  async request<T>(route: string, data: unknown, timeoutMs = 5000): Promise<Envelope<T>> {
    await this.connect()
    const id = ++this.requestId
    const body = new TextEncoder().encode(JSON.stringify(data ?? {}))
    const message = encodeMessage(id, MESSAGE_REQUEST, route, body)
    console.debug('[FireLand][ws] request', { route, id, bytes: message.byteLength })
    return new Promise<Envelope<T>>((resolve, reject) => {
      const timer = window.setTimeout(() => {
        this.pending.delete(id)
        console.error('[FireLand][ws] timeout', { route, id, pending: [...this.pending.keys()] })
        reject(new Error(`请求超时: ${route}`))
      }, timeoutMs)
      this.pending.set(id, { resolve: resolve as (value: Envelope) => void, reject, timer })
      this.sendPackage(PACKAGE_DATA, message)
    })
  }

  private async handlePacket(raw: ArrayBuffer | Blob): Promise<void> {
    if (!(raw instanceof ArrayBuffer)) {
      console.error('[FireLand][ws] ignored non-arraybuffer packet', raw)
      return
    }
    const packet = decodePackage(new Uint8Array(raw))
    if (!packet) {
      console.error('[FireLand][ws] invalid packet', { bytes: raw.byteLength })
      return
    }
    console.debug('[FireLand][ws] packet', { type: packet.type, bytes: packet.body.byteLength })
    if (packet.type === PACKAGE_HANDSHAKE) {
      const response = parseJson<{ code?: number; data?: { code?: number } }>(packet.body)
      const code = response.code ?? response.data?.code
      console.debug('[FireLand][ws] handshake', { code })
      if (code !== 200) {
        this.handshakeReject?.(new Error(`握手失败: ${code ?? 'unknown'}`))
        return
      }
      this.sendPackage(PACKAGE_HANDSHAKE_ACK, new Uint8Array())
      this.handshakeResolve?.()
      return
    }
    if (packet.type === PACKAGE_HEARTBEAT) {
      this.sendPackage(PACKAGE_HEARTBEAT, new Uint8Array())
      return
    }
    if (packet.type === PACKAGE_KICK) {
      this.cleanup(new Error('服务器已断开当前会话'))
      return
    }
    if (packet.type !== PACKAGE_DATA) return
    const message = await decodeMessage(packet.body)
    if (!message) {
      console.error('[FireLand][ws] invalid message', { bytes: packet.body.byteLength })
      return
    }
    console.debug('[FireLand][ws] decoded message', { type: message.type, id: message.id, route: message.route, bytes: message.body.byteLength })
    if (message.type === MESSAGE_RESPONSE && message.id !== undefined) {
      const pending = this.pending.get(message.id)
      if (!pending) return
      window.clearTimeout(pending.timer)
      this.pending.delete(message.id)
      try {
        const envelope = parseJson<Envelope>(message.body)
        console.debug('[FireLand][ws] response', { id: message.id, code: envelope.code, msg: envelope.msg })
        pending.resolve(envelope)
      } catch (error) {
        console.error('[FireLand][ws] response json error', error)
        pending.reject(error instanceof Error ? error : new Error('响应解析失败'))
      }
      return
    }
    if (message.type === MESSAGE_PUSH && message.route) {
      const payload = parseJson(message.body)
      this.handlers.get(message.route)?.forEach((handler) => handler(payload))
    }
  }

  private sendPackage(type: number, body: Uint8Array): void {
    if (!this.socket || this.socket.readyState !== WebSocket.OPEN) throw new Error('WebSocket 未连接')
    const packet = new Uint8Array(4 + body.length)
    packet[0] = type
    packet[1] = (body.length >>> 16) & 0xff
    packet[2] = (body.length >>> 8) & 0xff
    packet[3] = body.length & 0xff
    packet.set(body, 4)
    this.socket.send(packet)
  }

  private cleanup(reason: Error): void {
    this.handshakeReject?.(reason)
    if (this.heartbeatTimer) window.clearInterval(this.heartbeatTimer)
    this.heartbeatTimer = undefined
    this.pending.forEach(({ reject, timer }) => {
      window.clearTimeout(timer)
      reject(reason)
    })
    this.pending.clear()
  }
}

function encodeMessage(id: number, type: number, route: string, body: Uint8Array): Uint8Array {
  const routeBytes = new TextEncoder().encode(route)
  const idBytes: number[] = []
  let value = id
  do {
    idBytes.push(value & 0x7f)
    value >>>= 7
  } while (value > 0)
  const result = new Uint8Array(1 + idBytes.length + 1 + routeBytes.length + body.length)
  result[0] = type << 1
  let offset = 1
  idBytes.forEach((part, index) => {
    result[offset++] = index === idBytes.length - 1 ? part : part | 0x80
  })
  result[offset++] = routeBytes.length
  result.set(routeBytes, offset)
  offset += routeBytes.length
  result.set(body, offset)
  return result
}

function decodePackage(bytes: Uint8Array): { type: number; body: Uint8Array } | null {
  if (bytes.length < 4) return null
  const length = (bytes[1] << 16) | (bytes[2] << 8) | bytes[3]
  if (bytes.length < length + 4) return null
  return { type: bytes[0], body: bytes.slice(4, length + 4) }
}

export async function decodeMessage(bytes: Uint8Array): Promise<{ type: number; id?: number; route?: string; body: Uint8Array } | null> {
  if (bytes.length < 2) return null
  const flag = bytes[0]
  const type = (flag >> 1) & MESSAGE_TYPE_MASK
  let offset = 1
  let id: number | undefined
  if (type === MESSAGE_REQUEST || type === MESSAGE_RESPONSE) {
    id = 0
    let shift = 0
    while (offset < bytes.length) {
      const part = bytes[offset++]
      id |= (part & 0x7f) << shift
      if ((part & 0x80) === 0) break
      shift += 7
    }
  }
  let route: string | undefined
  if (type === MESSAGE_PUSH || type === MESSAGE_NOTIFY) {
    const routeLength = bytes[offset++]
    route = new TextDecoder().decode(bytes.slice(offset, offset + routeLength))
    offset += routeLength
  }
  let body = bytes.slice(offset)
  if ((flag & MESSAGE_DATA_COMPRESSED) !== 0) {
    try {
      const stream = new DecompressionStream('deflate')
      const writer = stream.writable.getWriter()
      await writer.write(body)
      await writer.close()
      body = new Uint8Array(await new Response(stream.readable).arrayBuffer())
    } catch (error) {
      console.error('[FireLand][ws] deflate decode error', error)
      return null
    }
  }
  return { type, id, route, body }
}

function parseJson<T = unknown>(bytes: Uint8Array): T {
  return JSON.parse(new TextDecoder().decode(bytes)) as T
}
