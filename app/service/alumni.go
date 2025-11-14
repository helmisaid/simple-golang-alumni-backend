package service

import (
	"go-mongo/app/model"
	"go-mongo/app/repository"

	"github.com/gofiber/fiber/v2" // Perbaikan typo dari github.com0
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type IAlumniService interface {
	CreateAlumni(c *fiber.Ctx) error
	GetAlumniByID(c *fiber.Ctx) error
	GetAlumniByUserID(c *fiber.Ctx) error // <-- Metode ini harus diimplementasi
	GetAllAlumni(c *fiber.Ctx) error
	UpdateAlumni(c *fiber.Ctx) error
	DeleteAlumni(c *fiber.Ctx) error
}

type alumniService struct {
	alumniRepo repository.IAlumniRepository
	// pekerjaanRepo repository.IPekerjaanRepository
}

func NewAlumniService(
	alumniRepo repository.IAlumniRepository,
	// pekerjaanRepo repository.IPekerjaanRepository,
) IAlumniService {
	return &alumniService{
		alumniRepo: alumniRepo,
		// pekerjaanRepo: pekerjaanRepo,
	}
}

// CreateAlumni godoc
// @Summary Buat data alumni baru 
// @Description Membuat profil alumni baru, terhubung dengan UserID
// @Tags Alumni
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param alumni body model.CreateAlumniRequest true "Data Alumni Baru"
// @Success 201 {object} model.APICreateAlumniResponse "Alumni created successfully"
// @Failure 400 {object} model.ErrorResponse "Invalid request body / data wajib tidak diisi"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 409 {object} model.ErrorResponse "Alumni dengan user ID / NIM / Email tersebut sudah ada"
// @Failure 500 {object} model.ErrorResponse "Gagal mengecek atau membuat data alumni"
// @Router /api/alumni [post]
func (s *alumniService) CreateAlumni(c *fiber.Ctx) error {
	var req model.CreateAlumniRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: "Invalid request body",
		})
	}

	if req.UserID == "" {
		return c.Status(400).JSON(model.ErrorResponse{Error: "user_id wajib diisi"})
	}

	userID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(model.ErrorResponse{
			Error: "Format user_id tidak valid",
		})
	}

	if req.Nama == "" || req.NIM == "" || req.Email == "" {
		return c.Status(400).JSON(model.ErrorResponse{Error: "NIM, Nama, dan Email wajib diisi"})
	}

	_, err = s.alumniRepo.GetAlumniByUserID(c.Context(), req.UserID)
	if err == nil {
		return c.Status(fiber.StatusConflict).JSON(model.ErrorResponse{Error: "Alumni dengan user ID tersebut sudah ada"})
	} else if err != mongo.ErrNoDocuments {
		return c.Status(fiber.StatusInternalServerError).JSON(model.ErrorResponse{Error: "Gagal mengecek data alumni"})
	}

	alumni := model.Alumni{
		UserID:     userID, // <-- Menggunakan user_id dari request
		NIM:        req.NIM,
		Nama:       req.Nama,
		Jurusan:    req.Jurusan,
		Angkatan:   req.Angkatan,
		TahunLulus: req.TahunLulus,
		Email:      req.Email,
		NoTelepon:  req.NoTelepon,
		Alamat:     req.Alamat,
	}

	if err := s.alumniRepo.CreateAlumni(c.Context(), &alumni); err != nil {
		if mongo.IsDuplicateKeyError(err) {
			return c.Status(fiber.StatusConflict).JSON(model.ErrorResponse{Error: "NIM atau Email sudah terdaftar"})
		}
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal membuat data alumni"})
	}

	return c.Status(201).JSON(model.APICreateAlumniResponse{
		Message: "Alumni created successfully",
		Alumni:  alumni,
	})
}

// GetAlumniByID godoc
// @Summary Dapatkan data alumni by ID
// @Description Mengambil satu data alumni berdasarkan ID unik alumni
// @Tags Alumni
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Alumni ID"
// @Success 200 {object} model.APIAlumniResponse "Alumni ditemukan"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 404 {object} model.ErrorResponse "Alumni tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data"
// @Router /api/alumni/{id} [get]
func (s *alumniService) GetAlumniByID(c *fiber.Ctx) error {
	id := c.Params("id")

	alumni, err := s.alumniRepo.GetAlumniByID(c.Context(), id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
		}
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
	}

	return c.JSON(model.APIAlumniResponse{Success: true, Data: *alumni})
}

// GetAllAlumni godoc
// @Summary Dapatkan semua data alumni
// @Description Mengambil daftar semua profil alumni
// @Tags Alumni
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} model.APIAlumniListResponse "Daftar alumni"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data alumni"
// @Router /api/alumni [get]
func (s *alumniService) GetAllAlumni(c *fiber.Ctx) error {
	list, err := s.alumniRepo.GetAllAlumni(c.Context())
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data alumni"})
	}
	return c.JSON(model.APIAlumniListResponse{Success: true, Data: list})
}

// UpdateAlumni godoc
// @Summary Update data alumni 
// @Description Memperbarui data alumni berdasarkan ID. Memerlukan hak akses Admin.
// @Tags Alumni
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Alumni ID"
// @Param alumni body model.UpdateAlumniRequest true "Data Update Alumni"
// @Success 200 {object} model.SuccessResponse "alumni berhasil di update"
// @Failure 400 {object} model.ErrorResponse "Request body tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 404 {object} model.ErrorResponse "Alumni tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal memperbarui data alumni"
// @Router /api/alumni/{id} [put]
func (s *alumniService) UpdateAlumni(c *fiber.Ctx) error {
	id := c.Params("id")
	var req model.UpdateAlumniRequest

	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
	}

	alumniToUpdate := &model.Alumni{
		NIM:        req.NIM,
		Nama:       req.Nama,
		Jurusan:    req.Jurusan,
		Angkatan:   req.Angkatan,
		TahunLulus: req.TahunLulus,
		Email:      req.Email,
		NoTelepon:  req.NoTelepon,
		Alamat:     req.Alamat,
	}

	rows, err := s.alumniRepo.UpdateAlumni(c.Context(), id, alumniToUpdate)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal memperbarui data alumni"})
	}

	if rows == 0 {
		return c.Status(404).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
	}

	return c.JSON(model.SuccessResponse{
		Success: true,
		Message: "alumni berhasil di update",
	})
}

// DeleteAlumni godoc
// @Summary Hapus data alumni 
// @Description Menghapus data alumni berdasarkan ID. Memerlukan hak akses Admin.
// @Tags Alumni
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Alumni ID"
// @Success 200 {object} model.SuccessResponse "Alumni berhasil dihapus"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 404 {object} model.ErrorResponse "Alumni tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal menghapus data alumni"
// @Router /api/alumni/{id} [delete]
func (s *alumniService) DeleteAlumni(c *fiber.Ctx) error {
	id := c.Params("id")

	rows, err := s.alumniRepo.DeleteAlumni(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal menghapus data alumni"})
	}

	if rows == 0 {
		return c.Status(404).JSON(model.ErrorResponse{Error: "Alumni tidak ditemukan"})
	}

	return c.JSON(model.SuccessResponse{
		Success: true,
		Message: "Alumni berhasil dihapus",
	})
}


func (s *alumniService) GetAlumniByUserID(c *fiber.Ctx) error {
	userID := c.Params("userid")
	if userID == "" {
		return c.Status(400).JSON(model.ErrorResponse{Error: "UserID param tidak boleh kosong"})
	}

	alumni, err := s.alumniRepo.GetAlumniByUserID(c.Context(), userID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(model.ErrorResponse{Error: "Alumni dengan UserID tersebut tidak ditemukan"})
		}
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
	}

	return c.JSON(model.APIAlumniResponse{Success: true, Data: *alumni})
}