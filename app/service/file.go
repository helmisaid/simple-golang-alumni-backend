package service

import (
	"fmt"
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

// uploadConfig menampung aturan validasi untuk setiap tipe file
type uploadConfig struct {
	FormField        string
	AllowedMIMETypes map[string]bool
	MaxSize          int64
	SavePath         string
	FileType         model.FileType
}

type IFileService interface {
	UploadFoto(c *fiber.Ctx) error
	UploadSertifikat(c *fiber.Ctx) error
	DeleteFile(c *fiber.Ctx) error
	GetFilesByUserID(c *fiber.Ctx) error
	GetFileMetadataByID(c *fiber.Ctx) error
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

// Definisikan konfigurasi upload sesuai tugas
var fotoConfig = uploadConfig{
	FormField: "foto",
	AllowedMIMETypes: map[string]bool{
		"image/jpeg": true,
		"image/png":  true,
		"image/jpg":  true,
	},
	MaxSize:  1 * 1024 * 1024, // 1MB
	SavePath: "./public/uploads/foto",
	FileType: model.FileTypeFoto,
}

var sertifikatConfig = uploadConfig{
	FormField: "sertifikat",
	AllowedMIMETypes: map[string]bool{
		"application/pdf": true, //
	},
	MaxSize:  2 * 1024 * 1024, // 2MB
	SavePath: "./public/uploads/sertifikat",
	FileType: model.FileTypeSertifikat,
}

// UploadFoto godoc
// @Summary Upload foto profil (User/Admin)
// @Description Upload/mengganti foto profil untuk user_id tertentu. Memerlukan hak akses pemilik user atau admin.
// @Tags File
// @Accept multipart/form-data
// @Produce json
// @Security ApiKeyAuth
// @Param user_id path string true "User ID"
// @Param foto formData file true "File foto (jpg/png, max 1MB)"
// @Success 201 {object} model.APIFileUploadResponse "File berhasil diupload"
// @Failure 400 {object} model.ErrorResponse "Bad request (form field, ukuran, atau tipe file salah)"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan user pemilik atau admin)"
// @Failure 500 {object} model.ErrorResponse "Gagal menyimpan file atau error server lainnya"
// @Router /api/user/{user_id}/foto [post]
func (s *fileService) UploadFoto(c *fiber.Ctx) error {
	return s.handleFileUpload(c, fotoConfig)
}

// UploadSertifikat godoc
// @Summary Upload sertifikat (User/Admin)
// @Description Upload/mengganti file sertifikat (PDF) untuk user_id tertentu. Memerlukan hak akses pemilik user atau admin.
// @Tags File
// @Accept multipart/form-data
// @Produce json
// @Security ApiKeyAuth
// @Param user_id path string true "User ID"
// @Param sertifikat formData file true "File sertifikat (pdf, max 2MB)"
// @Success 201 {object} model.APIFileUploadResponse "File berhasil diupload"
// @Failure 400 {object} model.ErrorResponse "Bad request (form field, ukuran, tipe file salah, atau profil alumni belum ada)"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan user pemilik atau admin)"
// @Failure 500 {object} model.ErrorResponse "Gagal menyimpan file atau error server lainnya"
// @Router /api/user/{user_id}/sertifikat [post]
func (s *fileService) UploadSertifikat(c *fiber.Ctx) error {
	return s.handleFileUpload(c, sertifikatConfig)
}

// handleFileUpload adalah fungsi generik untuk memproses upload
func (s *fileService) handleFileUpload(c *fiber.Ctx, config uploadConfig) error {
	// 1. Dapatkan UserID dari URL (sudah divalidasi oleh middleware)
	userIDStr := c.Params("user_id")
	userID, _ := primitive.ObjectIDFromHex(userIDStr) // Error sudah dicek di middleware

	// 2. Ambil file dari form
	fileHeader, err := c.FormFile(config.FormField)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: fmt.Sprintf("Form field '%s' tidak ditemukan", config.FormField),
		})
	}

	// 3. Validasi Ukuran
	if fileHeader.Size > config.MaxSize {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: fmt.Sprintf("Ukuran file melebihi batas. Maks: %dMB", config.MaxSize/(1024*1024)),
		})
	}

	// 4. Validasi Tipe MIME
	contentType := fileHeader.Header.Get("Content-Type")
	if !config.AllowedMIMETypes[contentType] {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: "Tipe file tidak diizinkan",
		})
	}

	// 5. Cek data alumni
	alumni, err := s.alumniRepo.GetAlumniByUserID(c.Context(), userIDStr)

	// 6. Validasi Khusus Sertifikat
	if config.FileType == model.FileTypeSertifikat && err == mongo.ErrNoDocuments {
		// Jika file-nya 'sertifikat' TAPI data alumni tidak ada, tolak.
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: "Anda harus membuat profil alumni terlebih dahulu sebelum mengupload sertifikat",
		})
	}

	// Variabel untuk menampung ID alumni jika ada
	var alumniID primitive.ObjectID
	if err == nil {
		// Jika data alumni ditemukan, simpan ID-nya
		alumniID = alumni.ID
	}
	// Jika error-nya BUKAN "NoDocuments", berarti itu error server
	if err != nil && err != mongo.ErrNoDocuments {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengecek data alumni"})
	}

	// 7. Hapus file lama jika ada (logika "replace")
	var existingFile *model.FileMetadata
	var errFind error

	if config.FileType == model.FileTypeFoto {
		// Foto terikat ke UserID
		existingFile, errFind = s.fileRepo.FindOneByUserIDAndType(c.Context(), userID, config.FileType)
	} else if alumniID != primitive.NilObjectID {
		// Sertifikat terikat ke AlumniID
		existingFile, errFind = s.fileRepo.FindOneByAlumniAndType(c.Context(), alumniID, config.FileType)
	}

	if errFind != nil && errFind != mongo.ErrNoDocuments {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengecek file lama"})
	}

	if existingFile != nil {
		// Hapus file fisik lama
		if err := os.Remove(existingFile.SavedPath); err != nil {
			fmt.Printf("Peringatan: Gagal menghapus file fisik lama: %s\n", existingFile.SavedPath)
		}
		// Hapus metadata lama dari DB
		if _, err := s.fileRepo.Delete(c.Context(), existingFile.ID); err != nil {
			fmt.Printf("Peringatan: Gagal menghapus metadata file lama: %s\n", existingFile.ID.Hex())
		}
	}

	// 8. Generate nama file unik & path
	ext := filepath.Ext(fileHeader.Filename)
	savedName := uuid.New().String() + ext
	if err := os.MkdirAll(config.SavePath, os.ModePerm); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal membuat direktori upload"})
	}
	savedPath := filepath.Join(config.SavePath, savedName)

	// 9. Simpan file ke disk
	if err := c.SaveFile(fileHeader, savedPath); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menyimpan file"})
	}

	// 10. Simpan metadata ke Database
	fileMetadata := &model.FileMetadata{
		AlumniID:     alumniID, // Akan 'omitempty' jika kosong
		UserID:       userID,
		Type:         config.FileType,
		OriginalName: fileHeader.Filename,
		SavedName:    savedName,
		SavedPath:    savedPath,
		MimeType:     contentType,
		Size:         fileHeader.Size,
	}

	if err := s.fileRepo.Create(c.Context(), fileMetadata); err != nil {
		os.Remove(savedPath)
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menyimpan metadata file"})
	}

	// 11. Kembalikan response sukses
	return c.Status(fiber.StatusCreated).JSON(model.APIFileUploadResponse{
		Message: "File berhasil diupload",
		Data:    *s.toFileUploadResponse(fileMetadata),
	})
}

// DeleteFile godoc
// @Summary Hapus file by File ID (User/Admin)
// @Description Menghapus file berdasarkan ID unik file. Memerlukan hak akses pemilik user atau admin.
// @Tags File
// @Produce json
// @Security ApiKeyAuth
// @Param file_id path string true "File ID"
// @Success 200 {object} model.SuccessResponse "File berhasil dihapus"
// @Failure 400 {object} model.ErrorResponse "File ID diperlukan"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Akses ditolak (Bukan user pemilik atau admin)"
// @Failure 404 {object} model.ErrorResponse "File tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil atau menghapus data file"
// @Router /api/file/{file_id} [delete]
func (s *fileService) DeleteFile(c *fiber.Ctx) error {
	// 1. Ambil info user dari token
	userIDStr := c.Locals("user_id").(string)
	userRole := c.Locals("role").(string)

	// 2. Ambil File ID dari URL
	fileID := c.Params("file_id")
	if fileID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: "File ID diperlukan"})
	}

	// 3. Ambil metadata file dari DB
	file, err := s.fileRepo.GetByID(c.Context(), fileID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "File tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data file"})
	}

	// 4. Otorisasi: Admin Boleh Hapus / User Hany Boleh Hapus Punya Sendiri
	if userRole != "admin" && file.UserID.Hex() != userIDStr {
		return c.Status(fiber.StatusForbidden).JSON(model.ErrorResponse{Error: "Akses ditolak"})
	}

	// 5. Hapus file fisik dari storage
	if err := os.Remove(file.SavedPath); err != nil {
		fmt.Printf("Peringatan: Gagal menghapus file fisik: %s. Error: %v\n", file.SavedPath, err)
	}

	// 6. Hapus metadata dari database
	if _, err := s.fileRepo.Delete(c.Context(), file.ID); err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menghapus metadata file"})
	}

	return c.JSON(model.SuccessResponse{Success: true, Message: "File berhasil dihapus"})
}

// Helper untuk mapping ke response
func (s *fileService) toFileUploadResponse(file *model.FileMetadata) *model.FileUploadResponse {
	publicPath := strings.Replace(file.SavedPath, "./public", "", 1)
	publicPath = filepath.ToSlash(publicPath)

	response := &model.FileUploadResponse{
		ID:           file.ID.Hex(),
		Type:         file.Type,
		UserID:       file.UserID.Hex(), // Tambahkan UserID
		OriginalName: file.OriginalName,
		SavedPath:    publicPath,
		Size:         file.Size,
		MimeType:     file.MimeType,
		CreatedAt:    file.CreatedAt,
	}

	// Hanya isi AlumniID jika ada
	if file.AlumniID != primitive.NilObjectID {
		response.AlumniID = file.AlumniID.Hex()
	}

	return response
}

// GetFilesByUserID godoc
// @Summary Dapatkan semua file metadata by User ID (User/Admin)
// @Description Mengambil daftar semua file (foto, sertifikat) milik user. Memerlukan hak akses pemilik user atau admin.
// @Tags File
// @Produce json
// @Security ApiKeyAuth
// @Param user_id path string true "User ID"
// @Success 200 {object} model.APIFileListResponse "Daftar file"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan user pemilik atau admin)"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data file"
// @Router /api/user/{user_id}/files [get]
func (s *fileService) GetFilesByUserID(c *fiber.Ctx) error {
	// 1. Ambil UserID dari URL
	// Middleware CanModifyUserData sudah memvalidasi hak akses
	userIDStr := c.Params("user_id")

	// 2. Panggil Repository
	files, err := s.fileRepo.GetFilesByUserID(c.Context(), userIDStr)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data file"})
	}

	// 3. Konversi ke Response
	// Kita gunakan lagi helper yg sudah ada
	var responses []model.FileUploadResponse // UBAH INI: Hapus tanda asterisk (*)
	for _, file := range files {
		responses = append(responses, *s.toFileUploadResponse(&file)) // UBAH INI: Tambahkan asterisk (*) untuk dereference
	}

	// Jika tidak ada file, 'responses' akan menjadi array kosong []
	return c.JSON(model.APIFileListResponse{
		Success: true,
		Data:    responses,
	})
}

// GetFileMetadataByID godoc
// @Summary Dapatkan metadata file by File ID
// @Description Mengambil metadata satu file spesifik berdasarkan ID unik file.
// @Tags File
// @Produce json
// @Security ApiKeyAuth
// @Param file_id path string true "File ID"
// @Success 200 {object} model.APIFileResponse "File metadata"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 404 {object} model.ErrorResponse "File tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data file"
// @Router /api/file/{file_id} [get]
func (s *fileService) GetFileMetadataByID(c *fiber.Ctx) error {
	// 1. Ambil File ID dari URL
	fileID := c.Params("file_id")

	// 2. Panggil Repository
	file, err := s.fileRepo.GetByID(c.Context(), fileID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "File tidak ditemukan"})
		}
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data file"})
	}

	// 4. Konversi ke Response dan kirim
	return c.JSON(model.APIFileResponse{
		Success: true,
		Data:    *s.toFileUploadResponse(file),
	})
}