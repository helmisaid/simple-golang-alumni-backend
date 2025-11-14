package route

import (
	"go-mongo/app/service"
	"go-mongo/middleware"
	"go-mongo/app/repository"
	"github.com/gofiber/fiber/v2"
)

func RegisterRoutes(app *fiber.App,authSvc service.IAuthService, alumniSvc service.IAlumniService,pekerjaanSvc service.IPekerjaanService, fileSvc service.IFileService, alumniRepo repository.IAlumniRepository,) {
	RegisterAuthRoutes(app, authSvc)

	authMiddleware := middleware.NewMiddleware(alumniRepo)
	api := app.Group("api",middleware.AuthRequired())
	RegisterAlumniRoutes(api, alumniSvc)
	RegisterPekerjaanRoutes(api, pekerjaanSvc)
	RegisterFileRoutes(api, fileSvc, authMiddleware)
}
