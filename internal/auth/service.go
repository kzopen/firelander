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
	ErrAccountExists      = errors.New("account already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrNotLoggedIn        = errors.New("not logged in")
	ErrInvalidInput       = errors.New("invalid input")
)

const sessionTTL = 7 * 24 * time.Hour

type User struct {
	UID          uint64
	Account      string
	PasswordHash string
	Nickname     string
	Avatar       string
}

type RegisterInput struct {
	Account  string
	Password string
	Nickname string
}

type LoginInput struct {
	Account  string
	Password string
}

type Result struct {
	UID      uint64 `json:"uid"`
	Token    string `json:"token"`
	Nickname string `json:"nickname"`
	Avatar   string `json:"avatar"`
}

type UserStore interface {
	Create(ctx context.Context, user User) (uint64, error)
	ByAccount(ctx context.Context, account string) (User, error)
}

type SessionStore interface {
	Set(ctx context.Context, token string, uid uint64, ttl time.Duration) error
	Get(ctx context.Context, token string) (uint64, error)
	Delete(ctx context.Context, token string) error
}

type Service struct {
	users    UserStore
	sessions SessionStore
}

func NewService(users UserStore, sessions SessionStore) *Service {
	return &Service{users: users, sessions: sessions}
}

func (s *Service) Register(ctx context.Context, in RegisterInput) (Result, error) {
	account := strings.TrimSpace(in.Account)
	if account == "" || len(account) > 64 || len(in.Password) < 6 || len(in.Password) > 128 {
		return Result{}, ErrInvalidInput
	}
	if _, err := s.users.ByAccount(ctx, account); err == nil {
		return Result{}, ErrAccountExists
	} else if !errors.Is(err, sql.ErrNoRows) && !errors.Is(err, ErrNotLoggedIn) {
		return Result{}, fmt.Errorf("lookup account: %w", err)
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return Result{}, fmt.Errorf("hash password: %w", err)
	}
	uid, err := s.users.Create(ctx, User{Account: account, PasswordHash: string(hash), Nickname: strings.TrimSpace(in.Nickname)})
	if err != nil {
		return Result{}, err
	}
	return s.issue(ctx, uid, account, strings.TrimSpace(in.Nickname), "")
}

func (s *Service) Login(ctx context.Context, in LoginInput) (Result, error) {
	account := strings.TrimSpace(in.Account)
	if account == "" || in.Password == "" {
		return Result{}, ErrInvalidInput
	}
	user, err := s.users.ByAccount(ctx, account)
	if errors.Is(err, sql.ErrNoRows) {
		return Result{}, ErrInvalidCredentials
	}
	if err != nil {
		return Result{}, fmt.Errorf("lookup account: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(in.Password)) != nil {
		return Result{}, ErrInvalidCredentials
	}
	return s.issue(ctx, user.UID, user.Account, user.Nickname, user.Avatar)
}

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

func (s *Service) ResolveSession(ctx context.Context, token string) (uint64, error) {
	if strings.TrimSpace(token) == "" {
		return 0, ErrNotLoggedIn
	}
	uid, err := s.sessions.Get(ctx, token)
	if errors.Is(err, redis.Nil) || errors.Is(err, sql.ErrNoRows) {
		return 0, ErrNotLoggedIn
	}
	if err != nil {
		return 0, err
	}
	return uid, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if strings.TrimSpace(token) == "" {
		return ErrNotLoggedIn
	}
	return s.sessions.Delete(ctx, token)
}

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

type memoryUserStore struct {
	mu     sync.RWMutex
	nextID uint64
	users  map[string]User
}

func NewMemoryUserStore() UserStore {
	return &memoryUserStore{nextID: 1, users: make(map[string]User)}
}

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

func (s *memoryUserStore) ByAccount(_ context.Context, account string) (User, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	user, ok := s.users[account]
	if !ok {
		return User{}, sql.ErrNoRows
	}
	return user, nil
}

type memorySessionStore struct {
	mu       sync.RWMutex
	sessions map[string]uint64
}

func NewMemorySessionStore() SessionStore {
	return &memorySessionStore{sessions: make(map[string]uint64)}
}

func (s *memorySessionStore) Set(_ context.Context, token string, uid uint64, _ time.Duration) error {
	s.mu.Lock()
	s.sessions[token] = uid
	s.mu.Unlock()
	return nil
}

func (s *memorySessionStore) Get(_ context.Context, token string) (uint64, error) {
	s.mu.RLock()
	uid, ok := s.sessions[token]
	s.mu.RUnlock()
	if !ok {
		return 0, redis.Nil
	}
	return uid, nil
}

func (s *memorySessionStore) Delete(_ context.Context, token string) error {
	s.mu.Lock()
	delete(s.sessions, token)
	s.mu.Unlock()
	return nil
}
