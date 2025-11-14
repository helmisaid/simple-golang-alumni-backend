package config

import (
    "go-mongo/app/service" 
    "go-mongo/middleware"
    "go-mongo/route"
    "go-mongo/app/repository"
    "github.com/gofiber/fiber/v2"
    "github.com/gofiber/fiber/v2/middleware/cors"
)


func NewApp(authSvc service.IAuthService,
			 alumniSvc service.IAlumniService,
			 pekerjaanSvc service.IPekerjaanService,	
             fileSvc service.IFileService, 
	         alumniRepo repository.IAlumniRepository,		
			 ) *fiber.App {


    app := fiber.New(fiber.Config{
		BodyLimit: 10 * 1024 * 1024, 
	})

    app.Use(cors.New())
    app.Use(middleware.LoggerMiddleware)

    app.Static("/", "./public")
    
    route.RegisterRoutes(app, authSvc, alumniSvc, pekerjaanSvc, fileSvc, alumniRepo)

    return app
}