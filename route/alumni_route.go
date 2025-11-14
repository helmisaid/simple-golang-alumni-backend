package route

import (
	"go-mongo/app/service"
	"go-mongo/middleware"

	"github.com/gofiber/fiber/v2"
)



func RegisterAlumniRoutes(router fiber.Router, alumniSvc service.IAlumniService) {
	alumni := router.Group("/alumni")
	alumni.Post("/", middleware.AdminOnly(), alumniSvc.CreateAlumni)
    alumni.Get("/", alumniSvc.GetAllAlumni) // Semua user bisa lihat
    alumni.Get("/:id", alumniSvc.GetAlumniByID) // Semua user bisa lihat
    alumni.Put("/:id", middleware.AdminOnly(), alumniSvc.UpdateAlumni)
    alumni.Delete("/:id", middleware.AdminOnly(), alumniSvc.DeleteAlumni)
	alumni.Get("/user/:id", alumniSvc.GetAlumniByUserID)


}