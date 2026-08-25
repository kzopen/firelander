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
	ErrAlreadyInMatch = errors.New("player is already matching or in a room")
	ErrNotInRoom      = errors.New("player is not in a room")
	ErrRoomState      = errors.New("room state does not allow this action")
	ErrNotYourTurn    = errors.New("not your turn")
	ErrIllegalPlay    = errors.New("illegal card play")
	ErrCardsNotOwned  = errors.New("cards are not owned by player")
	ErrCannotPass     = errors.New("cannot pass now")
)

type State uint8

const (
	StateMatching State = iota
	StateWaiting
	StateCalling
	StatePlaying
	StateOver
)

type Player struct {
	UID      uint64
	Nickname string
	Seat     int
	Ready    bool
	Hand     []int
}

type SeatView struct {
	UID      uint64 `json:"uid"`
	Nickname string `json:"nickname"`
	Seat     int    `json:"seat"`
}

type Play struct {
	Seat  int
	Cards []int
	Kind  algorithm.HandKind
	Rank  int
}

type Action struct {
	Round int    `json:"round"`
	Seat  int    `json:"seat"`
	UID   uint64 `json:"uid"`
	Type  int    `json:"action"`
	Cards []int  `json:"cards,omitempty"`
}

type DealState struct {
	LandlordSeat int   `json:"landlordSeat"`
	Cards        []int `json:"cards"`
	HandCounts   []int `json:"handCounts"`
}

type ReconnectState struct {
	RoomID       string `json:"roomId"`
	State        State  `json:"state"`
	Seat         int    `json:"seat"`
	LandlordSeat int    `json:"landlordSeat"`
	HandCards    []int  `json:"handCards"`
	LastPlay     *Play  `json:"lastPlay,omitempty"`
	TurnSeat     int    `json:"turnSeat"`
	CallSeat     int    `json:"callSeat"`
	RoomMode     int    `json:"mode"`
}

type Settlement struct {
	RoomID      string    `json:"roomId"`
	Mode        int       `json:"mode"`
	LandlordUID uint64    `json:"landlordUid"`
	WinnerUID   uint64    `json:"winnerUid"`
	BaseScore   int       `json:"baseScore"`
	BombCount   int       `json:"bombCount"`
	Mult        int       `json:"mult"`
	ScoreDelta  []int     `json:"scoreDelta"`
	StartedAt   time.Time `json:"startTime"`
	EndedAt     time.Time `json:"endTime"`
	Players     []*Player `json:"players"`
	Actions     []Action  `json:"actions"`
}

type SettlementSink interface {
	Save(ctx context.Context, settlement Settlement) error
}

type Room struct {
	mu           sync.Mutex
	ID           string
	Mode         int
	State        State
	Players      [3]*Player
	LandlordSeat int
	TurnSeat     int
	CallSeat     int
	Calls        [3]int
	HighestCall  int
	LastPlay     *Play
	PassCount    int
	BombCount    int
	BaseScore    int
	Bottom       []int
	Actions      []Action
	StartedAt    time.Time
}

type Manager struct {
	mu        sync.Mutex
	rooms     map[string]*Room
	byUID     map[uint64]*Room
	queues    map[int][]*Player
	nextID    uint64
	baseScore int
	sink      SettlementSink
}

func NewManager(baseScore int, sink SettlementSink) *Manager {
	if baseScore <= 0 {
		baseScore = 10
	}
	return &Manager{rooms: make(map[string]*Room), byUID: make(map[uint64]*Room), queues: make(map[int][]*Player), nextID: 1, baseScore: baseScore, sink: sink}
}

func (m *Manager) Match(uid uint64, nickname string, mode int) (*Room, error) {
	if uid == 0 || mode <= 0 {
		return nil, ErrRoomState
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.byUID[uid]; ok || m.queuedLocked(uid) {
		return nil, ErrAlreadyInMatch
	}
	queue := append(m.queues[mode], &Player{UID: uid, Nickname: nickname})
	m.queues[mode] = queue
	if len(queue) < 3 {
		return nil, nil
	}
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

func (m *Manager) Cancel(uid uint64) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if room, ok := m.byUID[uid]; ok {
		if room.State != StateWaiting && room.State != StateMatching {
			return ErrRoomState
		}
		delete(m.byUID, uid)
		return nil
	}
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
	if score > room.HighestCall {
		room.HighestCall = score
		room.LandlordSeat = player.Seat
	}
	if score == 3 || room.allCalledLocked() {
		if room.LandlordSeat < 0 {
			room.LandlordSeat = 0
		}
		room.finishCallingLocked()
	} else {
		room.CallSeat = (room.CallSeat + 1) % 3
	}
	return room, nil
}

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
	return play, settlement, m.saveSettlement(*settlement)
}

func playLocked(room *Room, player *Player, uid uint64, cards []int) (*Play, *Settlement, error) {
	if room.State != StatePlaying {
		return nil, nil, ErrRoomState
	}
	if player.Seat != room.TurnSeat {
		return nil, nil, ErrNotYourTurn
	}
	validation := algorithm.ValidateCards(cards)
	if !validation.Valid {
		return nil, nil, ErrIllegalPlay
	}
	if !containsCards(player.Hand, cards) {
		return nil, nil, ErrCardsNotOwned
	}
	if room.LastPlay != nil && room.PassCount < 2 && !beats(validation, room.LastPlay) {
		return nil, nil, ErrIllegalPlay
	}
	removeCards(&player.Hand, cards)
	play := &Play{Seat: player.Seat, Cards: append([]int(nil), cards...), Kind: validation.Kind, Rank: validation.Rank}
	room.LastPlay = play
	room.PassCount = 0
	room.Actions = append(room.Actions, Action{Round: len(room.Actions) + 1, Seat: player.Seat, UID: uid, Type: 1, Cards: append([]int(nil), cards...)})
	if validation.Kind == algorithm.HandBomb || validation.Kind == algorithm.HandRocket {
		room.BombCount++
	}
	if len(player.Hand) == 0 {
		settlement := room.finishGameLocked(uid)
		return play, &settlement, nil
	}
	room.TurnSeat = (room.TurnSeat + 1) % 3
	return play, nil, nil
}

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
	if room.LastPlay == nil {
		return nil, ErrCannotPass
	}
	room.Actions = append(room.Actions, Action{Round: len(room.Actions) + 1, Seat: player.Seat, UID: uid, Type: 2})
	room.PassCount++
	if room.PassCount >= 2 {
		room.LastPlay = nil
		room.PassCount = 0
	}
	room.TurnSeat = (room.TurnSeat + 1) % 3
	return room.LastPlay, nil
}

func (m *Manager) Reconnect(uid uint64) (ReconnectState, error) {
	room, player, err := m.playerRoom(uid)
	if err != nil {
		return ReconnectState{}, err
	}
	room.mu.Lock()
	defer room.mu.Unlock()
	state := ReconnectState{RoomID: room.ID, State: room.State, Seat: player.Seat, LandlordSeat: room.LandlordSeat, HandCards: append([]int(nil), player.Hand...), TurnSeat: room.TurnSeat, CallSeat: room.CallSeat, RoomMode: room.Mode}
	if room.LastPlay != nil {
		last := *room.LastPlay
		last.Cards = append([]int(nil), last.Cards...)
		state.LastPlay = &last
	}
	return state, nil
}

func (m *Manager) MatchRoom(roomID string) (*Room, bool) {
	m.mu.Lock()
	room, ok := m.rooms[roomID]
	m.mu.Unlock()
	return room, ok
}

func (r *Room) SnapshotPlayers() []SeatView {
	r.mu.Lock()
	defer r.mu.Unlock()
	players := make([]SeatView, 0, 3)
	for _, player := range r.Players {
		if player != nil {
			players = append(players, SeatView{UID: player.UID, Nickname: player.Nickname, Seat: player.Seat})
		}
	}
	return players
}

func (m *Manager) saveSettlement(settlement Settlement) error {
	if m.sink == nil {
		return nil
	}
	return m.sink.Save(context.Background(), settlement)
}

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

func (r *Room) handCountsLocked() []int {
	counts := make([]int, 3)
	for i, player := range r.Players {
		counts[i] = len(player.Hand)
	}
	return counts
}

func (r *Room) allCalledLocked() bool {
	for _, score := range r.Calls {
		if score == -1 {
			return false
		}
	}
	return true
}

func (r *Room) finishCallingLocked() {
	player := r.Players[r.LandlordSeat]
	player.Hand = append(player.Hand, r.Bottom...)
	sort.Ints(player.Hand)
	r.State = StatePlaying
	r.TurnSeat = r.LandlordSeat
}

func (r *Room) finishGameLocked(winnerUID uint64) Settlement {
	r.State = StateOver
	delta := make([]int, 3)
	mult := 1 << r.BombCount
	for i, player := range r.Players {
		if player.UID == winnerUID {
			delta[i] = r.BaseScore * mult * 2
		} else {
			delta[i] = -r.BaseScore * mult
		}
	}
	players := make([]*Player, 3)
	for i, player := range r.Players {
		copyPlayer := *player
		copyPlayer.Hand = append([]int(nil), player.Hand...)
		players[i] = &copyPlayer
	}
	return Settlement{RoomID: r.ID, Mode: r.Mode, LandlordUID: r.Players[r.LandlordSeat].UID, WinnerUID: winnerUID, BaseScore: r.BaseScore, BombCount: r.BombCount, Mult: mult, ScoreDelta: delta, StartedAt: r.StartedAt, EndedAt: time.Now(), Players: players, Actions: append([]Action(nil), r.Actions...)}
}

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

func beats(current algorithm.Validation, previous *Play) bool {
	if current.Kind == algorithm.HandRocket {
		return true
	}
	if current.Kind == algorithm.HandBomb && previous.Kind != algorithm.HandBomb {
		return true
	}
	return current.Kind == previous.Kind && current.Rank > previous.Rank
}
