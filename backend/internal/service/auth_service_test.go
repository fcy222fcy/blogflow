package service

import (
	"context"
	"testing"
	"time"

	dtorequest "blogflow/internal/model/dto/request"
	"blogflow/internal/model/entity"
	"blogflow/pkg/auth"
	bizerrors "blogflow/pkg/errors"
)

type fakeUserRepository struct {
	byUsername map[string]*entity.User
	byID       map[uint]*entity.User
	nextID     uint
}

func newFakeUserRepository() *fakeUserRepository {
	return &fakeUserRepository{
		byUsername: make(map[string]*entity.User),
		byID:       make(map[uint]*entity.User),
		nextID:     1,
	}
}

func (repo *fakeUserRepository) Create(ctx context.Context, user *entity.User) error {
	user.ID = repo.nextID
	repo.nextID++
	copy := *user
	repo.byUsername[user.Username] = &copy
	repo.byID[user.ID] = &copy
	return nil
}

func (repo *fakeUserRepository) FindByUsername(ctx context.Context, username string) (*entity.User, error) {
	return repo.byUsername[username], nil
}

func (repo *fakeUserRepository) FindByID(ctx context.Context, id uint) (*entity.User, error) {
	return repo.byID[id], nil
}

func TestAuthServiceRegistersUserWithHashedPasswordAndToken(t *testing.T) {
	repo := newFakeUserRepository()
	service := NewAuthService(repo, auth.NewTokenManager("test-secret", time.Hour))

	result, err := service.Register(context.Background(), dtorequest.AuthRequest{
		Username: "alice",
		Password: "secret123",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Token == "" || result.User.Username != "alice" {
		t.Fatalf("unexpected auth response: %#v", result)
	}
	stored := repo.byUsername["alice"]
	if stored == nil {
		t.Fatal("expected user to be stored")
	}
	if stored.PasswordHash == "secret123" || stored.PasswordHash == "" {
		t.Fatalf("expected hashed password, got %q", stored.PasswordHash)
	}
	if stored.Email == "" {
		t.Fatal("expected compatibility email to be stored")
	}
	if stored.Password != stored.PasswordHash {
		t.Fatal("expected compatibility password column to mirror password hash")
	}
}

func TestAuthServiceRejectsDuplicateUsername(t *testing.T) {
	repo := newFakeUserRepository()
	service := NewAuthService(repo, auth.NewTokenManager("test-secret", time.Hour))
	req := dtorequest.AuthRequest{Username: "alice", Password: "secret123"}
	if _, err := service.Register(context.Background(), req); err != nil {
		t.Fatalf("initial register: %v", err)
	}

	_, err := service.Register(context.Background(), req)

	if bizErr, ok := err.(*bizerrors.Error); !ok || bizErr.Code != bizerrors.CodeBadRequest {
		t.Fatalf("expected bad request error, got %v", err)
	}
}

func TestAuthServiceLogsInWithCorrectPassword(t *testing.T) {
	repo := newFakeUserRepository()
	service := NewAuthService(repo, auth.NewTokenManager("test-secret", time.Hour))
	req := dtorequest.AuthRequest{Username: "alice", Password: "secret123"}
	if _, err := service.Register(context.Background(), req); err != nil {
		t.Fatalf("register: %v", err)
	}

	result, err := service.Login(context.Background(), req)

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if result.Token == "" || result.User.Username != "alice" {
		t.Fatalf("unexpected login response: %#v", result)
	}
}

func TestAuthServiceRejectsWrongPassword(t *testing.T) {
	repo := newFakeUserRepository()
	service := NewAuthService(repo, auth.NewTokenManager("test-secret", time.Hour))
	if _, err := service.Register(context.Background(), dtorequest.AuthRequest{
		Username: "alice",
		Password: "secret123",
	}); err != nil {
		t.Fatalf("register: %v", err)
	}

	_, err := service.Login(context.Background(), dtorequest.AuthRequest{
		Username: "alice",
		Password: "wrong-password",
	})

	if bizErr, ok := err.(*bizerrors.Error); !ok || bizErr.Code != bizerrors.CodeUnauthorized {
		t.Fatalf("expected unauthorized error, got %v", err)
	}
}
