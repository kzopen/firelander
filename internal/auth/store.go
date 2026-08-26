package auth

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"time"

	"github.com/fireland/game/internal/db"
	"github.com/redis/go-redis/v9"
)

type SQLUserStore struct {
	DB *sql.DB
}

func (s *SQLUserStore) Create(ctx context.Context, user User) (uint64, error) {
	if s == nil || s.DB == nil {
		return 0, fmt.Errorf("mysql unavailable")
	}
	tx, err := s.DB.BeginTx(ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("begin user transaction: %w", err)
	}
	defer tx.Rollback()
	now := db.UnixSeconds(time.Now())
	result, err := tx.ExecContext(ctx, `INSERT INTO user (account, password_hash, nickname, avatar, created_at, updated_at, is_deleted) VALUES (?, ?, ?, ?, ?, ?, 0)`, user.Account, user.PasswordHash, user.Nickname, user.Avatar, now, now)
	if err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}
	uid, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("read user id: %w", err)
	}
	if _, err := tx.ExecContext(ctx, `INSERT INTO user_asset (user_id, coin, diamond, created_at, updated_at, is_deleted) VALUES (?, 10000, 0, ?, ?, 0)`, uid, now, now); err != nil {
		return 0, fmt.Errorf("insert user asset: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("commit user transaction: %w", err)
	}
	return uint64(uid), nil
}

func (s *SQLUserStore) ByAccount(ctx context.Context, account string) (User, error) {
	if s == nil || s.DB == nil {
		return User{}, fmt.Errorf("mysql unavailable")
	}
	var user User
	err := s.DB.QueryRowContext(ctx, `SELECT id, account, password_hash, nickname, avatar FROM user WHERE account = ? AND is_deleted = 0 LIMIT 1`, account).
		Scan(&user.UID, &user.Account, &user.PasswordHash, &user.Nickname, &user.Avatar)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

func (s *SQLUserStore) ByUID(ctx context.Context, uid uint64) (User, error) {
	if s == nil || s.DB == nil {
		return User{}, fmt.Errorf("mysql unavailable")
	}
	var user User
	err := s.DB.QueryRowContext(ctx, `SELECT id, account, password_hash, nickname, avatar FROM user WHERE id = ? AND is_deleted = 0 LIMIT 1`, uid).
		Scan(&user.UID, &user.Account, &user.PasswordHash, &user.Nickname, &user.Avatar)
	if err != nil {
		return User{}, err
	}
	return user, nil
}

type RedisSessionStore struct {
	Client *redis.Client
}

func (s *RedisSessionStore) Set(ctx context.Context, token string, uid uint64, ttl time.Duration) error {
	if s == nil || s.Client == nil {
		return fmt.Errorf("redis unavailable")
	}
	return s.Client.Set(ctx, "fl:session:"+token, strconv.FormatUint(uid, 10), ttl).Err()
}

func (s *RedisSessionStore) Get(ctx context.Context, token string) (uint64, error) {
	if s == nil || s.Client == nil {
		return 0, fmt.Errorf("redis unavailable")
	}
	value, err := s.Client.Get(ctx, "fl:session:"+token).Result()
	if err != nil {
		return 0, err
	}
	uid, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, fmt.Errorf("parse session uid: %w", err)
	}
	return uid, nil
}

func (s *RedisSessionStore) Delete(ctx context.Context, token string) error {
	if s == nil || s.Client == nil {
		return fmt.Errorf("redis unavailable")
	}
	return s.Client.Del(ctx, "fl:session:"+token).Err()
}
