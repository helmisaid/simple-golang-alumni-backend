package route

import (
	"fmt"
	"go-mongo/app/model"
	"go-mongo/app/service"
	"go-mongo/middleware"
	"log"
	"os"
	"path/filepath"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func toFileUploadResponse(file *model.FileMetadata) *model.FileUploadResponse {
	publicPath := strings.Replace(file.SavedPath, "./public", "", 1)
	publicPath = filepath.ToSlash(publicPath)

	response := &model.FileUploadResponse{
		ID:           file.ID.Hex(),
		Type:         file.Type,
		UserID:       file.UserID.Hex(),
		OriginalName: file.OriginalName,
		SavedPath:    publicPath,
		Size:         file.Size,
		MimeType:     file.MimeType,
		CreatedAt:    file.CreatedAt,
	}

	if file.AlumniID != primitive.NilObjectID {
		response.AlumniID = file.AlumniID.Hex()
	}
	return response
}

// handler generik untuk upload
func createUploadHandler(fileSvc service.IFileService, fileType string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		config, err := service.GetUploadConfig(fileType)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: err.Error()})
		}

		userIDStr := c.Params("user_id")
		fileHeader, err := c.FormFile(config.FormField)
		if err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
				Error: fmt.Sprintf("Form field '%s' tidak ditemukan", config.FormField),
			})
		}

		// Penyimpanan (File I/O)
		ext := filepath.Ext(fileHeader.Filename)
		savedName := uuid.New().String() + ext
		if err := os.MkdirAll(config.SavePath, os.ModePerm); err != nil {
			log.Println("Error MkdirAll:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal membuat direktori upload"})
		}
		savedPath := filepath.Join(config.SavePath, savedName)

		// Simpan nama asli 
		originalName := fileHeader.Filename
		// Timpa nama file di header
		fileHeader.Filename = savedName

		// Simpan File ke Disk 
		if err := c.SaveFile(fileHeader, savedPath); err != nil {
			log.Println("Error SaveFile:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menyimpan file"})
		}

		fileMetadata, err := fileSvc.UploadFileLogic(c.Context(), userIDStr, fileHeader, savedPath, config)

		//  Error 
		if err != nil {
			os.Remove(savedPath)

			errMsg := err.Error()
			if strings.Contains(errMsg, "Ukuran file") ||
				errMsg == "Tipe file tidak diizinkan" ||
				errMsg == "Anda harus membuat profil alumni terlebih dahulu sebelum mengupload sertifikat" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: errMsg})
			}

			log.Println("Error UploadFileLogic:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal memproses file"})
		}


		fileMetadata.OriginalName = originalName
		return c.Status(fiber.StatusCreated).JSON(model.APIFileUploadResponse{
			Message: "File berhasil diupload",
			Data:    *toFileUploadResponse(fileMetadata),
		})
	}
}

func RegisterFileRoutes(router fiber.Router, fileSvc service.IFileService, authMiddleware *middleware.Middleware) {

	userFiles := router.Group("/user/:user_id")
	userFiles.Use(authMiddleware.CanModifyUserData())

	// UploadFoto
	userFiles.Post("/foto", createUploadHandler(fileSvc, "foto"))
	// UploadSertifikat
	userFiles.Post("/sertifikat", createUploadHandler(fileSvc, "sertifikat"))

	// GetFilesByUserID
	userFiles.Get("/files", func(c *fiber.Ctx) error {
		userIDStr := c.Params("user_id")

		files, err := fileSvc.GetFilesByUserIDLogic(c.Context(), userIDStr)
		if err != nil {
			log.Println("Error GetFilesByUserIDLogic:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data file"})
		}

		var responses []model.FileUploadResponse
		for _, file := range files {
			responses = append(responses, *toFileUploadResponse(&file))
		}

		return c.JSON(model.APIFileListResponse{
			Success: true,
			Data:    responses,
		})
	})

	// DeleteFile
	router.Delete("/file/:file_id", func(c *fiber.Ctx) error {
		fileID := c.Params("file_id")
		userIDStr := c.Locals("user_id").(string)
		userRole := c.Locals("role").(string)

		err := fileSvc.DeleteFileLogic(c.Context(), fileID, userIDStr, userRole)
		if err != nil {
			errMsg := err.Error()
			if errMsg == "File tidak ditemukan" {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: errMsg})
			}
			if errMsg == "Akses ditolak" {
				return c.Status(fiber.StatusForbidden).JSON(model.ErrorResponse{Error: errMsg})
			}
			if errMsg == "File ID diperlukan" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: errMsg})
			}
			log.Println("Error DeleteFileLogic:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: errMsg})
		}

		return c.JSON(model.SuccessResponse{Success: true, Message: "File berhasil dihapus"})
	})

	// GetFileMetadataByID
	router.Get("/file/:file_id", func(c *fiber.Ctx) error {
		fileID := c.Params("file_id")

		file, err := fileSvc.GetFileMetadataByIDLogic(c.Context(), fileID)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "File tidak ditemukan"})
			}
			log.Println("Error GetFileMetadataByIDLogic:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data file"})
		}

		return c.JSON(model.APIFileResponse{
			Success: true,
			Data:    *toFileUploadResponse(file),
		})
	})
}