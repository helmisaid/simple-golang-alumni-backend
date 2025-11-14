package service

import (
	"context"
	"go-mongo/app/model"
	"go-mongo/utils" 
	"testing"        

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Mock Repo
type MockAuthRepository struct {
	MockGetUserByLogin func(ctx context.Context, login string) (*model.User, error)
	MockCreateUser     func(ctx context.Context, user *model.User) error
}

func (m *MockAuthRepository) GetUserByLogin(ctx context.Context, login string) (*model.User, error) {
	return m.MockGetUserByLogin(ctx, login)
}

func (m *MockAuthRepository) CreateUser(ctx context.Context, user *model.User) error {
	return m.MockCreateUser(ctx, user)
}

// =================== TEST CASES ===================

func TestRegisterLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAuthRepository{}
	authSvc := AuthService{repo: mockRepo} 
	ctx := context.Background()

	tests := []struct {
		name      string
		req       model.RegisterRequest
		setupMock func()
		wantErr   bool
		errMsg    string
	}{
		{
			name: "Success Register User",
			req: model.RegisterRequest{
				Username: "testuser",
				Email:    "test@example.com",
				Password: "password123",
				Role:     "user",
			},
			setupMock: func() {
				mockRepo.MockCreateUser = func(ctx context.Context, user *model.User) error {
					user.ID = primitive.NewObjectID() // Simulasi database memberi ID
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "Failed Register - Empty Username",
			req: model.RegisterRequest{
				Username: "", 
				Email:    "test@example.com",
				Password: "password123",
			},
			setupMock: func() {}, 
			wantErr:   true,
			errMsg:    "Username, email, dan password harus diisi",
		},
		{
			name: "Failed Register - Duplicate User",
			req: model.RegisterRequest{
				Username: "existinguser",
				Email:    "exist@example.com",
				Password: "password123",
			},
			setupMock: func() {
				mockRepo.MockCreateUser = func(ctx context.Context, user *model.User) error {
					return mongo.WriteException{WriteErrors: []mongo.WriteError{{Code: 11000}}}
				}
			},
			wantErr: true,
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock() 

			user, err := authSvc.RegisterLogic(ctx, tt.req)

			// Cek espektasi error
			if (err != nil) != tt.wantErr {
				t.Errorf("RegisterLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			// Cek pesan error spesifik jika ada
			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("RegisterLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}

			// Cek hasil sukses
			if !tt.wantErr {
				if user == nil {
					t.Errorf("RegisterLogic() user = nil, want not nil")
					return
				}
				if user.Username != tt.req.Username {
					t.Errorf("RegisterLogic() username = %v, want %v", user.Username, tt.req.Username)
				}
			}
		})
	}
}

func TestLoginLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAuthRepository{}
	authSvc := AuthService{repo: mockRepo}
	ctx := context.Background()

	// Buat mock user di "database"
	mockHashedPassword, _ := utils.HashPassword("password123")
	mockUser := &model.User{
		ID:           primitive.NewObjectID(),
		Username:     "testuser",
		PasswordHash: mockHashedPassword,
		Role:         "user",
	}

	tests := []struct {
		name      string
		req       model.LoginRequest
		setupMock func()
		wantErr   bool
		errMsg    string
	}{
		{
			name: "Success Login",
			req:  model.LoginRequest{Username: "testuser", Password: "password123"},
			setupMock: func() {
				mockRepo.MockGetUserByLogin = func(ctx context.Context, login string) (*model.User, error) {
					return mockUser, nil
				}
			},
			wantErr: false,
		},
		{
			name: "Failed Login - User Not Found",
			req:  model.LoginRequest{Username: "wronguser", Password: "password123"},
			setupMock: func() {
				mockRepo.MockGetUserByLogin = func(ctx context.Context, login string) (*model.User, error) {
					return nil, nil 
				}
			},
			wantErr: true,
			errMsg:  "username atau password salah", 
		},
		{
			name: "Failed Login - Wrong Password",
			req:  model.LoginRequest{Username: "testuser", Password: "wrongpassword"},
			setupMock: func() {
				mockRepo.MockGetUserByLogin = func(ctx context.Context, login string) (*model.User, error) {
					return mockUser, nil 
				}
			},
			wantErr: true, 
			errMsg:  "username atau password salah",
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			response, err := authSvc.LoginLogic(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("LoginLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}

			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("LoginLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}

			// Cek hasil sukses
			if !tt.wantErr {
				if response == nil {
					t.Errorf("LoginLogic() response = nil, want not nil")
					return
				}
				if response.Token == "" {
					t.Errorf("LoginLogic() token is empty")
				}
			}
		})
	}
}