package service

import (
	"context"
	"go-mongo/app/model"
	"mime/multipart"
	"net/textproto"    
	"testing"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// =================== MOCK REPOSITORIES ===================

// Implementasi IFileRepository tiruan
type MockFileRepository struct {
	MockCreate               func(ctx context.Context, file *model.FileMetadata) error
	MockGetByID              func(ctx context.Context, id string) (*model.FileMetadata, error)
	MockFindOneByAlumniAndType func(ctx context.Context, alumniID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error)
	MockFindOneByUserIDAndType func(ctx context.Context, userID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error)
	MockDelete               func(ctx context.Context, id primitive.ObjectID) (int64, error)
	MockGetFilesByUserID     func(ctx context.Context, userID string) ([]model.FileMetadata, error)
}

func (m *MockFileRepository) Create(ctx context.Context, f *model.FileMetadata) error {
	return m.MockCreate(ctx, f)
}
func (m *MockFileRepository) GetByID(ctx context.Context, id string) (*model.FileMetadata, error) {
	return m.MockGetByID(ctx, id)
}
func (m *MockFileRepository) FindOneByAlumniAndType(ctx context.Context, a primitive.ObjectID, f model.FileType) (*model.FileMetadata, error) {
	return m.MockFindOneByAlumniAndType(ctx, a, f)
}
func (m *MockFileRepository) FindOneByUserIDAndType(ctx context.Context, u primitive.ObjectID, f model.FileType) (*model.FileMetadata, error) {
	return m.MockFindOneByUserIDAndType(ctx, u, f)
}
func (m *MockFileRepository) Delete(ctx context.Context, id primitive.ObjectID) (int64, error) {
	return m.MockDelete(ctx, id)
}
func (m *MockFileRepository) GetFilesByUserID(ctx context.Context, u string) ([]model.FileMetadata, error) {
	return m.MockGetFilesByUserID(ctx, u)
}

// Implementasi IAlumniRepository tiruan (minimal)
type MockAlumniRepoForFile struct {
	MockGetAlumniByUserID func(ctx context.Context, userID string) (*model.Alumni, error)
}

func (m *MockAlumniRepoForFile) CreateAlumni(ctx context.Context, a *model.Alumni) error { return nil }
func (m *MockAlumniRepoForFile) GetAlumniByID(ctx context.Context, id string) (*model.Alumni, error) {
	return nil, nil
}
func (m *MockAlumniRepoForFile) GetAlumniByUserID(ctx context.Context, u string) (*model.Alumni, error) {
	return m.MockGetAlumniByUserID(ctx, u)
}
func (m *MockAlumniRepoForFile) GetAllAlumni(ctx context.Context) ([]model.Alumni, error) { return nil, nil }
func (m *MockAlumniRepoForFile) UpdateAlumni(ctx context.Context, id string, a *model.Alumni) (int64, error) {
	return 0, nil
}
func (m *MockAlumniRepoForFile) DeleteAlumni(ctx context.Context, id string) (int64, error) { return 0, nil }

// membuat mock FileHeader
func createMockFileHeader(filename, contentType string, size int64) *multipart.FileHeader {
	h := make(textproto.MIMEHeader)
	h.Set("Content-Type", contentType)
	return &multipart.FileHeader{
		Filename: filename,
		Header:   h,
		Size:     size,
	}
}

// =================== TEST CASES ===================

// Test Upload File Logic
func TestUploadFileLogic(t *testing.T) {
	// 1. Arrange
	mockFileRepo := &MockFileRepository{}
	mockAlumniRepo := &MockAlumniRepoForFile{}
	fileSvc := fileService{
		fileRepo:   mockFileRepo,
		alumniRepo: mockAlumniRepo,
	}
	ctx := context.Background()
	userID := primitive.NewObjectID()
	alumniID := primitive.NewObjectID()
	mockAlumni := &model.Alumni{ID: alumniID, UserID: userID}

	// Ambil config dari service
	fotoConfig, _ := GetUploadConfig("foto")
	sertifikatConfig, _ := GetUploadConfig("sertifikat")

	tests := []struct {
		name       string
		userIDStr  string
		fileHeader *multipart.FileHeader
		savedPath  string
		config     uploadConfig
		setupMock  func()
		wantErr    bool
		errMsg     string
	}{
		{
			name:       "Success Upload Foto (New)",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("foto.jpg", "image/jpeg", 500*1024), // 500KB
			savedPath:  "./public/uploads/foto/uuid.jpg",
			config:     fotoConfig,
			setupMock: func() {
				// Cek alumni (tidak wajib ada utk foto)
				mockAlumniRepo.MockGetAlumniByUserID = func(ctx context.Context, u string) (*model.Alumni, error) {
					return nil, mongo.ErrNoDocuments
				}
				// Cek file lama (tidak ada)
				mockFileRepo.MockFindOneByUserIDAndType = func(ctx context.Context, u primitive.ObjectID, f model.FileType) (*model.FileMetadata, error) {
					return nil, mongo.ErrNoDocuments
				}
				// Buat metadata baru (sukses)
				mockFileRepo.MockCreate = func(ctx context.Context, f *model.FileMetadata) error {
					return nil
				}
			},
			wantErr: false,
		},
		{
			name:       "Success Upload Foto (Replace)",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("foto-baru.jpg", "image/png", 600*1024),
			savedPath:  "./public/uploads/foto/uuid-baru.png",
			config:     fotoConfig,
			setupMock: func() {
				mockAlumniRepo.MockGetAlumniByUserID = func(ctx context.Context, u string) (*model.Alumni, error) {
					return nil, mongo.ErrNoDocuments
				}
				// Cek file lama (ditemukan)
				mockFileRepo.MockFindOneByUserIDAndType = func(ctx context.Context, u primitive.ObjectID, f model.FileType) (*model.FileMetadata, error) {
					return &model.FileMetadata{ID: primitive.NewObjectID(), SavedPath: "./public/uploads/foto/lama.jpg"}, nil
				}
				// Hapus metadata lama (sukses)
				mockFileRepo.MockDelete = func(ctx context.Context, id primitive.ObjectID) (int64, error) {
					return 1, nil
				}
				// Buat metadata baru (sukses)
				mockFileRepo.MockCreate = func(ctx context.Context, f *model.FileMetadata) error {
					return nil
				}
			},
			wantErr: false,
		},
		{
			name:       "Failed Upload - File Too Large",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("foto-besar.jpg", "image/jpeg", 2*1024*1024), // 2MB
			savedPath:  "./public/uploads/foto/uuid.jpg",
			config:     fotoConfig, // Config foto max 1MB
			setupMock:  func() {},  // Gagal di validasi awal
			wantErr:    true,
			errMsg:     "Ukuran file melebihi batas. Maks: 1MB",
		},
		{
			name:       "Failed Upload - Wrong MIME Type",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("bukan-foto.txt", "text/plain", 100),
			savedPath:  "./public/uploads/foto/uuid.txt",
			config:     fotoConfig,
			setupMock:  func() {},
			wantErr:    true,
			errMsg:     "Tipe file tidak diizinkan",
		},
		{
			name:       "Failed Upload Sertifikat - No Alumni Profile",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("sertifikat.pdf", "application/pdf", 1*1024*1024),
			savedPath:  "./public/uploads/sertifikat/uuid.pdf",
			config:     sertifikatConfig,
			setupMock: func() {
				// Cek alumni (gagal, tidak ketemu)
				mockAlumniRepo.MockGetAlumniByUserID = func(ctx context.Context, u string) (*model.Alumni, error) {
					return nil, mongo.ErrNoDocuments
				}
			},
			wantErr: true,
			errMsg:  "Anda harus membuat profil alumni terlebih dahulu sebelum mengupload sertifikat",
		},
		{
			name:       "Success Upload Sertifikat (Alumni Exists)",
			userIDStr:  userID.Hex(),
			fileHeader: createMockFileHeader("sertifikat.pdf", "application/pdf", 1*1024*1024),
			savedPath:  "./public/uploads/sertifikat/uuid.pdf",
			config:     sertifikatConfig,
			setupMock: func() {
				// Cek alumni (sukses)
				mockAlumniRepo.MockGetAlumniByUserID = func(ctx context.Context, u string) (*model.Alumni, error) {
					return mockAlumni, nil
				}
				// Cek file lama (tidak ada)
				mockFileRepo.MockFindOneByAlumniAndType = func(ctx context.Context, a primitive.ObjectID, f model.FileType) (*model.FileMetadata, error) {
					return nil, mongo.ErrNoDocuments
				}
				// Buat metadata (sukses)
				mockFileRepo.MockCreate = func(ctx context.Context, f *model.FileMetadata) error {
					return nil
				}
			},
			wantErr: false,
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			file, err := fileSvc.UploadFileLogic(ctx, tt.userIDStr, tt.fileHeader, tt.savedPath, tt.config)

			if (err != nil) != tt.wantErr {
				t.Errorf("UploadFileLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("UploadFileLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}
			if !tt.wantErr && file == nil {
				t.Errorf("UploadFileLogic() file = nil, want not nil")
			}
		})
	}
}

// Test Delete File Logic
func TestDeleteFileLogic(t *testing.T) {
	// 1. Arrange
	mockFileRepo := &MockFileRepository{}
	// Delete tidak butuh repo alumni
	fileSvc := fileService{fileRepo: mockFileRepo, alumniRepo: nil}
	ctx := context.Background()

	ownerUserID := primitive.NewObjectID()
	otherUserID := primitive.NewObjectID()
	fileID := primitive.NewObjectID()

	mockFile := &model.FileMetadata{
		ID:        fileID,
		UserID:    ownerUserID,
		SavedPath: "./public/uploads/foto/file-to-delete.jpg",
	}

	tests := []struct {
		name      string
		fileID    string
		userIDStr string
		userRole  string
		setupMock func()
		wantErr   bool
		errMsg    string
	}{
		{
			name:      "Success Delete (Owner)",
			fileID:    fileID.Hex(),
			userIDStr: ownerUserID.Hex(),
			userRole:  "user",
			setupMock: func() {
				mockFileRepo.MockGetByID = func(ctx context.Context, id string) (*model.FileMetadata, error) {
					return mockFile, nil
				}
				mockFileRepo.MockDelete = func(ctx context.Context, id primitive.ObjectID) (int64, error) {
					return 1, nil
				}
			},
			wantErr: false,
		},
		{
			name:      "Success Delete (Admin)",
			fileID:    fileID.Hex(),
			userIDStr: otherUserID.Hex(), // Admin BUKAN pemilik
			userRole:  "admin",
			setupMock: func() {
				mockFileRepo.MockGetByID = func(ctx context.Context, id string) (*model.FileMetadata, error) {
					return mockFile, nil
				}
				mockFileRepo.MockDelete = func(ctx context.Context, id primitive.ObjectID) (int64, error) {
					return 1, nil
				}
			},
			wantErr: false,
		},
		{
			name:      "Failed Delete - Forbidden",
			fileID:    fileID.Hex(),
			userIDStr: otherUserID.Hex(), // User BUKAN pemilik
			userRole:  "user",
			setupMock: func() {
				mockFileRepo.MockGetByID = func(ctx context.Context, id string) (*model.FileMetadata, error) {
					return mockFile, nil
				}
			},
			wantErr: true,
			errMsg:  "Akses ditolak",
		},
		{
			name:      "Failed Delete - File Not Found",
			fileID:    fileID.Hex(),
			userIDStr: ownerUserID.Hex(),
			userRole:  "user",
			setupMock: func() {
				mockFileRepo.MockGetByID = func(ctx context.Context, id string) (*model.FileMetadata, error) {
					return nil, mongo.ErrNoDocuments
				}
			},
			wantErr: true,
			errMsg:  "File tidak ditemukan",
		},
	}

	// 2. Act & 3. Assert
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tt.setupMock()

			err := fileSvc.DeleteFileLogic(ctx, tt.fileID, tt.userIDStr, tt.userRole)

			if (err != nil) != tt.wantErr {
				t.Errorf("DeleteFileLogic() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if tt.wantErr && tt.errMsg != "" {
				if err.Error() != tt.errMsg {
					t.Errorf("DeleteFileLogic() error msg = %v, want %v", err.Error(), tt.errMsg)
				}
			}
		})
	}
}