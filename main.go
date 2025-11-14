package main

import (
	"go-mongo/app/repository"
	"go-mongo/app/service"
	"go-mongo/config"
	"go-mongo/database"
	"log"
	"os"

	"github.com/joho/godotenv"

	fiberSwagger "github.com/swaggo/fiber-swagger"
	_ "go-mongo/docs"
)

// @title API Alumni 	
// @version 1.0
// @description API untuk mengelola data alumni, pekerjaan, dll.
// @host localhost:3000
// @BasePath /
// @schemes http
//
// @securityDefinitions.apikey ApiKeyAuth
// @in header
// @name Authorization
// @description "Masukkan 'Bearer' diikuti spasi dan token."
func main() {
	if err := godotenv.Load(); err != nil {
		log.Println("⚠️ Tidak menemukan file .env, pakai environment system")
	}

	db, err := database.ConnectDB()
	if err != nil {
		log.Fatal("❌ Gagal konek DB:", err)
	}

	authRepo := repository.NewAuthRepository(db)
	alumniRepo := repository.NewAlumniRepository(db)
	pekerjaanRepo := repository.NewPekerjaanRepository(db)
	fileRepo := repository.NewFileRepository(db)

	authSvc := service.NewAuthService(authRepo)
	alumniSvc := service.NewAlumniService(alumniRepo)
	pekerjaanSvc := service.NewPekerjaanService(pekerjaanRepo, alumniRepo)
	fileSvc := service.NewFileService(fileRepo, alumniRepo)

	app := config.NewApp(authSvc, alumniSvc, pekerjaanSvc, fileSvc, alumniRepo)

	app.Get("/swagger/*", fiberSwagger.WrapHandler)

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "3000"
	}

	log.Println("🚀 Server berjalan di port :" + port)
	log.Println("📚 Buka Swagger UI di http://localhost:" + port + "/swagger/index.html")

	log.Fatal(app.Listen(":" + port))
}