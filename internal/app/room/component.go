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

type Component struct {
	component.Base
	app     pitaya.Pitaya
	manager *gameroom.Manager
}

func New(app pitaya.Pitaya, manager *gameroom.Manager) *Component {
	return &Component{app: app, manager: manager}
}

type MatchRequest struct {
	Mode int `json:"mode"`
}

type CallRequest struct {
	Score int `json:"score"`
}

type PlayRequest struct {
	Cards []int `json:"cards"`
}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func (c *Component) Match(ctx context.Context, in *MatchRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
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
		return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
	}
	players := room.SnapshotPlayers()
	c.broadcastPlayers("room.onMatchSuccess", map[string]interface{}{"roomId": room.ID, "seats": players, "mode": room.Mode}, players)
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) MatchCancel(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	if err := c.manager.Cancel(uid); err != nil {
		return errorResponse(err), nil
	}
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) Ready(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	deals, err := c.manager.Ready(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	if deals != nil {
		for playerUID, deal := range deals {
			c.push("room.onDeal", playerUID, deal)
		}
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": 0, "thinkTimeSec": 30, "phase": "calling"}, c.playersFor(uid))
	}
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) CallLandlord(ctx context.Context, in *CallRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok || in == nil {
		return response(common.CodeBadParam, "参数错误"), nil
	}
	room, err := c.manager.CallLandlord(uid, in.Score)
	if err != nil {
		return errorResponse(err), nil
	}
	players := room.SnapshotPlayers()
	state, _ := c.manager.Reconnect(uid)
	c.broadcastPlayers("room.onCall", map[string]interface{}{"seat": roomSeat(players, uid), "score": in.Score, "nextSeat": state.CallSeat, "phase": state.State}, players)
	if state, err := c.manager.Reconnect(uid); err == nil && state.State == gameroom.StatePlaying {
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "phase": "playing"}, players)
	}
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) Play(ctx context.Context, in *PlayRequest) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok || in == nil || len(in.Cards) == 0 {
		return response(common.CodeBadParam, "参数错误"), nil
	}
	play, settlement, err := c.manager.Play(uid, in.Cards)
	if err != nil {
		return errorResponse(err), nil
	}
	state, _ := c.manager.Reconnect(uid)
	players := c.playersFor(uid)
	c.broadcastPlayers("room.onPlay", map[string]interface{}{"seat": play.Seat, "cards": play.Cards, "remain": len(state.HandCards)}, players)
	if settlement != nil {
		c.broadcastPlayers("room.onGameOver", settlement, players)
	} else {
		c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "phase": "playing"}, players)
	}
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) Pass(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	last, err := c.manager.Pass(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	state, _ := c.manager.Reconnect(uid)
	players := c.playersFor(uid)
	c.broadcastPlayers("room.onPass", map[string]interface{}{"seat": state.Seat}, players)
	c.broadcastPlayers("room.onTurn", map[string]interface{}{"seat": state.TurnSeat, "thinkTimeSec": 30, "lastPlay": last, "phase": "playing"}, players)
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) Reconnect(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	state, err := c.manager.Reconnect(uid)
	if err != nil {
		return errorResponse(err), nil
	}
	return response(common.CodeOK, "ok", state), nil
}

func (c *Component) Leave(ctx context.Context, _ *struct{}) (*Response, error) {
	uid, ok := c.uid(ctx)
	if !ok {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	if err := c.manager.Cancel(uid); err != nil {
		return errorResponse(err), nil
	}
	return response(common.CodeOK, "ok", map[string]bool{"ok": true}), nil
}

func (c *Component) uid(ctx context.Context) (uint64, bool) {
	session := c.app.GetSessionFromCtx(ctx)
	if session == nil || session.UID() == "" {
		return 0, false
	}
	uid, err := strconv.ParseUint(session.UID(), 10, 64)
	return uid, err == nil && uid > 0
}

func (c *Component) nickname(ctx context.Context) string {
	if session := c.app.GetSessionFromCtx(ctx); session != nil {
		if name := session.String("fireland.nickname"); name != "" {
			return name
		}
		return "玩家" + session.UID()
	}
	return "玩家"
}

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

func (c *Component) push(route string, uid uint64, payload interface{}) {
	_, _ = c.app.SendPushToUsers(route, payload, []string{strconv.FormatUint(uid, 10)}, "fireland")
}

func (c *Component) broadcastPlayers(route string, payload interface{}, players []gameroom.SeatView) {
	uids := make([]string, 0, len(players))
	for _, player := range players {
		uids = append(uids, strconv.FormatUint(player.UID, 10))
	}
	_, _ = c.app.SendPushToUsers(route, payload, uids, "fireland")
}

func roomSeat(players []gameroom.SeatView, uid uint64) int {
	for _, player := range players {
		if player.UID == uid {
			return player.Seat
		}
	}
	return -1
}

func response(code common.Code, msg string, data ...interface{}) *Response {
	var payload interface{}
	if len(data) > 0 {
		payload = data[0]
	}
	return &Response{Code: int(code), Msg: msg, Data: payload}
}

func errorResponse(err error) *Response {
	switch {
	case errors.Is(err, gameroom.ErrAlreadyInMatch):
		return response(common.CodeAlreadyInMatch, "已在匹配或房间中", nil)
	case errors.Is(err, gameroom.ErrNotInRoom):
		return response(common.CodeNotInRoom, "不在房间中", nil)
	case errors.Is(err, gameroom.ErrNotYourTurn):
		return response(common.CodeNotYourTurn, "非己方回合", nil)
	case errors.Is(err, gameroom.ErrCardsNotOwned):
		return response(common.CodeCardsNotOwned, "出牌不属于手牌", nil)
	case errors.Is(err, gameroom.ErrIllegalPlay):
		return response(common.CodeIllegalPlay, "出牌不合法", nil)
	case errors.Is(err, gameroom.ErrRoomState), errors.Is(err, gameroom.ErrCannotPass):
		return response(common.CodeRoomState, "房间状态不允许该操作", nil)
	default:
		return response(common.CodeSystemError, "系统错误", nil)
	}
}
