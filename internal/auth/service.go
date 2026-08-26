// Package auth 提供账号注册、登录、游客登录与会话（token）管理，
// 支持 SQL/Redis 持久化存储，也内置了内存版实现用于无外部依赖的场景。
package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/redis/go-redis/v9"
)

var (
	ErrAccountExists      = errors.New("account already exists") // 账号已存在
	ErrInvalidCredentials = errors.New("invalid credentials")    // 账号或密码错误
	ErrNotLoggedIn        = errors.New("not logged in")          // 未登录 / token 无效或过期
	ErrInvalidInput       = errors.New("invalid input")          // 输入参数不合法
)

// sessionTTL 会话 token 的有效期：7 天
const sessionTTL = 7 * 24 * time.Hour

// User 表示一个注册用户（与存储层对应的数据模型）
type User struct {
	UID          uint64 // 用户唯一 ID
	Account      string // 登录账号
	PasswordHash string // bcrypt 密码哈希
	Nickname     string // 昵称
	Avatar       string // 头像
}

// RegisterInput 注册接口的入参
type RegisterInput struct {
	Account  string
	Password string
	Nickname string
}

// LoginInput 登录接口的入参
type LoginInput struct {
	Account  string
	Password string
}

// Result 注册/登录/恢复会话成功后返回给客户端的结果
type Result struct {
	UID      uint64 `json:"uid"`
	Token    string `json:"token"` // 会话 token，后续请求凭此鉴权
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

// UserStore 用户数据的存取抽象，可用 SQL 或内存实现
type UserStore interface {
	Create(ctx context.Context, user User) (uint64, error)       // 创建用户，返回新 UID
	ByAccount(ctx context.Context, account string) (User, error) // 按账号查用户，未找到返回 sql.ErrNoRows
	ByUID(ctx context.Context, uid uint64) (User, error)         // 按 UID 查用户，未找到返回 sql.ErrNoRows
}

// SessionStore 会话 token 的存取抽象，可用 Redis 或内存实现
type SessionStore interface {
	Set(ctx context.Context, token string, uid uint64, ttl time.Duration) error // 保存 token -> uid 映射
	Get(ctx context.Context, token string) (uint64, error)                      // 按 token 取 uid，未命中返回 redis.Nil
	Delete(ctx context.Context, token string) error                             // 删除 token（登出）
}

// Service 是认证服务的核心业务逻辑，组合用户存储与会话存储
type Service struct {
	users    UserStore
	sessions SessionStore
}

// NewService 创建一个认证服务
func NewService(users UserStore, sessions SessionStore) *Service {
	return &Service{users: users, sessions: sessions}
}

// Register 注册新账号：校验输入 -> 检查账号唯一 -> bcrypt 哈希密码 -> 创建用户 -> 签发会话
func (s *Service) Register(ctx context.Context, in RegisterInput) (Result, error) {
	account := strings.TrimSpace(in.Account)
	// 校验：账号非空且 <=64 字符，密码长度 6~128
	if account == "" || len(account) > 64 || len(in.Password) < 6 || len(in.Password) > 128 {
		return Result{}, ErrInvalidInput
	}
	// 检查账号是否已存在；存储报错（非"未找到"）视为内部错误返回
	if _, err := s.users.ByAccount(ctx, account); err == nil {
		return Result{}, ErrAccountExists
	} else if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, ErrNotLoggedIn) {
		return Result{}, fmt.Errorf("lookup account: %w", err)
	}
	// 使用 bcrypt 对密码做不可逆哈希，绝不存储明文
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Result{}, fmt.Errorf("hash password: %w", err)
	}
	uid, err := s.users.Create(ctx, User{Account: account, PasswordHash: string(hash), Nickname: strings.TrimSpace(in.Nickname)})
	if err != nil {
		return Result{}, err
	}
	// 注册成功后直接登录并签发 token
	return s.issue(ctx, uid, account, strings.TrimSpace(in.Nickname), "")
}

// Login 账号密码登录：校验输入 -> 查用户 -> 比对密码哈希 -> 签发会话
func (s *Service) Login(ctx context.Context, in LoginInput) (Result, error) {
	account := strings.TrimSpace(in.Account)
	if account == "" || in.Password == "" {
		return Result{}, ErrInvalidInput
	}
	user, err := s.users.ByAccount(ctx, account)
	// 账号不存在统一返回"凭据无效"，避免暴露账号是否注册
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, fmt.Errorf("lookup account: %w", err)
	}
	// 比对 bcrypt 哈希验证密码
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		return Result{}, ErrInvalidCredentials
	}
	return s.issue(ctx, user.UID, user.Account, user.Nickname, user.Avatar)
}

// Guest 游客登录：随机生成 guest_ 前缀账号并直接创建（无密码），自动签发会话
func (s *Service) Guest(ctx context.Context) (Result, error) {
	buf := make([]byte, 12)
	if _, err := rand.Read(buf); err != nil {
		return Result{}, fmt.Errorf("generate guest account: %w", err)
	}
	account := "guest_" + hex.EncodeToString(buf)
	uid, err := s.users.Create(ctx, User{Account: account, Nickname: "游客"})
	if err != nil {
		return Result{}, err
	}
	return s.issue(ctx, uid, account, "游客", "")
}

// ResolveSession 校验 token 并解析出对应用户 UID；无效/过期返回 ErrNotLoggedIn
func (s *Service) ResolveSession(ctx context.Context, token string) (uint64, error) {
	if strings.TrimSpace(token) == "" {
		return 0, ErrNotLoggedIn
	}
	uid, err := s.sessions.Get(ctx, token)
	// Redis 未命中（redis.Nil）或 SQL 未找到均视为未登录
	if errors.Is(err, redis.Nil) || errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotLoggedIn
	}
	if err != nil {
		return 0, err
	}
	return uid, nil
}

// Resume 用已有 token 恢复登录态（例如前端刷新页面后自动续期登录）
func (s *Service) Resume(ctx context.Context, token string) (Result, error) {
	uid, err := s.ResolveSession(ctx, token)
	if err != nil {
		return Result{}, err
	}
	user, err := s.users.ByUID(ctx, uid)
	if err != nil {
		return Result{}, fmt.Errorf("lookup session user: %w", err)
	}
	return Result{UID: uid, Token: token, Nickname: user.Nickname, Avatar: user.Avatar}, nil
}

// Logout 登出：删除会话 token，使该 token 失效
func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return ErrNotLoggedIn
	}
	return s.sessions.Delete(ctx, token)
}

// issue 内部方法：生成随机 token 并写入会话存储，返回给客户端的登录结果
func (s *Service) issue(ctx context.Context, uid uint64, account, nickname, avatar string) (Result, error) {
	buf := make([]byte, 32)
	if _, err := rand.Read(buf); err != nil {
		return Result{}, fmt.Errorf("generate session token: %w", err)
	}
	token := hex.EncodeToString(buf)
	if err := s.sessions.Set(ctx, token, uid, sessionTTL); err != nil {
		return Result{}, fmt.Errorf("store session: %w", err)
	}
	return Result{UID: uid, Token: token, Nickname: nickname, Avatar: avatar}, nil
}

// memoryUserStore 内存版用户存储：用 map 按账号保存用户，进程内有效，重启即失
type memoryUserStore struct {
	mu     sync.RWMutex
	nextID uint64 // 自增 UID 分配器
	users  map[string]User
}

// NewMemoryUserStore 创建内存版用户存储（UID 从 1 开始）
func NewMemoryUserStore() UserStore {
	return &memoryUserStore{nextID: 1, users: make(map[string]User)}
}

// Create 创建用户；账号已存在返回 ErrAccountExists
func (s *memoryUserStore) Create(_ context.Context, user User) (uint64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.users[user.Account]; ok {
		return 0, ErrAccountExists
	}
	user.UID = s.nextID
	s.nextID++
	s.users[user.Account] = user
	return user.UID, nil
}

// ByAccount 按账号查用户；不存在返回 sql.ErrNoRows（与 SQL 实现保持一致语义）
func (s *memoryUserStore) ByAccount(_ context.Context, account string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[account]
	if !ok {
		return User{}, sql.ErrNoRows
	}
	return user, nil
}

// ByUID 按 UID 查用户；不存在返回 sql.ErrNoRows
func (s *memoryUserStore) ByUID(_ context.Context, uid uint64) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, user := range s.users {
		if user.UID == uid {
			return user, nil
		}
	}
	return User{}, sql.ErrNoRows
}

// memorySessionStore 内存版会话存储：map 保存 token -> uid，忽略 TTL（不自动过期）
type memorySessionStore struct {
	mu       sync.RWMutex
	sessions map[string]uint64
}

// NewMemorySessionStore 创建内存版会话存储
func NewMemorySessionStore() SessionStore {
	return &memorySessionStore{sessions: make(map[string]uint64)}
}

// Set 保存 token -> uid 映射；内存版忽略 ttl 参数
func (s *memorySessionStore) Set(_ context.Context, token string, uid uint64, _ time.Duration) error {
	s.mu.Lock()
	s.sessions[token] = uid
	s.mu.Unlock()
	return nil
}

// Get 按 token 取 uid；未命中返回 redis.Nil（与 Redis 实现保持一致语义）
func (s *memorySessionStore) Get(_ context.Context, token string) (uint64, error) {
	s.mu.RLock()
	uid, ok := s.sessions[token]
	s.mu.RUnlock()
	if !ok {
		return 0, redis.Nil
	}
	return uid, nil
}

// Delete 删除 token（登出时使会话失效）
func (s *memorySessionStore) Delete(_ context.Context, token string) error {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
	return nil
}
