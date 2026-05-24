package service

import (
	"context"
	"strings"

	dtorequest "blogflow/internal/model/dto/request"
	dtoresponse "blogflow/internal/model/dto/response"
	"blogflow/internal/model/entity"
	"blogflow/internal/repository"
	"blogflow/pkg/auth"
	bizerrors "blogflow/pkg/errors"

	"golang.org/x/crypto/bcrypt"
)

type authService struct {
	userRepo     repository.UserRepository
	tokenManager *auth.TokenManager
}

func NewAuthService(userRepo repository.UserRepository, tokenManager *auth.TokenManager) AuthService {
	return &authService{userRepo: userRepo, tokenManager: tokenManager}
}

func (svc *authService) Register(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error) {
	username, password, err := normalizeAuthRequest(req)
	if err != nil {
		return nil, err
	}

	existing, err := svc.userRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, bizerrors.New(bizerrors.CodeBadRequest, "username already exists")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	user := &entity.User{
		Username:     username,
		Email:        compatibilityEmail(username),
		Password:     string(hash),
		PasswordHash: string(hash),
	}
	if err := svc.userRepo.Create(ctx, user); err != nil {
		return nil, err
	}

	return svc.authResponse(user)
}

func (svc *authService) Login(ctx context.Context, req dtorequest.AuthRequest) (*dtoresponse.AuthResponse, error) {
	username, password, err := normalizeAuthRequest(req)
	if err != nil {
		return nil, err
	}

	user, err := svc.userRepo.FindByUsername(ctx, username)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "invalid username or password")
	}
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "invalid username or password")
	}

	return svc.authResponse(user)
}

func (svc *authService) CurrentUser(ctx context.Context, userID uint) (*dtoresponse.UserResponse, error) {
	user, err := svc.userRepo.FindByID(ctx, userID)
	if err != nil {
		return nil, err
	}
	if user == nil {
		return nil, bizerrors.New(bizerrors.CodeUnauthorized, "user not found")
	}

	return &dtoresponse.UserResponse{ID: user.ID, Username: user.Username}, nil
}

func (svc *authService) authResponse(user *entity.User) (*dtoresponse.AuthResponse, error) {
	token, err := svc.tokenManager.Generate(user.ID, user.Username)
	if err != nil {
		return nil, err
	}

	return &dtoresponse.AuthResponse{
		Token: token,
		User:  dtoresponse.UserResponse{ID: user.ID, Username: user.Username},
	}, nil
}

func normalizeAuthRequest(req dtorequest.AuthRequest) (string, string, error) {
	username := strings.TrimSpace(req.Username)
	password := strings.TrimSpace(req.Password)
	if username == "" || password == "" {
		return "", "", bizerrors.New(bizerrors.CodeBadRequest, "username and password are required")
	}
	if len(username) > 64 {
		return "", "", bizerrors.New(bizerrors.CodeBadRequest, "username is too long")
	}
	if len(password) < 6 {
		return "", "", bizerrors.New(bizerrors.CodeBadRequest, "password must be at least 6 characters")
	}
	return username, password, nil
}

func compatibilityEmail(username string) string {
	return username + "@local.invalid"
}
