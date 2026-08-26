// Package authapp 是认证服务的 Pitaya 协议层（component）：
// 接收前端请求、调用 internal/auth 的业务逻辑、把结果包装成统一 Response、
// 并把登录态（UID/token/昵称）绑定到 Pitaya 会话上。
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

// Component auth 组件：以 Pitaya component 形式对外暴露 Register/Login/Guest 等路由
type Component struct {
	component.Base
	app     pitaya.Pitaya
	service *auth.Service
}

// New 创建 auth 组件
func New(app pitaya.Pitaya, service *auth.Service) *Component {
	return &Component{app: app, service: service}
}

// RegisterRequest 注册接口请求体
type RegisterRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
	Nickname string `json:"nickname"`
}

// LoginRequest 登录接口请求体
type LoginRequest struct {
	Account  string `json:"account"`
	Password string `json:"password"`
}

// ResumeRequest 恢复登录接口请求体
type ResumeRequest struct {
	Token string `json:"token"`
}

// EmptyRequest 无参数的请求（Guest/Logout 用）
type EmptyRequest struct{}

// Response 保留 auth 组件原有导出类型名，实际使用公共响应结构。
type Response = common.Response

// Register 处理注册请求：调业务层注册，成功后绑定会话，返回 uid/token
func (c *Component) Register(ctx context.Context, in *RegisterRequest) (*Response, error) {
	if in == nil {
		logrus.Debug("auth.register rejected: nil request")
		return common.NewResponse(common.CodeBadParam, "参数错误"), nil
	}
	logrus.WithField("account", in.Account).Debug("auth.register received")
	result, err := c.service.Register(ctx, auth.RegisterInput{Account: in.Account, Password: in.Password, Nickname: in.Nickname})
	if err != nil {
		logrus.WithError(err).WithField("account", in.Account).Debug("auth.register failed")
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	logrus.WithFields(logrus.Fields{"account": in.Account, "uid": result.UID}).Debug("auth.register completed")
	return common.NewResponse(common.CodeOK, "ok", result), nil
}

// Login 处理登录请求：校验账号密码，成功后绑定会话
func (c *Component) Login(ctx context.Context, in *LoginRequest) (*Response, error) {
	if in == nil {
		return common.NewResponse(common.CodeBadParam, "参数错误"), nil
	}
	result, err := c.service.Login(ctx, auth.LoginInput{Account: in.Account, Password: in.Password})
	if err != nil {
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	return common.NewResponse(common.CodeOK, "ok", result), nil
}

// Guest 游客登录：免注册直接创建游客账号并绑定会话
func (c *Component) Guest(ctx context.Context, _ *EmptyRequest) (*Response, error) {
	result, err := c.service.Guest(ctx)
	if err != nil {
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	return common.NewResponse(common.CodeOK, "ok", result), nil
}

// Resume 用已有 token 恢复登录态（前端刷新/重连后调用）
func (c *Component) Resume(ctx context.Context, in *ResumeRequest) (*Response, error) {
	if in == nil {
		return common.NewResponse(common.CodeBadParam, "参数错误"), nil
	}
	result, err := c.service.Resume(ctx, in.Token)
	if err != nil {
		return errorResponse(err), nil
	}
	c.bindSession(ctx, result.UID, result.Token, result.Nickname)
	return common.NewResponse(common.CodeOK, "ok", result), nil
}

// Logout 登出：从当前 Pitaya 会话取 token 并使其失效
func (c *Component) Logout(ctx context.Context, _ *EmptyRequest) (*Response, error) {
	session := c.app.GetSessionFromCtx(ctx)
	if session == nil {
		return common.NewResponse(common.CodeNotLoggedIn, "未登录"), nil
	}
	token := session.String("fireland.session_token")
	if err := c.service.Logout(ctx, token); err != nil {
		return errorResponse(err), nil
	}
	return common.NewResponse(common.CodeOK, "ok"), nil
}

// bindSession 把登录结果写入 Pitaya 会话：
// UID 绑定（后续路由可凭会话取身份）、token/昵称存会话属性
func (c *Component) bindSession(ctx context.Context, uid uint64, token, nickname string) {
	if session := c.app.GetSessionFromCtx(ctx); session != nil {
		_ = session.Bind(ctx, strconv.FormatUint(uid, 10))
		_ = session.Set("fireland.session_token", token)
		_ = session.Set("fireland.nickname", nickname)
	}
}

// errorResponse 把业务错误翻译成对外错误码与中文提示
func errorResponse(err error) *Response {
	switch {
	case errors.Is(err, auth.ErrInvalidInput):
		return common.NewResponse(common.CodeBadParam, "参数错误")
	case errors.Is(err, auth.ErrAccountExists):
		return common.NewResponse(common.CodeAccountExists, "账号已存在")
	case errors.Is(err, auth.ErrInvalidCredentials):
		return common.NewResponse(common.CodeAccountOrPassWrong, "账号或密码错误")
	case errors.Is(err, auth.ErrNotLoggedIn):
		return common.NewResponse(common.CodeNotLoggedIn, "未登录")
	default:
		return common.NewResponse(common.CodeSystemError, "系统错误")
	}
}
