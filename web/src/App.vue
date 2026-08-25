<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { client, useSessionStore } from './stores/session'
import type { DealState, MatchResult, PlayState, TurnState } from './types/protocol'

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

const cards = computed(() => deal.value?.cards ?? [3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15])
const isLoggedIn = computed(() => session.authenticated)
const mySeat = computed(() => room.value?.seats.find((seat) => seat.uid === session.uid)?.seat ?? -1)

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
  try {
    const result = await client.request<MatchResult>('room.match', { mode: 1 })
    if (result.code !== 0) {
      notice.value = result.msg || '匹配失败'
      return
    }
    notice.value = '匹配请求已提交，等待其他玩家'
  } catch (error) {
    notice.value = error instanceof Error ? error.message : '匹配连接失败'
  } finally {
    matching.value = false
  }
}

async function ready() {
  await callRoom('room.ready', {})
}

async function callLandlord(score: number) {
  await callRoom('room.callLandlord', { score })
}

async function pass() {
  await callRoom('room.pass', {})
}

async function play() {
  if (!selectedCards.value.length) return
  await callRoom('room.play', { cards: selectedCards.value })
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

function toggleCard(card: number) {
  selectedCards.value = selectedCards.value.includes(card)
    ? selectedCards.value.filter((value) => value !== card)
    : [...selectedCards.value, card]
}

function cardLabel(card: number) {
  if (card === 52) return '小王'
  if (card === 53) return '大王'
  return card === 11 ? 'J' : card === 12 ? 'Q' : card === 13 ? 'K' : card === 14 ? 'A' : card === 15 ? '2' : String(card)
}

const stopMatch = client.on('room.onMatchSuccess', (payload) => { room.value = payload as MatchResult; notice.value = '三位玩家已到齐，请准备' })
const stopDeal = client.on('room.onDeal', (payload) => { deal.value = payload as DealState; phase.value = 'calling' })
const stopTurn = client.on('room.onTurn', (payload) => {
  const data = payload as TurnState & { phase?: string }
  turn.value = data
  if (data.phase === 'calling') phase.value = 'calling'
  if (data.phase === 'playing') phase.value = 'playing'
})
const stopPlay = client.on('room.onPlay', (payload) => { lastPlay.value = payload as PlayState; phase.value = 'playing' })
const stopGameOver = client.on('room.onGameOver', () => { phase.value = 'over' })
const stopCall = client.on('room.onCall', (payload) => {
  const data = payload as { nextSeat?: number; phase?: string | number }
  phase.value = Number(data.phase) === 3 ? 'playing' : 'calling'
  if (typeof data.nextSeat === 'number') turn.value = { seat: data.nextSeat, thinkTimeSec: 30 }
})

onMounted(() => {
  if (isLoggedIn.value) client.connect().catch(() => undefined)
})
onUnmounted(() => { stopMatch(); stopDeal(); stopTurn(); stopPlay(); stopGameOver(); stopCall() })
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
      <div class="table-header"><div><p class="eyebrow">ROOM LOBBY</p><h1>{{ room ? `房间 ${room.roomId}` : '经典场' }}</h1></div><div class="table-actions"><span v-if="notice" class="notice-text">{{ notice }}</span><button v-if="!room" class="secondary-button" @click="match" :disabled="matching">{{ matching ? '匹配中...' : '开始匹配' }}</button><button v-if="room && phase === 'waiting'" class="primary-button compact" @click="ready">准备 <span>→</span></button></div></div>
      <div class="game-table">
        <div class="table-grid"></div><div class="table-badge">FIRELAND <span>CLASSIC</span></div>
        <div v-for="seat in [0, 1, 2]" :key="seat" class="seat" :class="`seat-${seat}`"><div class="avatar">{{ room?.seats?.[seat]?.nickname?.slice(0, 1) || '?' }}</div><div><strong>{{ room?.seats?.[seat]?.nickname || '等待玩家' }}</strong><small>{{ room?.seats?.[seat] ? '已入座' : '空位' }}</small></div></div>
        <div class="center-status"><span class="status-chip">{{ phase === 'calling' ? `座位 ${turn?.seat ?? 0} 叫地主` : phase === 'playing' ? `座位 ${turn?.seat ?? 0} 出牌` : phase === 'over' ? '本局结束' : room ? '等待准备' : '尚未匹配' }}</span><p>{{ lastPlay ? `上一手：座位 ${lastPlay.seat} · ${lastPlay.cards.map(cardLabel).join(' ')}` : '牌局状态将在这里显示' }}</p></div>
        <div class="hand-area"><div class="hand-cards"><button v-for="card in cards" :key="card" class="playing-card" :class="{ selected: selectedCards.includes(card) }" @click="toggleCard(card)"><span>{{ cardLabel(card) }}</span><small>♠</small></button></div><div v-if="phase === 'calling'" class="hand-actions"><button v-for="score in [0, 1, 2, 3]" :key="score" class="secondary-button" :class="{ active: turn?.seat === mySeat }" :disabled="turn?.seat !== mySeat" @click="callLandlord(score)">{{ score === 0 ? '不叫' : `${score} 分` }}</button></div><div v-else class="hand-actions"><button class="secondary-button" @click="pass">不出</button><button class="primary-button compact" :disabled="!selectedCards.length" @click="play">出牌 <span>→</span></button></div></div>
      </div>
    </section>
  </main>
</template>
