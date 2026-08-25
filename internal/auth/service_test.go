package auth

import (
	"context"
	"testing"
)

func TestServiceRegisterLoginSession(t *testing.T) {
	users := NewMemoryUserStore()
	sessions := NewMemorySessionStore()
	service := NewService(users, sessions)

	registered, err := service.Register(context.Background(), RegisterInput{Account: "alice", Password: "secret", Nickname: "Alice"})
	if err != nil {
		t.Fatalf("register: %v", err)
	}
	if registered.UID == 0 || registered.Token == "" {
		t.Fatalf("register response missing uid/token: %#v", registered)
	}
	if _, err := service.Register(context.Background(), RegisterInput{Account: "alice", Password: "secret"}); err != ErrAccountExists {
		t.Fatalf("duplicate register error = %v, want %v", err, ErrAccountExists)
	}

	loggedIn, err := service.Login(context.Background(), LoginInput{Account: "alice", Password: "secret"})
	if err != nil {
		t.Fatalf("login: %v", err)
	}
	uid, err := service.ResolveSession(context.Background(), loggedIn.Token)
	if err != nil || uid != registered.UID {
		t.Fatalf("resolve session = %d, %v; want %d, nil", uid, err, registered.UID)
	}
	if _, err := service.Login(context.Background(), LoginInput{Account: "alice", Password: "wrong"}); err != ErrInvalidCredentials {
		t.Fatalf("wrong password error = %v, want %v", err, ErrInvalidCredentials)
	}
	if err := service.Logout(context.Background(), loggedIn.Token); err != nil {
		t.Fatalf("logout: %v", err)
	}
	if _, err := service.ResolveSession(context.Background(), loggedIn.Token); err != ErrNotLoggedIn {
		t.Fatalf("resolved logged-out token with error %v", err)
	}
}
