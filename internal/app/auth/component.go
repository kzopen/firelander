package authapp

import (
	"context"
	"errors"
	"strconv"

	"github.com/fireland/game/internal/auth"
	"github.com/fireland/game/internal/common"
	"github.com/sirupsen/logrus"
	"github.com/topfreegames/pitaya/v2"
	"github.com/topfreegames/pitaya/v2/component"
)

type Component struct {
	component.Base
	app     pitaya.Pitaya
	service *auth.Service
}

func New(app pitaya.Pitaya, service *auth.Service) *Component {
	return &Component{app: app, service: service}
}

type RegisterRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

type LoginRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

type EmptyRequest struct{}

type Response struct {
	Code int         `json:"code"`
	Msg  string      `json:"msg"`
	Data interface{} `json:"data,omitempty"`
}

func (c *Component) Register(ctx context.Context, in *RegisterRequest) (*Response, error) {
	if in == nil {
		logrus.Debug("auth.register rejected: nil request")
		return response(common.CodeBadParam, "参数错误"), nil
	}
	logrus.WithField("account", in.Account).Debug("auth.register received")
	result, err := c.service.Register(ctx, auth.RegisterInput{Account: in.Account, Password: in.Password, Nickname: in.Nickname})
	if err != nil {
		logrus.WithError(err).WithField("account", in.Account).Debug("auth.register failed")
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	logrus.WithFields(logrus.Fields{"account": in.Account, "uid": result.UID}).Debug("auth.register completed")
	return response(common.CodeOK, "ok", result), nil
}

func (c *Component) Login(ctx context.Context, in *LoginRequest) (*Response, error) {
	if in == nil {
		return response(common.CodeBadParam, "参数错误"), nil
	}
	result, err := c.service.Login(ctx, auth.LoginInput{Account: in.Account, Password: in.Password})
	if err != nil {
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	return response(common.CodeOK, "ok", result), nil
}

func (c *Component) Guest(ctx context.Context, _ *EmptyRequest) (*Response, error) {
	result, err := c.service.Guest(ctx)
	if err != nil {
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	return response(common.CodeOK, "ok", result), nil
}

func (c *Component) Logout(ctx context.Context, _ *EmptyRequest) (*Response, error) {
	session := c.app.GetSessionFromCtx(ctx)
	if session == nil {
		return response(common.CodeNotLoggedIn, "未登录"), nil
	}
	token := session.String("fireland.session_token")
	if err := c.service.Logout(ctx, token); err != nil {
		return errorResponse(err), nil
	}
	return response(common.CodeOK, "ok"), nil
}

func (c *Component) bindSession(ctx context.Context, uid uint64, token, nickname string) {
	if session := c.app.GetSessionFromCtx(ctx); session != nil {
		_ = session.Bind(ctx, strconv.FormatUint(uid, 10))
		_ = session.Set("fireland.session_token", token)
		_ = session.Set("fireland.nickname", nickname)
	}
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
	case errors.Is(err, auth.ErrInvalidInput):
		return response(common.CodeBadParam, "参数错误")
	case errors.Is(err, auth.ErrAccountExists):
		return response(common.CodeAccountExists, "账号已存在")
	case errors.Is(err, auth.ErrInvalidCredentials):
		return response(common.CodeAccountOrPassWrong, "账号或密码错误")
	case errors.Is(err, auth.ErrNotLoggedIn):
		return response(common.CodeNotLoggedIn, "未登录")
	default:
		return response(common.CodeSystemError, "系统错误")
	}
}
