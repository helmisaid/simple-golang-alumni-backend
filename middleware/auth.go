package middleware

import (
	"go-mongo/app/repository" // Import repository
	"go-mongo/utils"
	"strings"

	"github.com/gofiber/fiber/v2"
)

// Middleware struct untuk menampung dependencies
type Middleware struct {
	alumniRepo repository.IAlumniRepository
}

// NewMiddleware sebagai constructor
func NewMiddleware(alumniRepo repository.IAlumniRepository) *Middleware {
	return &Middleware{alumniRepo: alumniRepo}
}

// AuthRequired tetap sama (standalone function)
func AuthRequired() fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Token akses diperlukan",
			})
		}

		tokenParts := strings.Split(authHeader, " ")
		if len(tokenParts) != 2 || tokenParts[0] != "Bearer" {
			return c.Status(401).JSON(fiber.Map{
				"error": "Format token tidak valid",
			})
		}

		claims, err := utils.ValidateToken(tokenParts[1])
		if err != nil {
			return c.Status(401).JSON(fiber.Map{
				"error": "Token tidak valid atau expired",
			})
		}

		c.Locals("user_id", claims.UserID)
		c.Locals("username", claims.Username)
		c.Locals("role", claims.Role)
		return c.Next()
	}
}

// AdminOnly tetap sama (standalone function)
func AdminOnly() fiber.Handler {
	return func(c *fiber.Ctx) error {
		role := c.Locals("role").(string)
		if role != "admin" {
			return c.Status(403).JSON(fiber.Map{
				"error": "Akses ditolak. Hanya admin yang diizinkan",
			})
		}
		return c.Next()
	}
}

// Cek apakah user adalah 'admin' ATAU 'user' yang memiliki data user 
func (m *Middleware) CanModifyUserData() fiber.Handler {
	return func(c *fiber.Ctx) error {
		// 1. Ambil data user dari token
		role := c.Locals("role").(string)
		userIDFromToken := c.Locals("user_id").(string)

		// 2. Jika 'admin', langsung izinkan
		if role == "admin" {
			return c.Next()
		}

		// 3. Jika 'user', cek kepemilikan
		// Ambil user_id dari parameter URL (e.g., /api/user/:user_id/foto)
		userIDFromParams := c.Params("user_id")
		if userIDFromParams == "" {
			return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Parameter user_id tidak ditemukan"})
		}

		// 4. Bandingkan ID user di token dengan ID di parameter
		if userIDFromToken != userIDFromParams {
			// User ini mencoba mengubah data milik user lain
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{"error": "Akses ditolak. Anda hanya bisa mengubah data Anda sendiri"})
		}

		// 5. Izinkan akses
		return c.Next()
	}
}