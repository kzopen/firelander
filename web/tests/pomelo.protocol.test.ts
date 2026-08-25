import assert from 'node:assert/strict'
import test from 'node:test'
import { decodeMessage } from '../src/net/pomelo.ts'
import { normalizeAuthResult } from '../src/types/protocol.ts'

test('decodes compressed response messages', async () => {
  const payload = new TextEncoder().encode(JSON.stringify({ code: 0, msg: 'ok' }))
  const compressor = new CompressionStream('deflate')
  const writer = compressor.writable.getWriter()
  await writer.write(payload)
  await writer.close()
  const compressed = new Uint8Array(await new Response(compressor.readable).arrayBuffer())
  const message = new Uint8Array(2 + compressed.length)
  message[0] = 0x14
  message[1] = 7
  message.set(compressed, 2)

  const decoded = await decodeMessage(message)

  assert.equal(decoded?.type, 2)
  assert.equal(decoded?.id, 7)
  assert.deepEqual(new Uint8Array(decoded?.body ?? []), payload)
})

test('normalizes legacy uppercase auth response fields', () => {
  assert.deepEqual(normalizeAuthResult({ UID: 7, Token: 'token', Nickname: 'Alice', Avatar: 'avatar' }), {
    uid: 7,
    token: 'token',
    nickname: 'Alice',
    avatar: 'avatar',
  })
})
