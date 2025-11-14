package route

import (
	"go-mongo/app/service"
	"go-mongo/middleware"

	"github.com/gofiber/fiber/v2"
)

// Menggunakan authMiddleware untuk mengakses CanModifyAlumniData
func RegisterFileRoutes(router fiber.Router, fileSvc service.IFileService, authMiddleware *middleware.Middleware) {
	
    // Grup rute file yang terkait dengan user
	userFiles := router.Group("/user/:user_id")
	
    // Terapkan middleware otorisasi di sini
	userFiles.Use(authMiddleware.CanModifyUserData())

	userFiles.Post("/foto", fileSvc.UploadFoto)
	userFiles.Post("/sertifikat", fileSvc.UploadSertifikat)

	userFiles.Get("/files", fileSvc.GetFilesByUserID)
	// Rute untuk delete file. Otorisasi ditangani di dalam service.
	router.Delete("/file/:file_id", fileSvc.DeleteFile)
	router.Get("/file/:file_id", fileSvc.GetFileMetadataByID)
}