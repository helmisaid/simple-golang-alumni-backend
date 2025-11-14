package route

import (
	"go-mongo/app/model"
	"go-mongo/app/service"
	"log"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

func RegisterAuthRoutes(app *fiber.App, authSvc service.IAuthService) {

	// Register
	app.Post("/register", func(c *fiber.Ctx) error {
		// 1. Tugas Handler: Parsing Request Body
		var req model.RegisterRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
				Error: "Request body tidak valid",
			})
		}

		// 2. Memanggil Logic dari Service
		user, err := authSvc.RegisterLogic(c.Context(), req)

		// 3. Error 
		if err != nil {
			if mongo.IsDuplicateKeyError(err) {
				return c.Status(fiber.StatusConflict).JSON(model.ErrorResponse{Error: "Username atau email sudah terdaftar"})
			}
			if err.Error() == "Username, email, dan password harus diisi" {
				return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{Error: err.Error()})
			}
			log.Println("!!! ERROR SAAT REGISTER:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "gagal membuat user"})
		}

		// 4. Response
		user.PasswordHash = "" 
		apiResponse := model.APIRegisterResponse{
			Success: true,
			Message: "User berhasil didaftarkan",
			Data:    *user,
		}
		return c.Status(fiber.StatusCreated).JSON(apiResponse)
	})

	// Login
	app.Post("/login", func(c *fiber.Ctx) error {
		// 1. Parsing Request 
		var req model.LoginRequest
		if err := c.BodyParser(&req); err != nil {
			return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
				Error: "request body tidak valid",
			})
		}

		// 2. Memanggil Logic dari Service
		response, err := authSvc.LoginLogic(c.Context(), req)

		// 3. Error 
		if err != nil {
			if err == mongo.ErrNoDocuments {
				return c.Status(fiber.StatusUnauthorized).JSON(model.ErrorResponse{Error: "username atau password salah"})
			}
			if err.Error() == "username atau password salah" || err.Error() == "username dan password kudu di isi" {
				return c.Status(fiber.StatusUnauthorized).JSON(model.ErrorResponse{Error: err.Error()})
			}
			log.Println("!!! ERROR SAAT LOGIN:", err)
			return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: err.Error()})
		}

		// 4. Response 
		apiResponse := model.APILoginResponse{
			Success: true,
			Message: "login berhasil",
			Data:    *response,
		}
		return c.JSON(apiResponse)
	})
}