package service

import (
	"context"
	"errors"
	"fmt"
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"mime/multipart" 
	"os"             

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)


type uploadConfig struct {
	FormField        string
	AllowedMIMETypes map[string]bool
	MaxSize          int64
	SavePath         string
	FileType         model.FileType
}

var fotoConfig = uploadConfig{
	FormField: "foto",
	AllowedMIMETypes: map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/jpg":  true,
	},
	MaxSize:  1 * 1024 * 1024,
	SavePath: "./public/uploads/foto",
	FileType: model.FileTypeFoto,
}

var sertifikatConfig = uploadConfig{
	FormField: "sertifikat",
	AllowedMIMETypes: map[string]bool{
		"application/pdf": true,
	},
	MaxSize:  2 * 1024 * 1024, 
	SavePath: "./public/uploads/sertifikat",
	FileType: model.FileTypeSertifikat,
}

func GetUploadConfig(fileType string) (uploadConfig, error) {
	if fileType == "foto" {
		return fotoConfig, nil
	}
	if fileType == "sertifikat" {
		return sertifikatConfig, nil
	}
	return uploadConfig{}, errors.New("Invalid file type")
}

type IFileService interface {
	UploadFileLogic(ctx context.Context, userIDStr string, fileHeader *multipart.FileHeader, savedPath string, config uploadConfig) (*model.FileMetadata, error)
	DeleteFileLogic(ctx context.Context, fileID string, userIDStr string, userRole string) error
	GetFilesByUserIDLogic(ctx context.Context, userID string) ([]model.FileMetadata, error)
	GetFileMetadataByIDLogic(ctx context.Context, id string) (*model.FileMetadata, error)
}

type fileService struct {
	fileRepo   repository.IFileRepository
	alumniRepo repository.IAlumniRepository
}

func NewFileService(fileRepo repository.IFileRepository, alumniRepo repository.IAlumniRepository) IFileService {
	return &fileService{
		fileRepo:   fileRepo,
		alumniRepo: alumniRepo,
	}
}

// Upload File
func (s *fileService) UploadFileLogic(ctx context.Context, userIDStr string, fileHeader *multipart.FileHeader, savedPath string, config uploadConfig) (*model.FileMetadata, error) {
	// Validasi Ukuran
	if fileHeader.Size > config.MaxSize {
		return nil, errors.New(fmt.Sprintf("Ukuran file melebihi batas. Maks: %dMB", config.MaxSize/(1024*1024)))
	}

	// Validasi Tipe 
	contentType := fileHeader.Header.Get("Content-Type")
	if !config.AllowedMIMETypes[contentType] {
		return nil, errors.New("Tipe file tidak diizinkan")
	}

	userID, _ := primitive.ObjectIDFromHex(userIDStr) // Diasumsikan valid dari middleware

	// Cek data alumni
	alumni, err := s.alumniRepo.GetAlumniByUserID(ctx, userIDStr)

	// Validasi Khusus Sertifikat
	if config.FileType == model.FileTypeSertifikat && err == mongo.ErrNoDocuments {
		return nil, errors.New("Anda harus membuat profil alumni terlebih dahulu sebelum mengupload sertifikat")
	}

	var alumniID primitive.ObjectID
	if err == nil {
		alumniID = alumni.ID
	}
	if err != nil && err != mongo.ErrNoDocuments {
		return nil, errors.New("Gagal mengecek data alumni")
	}

	// Hapus file lama jika ada 
	var existingFile *model.FileMetadata
	var errFind error

	if config.FileType == model.FileTypeFoto {
		existingFile, errFind = s.fileRepo.FindOneByUserIDAndType(ctx, userID, config.FileType)
	} else if alumniID != primitive.NilObjectID {
		existingFile, errFind = s.fileRepo.FindOneByAlumniAndType(ctx, alumniID, config.FileType)
	}

	if errFind != nil && errFind != mongo.ErrNoDocuments {
		return nil, errors.New("Gagal mengecek file lama")
	}

	if existingFile != nil {
		if err := os.Remove(existingFile.SavedPath); err != nil {
			fmt.Printf("Peringatan: Gagal menghapus file fisik lama: %s\n", existingFile.SavedPath)
		}
		if _, err := s.fileRepo.Delete(ctx, existingFile.ID); err != nil {
			fmt.Printf("Peringatan: Gagal menghapus metadata file lama: %s\n", existingFile.ID.Hex())
		}
	}

	// Simpan ke database
	fileMetadata := &model.FileMetadata{
		AlumniID:     alumniID, 
		UserID:       userID,
		Type:         config.FileType,
		OriginalName: fileHeader.Filename,
		SavedName:    fileHeader.Filename, 
		SavedPath:    savedPath,           
		MimeType:     contentType,
		Size:         fileHeader.Size,
	}

	fileMetadata.SavedName = fileHeader.Filename

	if err := s.fileRepo.Create(ctx, fileMetadata); err != nil {
		return nil, errors.New("Gagal menyimpan metadata file")
	}

	return fileMetadata, nil
}

// Delete File
func (s *fileService) DeleteFileLogic(ctx context.Context, fileID string, userIDStr string, userRole string) error {
	if fileID == "" {
		return errors.New("File ID diperlukan")
	}

	file, err := s.fileRepo.GetByID(ctx, fileID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return errors.New("File tidak ditemukan") // 404
		}
		return errors.New("Gagal mengambil data file") // 500
	}

	if userRole != "admin" && file.UserID.Hex() != userIDStr {
		return errors.New("Akses ditolak") // 403
	}

	if err := os.Remove(file.SavedPath); err != nil {
		fmt.Printf("Peringatan: Gagal menghapus file fisik: %s. Error: %v\n", file.SavedPath, err)
	}

	if _, err := s.fileRepo.Delete(ctx, file.ID); err != nil {
		return errors.New("Gagal menghapus metadata file") // 500
	}

	return nil
}

// Get Files By User ID
func (s *fileService) GetFilesByUserIDLogic(ctx context.Context, userID string) ([]model.FileMetadata, error) {
	return s.fileRepo.GetFilesByUserID(ctx, userID)
}

// Get File Metadata By ID
func (s *fileService) GetFileMetadataByIDLogic(ctx context.Context, id string) (*model.FileMetadata, error) {
	return s.fileRepo.GetByID(ctx, id)
}