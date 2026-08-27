// Package room 实现斗地主对局的核心逻辑：玩家匹配、房间状态机、
// 发牌、叫地主、出牌/过牌、结算，以及内存版房间管理（Manager）。
package room

import (
	"context"
	"errors"
	"fmt"
	"math/rand"
	"sort"
	"sync"
	"time"

	"github.com/fireland/game/internal/algorithm"
)

var (
	ErrAlreadyInMatch = errors.New("player is already matching or in a room") // 玩家已在匹配队列或房间中
	ErrNotInRoom      = errors.New("player is not in a room")                 // 玩家不在任何房间
	ErrRoomState      = errors.New("room state does not allow this action")   // 当前房间状态不允许该操作
	ErrNotYourTurn    = errors.New("not your turn")                           // 还没轮到该玩家
	ErrIllegalPlay    = errors.New("illegal card play")                       // 出牌不合法（牌型/压不过上家）
	ErrCardsNotOwned  = errors.New("cards are not owned by player")           // 出的牌不属于该玩家手牌
	ErrCannotPass     = errors.New("cannot pass now")                         // 当前不能过牌（上家无牌可压时）
)

// State 房间状态机：匹配中 -> 等待准备 -> 叫地主 -> 出牌中 -> 对局结束
type State uint8

const (
	StateMatching State = iota // 匹配中：玩家在队列里等待凑齐对手
	StateWaiting               // 已凑齐 3 人，等待所有人点"准备"
	StateCalling               // 发牌完成，正在叫地主
	StatePlaying               // 出牌阶段
	StateOver                  // 本局结束
)

// Player 房间内的一名玩家（含手牌等对局数据）
type Player struct {
	UID      uint64 `json:"uid"`            // 玩家唯一 ID（登录后由 auth 系统分配，全局唯一）
	Nickname string `json:"nickname"`       // 玩家昵称（注册/游客时设置，对局中展示用）
	Seat     int    `json:"seat"`           // 座位号：0/1/2，发牌后固定不变，用于轮转出牌
	Ready    bool   `json:"ready"`          // 是否已点"准备"：三人全 true 才发牌
	Hand     []int  `json:"hand,omitempty"` // 手牌：牌值编码见 algorithm 包（3~15 普通牌 + 52 小王 + 53 大王）
	Score    int    `json:"score"`          // 累计积分：新玩家初始 10000，每局按结算增减
}

// SeatView 对外可见的座位信息（不含手牌，用于推送/房间列表）
type SeatView struct {
	UID      uint64 `json:"uid"`      // 玩家 UID
	Nickname string `json:"nickname"` // 玩家昵称
	Seat     int    `json:"seat"`     // 座位号 0/1/2
	Score    int    `json:"score"`    // 当前累计积分
}

// Play 一次出牌记录
type Play struct {
	Seat  int                // 出牌座位号（0/1/2）
	Cards []int              // 打出的牌（原始牌值列表）
	Kind  algorithm.HandKind // 牌型：单张/对子/顺子/炸弹/王炸等（见 algorithm 包）
	Rank  int                // 牌型大小基准值：同牌型比较时 rank 大者压过对方
}

// Action 一局内的动作流水（用于回放与结算）
// Type 取值：1 = 出牌，2 = 过牌，3 = 叫地主（Cards[0] 存叫分）
type Action struct {
	Round int    `json:"round"`           // 动作序号：从 1 递增，等于动作在流水中的位置
	Seat  int    `json:"seat"`            // 执行动作的座位号
	UID   uint64 `json:"uid"`             // 执行动作的玩家 UID
	Type  int    `json:"action"`          // 动作类型：1 出牌 / 2 过牌 / 3 叫地主
	Cards []int  `json:"cards,omitempty"` // 出牌时为打出的牌；叫地主时为 [叫分]
}

// DealState 发牌后下发给单个玩家的数据（各自只知道自己手牌，不暴露他人牌面）
type DealState struct {
	LandlordSeat int   `json:"landlordSeat"` // 地主座位：此时尚未叫地主，固定为 -1
	Cards        []int `json:"cards"`        // 该玩家自己的 17 张手牌（升序排列）
	HandCounts   []int `json:"handCounts"`   // 三家手牌张数快照：发牌后为 [17,17,17]
}

// ReconnectState 断线重连时返回的完整对局快照
type ReconnectState struct {
	RoomID       string     `json:"roomId"`             // 房间号（如 R000001），用于前端定位对局
	State        State      `json:"state"`              // 当前房间阶段（等待/叫地主/出牌/结束）
	Seat         int        `json:"seat"`               // 该玩家自己的座位号 0/1/2
	Seats        []SeatView `json:"seats"`              // 房间内三家座位信息
	LandlordSeat int        `json:"landlordSeat"`       // 地主座位；尚未确定时为 -1
	HandCards    []int      `json:"handCards"`          // 该玩家当前手牌（可能已出掉一部分）
	LastPlay     *Play      `json:"lastPlay,omitempty"` // 上一手出的牌；两家过牌清空后为 nil
	TurnSeat     int        `json:"turnSeat"`           // 当前轮到谁出牌
	CallSeat     int        `json:"callSeat"`           // 当前轮到谁叫地主（叫地主阶段有效）
	RoomMode     int        `json:"mode"`               // 房间模式（匹配时传入，1 为默认模式）
}

// Settlement 一局结束的结算数据（既推送给客户端，也写入存储落库）
type Settlement struct {
	RoomID      string    `json:"roomId"`      // 房间号
	Mode        int       `json:"mode"`        // 房间模式
	LandlordUID uint64    `json:"landlordUid"` // 地主玩家 UID
	WinnerUID   uint64    `json:"winnerUid"`   // 本局赢家 UID（最先出完牌的人）
	BaseScore   int       `json:"baseScore"`   // 基础分：一局的计分单位
	BombCount   int       `json:"bombCount"`   // 本局出现过的炸弹/王炸总数（决定翻倍）
	Mult        int       `json:"mult"`        // 翻倍倍数 = 2^BombCount：每炸一次乘 2
	ScoreDelta  []int     `json:"scoreDelta"`  // 三家积分变动：地主赢地主 +2 份、农民各 -1 份；地主输地主 -2 份、农民各 +1 份
	Scores      []int     `json:"scores"`      // 三家结算后的累计积分（按座位序）
	StartedAt   time.Time `json:"startTime"`   // 发牌时间（本局开始）
	EndedAt     time.Time `json:"endTime"`     // 结算时间（本局结束）
	Players     []*Player `json:"players"`     // 三家玩家终局快照（含各自剩余手牌与最终积分）
	Actions     []Action  `json:"actions"`     // 本局完整动作流水（叫地主/出牌/过牌，供回放）
}

// SettlementSink 结算落库抽象；sink 为 nil 时表示不持久化
type SettlementSink interface {
	Save(ctx context.Context, settlement Settlement) error
}

// Room 一局斗地主的全部状态（对局数据与状态机）
// 注意：所有以 Locked 结尾的内部方法都要求调用方已持有 mu 锁。
type Room struct {
	mu           sync.Mutex // 保护本房间状态的互斥锁（防并发出牌/叫地主等）
	ID           string     // 房间号：形如 R000001，创建时由 Manager 分配
	Mode         int        // 房间模式：匹配时传入，1 为默认普通模式
	State        State      // 当前阶段：StateWaiting/StateCalling/StatePlaying/StateOver
	Players      [3]*Player // 固定 3 个座位，下标即座位号；未满员的座位为 nil
	LandlordSeat int        // 地主座位：叫地主确定后 >=0；未确定时为 -1
	TurnSeat     int        // 当前轮到出牌的座位（StatePlaying 阶段有效）
	CallSeat     int        // 当前轮到叫地主的座位（StateCalling 阶段有效，从 0 号开始）
	Calls        [3]int     // 三家叫分记录：下标为座位号，-1 未叫，0 不叫，1~3 叫分
	HighestCall  int        // 已出现过的最高叫分：决定最终地主归属
	LastPlay     *Play      // 上一手出的牌：下家必须压过它；两家过牌后清空为 nil
	PassCount    int        // 连续过牌计数：达到 2（另外两家都过）则清空 LastPlay 重新出牌
	BombCount    int        // 本局炸弹/王炸出现次数：结算时用于翻倍（mult = 2^BombCount）
	BaseScore    int        // 基础分：结算时每家的计分基数（配置或默认 10）
	Bottom       []int      // 底牌 3 张：叫地主结束后并入地主手牌
	Actions      []Action   // 本局动作流水：叫地主/出牌/过牌按序追加，用于回放与结算
	StartedAt    time.Time  // 本局发牌时刻（进入 StateCalling 时记录）
}

// Manager 房间管理器：维护所有房间、玩家->房间映射、各模式匹配队列
// 全局唯一实例，由 main 创建并注入 room 组件；所有字段受 mu 保护。
type Manager struct {
	mu        sync.Mutex        // 管理器全局锁：保护 rooms/byUID/queues/nextID
	rooms     map[string]*Room  // roomID -> Room：所有已创建的房间
	byUID     map[uint64]*Room  // 玩家 UID -> 所在 Room：用于按玩家快速定位房间
	queues    map[int][]*Player // 模式 -> 匹配队列：每凑满 3 人出队开一局
	nextID    uint64            // 房间号自增分配器：从 1 开始，生成 R000001...
	baseScore int               // 新建房间使用的默认基础分（配置传入，非法时 10）
	sink      SettlementSink    // 结算落库接口：nil 表示不持久化
}

// NewManager 创建房间管理器；baseScore 非法时默认 10
func NewManager(baseScore int, sink SettlementSink) *Manager {
	if baseScore <= 0 {
		baseScore = 10
	}
	return &Manager{rooms: make(map[string]*Room), byUID: make(map[uint64]*Room), queues: make(map[int][]*Player), nextID: 1, baseScore: baseScore, sink: sink}
}

// Match 玩家进入匹配队列；凑满 3 人时创建房间并返回，
// 否则返回 (nil, nil) 表示仍在排队（前端轮询等待）
func (m *Manager) Match(uid uint64, nickname string, mode int) (*Room, error) {
	if uid == 0 || mode <= 0 {
		return nil, ErrRoomState
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	// 已在房间或队列中则拒绝重复匹配
	if _, ok := m.byUID[uid]; ok || m.queuedLocked(uid) {
		return nil, ErrAlreadyInMatch
	}
	// 入队；新玩家初始积分 10000
	queue := append(m.queues[mode], &Player{UID: uid, Nickname: nickname, Score: 10000})
	m.queues[mode] = queue
	if len(queue) < 3 {
		return nil, nil
	}
	// 凑满 3 人：取出前 3 名创建房间
	players := queue[:3]
	m.queues[mode] = queue[3:]
	roomID := fmt.Sprintf("R%06d", m.nextID)
	m.nextID++
	room := &Room{ID: roomID, Mode: mode, State: StateWaiting, LandlordSeat: -1, TurnSeat: -1, CallSeat: 0, BaseScore: m.baseScore}
	for seat, player := range players {
		player.Seat = seat
		room.Players[seat] = player
		m.byUID[player.UID] = room
	}
	m.rooms[roomID] = room
	return room, nil
}

// Cancel 取消匹配或离开房间（仅限等待/结束状态可离开）
func (m *Manager) Cancel(uid uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	// 已在房间：只有等待或已结束才能离开
	if room, ok := m.byUID[uid]; ok {
		if room.State != StateWaiting && room.State != StateMatching && room.State != StateOver {
			return ErrRoomState
		}
		delete(m.byUID, uid)
		return nil
	}
	// 在匹配队列中：从队列移除
	for mode, queue := range m.queues {
		for i, player := range queue {
			if player.UID == uid {
				m.queues[mode] = append(queue[:i], queue[i+1:]...)
				return nil
			}
		}
	}
	return ErrNotInRoom
}

// queuedLocked 判断玩家是否已在某个匹配队列中（须持有 m.mu）
func (m *Manager) queuedLocked(uid uint64) bool {
	for _, queue := range m.queues {
		for _, player := range queue {
			if player.UID == uid {
				return true
			}
		}
	}
	return false
}

// playerRoom 按 UID 找到玩家所在的房间及其 Player 对象
func (m *Manager) playerRoom(uid uint64) (*Room, *Player, error) {
	m.mu.Lock()
	room := m.byUID[uid]
	m.mu.Unlock()
	if room == nil {
		return nil, nil, ErrNotInRoom
	}
	room.mu.Lock()
	var player *Player
	for _, candidate := range room.Players {
		if candidate != nil && candidate.UID == uid {
			player = candidate
			break
		}
	}
	room.mu.Unlock()
	if player == nil {
		return nil, nil, ErrNotInRoom
	}
	return room, player, nil
}

// Ready 玩家点"准备"；三人全部就绪后自动发牌，返回各玩家的手牌
func (m *Manager) Ready(uid uint64) (map[uint64]DealState, error) {
	room, player, err := m.playerRoom(uid)
	if err != nil {
		return nil, err
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.State != StateWaiting || player.Ready {
		return nil, ErrRoomState
	}
	player.Ready = true
	// 还有人未准备则继续等待
	for _, p := range room.Players {
		if p == nil || !p.Ready {
			return nil, nil
		}
	}
	room.dealLocked()
	result := make(map[uint64]DealState, 3)
	for _, p := range room.Players {
		result[p.UID] = DealState{LandlordSeat: -1, Cards: append([]int(nil), p.Hand...), HandCounts: room.handCountsLocked()}
	}
	return result, nil
}

// CallLandlord 叫地主：score 0-3（0 不叫，3 直接定地主）；流程结束进入出牌阶段
func (m *Manager) CallLandlord(uid uint64, score int) (*Room, error) {
	if score < 0 || score > 3 {
		return nil, ErrIllegalPlay
	}
	room, player, err := m.playerRoom(uid)
	if err != nil {
		return nil, err
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.State != StateCalling || player.Seat != room.CallSeat {
		return nil, ErrRoomState
	}
	room.Calls[player.Seat] = score
	room.Actions = append(room.Actions, Action{Round: len(room.Actions) + 1, Seat: player.Seat, UID: uid, Type: 3, Cards: []int{score}})
	// 记录当前最高叫分对应的地主
	if score > room.HighestCall {
		room.HighestCall = score
		room.LandlordSeat = player.Seat
	}
	// 有人叫 3 分或三人全部叫完则定地主；否则轮到下一家
	if score == 3 || room.allCalledLocked() {
		if room.LandlordSeat < 0 {
			room.LandlordSeat = 0 // 三家都不叫，默认 0 号位当地主
		}
		room.finishCallingLocked()
	} else {
		room.CallSeat = (room.CallSeat + 1) % 3
	}
	return room, nil
}

// Play 出牌：校验合法性、扣手牌、推进回合；出完即结算并落库
func (m *Manager) Play(uid uint64, cards []int) (*Play, *Settlement, error) {
	room, player, err := m.playerRoom(uid)
	if err != nil {
		return nil, nil, err
	}
	room.mu.Lock()
	play, settlement, playErr := playLocked(room, player, uid, cards)
	room.mu.Unlock()
	if playErr != nil || settlement == nil {
		return play, settlement, playErr
	}
	// 对局结束：结算并写入存储
	return play, settlement, m.saveSettlement(*settlement)
}

// playLocked 出牌核心校验（须持有 room.mu）
func playLocked(room *Room, player *Player, uid uint64, cards []int) (*Play, *Settlement, error) {
	if room.State != StatePlaying {
		return nil, nil, ErrRoomState
	}
	if player.Seat != room.TurnSeat {
		return nil, nil, ErrNotYourTurn
	}
	// 牌型合法性（algorithm 包校验）
	validation := algorithm.ValidateCards(cards)
	if !validation.Valid {
		return nil, nil, ErrIllegalPlay
	}
	// 手牌归属校验
	if !containsCards(player.Hand, cards) {
		return nil, nil, ErrCardsNotOwned
	}
	// 若上家出过牌且还有两家未过，则必须压过上家
	if room.LastPlay != nil && room.PassCount < 2 && !beats(validation, room.LastPlay) {
		return nil, nil, ErrIllegalPlay
	}
	// 扣手牌并记录本手出牌
	removeCards(&player.Hand, cards)
	play := &Play{Seat: player.Seat, Cards: append([]int(nil), cards...), Kind: validation.Kind, Rank: validation.Rank}
	room.LastPlay = play
	room.PassCount = 0
	room.Actions = append(room.Actions, Action{Round: len(room.Actions) + 1, Seat: player.Seat, UID: uid, Type: 1, Cards: append([]int(nil), cards...)})
	// 炸弹/王炸计数（用于结算翻倍）
	if validation.Kind == algorithm.HandBomb || validation.Kind == algorithm.HandRocket {
		room.BombCount++
	}
	// 手牌出完 -> 本局结束
	if len(player.Hand) == 0 {
		settlement := room.finishGameLocked(uid)
		return play, &settlement, nil
	}
	room.TurnSeat = (room.TurnSeat + 1) % 3
	return play, nil, nil
}

// Pass 过牌；两家连续过牌后清空 LastPlay，重新开一轮
func (m *Manager) Pass(uid uint64) (*Play, error) {
	room, player, err := m.playerRoom(uid)
	if err != nil {
		return nil, err
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.State != StatePlaying {
		return nil, ErrRoomState
	}
	if player.Seat != room.TurnSeat {
		return nil, ErrNotYourTurn
	}
	// 上一手是自己出的（无人可压）时不能过牌
	if room.LastPlay == nil {
		return nil, ErrCannotPass
	}
	room.Actions = append(room.Actions, Action{Round: len(room.Actions) + 1, Seat: player.Seat, UID: uid, Type: 2})
	room.PassCount++
	// 两家都过 -> 清空上一手，重新出牌
	if room.PassCount >= 2 {
		room.LastPlay = nil
		room.PassCount = 0
	}
	room.TurnSeat = (room.TurnSeat + 1) % 3
	return room.LastPlay, nil
}

// Reconnect 断线重连：返回当前对局的完整快照
func (m *Manager) Reconnect(uid uint64) (ReconnectState, error) {
	room, player, err := m.playerRoom(uid)
	if err != nil {
		if errors.Is(err, ErrNotInRoom) {
			m.removeQueuedLocked(uid)
		}
		return ReconnectState{}, err
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	if room.State == StateOver {
		m.clearRoomLocked(room)
		return ReconnectState{}, ErrNotInRoom
	}
	seats := make([]SeatView, 0, len(room.Players))
	for _, candidate := range room.Players {
		if candidate != nil {
			seats = append(seats, SeatView{UID: candidate.UID, Nickname: candidate.Nickname, Seat: candidate.Seat, Score: candidate.Score})
		}
	}
	state := ReconnectState{RoomID: room.ID, State: room.State, Seat: player.Seat, Seats: seats, LandlordSeat: room.LandlordSeat, HandCards: append([]int(nil), player.Hand...), TurnSeat: room.TurnSeat, CallSeat: room.CallSeat, RoomMode: room.Mode}
	if room.LastPlay != nil {
		last := *room.LastPlay
		last.Cards = append([]int(nil), last.Cards...)
		state.LastPlay = &last
	}
	return state, nil
}

// MatchRoom 按房间号查房间（供协议层推送时使用）
func (m *Manager) MatchRoom(roomID string) (*Room, bool) {
	m.mu.Lock()
	room, ok := m.rooms[roomID]
	m.mu.Unlock()
	return room, ok
}

func (m *Manager) clearRoomLocked(room *Room) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, player := range room.Players {
		if player != nil {
			delete(m.byUID, player.UID)
		}
	}
	delete(m.rooms, room.ID)
}

func (m *Manager) removeQueuedLocked(uid uint64) {
	m.mu.Lock()
	defer m.mu.Unlock()
	for mode, queue := range m.queues {
		for index, player := range queue {
			if player.UID == uid {
				m.queues[mode] = append(queue[:index], queue[index+1:]...)
				return
			}
		}
	}
}

// SnapshotPlayers 返回房间内玩家对外可见信息（座位/昵称/积分）
func (r *Room) SnapshotPlayers() []SeatView {
	r.mu.Lock()
	defer r.mu.Unlock()
	players := make([]SeatView, 0, 3)
	for _, player := range r.Players {
		if player != nil {
			players = append(players, SeatView{UID: player.UID, Nickname: player.Nickname, Seat: player.Seat, Score: player.Score})
		}
	}
	return players
}

// saveSettlement 结算落库；未配置存储时静默跳过
func (m *Manager) saveSettlement(settlement Settlement) error {
	if m.sink == nil {
		return nil
	}
	return m.sink.Save(context.Background(), settlement)
}

// dealLocked 洗牌发牌：52 张普通牌（rank 3-15 各 4 张）+ 小王 52 + 大王 53，
// 每人 17 张，底牌 3 张；然后进入叫地主阶段（须持有 room.mu）
func (r *Room) dealLocked() {
	deck := make([]int, 0, 54)
	for rank := 3; rank <= 15; rank++ {
		for copy := 0; copy < 4; copy++ {
			deck = append(deck, rank)
		}
	}
	deck = append(deck, 52, 53)
	rand.New(rand.NewSource(time.Now().UnixNano())).Shuffle(len(deck), func(i, j int) { deck[i], deck[j] = deck[j], deck[i] })
	for seat := range r.Players {
		r.Players[seat].Hand = append([]int(nil), deck[seat*17:(seat+1)*17]...)
		sort.Ints(r.Players[seat].Hand)
	}
	r.Bottom = append([]int(nil), deck[51:]...)
	r.State = StateCalling
	r.CallSeat = 0
	r.Calls = [3]int{-1, -1, -1}
	r.StartedAt = time.Now()
}

// handCountsLocked 三家手牌剩余张数（须持有 room.mu）
func (r *Room) handCountsLocked() []int {
	counts := make([]int, 3)
	for i, player := range r.Players {
		counts[i] = len(player.Hand)
	}
	return counts
}

// allCalledLocked 三家是否都已叫过地主（须持有 room.mu）
func (r *Room) allCalledLocked() bool {
	for _, score := range r.Calls {
		if score == -1 {
			return false
		}
	}
	return true
}

// finishCallingLocked 叫地主结束：地主收底牌，进入出牌阶段，地主先出（须持有 room.mu）
func (r *Room) finishCallingLocked() {
	player := r.Players[r.LandlordSeat]
	player.Hand = append(player.Hand, r.Bottom...)
	sort.Ints(player.Hand)
	r.State = StatePlaying
	r.TurnSeat = r.LandlordSeat
}

// finishGameLocked 某玩家出完牌即结束：按地主/农民身份计算三家积分变动并生成结算数据（须持有 room.mu）
func (r *Room) finishGameLocked(winnerUID uint64) Settlement {
	r.State = StateOver
	delta := make([]int, 3)
	mult := 1 << r.BombCount // 每炸一次翻一倍
	unit := r.BaseScore * mult
	if r.Players[r.LandlordSeat].UID == winnerUID {
		delta[r.LandlordSeat] = unit * 2
		for seat := range r.Players {
			if seat != r.LandlordSeat {
				delta[seat] = -unit
			}
		}
	} else {
		delta[r.LandlordSeat] = -unit * 2
		for seat := range r.Players {
			if seat != r.LandlordSeat {
				delta[seat] = unit
			}
		}
	}
	// 深拷贝玩家快照（含终局手牌）
	players := make([]*Player, 3)
	for i, player := range r.Players {
		copyPlayer := *player
		copyPlayer.Hand = append([]int(nil), player.Hand...)
		players[i] = &copyPlayer
	}
	scores := make([]int, 3)
	for i, player := range r.Players {
		player.Score += delta[i]
		scores[i] = player.Score
	}
	for i, player := range r.Players {
		players[i].Score = player.Score
	}
	return Settlement{RoomID: r.ID, Mode: r.Mode, LandlordUID: r.Players[r.LandlordSeat].UID, WinnerUID: winnerUID, BaseScore: r.BaseScore, BombCount: r.BombCount, Mult: mult, ScoreDelta: delta, Scores: scores, StartedAt: r.StartedAt, EndedAt: time.Now(), Players: players, Actions: append([]Action(nil), r.Actions...)}
}

// containsCards 判断手牌是否包含要出的这些牌（按数量逐个扣减比较）
func containsCards(hand, cards []int) bool {
	counts := make(map[int]int, len(hand))
	for _, card := range hand {
		counts[card]++
	}
	for _, card := range cards {
		if counts[card] == 0 {
			return false
		}
		counts[card]--
	}
	return true
}

// removeCards 从手牌中移除指定牌（原地操作，保持原顺序）
func removeCards(hand *[]int, cards []int) {
	remove := make(map[int]int, len(cards))
	for _, card := range cards {
		remove[card]++
	}
	result := (*hand)[:0]
	for _, card := range *hand {
		if remove[card] > 0 {
			remove[card]--
			continue
		}
		result = append(result, card)
	}
	*hand = result
}

// beats 判断当前牌型能否压过上一手：王炸最大，炸弹压非炸弹，
// 同牌型比大小（rank 大者胜）
func beats(current algorithm.Validation, previous *Play) bool {
	if current.Kind == algorithm.HandRocket {
		return true
	}
	if current.Kind == algorithm.HandBomb && previous.Kind != algorithm.HandBomb {
		return true
	}
	if current.Kind != previous.Kind || current.Rank <= previous.Rank {
		return false
	}
	if current.Kind == algorithm.HandConsecutivePairs {
		return current.Size == len(previous.Cards)
	}
	return true
}
