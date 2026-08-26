<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { client, useSessionStore } from './stores/session'
import { applyPass, applyPlay, clearRoundPlays, removePlayedCards, seatPosition, toggleCardSelection, type RoundPlays } from './game/tableState'
import type { DealState, GameOverState, HandState, MatchResult, PassState, PlayState, ReconnectState, TurnState } from './types/protocol'

const session = useSessionStore()
const mode = ref<'login' | 'register'>('login')
const account = ref('')
const password = ref('')
const nickname = ref('')
const room = ref<MatchResult | null>(null)
const deal = ref<DealState | null>(null)
const turn = ref<TurnState | null>(null)
const phase = ref<'waiting' | 'calling' | 'playing' | 'over'>('waiting')
const selectedCards = ref<number[]>([])
const lastPlay = ref<PlayState | null>(null)
const notice = ref('')
const matching = ref(false)
const gameOver = ref<GameOverState | null>(null)
const roundPlays = ref<RoundPlays>({})
const landlordSeat = ref(-1)
let reconnecting = false
let reconnectTimer: number | undefined

const cards = computed(() => deal.value?.cards ?? [])
const isLoggedIn = computed(() => session.authenticated)
const mySeat = computed(() => room.value?.seats.find((seat) => seat.uid === session.uid)?.seat ?? -1)
const myPlayer = computed(() => room.value?.seats.find((seat) => seat.uid === session.uid) ?? null)
const turnPlayer = computed(() => room.value?.seats.find((seat) => seat.seat === turn.value?.seat) ?? null)
const playPlayer = computed(() => room.value?.seats.find((seat) => seat.seat === lastPlay.value?.seat) ?? null)
const turnMessage = computed(() => {
  if (phase.value === 'calling') return turnPlayer.value?.uid === session.uid ? '轮到你叫地主' : `轮到 ${turnPlayer.value?.nickname || `座位 ${turn.value?.seat ?? 0}`} 叫地主`
  if (phase.value === 'playing') return turnPlayer.value?.uid === session.uid ? '轮到你出牌' : `轮到 ${turnPlayer.value?.nickname || `座位 ${turn.value?.seat ?? 0}`} 出牌`
  if (phase.value === 'over') return '本局结束'
  return room.value ? '等待所有玩家准备' : '尚未匹配'
})

async function submitAuth() {
  const ok = mode.value === 'login'
    ? await session.login(account.value, password.value)
    : await session.register(account.value, password.value, nickname.value)
  if (!ok) return
  notice.value = '已连接到 FireLand'
}

async function useGuest() {
  if (await session.guest()) notice.value = '游客账号已创建'
}

async function match() {
  matching.value = true
  notice.value = ''
  let queued = false
  try {
    if (!session.connected && !(await session.resume())) {
      notice.value = session.error || '登录已失效'
      return
    }
    const result = await client.request<MatchResult>('room.match', { mode: 1 })
    if (result.code !== 0) {
      notice.value = result.msg || '匹配失败'
      return
    }
    queued = true
    notice.value = '匹配请求已提交，等待其他玩家'
  } catch (error) {
    notice.value = error instanceof Error ? error.message : '匹配连接失败'
  } finally {
    if (!queued || room.value) matching.value = false
  }
}

async function ready() {
  await callRoom('room.ready', {})
}

async function callLandlord(score: number) {
  try {
    const result = await client.request('room.callLandlord', { score })
    if (result.code !== 0) notice.value = result.msg || '叫地主失败'
  } catch (error) {
    notice.value = error instanceof Error ? error.message : '叫地主失败'
  }
}

async function pass() {
  await callRoom('room.pass', {})
}

async function play() {
  if (!selectedCards.value.length) return
  await callRoom('room.play', { cards: selectedCards.value.map((index) => cards.value[index]) })
  selectedCards.value = []
}

async function callRoom(route: string, payload: unknown) {
  try {
    const result = await client.request(route, payload)
    notice.value = result.code === 0 ? '操作已提交' : result.msg || '操作失败'
  } catch (error) {
    notice.value = error instanceof Error ? error.message : '操作失败'
  }
}

function toggleCard(index: number) {
  selectedCards.value = toggleCardSelection(selectedCards.value, index)
}

function cardLabel(card: number) {
  if (card === 52) return '小王'
  if (card === 53) return '大王'
  return card === 11 ? 'J' : card === 12 ? 'Q' : card === 13 ? 'K' : card === 14 ? 'A' : card === 15 ? '2' : String(card)
}

const stopMatch = client.on('room.onMatchSuccess', (payload) => { room.value = payload as MatchResult; matching.value = false; gameOver.value = null; notice.value = '三位玩家已到齐，请准备' })
const stopDeal = client.on('room.onDeal', (payload) => { deal.value = payload as DealState; landlordSeat.value = -1; roundPlays.value = clearRoundPlays(roundPlays.value); gameOver.value = null; selectedCards.value = []; lastPlay.value = null; phase.value = 'calling' })
const stopHand = client.on('room.onHand', (payload) => {
  const data = payload as HandState
  landlordSeat.value = data.landlordSeat
  deal.value = { ...(deal.value ?? { handCounts: [] }), landlordSeat: data.landlordSeat, cards: data.cards, handCounts: deal.value?.handCounts ?? [] }
  selectedCards.value = []
})
const stopTurn = client.on('room.onTurn', (payload) => {
  const data = payload as TurnState & { phase?: string }
  turn.value = data
  if (data.phase === 'calling') phase.value = 'calling'
  if (data.phase === 'playing') phase.value = 'playing'
})
const stopPlay = client.on('room.onPlay', (payload) => {
  const data = payload as PlayState
  lastPlay.value = data
  roundPlays.value = applyPlay(roundPlays.value, data)
  if (data.seat === mySeat.value && deal.value) {
    const handCounts = [...deal.value.handCounts]
    if (mySeat.value >= 0) handCounts[mySeat.value] = data.remain
    deal.value = { ...deal.value, cards: removePlayedCards(deal.value.cards, data.cards), handCounts }
  }
  phase.value = 'playing'
})
const stopPass = client.on('room.onPass', (payload) => {
  const data = payload as PassState
  lastPlay.value = applyPass(lastPlay.value, data)
  if (data.cleared) roundPlays.value = clearRoundPlays(roundPlays.value)
  if (data.cleared) notice.value = '新一轮开始'
})
const stopGameOver = client.on('room.onGameOver', (payload) => {
  gameOver.value = payload as GameOverState
  const result = gameOver.value
  if (room.value) room.value = { ...room.value, seats: room.value.seats.map((seat) => ({ ...seat, score: result.scores[seat.seat] ?? seat.score })) }
  lastPlay.value = null
  roundPlays.value = clearRoundPlays(roundPlays.value)
  phase.value = 'over'
})
const stopCall = client.on('room.onCall', (payload) => {
  const data = payload as { seat?: number; score?: number; nextSeat?: number; landlordSeat?: number; phase?: string | number }
  phase.value = Number(data.phase) === 3 || data.phase === 'playing' ? 'playing' : 'calling'
  if (typeof data.landlordSeat === 'number' && data.landlordSeat >= 0) {
    landlordSeat.value = data.landlordSeat
    const landlord = room.value?.seats.find((player) => player.seat === data.landlordSeat)
    notice.value = `${landlord?.nickname || `座位 ${data.landlordSeat}`} 成为地主`
  } else if (typeof data.seat === 'number') {
    const caller = room.value?.seats.find((player) => player.seat === data.seat)
    notice.value = `${caller?.nickname || `座位 ${data.seat}`} 叫 ${data.score ?? 0} 分`
  }
  if (typeof data.nextSeat === 'number') turn.value = { seat: data.nextSeat, thinkTimeSec: 30 }
})

async function restoreAfterReconnect() {
  if (!session.authenticated || reconnecting) return
  reconnecting = true
  try {
    await client.connect()
    if (!(await session.resume())) return
    if (room.value) {
      const result = await client.request<ReconnectState>('room.reconnect', {})
      if (result.code !== 0 || !result.data) return
      const state = result.data
      landlordSeat.value = state.landlordSeat
      if (state.handCards.length) deal.value = { ...(deal.value ?? { landlordSeat: state.landlordSeat, handCounts: [] }), landlordSeat: state.landlordSeat, cards: state.handCards, handCounts: deal.value?.handCounts ?? [] }
      lastPlay.value = state.lastPlay ?? null
      turn.value = { seat: state.state === 2 ? state.callSeat : state.turnSeat, thinkTimeSec: 30 }
      phase.value = state.state === 2 ? 'calling' : state.state === 3 ? 'playing' : state.state === 4 ? 'over' : 'waiting'
      notice.value = '已重新连回房间'
    } else if (matching.value) {
      await client.request('room.matchCancel', {})
      matching.value = false
      notice.value = '连接中断，已退出匹配'
    }
  } catch {
    reconnectTimer = window.setTimeout(() => { void restoreAfterReconnect() }, 2000)
  } finally {
    reconnecting = false
  }
}

const stopConnection = client.onConnectionChange((connected) => {
  if (!connected && session.authenticated && (room.value || matching.value)) {
    reconnectTimer = window.setTimeout(() => { void restoreAfterReconnect() }, 500)
  }
})

onMounted(async () => {
  if (isLoggedIn.value) await session.resume()
})
onUnmounted(() => { stopMatch(); stopDeal(); stopHand(); stopTurn(); stopPlay(); stopPass(); stopGameOver(); stopCall(); stopConnection(); if (reconnectTimer) window.clearTimeout(reconnectTimer) })

async function leaveRoom() {
  try { await client.request('room.leave', {}) } catch { /* local table state still needs to reset */ }
  room.value = null
  deal.value = null
  gameOver.value = null
  lastPlay.value = null
  turn.value = null
  phase.value = 'waiting'
  selectedCards.value = []
  roundPlays.value = {}
  landlordSeat.value = -1
  notice.value = '已退出房间，可以重新匹配'
}
</script>

<template>
  <main class="app-shell">
    <header class="topbar">
      <div class="brand-mark"><span class="brand-glyph">F</span><div><strong>FIRELAND</strong><small>斗地主 · 经典场</small></div></div>
      <div v-if="isLoggedIn" class="account-bar"><span class="status-dot" :class="{ online: session.connected }"></span><span>{{ session.nickname || '玩家' }}</span><button class="text-button" @click="session.logout">退出</button></div>
    </header>

    <section v-if="!isLoggedIn" class="auth-layout">
      <div class="intro-panel"><p class="eyebrow">CLASSIC TABLE · 01</p><h1>把每一手牌，<br /><em>打成你的节奏。</em></h1><p class="intro-copy">清晰的牌桌状态，稳定的实时连接，专注于下一步出牌。</p><div class="intro-meta"><span>03</span><small>座位 · 经典斗地主</small></div></div>
      <form class="auth-card" @submit.prevent="submitAuth">
        <div class="card-heading"><div><p class="eyebrow">WELCOME BACK</p><h2>{{ mode === 'login' ? '登录牌桌' : '创建账号' }}</h2></div><span class="signal">● LIVE</span></div>
        <label v-if="mode === 'register'">昵称<input v-model="nickname" placeholder="牌桌昵称" maxlength="32" /></label>
        <label>账号<input v-model="account" placeholder="输入账号" autocomplete="username" maxlength="64" /></label>
        <label>密码<input v-model="password" type="password" placeholder="至少 6 位" autocomplete="current-password" /></label>
        <p v-if="session.error" class="error-text">{{ session.error }}</p><p v-if="notice" class="notice-text">{{ notice }}</p>
        <button class="primary-button" :disabled="session.busy">{{ session.busy ? '连接中...' : mode === 'login' ? '进入牌桌' : '创建并进入' }}<span>→</span></button>
        <button type="button" class="secondary-button" @click="useGuest">游客登录</button>
        <button type="button" class="switch-button" @click="mode = mode === 'login' ? 'register' : 'login'">{{ mode === 'login' ? '首次来玩？创建账号' : '已有账号？返回登录' }}</button>
      </form>
    </section>

    <section v-else class="table-layout">
      <div class="table-header"><div><p class="eyebrow">ROOM LOBBY</p><h1>{{ room ? `房间 ${room.roomId}` : '经典场' }}</h1></div><div class="table-actions"><span v-if="notice" class="notice-text">{{ notice }}</span><button v-if="!room" class="secondary-button" @click="match" :disabled="matching || session.busy">{{ matching ? '匹配中...' : '开始匹配' }}</button><button v-if="room && phase === 'waiting'" class="primary-button compact ready-button" @click="ready">准备 <span>→</span></button></div></div>
      <div class="game-table">
        <div class="table-grid"></div><div class="table-badge">FIRELAND <span>CLASSIC</span></div>
        <template v-for="player in room?.seats" :key="player.uid">
          <div v-if="player.uid !== session.uid" class="seat" :class="[`seat-${seatPosition(player.seat, mySeat)}`, { active: turn?.seat === player.seat }]">
            <div class="avatar">{{ player.nickname.slice(0, 1) || '?' }}</div><div><strong>{{ player.nickname || `座位 ${player.seat}` }} <span v-if="landlordSeat === player.seat" class="landlord-badge">地主</span></strong><small>{{ player.score }} 积分 · {{ turn?.seat === player.seat ? (phase === 'calling' ? '叫地主中' : '出牌中') : '已入座' }}</small><div v-if="roundPlays[player.seat]" class="round-play"><span v-for="(card, index) in roundPlays[player.seat].cards" :key="`${card}-${index}`">{{ cardLabel(card) }}</span></div></div>
          </div>
        </template>
        <div class="center-status"><span class="status-chip">{{ turnMessage }}</span><p>{{ lastPlay ? `${playPlayer?.nickname || `座位 ${lastPlay.seat}`}：${lastPlay.cards.map(cardLabel).join(' ')}` : '牌局状态将在这里显示' }}</p></div>
        <div class="hand-area" :class="{ active: turn?.seat === mySeat }"><div class="hand-player"><div class="avatar">{{ myPlayer?.nickname?.slice(0, 1) || session.nickname?.slice(0, 1) || '?' }}</div><div><strong>{{ myPlayer?.nickname || session.nickname || '玩家' }} <span v-if="landlordSeat === mySeat" class="landlord-badge">地主</span></strong><small>{{ myPlayer?.score ?? 10000 }} 积分 · {{ turn?.seat === mySeat ? turnMessage : `你的手牌 · ${cards.length} 张` }}</small><div v-if="roundPlays[mySeat]" class="round-play own-round-play"><span v-for="(card, index) in roundPlays[mySeat].cards" :key="`${card}-${index}`">{{ cardLabel(card) }}</span></div></div></div><div v-if="!cards.length" class="hand-empty">等待发牌</div><div v-else class="hand-cards"><button v-for="(card, index) in cards" :key="`${card}-${index}`" class="playing-card" :class="{ selected: selectedCards.includes(index) }" @click="toggleCard(index)"><span>{{ cardLabel(card) }}</span><small>♠</small></button></div><div v-if="phase === 'calling' && turn?.seat === mySeat" class="hand-actions"><button v-for="score in [0, 1, 2, 3]" :key="score" class="secondary-button active" @click="callLandlord(score)">{{ score === 0 ? '不叫' : `${score} 分` }}</button></div><div v-else-if="phase === 'playing' && turn?.seat === mySeat" class="hand-actions"><button class="secondary-button" @click="pass">不出</button><button class="primary-button compact" :disabled="!selectedCards.length" @click="play">出牌 <span>→</span></button></div><div v-else-if="phase === 'playing'" class="hand-actions waiting-actions"><span>{{ turnMessage }}</span></div></div>
        <div v-if="gameOver" class="game-over-panel"><strong>{{ gameOver.winnerUid === session.uid ? '本局胜利' : '本局结束' }}</strong><div class="score-results"><span v-for="player in room?.seats" :key="player.uid">{{ player.nickname }} {{ (gameOver.scoreDelta[player.seat] ?? 0) >= 0 ? '赢' : '输' }} {{ (gameOver.scoreDelta[player.seat] ?? 0) >= 0 ? '+' : '' }}{{ gameOver.scoreDelta[player.seat] ?? 0 }}</span></div><button class="primary-button compact" @click="leaveRoom">退出房间，回到匹配</button></div>
      </div>
    </section>
  </main>
</template>
