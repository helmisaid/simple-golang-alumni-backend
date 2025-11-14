package route

import (
	"go-mongo/app/model"
	"go-mongo/app/service"
	"go-mongo/middleware"
	"log" 

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo" 
)

func RegisterAlumniRoutes(router fiber.Router, alumniSvc service.IAlumniService) {

	alumni := router.Group("/alumni")

	// Create Alumni
	alumni.Post("/", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		var req model.CreateAlumniRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
				Error: "Invalid request body",
			})
		}
	
		alumni, err := alumniSvc.CreateAlumniLogic(c.Context(), req)

		// Error
		if err != nil {
			if mongo.IsDuplicateKeyError(err) {
				return c.Status(fiber.StatusConflict).JSON(model.ErrorResponse{Error: "NIM atau Email sudah terdaftar"})
			}
			errMsg := err.Error()
			if errMsg == "user_id wajib diisi" ||
				errMsg == "Format user_id tidak valid" ||
				errMsg == "NIM, Nama, dan Email wajib diisi" ||
				errMsg == "Alumni dengan user ID tersebut sudah ada" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: errMsg})
			}
			log.Println("Error CreateAlumni:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal membuat data alumni"})
		}

		return c.Status(fiber.StatusCreated).JSON(model.APICreateAlumniResponse{
			Message: "Alumni created successfully",
			Alumni:  *alumni,
		})
	})

	// Get All Alumni
	alumni.Get("/", func(c *fiber.Ctx) error {
		list, err := alumniSvc.GetAllAlumniLogic(c.Context())
		if err != nil {
			log.Println("Error GetAllAlumni:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data alumni"})
		}
		return c.JSON(model.APIAlumniListResponse{Success: true, Data: list})
	})

	// Get alumni by ID
	alumni.Get("/:id", func(c *fiber.Ctx) error {
		id := c.Params("id")

		alumni, err := alumniSvc.GetAlumniByIDLogic(c.Context(), id)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
			}
			log.Println("Error GetAlumniByID:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
		}

		return c.JSON(model.APIAlumniResponse{Success: true, Data: *alumni})
	})

	// Update Alumni
	alumni.Put("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		id := c.Params("id")
		var req model.UpdateAlumniRequest

		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
		}

		rows, err := alumniSvc.UpdateAlumniLogic(c.Context(), id, req)
		if err != nil {
			log.Println("Error UpdateAlumni:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal memperbarui data alumni"})
		}

		if rows == 0 {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
		}

		return c.JSON(model.SuccessResponse{
			Success: true,
			Message: "alumni berhasil di update",
		})
	})

	// Delete Alumni
	alumni.Delete("/:id", middleware.AdminOnly(), func(c *fiber.Ctx) error {
		id := c.Params("id")

		rows, err := alumniSvc.DeleteAlumniLogic(c.Context(), id)
		if err != nil {
			log.Println("Error DeleteAlumni:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal menghapus data alumni"})
		}

		if rows == 0 {
			return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
		}

		return c.JSON(model.SuccessResponse{
			Success: true,
			Message: "Alumni berhasil dihapus",
		})
	})

	// Get alumni by user id
	alumni.Get("/user/:id", func(c *fiber.Ctx) error {
		userID := c.Params("id")

		alumni, err := alumniSvc.GetAlumniByUserIDLogic(c.Context(), userID)
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusNotFound).JSON(model.ErrorResponse{Error: "Alumni dengan UserID tersebut tidak ditemukan"})
			}
			if err.Error() == "UserID param tidak boleh kosong" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: err.Error()})
			}
			log.Println("Error GetAlumniByUserID:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
		}

		return c.JSON(model.APIAlumniResponse{Success: true, Data: *alumni})
	})
}