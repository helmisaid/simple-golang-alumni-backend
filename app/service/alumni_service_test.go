package service

import (
	"context"
	"go-mongo/app/model"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// Mock Repository
// Implementasi IAlumniRepository tiruan
type MockAlumniRepository struct {
	MockCreateAlumni      func(ctx context.Context, alumni *model.Alumni) error
	MockGetAlumniByID     func(ctx context.Context, id string) (*model.Alumni, error)
	MockGetAlumniByUserID func(ctx context.Context, userID string) (*model.Alumni, error)
	MockGetAllAlumni      func(ctx context.Context) ([]model.Alumni, error)
	MockUpdateAlumni      func(ctx context.Context, id string, alumni *model.Alumni) (int64, error)
	MockDeleteAlumni      func(ctx context.Context, id string) (int64, error)
}

// Implementasi interface
func (m *MockAlumniRepository) CreateAlumni(ctx context.Context, alumni *model.Alumni) error {
	return m.MockCreateAlumni(ctx, alumni)
}
func (m *MockAlumniRepository) GetAlumniByID(ctx context.Context, id string) (*model.Alumni, error) {
	return m.MockGetAlumniByID(ctx, id)
}
func (m *MockAlumniRepository) GetAlumniByUserID(ctx context.Context, userID string) (*model.Alumni, error) {
	return m.MockGetAlumniByUserID(ctx, userID)
}
func (m *MockAlumniRepository) GetAllAlumni(ctx context.Context) ([]model.Alumni, error) {
	return m.MockGetAllAlumni(ctx)
}
func (m *MockAlumniRepository) UpdateAlumni(ctx context.Context, id string, alumni *model.Alumni) (int64, error) {
	return m.MockUpdateAlumni(ctx, id, alumni)
}
func (m *MockAlumniRepository) DeleteAlumni(ctx context.Context, id string) (int64, error) {
	return m.MockDeleteAlumni(ctx, id)
}

// =================== TEST CASES ===================

// Test Create Alumni Logic
func TestCreateAlumniLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAlumniRepository{}
	alumniSvc := alumniService{alumniRepo: mockRepo}
	ctx := context.Background()
	userID := primitive.NewObjectID()

	tests := []struct {
		name      string
		req       model.CreateAlumniRequest
		setupMock func()
		wantErr   bool
		errMsg    string
	}{
		{
			name: "Success Create Alumni",
			req: model.CreateAlumniRequest{
				UserID: userID.Hex(),
				NIM:    "12345",
				Nama:   "Test User",
				Email:  "test@example.com",
			},
			setupMock: func() {
				// Cek duplikat
				mockRepo.MockGetAlumniByUserID = func(ctx context.Context, userID string) (*model.Alumni, error) {
					return nil, mongo.ErrNoDocuments
				}
				mockRepo.MockCreateAlumni = func(ctx context.Context, alumni *model.Alumni) error {
					alumni.ID = primitive.NewObjectID()
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "Failed Create - UserID Already Exists",
			req: model.CreateAlumniRequest{
				UserID: userID.Hex(),
				NIM:    "12345",
				Nama:   "Test User",
				Email:  "test@example.com",
			},
			setupMock: func() {
				// Cek duplikat
				mockRepo.MockGetAlumniByUserID = func(ctx context.Context, userID string) (*model.Alumni, error) {
					return &model.Alumni{}, nil // Kembalikan alumni
				}
			},
			wantErr: true,
			errMsg:  "Alumni dengan user ID tersebut sudah ada",
		},
		{
			name: "Failed Create - Validation Empty NIM",
			req: model.CreateAlumniRequest{
				UserID: userID.Hex(),
				NIM:    "", // NIM Kosong
				Nama:   "Test User",
				Email:  "test@example.com",
			},
			setupMock: func() {},
			wantErr:   true,
			errMsg:    "NIM, Nama, dan Email wajib diisi",
		},
		{
			name: "Failed Create - Invalid UserID Format",
			req: model.CreateAlumniRequest{
				UserID: "123", // Format salah
				NIM:    "12345",
				Nama:   "Test User",
				Email:  "test@example.com",
			},
			setupMock: func() {},
			wantErr:   true,
			errMsg:    "Format user_id tidak valid",
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			alumni, err := alumniSvc.CreateAlumniLogic(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreateAlumniLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("CreateAlumniLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}
			if !tt.wantErr && alumni == nil {
				t.Errorf("CreateAlumniLogic() alumni = nil, want not nil")
			}
		})
	}
}

// Test Get Alumni By ID Logic
func TestGetAlumniByIDLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAlumniRepository{}
	alumniSvc := alumniService{alumniRepo: mockRepo}
	ctx := context.Background()

	alumniID := primitive.NewObjectID()
	mockAlumni := &model.Alumni{
		ID:   alumniID,
		Nama: "Test User",
	}

	// 2. Act & 3. Assert
	t.Run("Success Get By ID", func(t *testing.T) {
		mockRepo.MockGetAlumniByID = func(ctx context.Context, id string) (*model.Alumni, error) {
			return mockAlumni, nil
		}

		alumni, err := alumniSvc.GetAlumniByIDLogic(ctx, alumniID.Hex())

		if err != nil {
			t.Errorf("GetAlumniByIDLogic() error = %v, want nil", err)
		}
		if alumni == nil || alumni.ID != alumniID {
			t.Errorf("GetAlumniByIDLogic() = %v, want %v", alumni, mockAlumni)
		}
	})

	t.Run("Failed Get By ID - Not Found", func(t *testing.T) {
		mockRepo.MockGetAlumniByID = func(ctx context.Context, id string) (*model.Alumni, error) {
			return nil, mongo.ErrNoDocuments
		}

		_, err := alumniSvc.GetAlumniByIDLogic(ctx, alumniID.Hex())

		if err == nil {
			t.Errorf("GetAlumniByIDLogic() error = nil, want %v", mongo.ErrNoDocuments)
		}
		if err != mongo.ErrNoDocuments {
			t.Errorf("GetAlumniByIDLogic() error = %v, want %v", err, mongo.ErrNoDocuments)
		}
	})
}

// Test Get All Alumni Logic
func TestGetAllAlumniLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAlumniRepository{}
	alumniSvc := alumniService{alumniRepo: mockRepo}
	ctx := context.Background()

	mockAlumniList := []model.Alumni{
		{ID: primitive.NewObjectID(), Nama: "User 1"},
		{ID: primitive.NewObjectID(), Nama: "User 2"},
	}

	// 2. Act & 3. Assert
	t.Run("Success Get All", func(t *testing.T) {
		mockRepo.MockGetAllAlumni = func(ctx context.Context) ([]model.Alumni, error) {
			return mockAlumniList, nil
		}

		list, err := alumniSvc.GetAllAlumniLogic(ctx)

		if err != nil {
			t.Errorf("GetAllAlumniLogic() error = %v, want nil", err)
		}
		if len(list) != 2 {
			t.Errorf("GetAllAlumniLogic() count = %d, want 2", len(list))
		}
	})
}

// Test Update Alumni Logic
func TestUpdateAlumniLogic(t *testing.T) {
	// 1. Arrange
	mockRepo := &MockAlumniRepository{}
	alumniSvc := alumniService{alumniRepo: mockRepo}
	ctx := context.Background()
	alumniID := primitive.NewObjectID().Hex()
	req := model.UpdateAlumniRequest{Nama: "Updated Name"}

	// 2. Act & 3. Assert
	t.Run("Success Update", func(t *testing.T) {
		mockRepo.MockUpdateAlumni = func(ctx context.Context, id string, alumni *model.Alumni) (int64, error) {
			return 1, nil
		}

		rows, err := alumniSvc.UpdateAlumniLogic(ctx, alumniID, req)

		if err != nil {
			t.Errorf("UpdateAlumniLogic() error = %v, want nil", err)
		}
		if rows != 1 {
			t.Errorf("UpdateAlumniLogic() rows = %d, want 1", rows)
		}
	})

	t.Run("Failed Update - Not Found", func(t *testing.T) {
		mockRepo.MockUpdateAlumni = func(ctx context.Context, id string, alumni *model.Alumni) (int64, error) {
			return 0, nil
		}

		rows, err := alumniSvc.UpdateAlumniLogic(ctx, alumniID, req)

		if err != nil {
			t.Errorf("UpdateAlumniLogic() error = %v, want nil", err)
		}
		if rows != 0 {
			t.Errorf("UpdateAlumniLogic() rows = %d, want 0", rows)
		}
	})
}