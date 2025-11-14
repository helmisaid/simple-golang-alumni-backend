package service

import (
	"context"
	"errors"
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"go-mongo/utils"
	"strings"
)

type IAuthService interface {
	RegisterLogic(ctx context.Context, req model.RegisterRequest) (*model.User, error)
	LoginLogic(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error)
}

type AuthService struct {
	repo repository.IAuthRepository
}

func NewAuthService(repo repository.IAuthRepository) IAuthService {
	return &AuthService{repo: repo}
}

// Register
func (s *AuthService) RegisterLogic(ctx context.Context, req model.RegisterRequest) (*model.User, error) {
	// 1. Validasi Input
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return nil, errors.New("Username, email, dan password harus diisi")
	}

	// 2. Logika Bisnis
	req.Role = strings.ToLower(req.Role)
	if req.Role != "admin" && req.Role != "user" {
		req.Role = "user"
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return nil, errors.New("Gagal memproses password")
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash,
		Role:         req.Role,
	}

	// 3. Panggil Repository
	if err := s.repo.CreateUser(ctx, user); err != nil {
		return nil, err 
	}

	// 4. Kembalikan data
	return user, nil
}

// Login
func (s *AuthService) LoginLogic(ctx context.Context, req model.LoginRequest) (*model.LoginResponse, error) {
	// Validasi Input
	if req.Username == "" || req.Password == "" {
		return nil, errors.New("username dan password kudu di isi")
	}

	user, err := s.repo.GetUserByLogin(ctx, req.Username)
	if err != nil {
		return nil, err
	}
	
	if user == nil {
		return nil, errors.New("username atau password salah")
	}

	// Cek Password
	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return nil, errors.New("username atau password salah")
	}

	// Generate Token
	token, err := utils.GenerateToken(*user)
	if err != nil {
		return nil, errors.New("Gagal membuat token")
	}

	user.PasswordHash = ""
	response := model.LoginResponse{User: *user, Token: token}
	return &response, nil
}