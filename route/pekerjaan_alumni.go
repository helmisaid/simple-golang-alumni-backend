package route

import (
	"go-mongo/app/model"
	"go-mongo/app/service"
	"go-mongo/middleware"
	"log"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterPekerjaanRoutes(router fiber.Router, pekerjaanSvc service.IPekerjaanService) {

	pekerjaan := router.Group("/pekerjaan")

	// GetAllPekerjaan
	pekerjaan.Get("/", func(c *fiber.Ctx) error {
		list, err := pekerjaanSvc.GetAllPekerjaanLogic(c.Context())
		if err != nil {
			log.Println("Error GetAllPekerjaan:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data pekerjaan"})
		}
		return c.JSON(model.APIPekerjaanListResponse{Success: true, Data: list})
	})

	// GetPekerjaanByID
	pekerjaan.Get("/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")
		pekerjaan, err := pekerjaanSvc.GetPekerjaanByIDLogic(c.Context(), id)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
			}
			log.Println("Error GetPekerjaanByID:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
		}
		return c.JSON(model.APIPekerjaanResponse{Success: true, Data: *pekerjaan})
	})

	// GetPekerjaanByAlumniID
	pekerjaan.Get("/alumni/:alumni_id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		alumniID := c.Params("alumni_id")
		list, err := pekerjaanSvc.GetPekerjaanByAlumniIDLogic(c.Context(), alumniID)
		if err != nil {
			if err.Error() == "Format AlumniID tidak valid" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: err.Error()})
			}
			log.Println("Error GetPekerjaanByAlumniID:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data pekerjaan"})
		}
		return c.JSON(model.APIPekerjaanListResponse{Success: true, Data: list})
	})

	// CreatePekerjaan
	pekerjaan.Post("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		var req model.CreatePekerjaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
		}

		pekerjaan, err := pekerjaanSvc.CreatePekerjaanLogic(c.Context(), req)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Alumni dengan ID tersebut tidak ditemukan"})
			}

			errMsg := err.Error()
			if errMsg == "AlumniID, NamaPerusahaan, PosisiJabatan, dan TanggalMulaiKerja wajib diisi" ||
				errMsg == "Format AlumniID tidak valid" ||
				errMsg == "Format tanggal_mulai_kerja harus YYYY-MM-DD" ||
				errMsg == "Format tanggal_selesai_kerja harus YYYY-MM-DD" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: errMsg})
			}

			log.Println("Error CreatePekerjaan:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menyimpan data pekerjaan"})
		}

		return c.Status(fiber.StatusCreated).JSON(model.APIPekerjaanResponse{Success: true, Data: *pekerjaan})
	})

	// UpdatePekerjaan
	pekerjaan.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		id := c.Params("id")
		var req model.UpdatePekerjaanRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
		}

		rows, err := pekerjaanSvc.UpdatePekerjaanLogic(c.Context(), id, req)
		if err != nil {
			errMsg := err.Error()
			if errMsg == "Format tanggal_mulai_kerja harus YYYY-MM-DD" || errMsg == "Format tanggal_selesai_kerja harus YYYY-MM-DD" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: errMsg})
			}
			log.Println("Error UpdatePekerjaan:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal update pekerjaan"})
		}

		if rows == 0 {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
		}

		return c.JSON(model.SuccessResponse{Success: true, Message: "Pekerjaan berhasil diupdate"})
	})

	// DeletePekerjaan
	pekerjaan.Delete("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		id := c.Params("id")
		rows, err := pekerjaanSvc.DeletePekerjaanLogic(c.Context(), id)
		if err != nil {
			log.Println("Error DeletePekerjaan:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal hapus pekerjaan"})
		}
		if rows == 0 {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
		}
		return c.JSON(model.SuccessResponse{Success: true, Message: "Pekerjaan berhasil dihapus"})
	})
}