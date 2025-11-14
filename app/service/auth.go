package service

import (
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"go-mongo/utils"
	"log"
	"strings"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/mongo"
)

type IAuthService interface {
	Login(c *fiber.Ctx) error
	Register(c *fiber.Ctx) error
}

type AuthService struct {
	repo repository.IAuthRepository
}

func NewAuthService(repo repository.IAuthRepository) IAuthService {
	return &AuthService{repo: repo}
}

// Login godoc
// @Summary Login user
// @Description Autentikasi user dan dapatkan token JWT
// @Tags Auth
// @Accept json
// @Produce json
// @Param credentials body model.LoginRequest true "Credentials"
// @Success 200 {object} model.APILoginResponse "Login Berhasil"
// @Failure 400 {object} model.ErrorResponse "Request body tidak valid"
// @Failure 401 {object} model.ErrorResponse "Username atau password salah"
// @Failure 500 {object} model.ErrorResponse "Error server"
// @Router /login [post]
func (s *AuthService) Login(c *fiber.Ctx) error {
	var req model.LoginRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(model.ErrorResponse{
			Error: "request body tidak valid",
		})
	}
	if req.Username == "" || req.Password == "" {
		return c.Status(400).JSON(model.ErrorResponse{
			Error: "username dan password kudu di isi",
		})
	}
	user, err := s.repo.GetUserByLogin(c.Context(), req.Username)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(401).JSON(model.ErrorResponse{
				Error: "username atau password salah",
			})
		}
		return c.Status(500).JSON(model.ErrorResponse{
			Error: "error server",
		})
	}

	if user == nil {
		return c.Status(401).JSON(model.ErrorResponse{
			Error: "username atau password salah",
		})
	}

	log.Printf(">>> DEBUG LOGIN <<<")
	log.Printf("Password dari Postman: '%s'", req.Password)
	log.Printf("Password Hash dari DB : '%s'", user.PasswordHash)

	if !utils.CheckPassword(req.Password, user.PasswordHash) {
		return c.Status(401).JSON(model.ErrorResponse{Error: "Username atau password salah"})
	}

	token, err := utils.GenerateToken(*user)

	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal membuat token"})
	}

	user.PasswordHash = ""

	response := model.LoginResponse{User: *user, Token: token}

	apiResponse := model.APILoginResponse{
		Success: true,
		Message: "login berhasil",
		Data:    response,
	}
	return c.JSON(apiResponse)
}

// Register godoc
// @Summary Register user baru
// @Description Membuat akun user baru (default role 'user')
// @Tags Auth
// @Accept json
// @Produce json
// @Param user body model.RegisterRequest true "Data Registrasi"
// @Success 201 {object} model.APIRegisterResponse "User berhasil didaftarkan"
// @Failure 400 {object} model.ErrorResponse "Request body tidak valid"
// @Failure 409 {object} model.ErrorResponse "Username atau email sudah terdaftar"
// @Failure 500 {object} model.ErrorResponse "Gagal membuat user"
// @Router /register [post]
func (s *AuthService) Register(c *fiber.Ctx) error {

	var req model.RegisterRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
	}
	if req.Username == "" || req.Email == "" || req.Password == "" {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Username, email, dan password harus diisi"})
	}

	req.Role = strings.ToLower(req.Role)
	if req.Role != "admin" && req.Role != "user" {
		req.Role = "user"
	}

	passwordHash, err := utils.HashPassword(req.Password)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal memproses password"})
	}

	user := &model.User{
		Username:     req.Username,
		Email:        req.Email,
		PasswordHash: passwordHash, // Masukkan hash ke model
		Role:         req.Role,
	}

	if err := s.repo.CreateUser(c.Context(), user); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return c.Status(409).JSON(model.ErrorResponse{Error: "Username atau email sudah terdaftar"})
		}
		log.Println("!!! ERROR SAAT CREATE USER:", err)
		return c.Status(500).JSON(model.ErrorResponse{Error: "gagal membuat user"})
	}

	user.PasswordHash = ""
	apiResponse := model.APIRegisterResponse{
		Success: true,
		Message: "User berhasil didaftarkan",
		Data:    *user,
	}
	return c.Status(201).JSON(apiResponse)
}