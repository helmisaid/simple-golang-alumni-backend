package service

import (
	"context"
	"go-mongo/app/model"
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// =================== MOCK REPOSITORIES ===================

// Implementasi IPekerjaanRepository tiruan
type MockPekerjaanRepository struct {
	MockCreatePekerjaan        func(ctx context.Context, pekerjaan *model.Pekerjaan) error
	MockGetPekerjaanByID       func(ctx context.Context, id string) (*model.Pekerjaan, error)
	MockGetPekerjaanByAlumniID func(ctx context.Context, alumniID primitive.ObjectID) ([]model.Pekerjaan, error)
	MockGetAllPekerjaan        func(ctx context.Context) ([]model.Pekerjaan, error)
	MockUpdatePekerjaan        func(ctx context.Context, id string, pekerjaan *model.Pekerjaan) (int64, error)
	MockDeletePekerjaan        func(ctx context.Context, id string) (int64, error)
}

func (m *MockPekerjaanRepository) CreatePekerjaan(ctx context.Context, p *model.Pekerjaan) error {
	return m.MockCreatePekerjaan(ctx, p)
}
func (m *MockPekerjaanRepository) GetPekerjaanByID(ctx context.Context, id string) (*model.Pekerjaan, error) {
	return m.MockGetPekerjaanByID(ctx, id)
}
func (m *MockPekerjaanRepository) GetPekerjaanByAlumniID(ctx context.Context, alumniID primitive.ObjectID) ([]model.Pekerjaan, error) {
	return m.MockGetPekerjaanByAlumniID(ctx, alumniID)
}
func (m *MockPekerjaanRepository) GetAllPekerjaan(ctx context.Context) ([]model.Pekerjaan, error) {
	return m.MockGetAllPekerjaan(ctx)
}
func (m *MockPekerjaanRepository) UpdatePekerjaan(ctx context.Context, id string, p *model.Pekerjaan) (int64, error) {
	return m.MockUpdatePekerjaan(ctx, id, p)
}
func (m *MockPekerjaanRepository) DeletePekerjaan(ctx context.Context, id string) (int64, error) {
	return m.MockDeletePekerjaan(ctx, id)
}

// MockAlumniRepository
type MockAlumniRepoForPekerjaan struct {
	MockGetAlumniByID func(ctx context.Context, id string) (*model.Alumni, error)
}

func (m *MockAlumniRepoForPekerjaan) CreateAlumni(ctx context.Context, alumni *model.Alumni) error {
	return nil
}
func (m *MockAlumniRepoForPekerjaan) GetAlumniByID(ctx context.Context, id string) (*model.Alumni, error) {
	return m.MockGetAlumniByID(ctx, id)
}
func (m *MockAlumniRepoForPekerjaan) GetAlumniByUserID(ctx context.Context, userID string) (*model.Alumni, error) {
	return nil, nil
}
func (m *MockAlumniRepoForPekerjaan) GetAllAlumni(ctx context.Context) ([]model.Alumni, error) {
	return nil, nil
}
func (m *MockAlumniRepoForPekerjaan) UpdateAlumni(ctx context.Context, id string, alumni *model.Alumni) (int64, error) {
	return 0, nil
}
func (m *MockAlumniRepoForPekerjaan) DeleteAlumni(ctx context.Context, id string) (int64, error) {
	return 0, nil
}

// =================== TEST CASES ===================

// Test Create Pekerjaan Logic
func TestCreatePekerjaanLogic(t *testing.T) {
	// 1. Arrange
	mockPekerjaanRepo := &MockPekerjaanRepository{}
	mockAlumniRepo := &MockAlumniRepoForPekerjaan{}
	// Suntik kedua mock
	pekerjaanSvc := pekerjaanService{
		pekerjaanRepo: mockPekerjaanRepo,
		alumniRepo:    mockAlumniRepo,
	}
	ctx := context.Background()
	alumniID := primitive.NewObjectID()

	tests := []struct {
		name      string
		req       model.CreatePekerjaanRequest
		setupMock func()
		wantErr   bool
		errMsg    string
	}{
		{
			name: "Success Create Pekerjaan",
			req: model.CreatePekerjaanRequest{
				AlumniID:          alumniID.Hex(),
				NamaPerusahaan:    "Google",
				PosisiJabatan:     "Engineer",
				TanggalMulaiKerja: "2020-01-01",
			},
			setupMock: func() {
				// Mock cek alumni -> Sukses
				mockAlumniRepo.MockGetAlumniByID = func(ctx context.Context, id string) (*model.Alumni, error) {
					return &model.Alumni{}, nil
				}
				// Mock create pekerjaan -> Sukses
				mockPekerjaanRepo.MockCreatePekerjaan = func(ctx context.Context, p *model.Pekerjaan) error {
					p.ID = primitive.NewObjectID()
					return nil
				}
			},
			wantErr: false,
		},
		{
			name: "Failed Create - Alumni Not Found",
			req: model.CreatePekerjaanRequest{
				AlumniID:          alumniID.Hex(),
				NamaPerusahaan:    "Google",
				PosisiJabatan:     "Engineer",
				TanggalMulaiKerja: "2020-01-01",
			},
			setupMock: func() {
				// Mock cek alumni -> Gagal
				mockAlumniRepo.MockGetAlumniByID = func(ctx context.Context, id string) (*model.Alumni, error) {
					return nil, mongo.ErrNoDocuments
				}
			},
			wantErr: true,
			errMsg:  mongo.ErrNoDocuments.Error(), // Error harus sama persis
		},
		{
			name: "Failed Create - Invalid Tanggal Format",
			req: model.CreatePekerjaanRequest{
				AlumniID:          alumniID.Hex(),
				NamaPerusahaan:    "Google",
				PosisiJabatan:     "Engineer",
				TanggalMulaiKerja: "01-01-2020", // Format salah
			},
			setupMock: func() {
				mockAlumniRepo.MockGetAlumniByID = func(ctx context.Context, id string) (*model.Alumni, error) {
					return &model.Alumni{}, nil
				}
			},
			wantErr: true,
			errMsg:  "Format tanggal_mulai_kerja harus YYYY-MM-DD",
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()
			pekerjaan, err := pekerjaanSvc.CreatePekerjaanLogic(ctx, tt.req)

			if (err != nil) != tt.wantErr {
				t.Errorf("CreatePekerjaanLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("CreatePekerjaanLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}
			if !tt.wantErr && pekerjaan == nil {
				t.Errorf("CreatePekerjaanLogic() pekerjaan = nil, want not nil")
			}
		})
	}
}

// Test Get Pekerjaan By Alumni ID Logic
func TestGetPekerjaanByAlumniIDLogic(t *testing.T) {
	// 1. Arrange
	mockPekerjaanRepo := &MockPekerjaanRepository{}
	mockAlumniRepo := &MockAlumniRepoForPekerjaan{}
	pekerjaanSvc := pekerjaanService{
		pekerjaanRepo: mockPekerjaanRepo,
		alumniRepo:    mockAlumniRepo,
	}
	ctx := context.Background()
	alumniID := primitive.NewObjectID()

	mockPekerjaanList := []model.Pekerjaan{
		{ID: primitive.NewObjectID(), NamaPerusahaan: "Google"},
		{ID: primitive.NewObjectID(), NamaPerusahaan: "Meta"},
	}

	// 2. Act & 3. Assert
	t.Run("Success Get By Alumni ID", func(t *testing.T) {
		mockPekerjaanRepo.MockGetPekerjaanByAlumniID = func(ctx context.Context, id primitive.ObjectID) ([]model.Pekerjaan, error) {
			return mockPekerjaanList, nil
		}

		list, err := pekerjaanSvc.GetPekerjaanByAlumniIDLogic(ctx, alumniID.Hex())

		if err != nil {
			t.Errorf("GetPekerjaanByAlumniIDLogic() error = %v, want nil", err)
		}
		if len(list) != 2 {
			t.Errorf("GetPekerjaanByAlumniIDLogic() count = %d, want 2", len(list))
		}
	})

	t.Run("Failed Get By Alumni ID - Invalid Format", func(t *testing.T) {
		_, err := pekerjaanSvc.GetPekerjaanByAlumniIDLogic(ctx, "invalid-id")

		if err == nil {
			t.Errorf("GetPekerjaanByAlumniIDLogic() error = nil, want error")
		}
		if err.Error() != "Format AlumniID tidak valid" {
			t.Errorf("GetPekerjaanByAlumniIDLogic() error = %v, want 'Format AlumniID tidak valid'", err)
		}
	})
}