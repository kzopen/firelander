import {
  _decorator,
  Button,
  Camera,
  Canvas,
  Color,
  Component,
  EditBox,
  Graphics,
  Label,
  Node,
  UITransform,
  Vec3,
  view,
  sys,
} from 'cc'
import { PomeloClient } from './PomeloClient'
import {
  AuthResult,
  Envelope,
  GameOverState,
  MatchResult,
  PassState,
  PlayState,
  ReconnectState,
  TurnState,
  cardLabel,
} from './protocol'
import { createSessionStorage, resolveTabStorage } from './sessionStorage'

const { ccclass, property } = _decorator

type Phase = 'login' | 'lobby' | 'waiting' | 'calling' | 'playing' | 'over'

interface Seat {
  uid: number
  nickname: string
  seat: number
  score: number
}

interface PlayRecord extends PlayState {
  cards: number[]
}

type SeatAction = { kind: 'play'; cards: number[] } | { kind: 'pass'; cleared: boolean }

type LastAction = { kind: 'play'; seat: number; cards: number[] } | { kind: 'pass'; seat: number; cleared: boolean }

@ccclass('FireLandGame')
export class FireLandGame extends Component {
  @property({ tooltip: 'Pitaya WebSocket endpoint' })
  serverUrl = 'ws://127.0.0.1:3250'

  private client!: PomeloClient
  private uiRoot!: Node
  private notice!: Label
  private auth: AuthResult | null = null
  private room: MatchResult | null = null
  private phase: Phase = 'login'
  private hand: number[] = []
  private selected: number[] = []
  private turn: TurnState | null = null
  private landlordSeat = -1
  private plays: Record<number, PlayRecord> = {}
  private seatActions: Record<number, SeatAction> = {}
  private lastAction: LastAction | null = null
  private gameOver: GameOverState | null = null
  private noticeText = ''
  private accountEdit: EditBox | null = null
  private passwordEdit: EditBox | null = null
  private nicknameEdit: EditBox | null = null
  private registerMode = false
  private readonly tabStorage = createSessionStorage(resolveTabStorage(sys.localStorage))

  onLoad(): void {
    this.createRuntimeCanvas()
    this.client = new PomeloClient(this.serverUrl)
    this.bindPushes()
    this.renderLogin()
    const token = this.tabStorage.readToken()
    if (token) void this.resume(token)
  }

  onDestroy(): void {
    this.client?.disconnect()
  }

  private createRuntimeCanvas(): void {
    const canvasNode = this.node.parent ?? this.node
    this.uiRoot = new Node('RuntimeUI')
    canvasNode.addChild(this.uiRoot)
    if (!canvasNode.getComponent(Canvas)) canvasNode.addComponent(Canvas)
    if (!canvasNode.getComponent(UITransform)) canvasNode.addComponent(UITransform)
    if (!this.node.scene?.getComponentInChildren(Camera)) {
      const cameraNode = new Node('Main Camera')
      const camera = cameraNode.addComponent(Camera)
      camera.clearColor = new Color(7, 12, 24, 255)
      this.node.scene?.addChild(cameraNode)
    }
  }

  private bindPushes(): void {
    this.client.on('room.onMatchSuccess', (payload) => {
      this.room = payload as MatchResult
      this.phase = 'waiting'
      this.gameOver = null
      this.plays = {}
      this.seatActions = {}
      this.lastAction = null
      this.setNotice('三位玩家已到齐，请准备')
      this.renderTable()
    })
    this.client.on('room.onDeal', (payload) => {
      const data = payload as { cards?: number[]; landlordSeat?: number }
      this.hand = [...(data.cards ?? [])]
      this.landlordSeat = data.landlordSeat ?? -1
      this.selected = []
      this.plays = {}
      this.seatActions = {}
      this.lastAction = null
      this.gameOver = null
      this.phase = 'calling'
      this.setNotice('发牌完成，等待叫地主')
      this.renderTable()
    })
    this.client.on('room.onHand', (payload) => {
      const data = payload as { cards?: number[]; landlordSeat?: number }
      this.hand = [...(data.cards ?? this.hand)]
      this.landlordSeat = data.landlordSeat ?? this.landlordSeat
      this.selected = []
      this.phase = 'playing'
      this.renderTable()
    })
    this.client.on('room.onTurn', (payload) => {
      this.turn = payload as TurnState
      if (this.turn.phase === 'calling') this.phase = 'calling'
      if (this.turn.phase === 'playing') this.phase = 'playing'
      this.setNotice(this.turnText())
      this.renderTable()
    })
    this.client.on('room.onCall', (payload) => {
      const data = payload as { seat?: number; score?: number; nextSeat?: number; landlordSeat?: number; phase?: string | number }
      if (typeof data.landlordSeat === 'number') this.landlordSeat = data.landlordSeat
      if (typeof data.nextSeat === 'number') {
        const phase = data.phase === 3 || data.phase === 'playing' ? 'playing' : 'calling'
        this.turn = { seat: data.nextSeat, thinkTimeSec: 30, phase }
        this.phase = phase
      }
      if (typeof data.seat === 'number') {
        this.setNotice(`${this.playerLabel(data.seat)} ${data.score === 0 ? '不叫' : `叫 ${data.score ?? 0} 分`}`)
      }
      this.renderTable()
    })
    this.client.on('room.onPlay', (payload) => {
      const data = payload as PlayRecord
      this.plays[data.seat] = data
      if (this.lastAction?.kind === 'pass' && this.lastAction.cleared) this.seatActions = {}
      this.seatActions[data.seat] = { kind: 'play', cards: [...data.cards] }
      this.lastAction = { kind: 'play', seat: data.seat, cards: [...data.cards] }
      if (data.seat === this.mySeat) {
        this.hand = removeCards(this.hand, data.cards)
        this.selected = []
      }
      this.phase = 'playing'
      this.setNotice(`${this.playerLabel(data.seat)} 出牌`)
      this.renderTable()
    })
    this.client.on('room.onPass', (payload) => {
      const data = payload as PassState
      if (data.cleared) {
        this.plays = {}
        this.seatActions = {}
      }
      this.seatActions[data.seat] = { kind: 'pass', cleared: data.cleared }
      this.lastAction = { kind: 'pass', seat: data.seat, cleared: data.cleared }
      this.setNotice(`${this.playerLabel(data.seat)} 不出${data.cleared ? '，新一轮重新出牌' : ''}`)
      this.renderTable()
    })
    this.client.on('room.onGameOver', (payload) => {
      this.gameOver = payload as GameOverState
      this.phase = 'over'
      this.renderTable()
    })
    this.client.on('room.onLeave', () => {
      this.room = null
      this.plays = {}
      this.seatActions = {}
      this.lastAction = null
      this.phase = 'lobby'
      this.renderLobby()
    })
  }

  private get mySeat(): number {
    if (!this.room || !this.auth) return -1
    return this.room.seats.find((seat) => seat.uid === this.auth?.uid)?.seat ?? -1
  }

  private get visibleSize(): { width: number; height: number } {
    const size = view.getVisibleSize()
    return { width: Math.max(size.width, 720), height: Math.max(size.height, 420) }
  }

  private clearUI(): void {
    this.uiRoot.removeAllChildren()
    this.notice = null as unknown as Label
    this.accountEdit = null
    this.passwordEdit = null
    this.nicknameEdit = null
  }

  private renderLogin(): void {
    this.clearUI()
    this.phase = 'login'
    const { width, height } = this.visibleSize
    this.addPanel(this.uiRoot, width, height, new Color(7, 12, 24, 255), 0)
    const left = this.addPanel(this.uiRoot, width * 0.54, height, new Color(14, 31, 46, 255), 0)
    left.setPosition(new Vec3(-width * 0.23, 0, 0))
    this.addLabel(left, 'FIRELAND', 44, new Color(232, 183, 88), new Vec3(-width * 0.12, 120, 0))
    this.addLabel(left, '经典斗地主', 22, new Color(170, 190, 205), new Vec3(-width * 0.12, 72, 0))
    this.addLabel(left, '把每一手牌，打成你的节奏。', 26, Color.WHITE, new Vec3(-width * 0.12, -30, 0))
    this.addLabel(left, '清晰的牌桌状态，稳定的实时连接，专注于下一步出牌。', 15, new Color(165, 181, 194), new Vec3(-width * 0.12, -76, 0))

    const cardHeight = Math.min(this.registerMode ? 430 : 400, height - 28)
    const card = this.addPanel(this.uiRoot, 380, cardHeight, new Color(20, 28, 42, 255), 18)
    card.setPosition(new Vec3(width * 0.26, 0, 0))
    this.addLabel(card, this.registerMode ? '创建账号' : '登录牌桌', 28, Color.WHITE, new Vec3(0, cardHeight / 2 - 62, 0))
    this.addLabel(card, 'FIRELAND ONLINE', 12, new Color(232, 183, 88), new Vec3(0, cardHeight / 2 - 96, 0))
    if (this.registerMode) this.nicknameEdit = this.addEdit(card, '牌桌昵称', new Vec3(0, 68, 0))
    this.accountEdit = this.addEdit(card, '账号', new Vec3(0, this.registerMode ? 8 : 38, 0))
    this.passwordEdit = this.addEdit(card, '密码', new Vec3(0, this.registerMode ? -52 : -28, 0))
    this.addButton(card, this.registerMode ? '创建并进入' : '进入牌桌', 280, 46, new Vec3(0, this.registerMode ? -106 : -92), () => void this.submitAuth())
    this.addButton(card, '游客登录', 280, 38, new Vec3(0, this.registerMode ? -150 : -136), () => void this.guest(), new Color(53, 67, 84, 255))
    this.addButton(card, this.registerMode ? '已有账号？返回登录' : '首次来玩？创建账号', 280, 32, new Vec3(0, this.registerMode ? -188 : -174), () => {
      this.registerMode = !this.registerMode
      this.renderLogin()
    }, new Color(32, 41, 56, 255), new Color(177, 190, 205))
    this.notice = this.addLabel(this.uiRoot, this.noticeText, 15, new Color(255, 180, 112), new Vec3(width * 0.26, -cardHeight / 2 - 28, 0))
  }

  private renderLobby(): void {
    this.clearUI()
    const { width, height } = this.visibleSize
    this.addPanel(this.uiRoot, width, height, new Color(7, 12, 24, 255), 0)
    this.addLabel(this.uiRoot, 'FIRELAND', 26, new Color(232, 183, 88), new Vec3(-width / 2 + 90, height / 2 - 54, 0))
    this.addLabel(this.uiRoot, this.auth?.nickname || '玩家', 16, new Color(200, 210, 220), new Vec3(width / 2 - 90, height / 2 - 54, 0))
    const panel = this.addPanel(this.uiRoot, 530, 300, new Color(14, 31, 46, 255), 22)
    this.addLabel(panel, '经典场', 38, Color.WHITE, new Vec3(0, 75, 0))
    this.addLabel(panel, '3 人匹配 · 实时牌局 · 经典规则', 16, new Color(164, 182, 194), new Vec3(0, 28, 0))
    this.addButton(panel, '开始匹配', 260, 54, new Vec3(0, -55), () => void this.match())
    this.addLabel(panel, this.noticeText || '准备开始一局游戏', 14, new Color(232, 183, 88), new Vec3(0, -110, 0))
    this.addButton(this.uiRoot, '退出登录', 130, 38, new Vec3(width / 2 - 88, -height / 2 + 42), () => this.logout(), new Color(38, 47, 62, 255))
    this.notice = this.addLabel(this.uiRoot, this.noticeText, 15, new Color(255, 180, 112), new Vec3(0, -height / 2 + 84, 0))
  }

  private renderTable(): void {
    this.clearUI()
    const { width, height } = this.visibleSize
    this.addPanel(this.uiRoot, width, height, new Color(7, 12, 24, 255), 0)
    this.addLabel(this.uiRoot, `房间 ${this.room?.roomId || '等待中'}`, 24, Color.WHITE, new Vec3(-width / 2 + 104, height / 2 - 46, 0))
    this.addLabel(this.uiRoot, this.auth?.nickname || '玩家', 16, new Color(200, 210, 220), new Vec3(width / 2 - 86, height / 2 - 46, 0))
    const table = this.addPanel(this.uiRoot, Math.min(width - 90, 1110), Math.min(height - 160, 560), new Color(16, 82, 66, 255), 42)
    this.drawTableLines(table, Math.min(width - 90, 1110), Math.min(height - 160, 560))
    this.addLabel(table, 'FIRELAND  CLASSIC', 15, new Color(190, 218, 197), new Vec3(0, 205, 0))
    this.renderPlayers(table)
    if (this.phase !== 'over') this.renderCenterStatus(table)
    if (this.phase !== 'over') this.renderHand(table)
    this.renderTableActions(table)
    this.notice = this.addLabel(this.uiRoot, this.noticeText, 15, new Color(255, 180, 112), new Vec3(0, -height / 2 + 42, 0))
  }

  private renderPlayers(table: Node): void {
    for (const player of this.room?.seats ?? []) {
      if (player.seat === this.mySeat) continue
      const position = player.seat === ((this.mySeat + 1) % 3) ? new Vec3(350, 82, 0) : new Vec3(-350, 82, 0)
      const active = this.turn?.seat === player.seat
      const text = `${player.nickname || `座位 ${player.seat}`}  ${player.score} 分${this.landlordSeat === player.seat ? '  地主' : ''}`
      this.addLabel(table, active ? `● ${text}` : text, 16, active ? new Color(255, 226, 143) : Color.WHITE, position)
      this.renderSeatAction(table, player.seat, new Vec3(position.x, position.y - 52, 0), 0.62)
    }
  }

  private renderHand(table: Node): void {
    const handLabel = `${this.auth?.nickname || '玩家'}  ${this.landlordSeat === this.mySeat ? '地主' : ''}  ${this.hand.length} 张`
    this.addLabel(table, handLabel, 17, this.turn?.seat === this.mySeat ? new Color(255, 226, 143) : Color.WHITE, new Vec3(0, -128, 0))
    this.renderSeatAction(table, this.mySeat, new Vec3(0, -92, 0), 0.66)
    const cardWidth = this.hand.length > 15 ? 56 : 66
    const spacing = Math.min(cardWidth - 10, 48)
    const start = -((this.hand.length - 1) * spacing) / 2
    this.hand.forEach((card, index) => {
      const isSelected = this.selected.indexOf(index) >= 0
      const node = this.addCard(table, card, index, cardWidth, 92, isSelected)
      node.setPosition(new Vec3(start + index * spacing, -196 + (isSelected ? 12 : 0), 0))
      node.addComponent(Button)
      node.on(Node.EventType.TOUCH_END, () => this.toggleCard(index), this)
    })
  }

  private renderTableActions(table: Node): void {
    if (this.phase === 'waiting') {
      this.addButton(table, '准备', 150, 44, new Vec3(0, -260, 0), () => void this.ready())
      this.addButton(table, '离开', 110, 38, new Vec3(0, -312, 0), () => void this.leave(), new Color(45, 54, 66, 255))
      return
    }
    if (this.phase === 'calling' && this.turn?.seat === this.mySeat) {
      ;[0, 1, 2, 3].forEach((score, index) => this.addButton(table, score === 0 ? '不叫' : `${score} 分`, 86, 42, new Vec3(-150 + index * 100, -274, 0), () => void this.callLandlord(score), new Color(47, 66, 82, 255)))
      return
    }
    if (this.phase === 'playing' && this.turn?.seat === this.mySeat) {
      this.addButton(table, '不出', 112, 42, new Vec3(-82, -274, 0), () => void this.pass(), new Color(47, 66, 82, 255))
      this.addButton(table, '出牌', 112, 42, new Vec3(82, -274, 0), () => void this.play(), new Color(183, 126, 47, 255))
      return
    }
    if (this.phase === 'over') {
      this.renderGameOver(table)
    }
  }

  private renderCenterStatus(table: Node): void {
    this.addPanel(table, 330, 46, new Color(22, 70, 60, 230), 12).setPosition(new Vec3(0, 36, 0))
    this.addLabel(table, this.turnText(), 18, new Color(255, 224, 150), new Vec3(0, 39, 0))
    this.addLabel(table, this.lastPlayText(), 14, new Color(213, 231, 221), new Vec3(0, -4, 0))
  }

  private renderSeatAction(parent: Node, seat: number, position: Vec3, scale: number): void {
    const action = this.seatActions[seat]
    if (!action) return
    if (action.kind === 'pass') {
      const tag = this.addPanel(parent, 96, 30, new Color(44, 58, 69, 245), 8)
      tag.setPosition(position)
      this.addLabel(tag, action.cleared ? '不出 / 清轮' : '不出', 13, new Color(222, 231, 226), new Vec3(0, 0, 0))
      return
    }
    this.renderCardRow(parent, action.cards, position, scale)
  }

  private renderCardRow(parent: Node, cards: number[], position: Vec3, scale: number): void {
    if (!cards.length) return
    const width = 46 * scale
    const height = 68 * scale
    const spacing = 30 * scale
    const start = -((cards.length - 1) * spacing) / 2
    cards.forEach((card, index) => {
      const node = this.addCard(parent, card, index, width, height, false)
      node.setPosition(new Vec3(position.x + start + index * spacing, position.y, position.z))
    })
  }

  private renderGameOver(table: Node): void {
    const title = this.gameOver?.winnerUid === this.auth?.uid ? '本局胜利' : '本局结束'
    const panel = this.addPanel(table, 430, 150, new Color(20, 35, 44, 245), 14)
    panel.setPosition(new Vec3(0, -60, 0))
    this.addLabel(panel, title, 22, new Color(255, 226, 143), new Vec3(0, 48, 0))
    for (const player of this.room?.seats ?? []) {
      const delta = this.gameOver?.scoreDelta?.[player.seat] ?? 0
      const sign = delta > 0 ? '+' : ''
      const color = delta >= 0 ? new Color(128, 225, 155) : new Color(255, 143, 124)
      const name = player.uid === this.auth?.uid ? '你' : player.nickname || `座位 ${player.seat}`
      this.addLabel(panel, `${name}: ${sign}${delta} 分`, 15, color, new Vec3(-110 + player.seat * 110, 4, 0))
    }
    this.addButton(table, '退出房间', 150, 42, new Vec3(0, -160, 0), () => void this.leave(), new Color(183, 126, 47, 255))
  }

  private drawTableLines(table: Node, width: number, height: number): void {
    const graphics = table.addComponent(Graphics)
    graphics.strokeColor = new Color(81, 145, 117, 120)
    graphics.lineWidth = 2
    graphics.moveTo(-width * 0.4, 0)
    graphics.lineTo(width * 0.4, 0)
    graphics.moveTo(-width * 0.28, -height * 0.27)
    graphics.lineTo(width * 0.28, -height * 0.27)
    graphics.stroke()
  }

  private turnText(): string {
    if (this.phase === 'waiting') return '等待所有玩家准备'
    if (this.phase === 'calling') return this.turn ? `轮到${this.playerLabel(this.turn.seat)}叫地主` : '叫地主阶段'
    if (this.phase === 'playing') return this.turn ? `轮到${this.playerLabel(this.turn.seat)}出牌` : '出牌阶段'
    if (this.phase === 'over') return '本局已结束'
    return '等待牌局状态'
  }

  private lastPlayText(): string {
    if (!this.lastAction) return '牌局状态将在这里显示'
    if (this.lastAction.kind === 'pass') {
      return `${this.playerLabel(this.lastAction.seat)}不出${this.lastAction.cleared ? '，上手已清空' : ''}`
    }
    return `${this.playerLabel(this.lastAction.seat)}出了 ${this.lastAction.cards.map(cardLabel).join(' ')}`
  }

  private async submitAuth(): Promise<void> {
    const account = this.accountEdit?.string.trim() || ''
    const password = this.passwordEdit?.string || ''
    if (!account || !password) {
      this.setNotice('请输入账号和密码')
      return
    }
    const route = this.registerMode ? 'auth.register' : 'auth.login'
    const payload = this.registerMode
      ? { account, password, nickname: this.nicknameEdit?.string.trim() || account }
      : { account, password }
    try {
      const result = await this.request<AuthResult>(route, payload)
      this.saveAuth(result)
      this.renderLobby()
      await this.tryReconnect()
    } catch (error) {
      this.setNotice(error instanceof Error ? error.message : '登录失败')
      this.renderLogin()
    }
  }

  private async guest(): Promise<void> {
    try {
      const result = await this.request<AuthResult>('auth.guest', {})
      this.saveAuth(result)
      this.renderLobby()
    } catch (error) {
      this.setNotice(error instanceof Error ? error.message : '游客登录失败')
      this.renderLogin()
    }
  }

  private async resume(token: string): Promise<void> {
    try {
      const result = await this.request<AuthResult>('auth.resume', { token })
      this.saveAuth(result)
      this.renderLobby()
      await this.tryReconnect()
    } catch {
      this.tabStorage.clearToken()
      this.setNotice('登录状态已过期，请重新登录')
      this.renderLogin()
    }
  }

  private async tryReconnect(): Promise<void> {
    try {
      const state = await this.request<ReconnectState>('room.reconnect', {})
      this.setNotice(`已恢复房间 ${state.roomId}`)
      this.phase = state.state === 2 ? 'calling' : state.state === 3 ? 'playing' : state.state === 4 ? 'over' : 'waiting'
      this.hand = [...(state.handCards ?? [])]
      this.landlordSeat = state.landlordSeat
      const turnSeat = this.phase === 'calling' ? state.callSeat : state.turnSeat
      this.turn = { seat: turnSeat, phase: this.phase === 'calling' ? 'calling' : 'playing' }
      this.plays = {}
      this.seatActions = {}
      const lastPlay = state.lastPlay
      if (lastPlay) {
        this.plays[lastPlay.seat] = { ...lastPlay, cards: [...lastPlay.cards] }
        this.seatActions[lastPlay.seat] = { kind: 'play', cards: [...lastPlay.cards] }
        this.lastAction = { kind: 'play', seat: lastPlay.seat, cards: [...lastPlay.cards] }
      } else {
        this.lastAction = null
      }
      this.room = { roomId: state.roomId, mode: state.mode, seats: state.seats ?? [] }
      this.renderTable()
    } catch {
      // Being outside a room is the normal post-login state.
    }
  }

  private async match(): Promise<void> {
    try {
      await this.request('room.match', { mode: 1 })
      this.phase = 'waiting'
      this.setNotice('正在匹配三位玩家...')
      this.renderTable()
    } catch (error) {
      this.setNotice(error instanceof Error ? error.message : '匹配失败')
      this.renderLobby()
    }
  }

  private async ready(): Promise<void> {
    await this.action('room.ready', {}, '已准备，等待其他玩家')
  }

  private async callLandlord(score: number): Promise<void> {
    await this.action('room.callLandlord', { score }, score === 0 ? '选择不叫' : `叫 ${score} 分`)
  }

  private async play(): Promise<void> {
    if (!this.selected.length) {
      this.setNotice('请选择要出的牌')
      this.renderTable()
      return
    }
    await this.action('room.play', { cards: this.selected.map((index) => this.hand[index]) }, '出牌请求已发送')
  }

  private async pass(): Promise<void> {
    await this.action('room.pass', {}, '选择不出')
  }

  private async leave(): Promise<void> {
    await this.action('room.leave', {}, '已离开房间')
    this.room = null
    this.hand = []
    this.selected = []
    this.turn = null
    this.plays = {}
    this.seatActions = {}
    this.lastAction = null
    this.phase = 'lobby'
    this.renderLobby()
  }

  private async action(route: string, data: unknown, message: string): Promise<void> {
    try {
      await this.request(route, data)
      this.setNotice(message)
    } catch (error) {
      this.setNotice(error instanceof Error ? error.message : '操作失败')
    }
    this.renderTable()
  }

  private async request<T>(route: string, data: unknown): Promise<T> {
    const envelope = await this.client.request<T>(route, data)
    if (envelope.code !== 0) throw new Error(envelope.msg || '请求失败')
    return envelope.data as T
  }

  private saveAuth(result: AuthResult): void {
    this.auth = {
      uid: Number((result as AuthResult & { UID?: number }).uid ?? (result as AuthResult & { UID?: number }).UID ?? 0),
      token: result.token || (result as AuthResult & { Token?: string }).Token || '',
      nickname: result.nickname || (result as AuthResult & { Nickname?: string }).Nickname || '玩家',
      avatar: result.avatar,
    }
    this.tabStorage.writeToken(this.auth.token)
  }

  private logout(): void {
    void this.client.request('auth.logout', {}).catch(() => undefined)
    this.tabStorage.clearToken()
    this.auth = null
    this.room = null
    this.hand = []
    this.plays = {}
    this.seatActions = {}
    this.lastAction = null
    this.renderLogin()
  }

  private toggleCard(index: number): void {
    this.selected = this.selected.indexOf(index) >= 0 ? this.selected.filter((value) => value !== index) : [...this.selected, index]
    this.renderTable()
  }

  private setNotice(message: string): void {
    this.noticeText = message
    if (this.notice) this.notice.string = message
  }

  private playerLabel(seat: number): string {
    if (seat === this.mySeat) return '你'
    return this.room?.seats.find((player) => player.seat === seat)?.nickname || `座位 ${seat}`
  }

  private addPanel(parent: Node, width: number, height: number, color: Color, radius: number): Node {
    const node = new Node('Panel')
    parent.addChild(node)
    node.addComponent(UITransform).setContentSize(width, height)
    if (radius >= 0) {
      const graphics = node.addComponent(Graphics)
      graphics.fillColor = color
      graphics.roundRect(-width / 2, -height / 2, width, height, radius)
      graphics.fill()
    }
    return node
  }

  private addLabel(parent: Node, text: string, fontSize: number, color: Color, position: Vec3): Label {
    const node = new Node('Label')
    parent.addChild(node)
    node.setPosition(position)
    const label = node.addComponent(Label)
    label.string = text
    label.fontSize = fontSize
    label.lineHeight = fontSize + 7
    label.color = color
    label.horizontalAlign = Label.HorizontalAlign.CENTER
    label.verticalAlign = Label.VerticalAlign.CENTER
    return label
  }

  private addCard(parent: Node, card: number, index: number, width: number, height: number, selected: boolean): Node {
    const node = new Node('Card')
    parent.addChild(node)
    node.addComponent(UITransform).setContentSize(width, height)
    const graphics = node.addComponent(Graphics)
    graphics.fillColor = selected ? new Color(255, 226, 143) : new Color(247, 246, 240, 255)
    graphics.roundRect(-width / 2, -height / 2, width, height, 8)
    graphics.fill()
    graphics.strokeColor = selected ? new Color(165, 110, 35, 255) : new Color(207, 211, 204, 255)
    graphics.lineWidth = 2
    graphics.roundRect(-width / 2 + 1, -height / 2 + 1, width - 2, height - 2, 8)
    graphics.stroke()

    const rank = cardLabel(card)
    const suit = cardSuit(card, index)
    const suitColor = cardColor(card, index)
    const rankSize = Math.max(13, Math.round(width * 0.34))
    this.addLabel(node, rank, rankSize, suitColor, new Vec3(0, height * 0.12, 0))
    this.addLabel(node, suit, Math.max(11, Math.round(width * 0.25)), suitColor, new Vec3(0, -height * 0.18, 0))
    this.addLabel(node, rank, Math.max(9, Math.round(width * 0.18)), suitColor, new Vec3(-width * 0.32, height * 0.32, 0))
    this.addLabel(node, suit, Math.max(8, Math.round(width * 0.16)), suitColor, new Vec3(width * 0.32, -height * 0.32, 0))
    return node
  }

  private addEdit(parent: Node, labelText: string, position: Vec3): EditBox {
    const field = new Node('InputField')
    parent.addChild(field)
    field.setPosition(position)
    this.addLabel(field, labelText, 12, new Color(174, 190, 202), new Vec3(-118, 25, 0))
    const node = this.addPanel(field, 280, 42, new Color(31, 42, 58, 255), 8)
    node.setPosition(new Vec3(0, -4, 0))
    const edit = node.addComponent(EditBox)
    edit.placeholder = ''
    edit.maxLength = 64
    const styledEdit = edit as EditBox & {
      fontSize?: number
      placeholderFontSize?: number
      fontColor?: Color
      placeholderFontColor?: Color
    }
    styledEdit.fontSize = 18
    styledEdit.placeholderFontSize = 18
    styledEdit.fontColor = Color.WHITE
    styledEdit.placeholderFontColor = new Color(120, 139, 154, 255)
    return edit
  }

  private addButton(parent: Node, text: string, width: number, height: number, position: Vec3, action: () => void, color = new Color(183, 126, 47, 255), textColor = Color.WHITE): Node {
    const node = this.addPanel(parent, width, height, color, 8)
    node.setPosition(position)
    node.addComponent(Button)
    this.addLabel(node, text, 16, textColor, new Vec3(0, 0, 0))
    node.on(Node.EventType.TOUCH_END, action, this)
    return node
  }
}

function removeCards(hand: number[], played: number[]): number[] {
  const counts = new Map<number, number>()
  played.forEach((card) => counts.set(card, (counts.get(card) ?? 0) + 1))
  return hand.filter((card) => {
    const count = counts.get(card) ?? 0
    if (count === 0) return true
    counts.set(card, count - 1)
    return false
  })
}

function cardSuit(card: number, index: number): string {
  if (card === 52 || card === 53) return '★'
  return ['♠', '♥', '♣', '♦'][(card + index) % 4]
}

function cardColor(card: number, index: number): Color {
  if (card === 52) return new Color(42, 94, 176, 255)
  if (card === 53) return new Color(185, 61, 58, 255)
  const suit = cardSuit(card, index)
  return suit === '♥' || suit === '♦' ? new Color(186, 67, 65, 255) : new Color(35, 41, 50, 255)
}
