// Package roomapp 是房间/对局服务的 Pitaya 协议层（component）：
// 把前端请求（匹配/准备/叫地主/出牌/过牌/重连）转发给 internal/room 的 Manager，
// 并通过 Pitaya 推送（push）把对局事件实时广播给房间内玩家。
package roomapp

import (
	"context"
	"errors"
	"strconv"

	"github.com/fireland/game/internal/common"
	gameroom "github.com/fireland/game/internal/room"
	"github.com/topfreegames/pitaya/v2"
	"github.com/topfreegames/pitaya/v2/component"
)

// Component room 组件：以 Pitaya component 形式对外暴露 Match/Play/Pass 等路由
type Component struct {
	component.Base
	app     pitaya.Pitaya
	manager *gameroom.Manager
}

// New 创建 room 组件
func New(app pitaya.Pitaya, manager *gameroom.Manager) *Component {
	return &Component{app: app, manager: manager}
}

// MatchRequest 匹配接口请求体
type MatchRequest struct {
	Mode int `json:"mode"`
}

// CallRequest 叫地主接口请求体
type CallRequest struct {
	Score int `json:"score"`
}

// PlayRequest 出牌接口请求体
type PlayRequest struct {
	Cards []int `json:"cards"`
}

// Response 保留 room 组件原有导出类型名，实际使用公共响应结构。
type Response = common.Response

// Match 开始匹配：从会话取 UID 入队；凑满 3 人时创建房间并广播 room.onMatchSuccess
func (c *Component) Match(ctx context.Context, in *MatchRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	mode := 1
	if in != nil && in.Mode > 0 {
		mode = in.Mode
	}
	room, err := c.manager.Match(uid, c.nickname(ctx), mode)
	if err != nil {
		return errorResponse(err), nil
	}
	if room == nil {
		// 仍在排队，先返回 ok，等凑齐后再由服务端推送
		return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
	}
	players := room.SnapshotPlayers()
	c.broadcastPlayers("room.onMatchSuccess", map[string]interface{}{"roomId": room.ID, "seats": players, "mode": room.Mode}, players)
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// MatchCancel 取消匹配
func (c *Component) MatchCancel(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	if err := c.manager.Cancel(uid); err != nil {
		return errorResponse(err), nil
	}
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// Ready 点"准备"：三人就绪后自动发牌，向各玩家推送 room.onDeal（各自手牌）并广播叫地主回合
func (c *Component) Ready(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	deals, err := c.manager.Ready(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	if deals != nil {
		// 发牌：每人单独推送自己的手牌
		for playerUID, deal := range deals {
			c.push("room.onDeal", playerUID, deal)
		}
		// 广播：0 号位先叫地主
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": 0, "thinkTimeSec": 30, "phase": "calling"}, c.playersFor(uid))
	}
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// CallLandlord 叫地主：广播 room.onCall；叫完后广播地主手牌与出牌回合
func (c *Component) CallLandlord(ctx context.Context, in *CallRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok || in == nil {
		return common.NewResponse(common.CodeBadParam, "参数错误"), nil
	}
	room, err := c.manager.CallLandlord(uid, in.Score)
	if err != nil {
		return errorResponse(err), nil
	}
	players := room.SnapshotPlayers()
	state, _ := c.manager.Reconnect(uid)
	nextSeat := state.CallSeat
	if state.State == gameroom.StatePlaying {
		nextSeat = state.TurnSeat
	}
	c.broadcastPlayers("room.onCall", map[string]interface{}{"seat": roomSeat(players, uid), "score": in.Score, "nextSeat": nextSeat, "landlordSeat": state.LandlordSeat, "phase": state.State}, players)
	// 叫地主结束进入出牌：向每人推送地主是谁，并广播出牌回合
	if state, err := c.manager.Reconnect(uid); err == nil && state.State == gameroom.StatePlaying {
		for _, player := range players {
			if hand, handErr := c.manager.Reconnect(player.UID); handErr == nil {
				c.push("room.onHand", player.UID, map[string]interface{}{"landlordSeat": hand.LandlordSeat, "cards": hand.HandCards})
			}
		}
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "phase": "playing"}, players)
	}
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// Play 出牌：广播 room.onPlay；若本局结束则广播 room.onGameOver（结算），否则广播下一回合
func (c *Component) Play(ctx context.Context, in *PlayRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok || in == nil || len(in.Cards) == 0 {
		return common.NewResponse(common.CodeBadParam, "参数错误"), nil
	}
	play, settlement, err := c.manager.Play(uid, in.Cards)
	if err != nil {
		return errorResponse(err), nil
	}
	if settlement != nil {
		players := settlementPlayers(settlement)
		c.broadcastPlayers("room.onPlay", map[string]interface{}{"seat": play.Seat, "cards": play.Cards, "remain": 0}, players)
		c.broadcastPlayers("room.onGameOver", settlement, players)
	} else {
		state, _ := c.manager.Reconnect(uid)
		players := c.playersFor(uid)
		c.broadcastPlayers("room.onPlay", map[string]interface{}{"seat": play.Seat, "cards": play.Cards, "remain": len(state.HandCards)}, players)
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "phase": "playing"}, players)
	}
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// Pass 过牌：广播 room.onPass；两家都过则清空上一手（cleared=true）
func (c *Component) Pass(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	last, err := c.manager.Pass(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	state, _ := c.manager.Reconnect(uid)
	players := c.playersFor(uid)
	c.broadcastPlayers("room.onPass", map[string]interface{}{"seat": state.Seat, "cleared": last == nil}, players)
	c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "lastPlay": last, "phase": "playing"}, players)
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// Reconnect 断线重连：返回当前对局完整快照（状态/座位/手牌/轮到谁）
func (c *Component) Reconnect(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	state, err := c.manager.Reconnect(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	return common.NewResponse(common.CodeOK, "ok", state), nil
}

// Leave 离开房间（等同取消匹配/离桌）
func (c *Component) Leave(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	if err := c.manager.Cancel(uid); err != nil {
		return errorResponse(err), nil
	}
	return common.NewResponse(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

// uid 从 Pitaya 会话取当前玩家 UID（未登录或非法则返回 false）
func (c *Component) uid(ctx context.Context) (uint64, bool) {
	session := c.app.GetSessionFromCtx(ctx)
	if session == nil || session.UID() == "" {
		return 0, false
	}
	uid, err := strconv.ParseUint(session.UID(), 10, 64)
	return uid, err == nil && uid > 0
}

// nickname 从会话取玩家昵称，缺失时用"玩家+UID"兜底
func (c *Component) nickname(ctx context.Context) string {
	if session := c.app.GetSessionFromCtx(ctx); session != nil {
		if name := session.String("fireland.nickname"); name != "" {
			return name
		}
		return "玩家" + session.UID()
	}
	return "玩家"
}

// playersFor 取当前玩家所在房间的三家座位信息
func (c *Component) playersFor(uid uint64) []gameroom.SeatView {
	state, err := c.manager.Reconnect(uid)
	if err != nil {
		return nil
	}
	room, _ := c.manager.MatchRoom(state.RoomID)
	if room == nil {
		return nil
	}
	return room.SnapshotPlayers()
}

// push 向单个玩家推送事件
func (c *Component) push(route string, uid uint64, payload interface{}) {
	_, _ = c.app.SendPushToUsers(route, payload, []string{strconv.FormatUint(uid, 10)}, "fireland")
}

// broadcastPlayers 向房间内所有玩家广播事件
func (c *Component) broadcastPlayers(route string, payload interface{}, players []gameroom.SeatView) {
	uids := make([]string, 0, len(players))
	for _, player := range players {
		uids = append(uids, strconv.FormatUint(player.UID, 10))
	}
	_, _ = c.app.SendPushToUsers(route, payload, uids, "fireland")
}

// roomSeat 按 UID 查座位号，找不到返回 -1
func roomSeat(players []gameroom.SeatView, uid uint64) int {
	for _, player := range players {
		if player.UID == uid {
			return player.Seat
		}
	}
	return -1
}

func settlementPlayers(settlement *gameroom.Settlement) []gameroom.SeatView {
	players := make([]gameroom.SeatView, 0, len(settlement.Players))
	for _, player := range settlement.Players {
		if player != nil {
			players = append(players, gameroom.SeatView{UID: player.UID, Nickname: player.Nickname, Seat: player.Seat, Score: player.Score})
		}
	}
	return players
}

// errorResponse 把房间业务错误翻译成对外错误码与中文提示
func errorResponse(err error) *Response {
	switch {
	case errors.Is(err, gameroom.ErrAlreadyInMatch):
		return common.NewResponse(common.CodeAlreadyInMatch, "已在匹配或房间中", nil)
	case errors.Is(err, gameroom.ErrNotInRoom):
		return common.NewResponse(common.CodeNotInRoom, "不在房间中", nil)
	case errors.Is(err, gameroom.ErrNotYourTurn):
		return common.NewResponse(common.CodeNotYourTurn, "非己方回合", nil)
	case errors.Is(err, gameroom.ErrCardsNotOwned):
		return common.NewResponse(common.CodeCardsNotOwned, "出牌不属于手牌", nil)
	case errors.Is(err, gameroom.ErrIllegalPlay):
		return common.NewResponse(common.CodeIllegalPlay, "出牌不合法", nil)
	case errors.Is(err, gameroom.ErrRoomState), errors.Is(err, gameroom.ErrCannotPass):
		return common.NewResponse(common.CodeRoomState, "房间状态不允许该操作", nil)
	default:
		return common.NewResponse(common.CodeSystemError, "系统错误", nil)
	}
}
