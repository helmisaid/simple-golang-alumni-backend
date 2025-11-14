package service

import (
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"time"

	"github.com/gofiber/fiber/v2"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type IPekerjaanService interface {
	CreatePekerjaan(c *fiber.Ctx) error
	GetPekerjaanByID(c *fiber.Ctx) error
	GetPekerjaanByAlumniID(c *fiber.Ctx) error
	GetAllPekerjaan(c *fiber.Ctx) error
	UpdatePekerjaan(c *fiber.Ctx) error
	DeletePekerjaan(c *fiber.Ctx) error
}

type pekerjaanService struct {
	pekerjaanRepo repository.IPekerjaanRepository
	alumniRepo    repository.IAlumniRepository
}

func NewPekerjaanService(
	pekerjaanRepo repository.IPekerjaanRepository,
	alumniRepo repository.IAlumniRepository,
) IPekerjaanService {
	return &pekerjaanService{
		pekerjaanRepo: pekerjaanRepo,
		alumniRepo:    alumniRepo,
	}
}

func parseTanggal(tgl string) (time.Time, error) {
	// Format date
	return time.Parse("2006-01-02", tgl)
}

// CreatePekerjaan godoc
// @Summary Buat data pekerjaan baru
// @Description Menambahkan data pekerjaan baru yang terhubung ke ID alumni. Memerlukan hak akses Admin.
// @Tags Pekerjaan
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param pekerjaan body model.CreatePekerjaanRequest true "Data Pekerjaan Baru"
// @Success 201 {object} model.APIPekerjaanResponse "Pekerjaan berhasil dibuat"
// @Failure 400 {object} model.ErrorResponse "Request body tidak valid, data wajib tidak diisi, atau format AlumniID/tanggal salah"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 404 {object} model.ErrorResponse "Alumni dengan ID tersebut tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal mengecek data alumni atau Gagal menyimpan data pekerjaan"
// @Router /api/pekerjaan [post]
func (s *pekerjaanService) CreatePekerjaan(c *fiber.Ctx) error {
	var req model.CreatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
	}

	// Validasi data
	if req.AlumniID == "" || req.NamaPerusahaan == "" || req.PosisiJabatan == "" || req.TanggalMulaiKerja == "" {
		return c.Status(400).JSON(model.ErrorResponse{Error: "AlumniID, NamaPerusahaan, PosisiJabatan, dan TanggalMulaiKerja wajib diisi"})
	}

	alumniObjID, err := primitive.ObjectIDFromHex(req.AlumniID)
	if err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Format AlumniID tidak valid"})
	}

	_, err = s.alumniRepo.GetAlumniByID(c.Context(), req.AlumniID)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(model.ErrorResponse{Error: "Alumni dengan ID tersebut tidak ditemukan"})
		}
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengecek data alumni"})
	}

	tanggalMulai, err := parseTanggal(req.TanggalMulaiKerja)
	if err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Format tanggal_mulai_kerja harus YYYY-MM-DD"})
	}

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		t, err := parseTanggal(*req.TanggalSelesaiKerja)
		if err != nil {
			return c.Status(400).JSON(model.ErrorResponse{Error: "Format tanggal_selesai_kerja harus YYYY-MM-DD"})
		}
		tanggalSelesai = &t
	}

	pekerjaan := model.Pekerjaan{
		AlumniID:            alumniObjID,
		NamaPerusahaan:      req.NamaPerusahaan,
		PosisiJabatan:       req.PosisiJabatan,
		BidangIndustri:      req.BidangIndustri,
		LokasiKerja:         req.LokasiKerja,
		GajiRange:           req.GajiRange,
		TanggalMulaiKerja:   tanggalMulai,
		TanggalSelesaiKerja: tanggalSelesai,
		StatusPekerjaan:     req.StatusPekerjaan,
		DeskripsiPekerjaan:  req.DeskripsiPekerjaan,
	}

	if err := s.pekerjaanRepo.CreatePekerjaan(c.Context(), &pekerjaan); err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal menyimpan data pekerjaan"})
	}

	return c.Status(201).JSON(model.APIPekerjaanResponse{Success: true, Data: pekerjaan})
}

// GetPekerjaanByID godoc
// @Summary Dapatkan data pekerjaan by ID
// @Description Mengambil satu data pekerjaan berdasarkan ID unik pekerjaan.
// @Tags Pekerjaan
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Pekerjaan ID"
// @Success 200 {object} model.APIPekerjaanResponse "Pekerjaan ditemukan"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data"
// @Router /api/pekerjaan/{id} [get]
func (s *pekerjaanService) GetPekerjaanByID(c *fiber.Ctx) error {
	id := c.Params("id")
	pekerjaan, err := s.pekerjaanRepo.GetPekerjaanByID(c.Context(), id)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return c.Status(404).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
		}
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data"})
	}
	return c.JSON(model.APIPekerjaanResponse{Success: true, Data: *pekerjaan})
}

// GetPekerjaanByAlumniID godoc
// @Summary Dapatkan daftar pekerjaan by Alumni ID 
// @Description Mengambil daftar semua pekerjaan yang terhubung ke satu Alumni ID. Memerlukan hak akses Admin.
// @Tags Pekerjaan
// @Produce json
// @Security ApiKeyAuth
// @Param alumni_id path string true "Alumni ID"
// @Success 200 {object} model.APIPekerjaanListResponse "Daftar pekerjaan ditemukan"
// @Failure 400 {object} model.ErrorResponse "Format AlumniID tidak valid"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data pekerjaan"
// @Router /api/pekerjaan/alumni/{alumni_id} [get]
func (s *pekerjaanService) GetPekerjaanByAlumniID(c *fiber.Ctx) error {
	alumniID := c.Params("alumni_id")
	alumniObjID, err := primitive.ObjectIDFromHex(alumniID)
	if err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Format AlumniID tidak valid"})
	}

	list, err := s.pekerjaanRepo.GetPekerjaanByAlumniID(c.Context(), alumniObjID)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data pekerjaan"})
	}
	return c.JSON(model.APIPekerjaanListResponse{Success: true, Data: list})
}

// GetAllPekerjaan godoc
// @Summary Dapatkan semua data pekerjaan
// @Description Mengambil daftar semua data pekerjaan dari semua alumni.
// @Tags Pekerjaan
// @Produce json
// @Security ApiKeyAuth
// @Success 200 {object} model.APIPekerjaanListResponse "Daftar semua pekerjaan"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 500 {object} model.ErrorResponse "Gagal mengambil data pekerjaan"
// @Router /api/pekerjaan [get]
func (s *pekerjaanService) GetAllPekerjaan(c *fiber.Ctx) error {
	list, err := s.pekerjaanRepo.GetAllPekerjaan(c.Context())
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal mengambil data pekerjaan"})
	}
	return c.JSON(model.APIPekerjaanListResponse{Success: true, Data: list})
}

// UpdatePekerjaan godoc
// @Summary Update data pekerjaan
// @Description Memperbarui data pekerjaan berdasarkan ID unik pekerjaan. Memerlukan hak akses Admin.
// @Tags Pekerjaan
// @Accept json
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Pekerjaan ID"
// @Param pekerjaan body model.UpdatePekerjaanRequest true "Data Update Pekerjaan"
// @Success 200 {object} model.SuccessResponse "Pekerjaan berhasil diupdate"
// @Failure 400 {object} model.ErrorResponse "Request body tidak valid atau format tanggal salah"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal update pekerjaan"
// @Router /api/pekerjaan/{id} [put]
func (s *pekerjaanService) UpdatePekerjaan(c *fiber.Ctx) error {
	id := c.Params("id")
	var req model.UpdatePekerjaanRequest
	if err := c.BodyParser(&req); err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Request body tidak valid"})
	}

	// Parse Tanggal
	tanggalMulai, err := parseTanggal(req.TanggalMulaiKerja)
	if err != nil {
		return c.Status(400).JSON(model.ErrorResponse{Error: "Format tanggal_mulai_kerja harus YYYY-MM-DD"})
	}

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		t, err := parseTanggal(*req.TanggalSelesaiKerja)
		if err != nil {
			return c.Status(400).JSON(model.ErrorResponse{Error: "Format tanggal_selesai_kerja harus YYYY-MM-DD"})
		}
		tanggalSelesai = &t
	}

	pekerjaan := model.Pekerjaan{
		NamaPerusahaan:      req.NamaPerusahaan,
		PosisiJabatan:       req.PosisiJabatan,
		BidangIndustri:      req.BidangIndustri,
		LokasiKerja:         req.LokasiKerja,
		GajiRange:           req.GajiRange,
		TanggalMulaiKerja:   tanggalMulai,
		TanggalSelesaiKerja: tanggalSelesai,
		StatusPekerjaan:     req.StatusPekerjaan,
		DeskripsiPekerjaan:  req.DeskripsiPekerjaan,
	}

	rows, err := s.pekerjaanRepo.UpdatePekerjaan(c.Context(), id, &pekerjaan)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal update pekerjaan"})
	}
	if rows == 0 {
		return c.Status(404).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
	}

	return c.JSON(model.SuccessResponse{Success: true, Message: "Pekerjaan berhasil diupdate"})
}

// DeletePekerjaan godoc
// @Summary Hapus data pekerjaan 
// @Description Menghapus data pekerjaan berdasarkan ID unik pekerjaan. Memerlukan hak akses Admin.
// @Tags Pekerjaan
// @Produce json
// @Security ApiKeyAuth
// @Param id path string true "Pekerjaan ID"
// @Success 200 {object} model.SuccessResponse "Pekerjaan berhasil dihapus"
// @Failure 401 {object} model.ErrorResponse "Unauthorized (Token tidak valid)"
// @Failure 403 {object} model.ErrorResponse "Forbidden (Bukan Admin)"
// @Failure 404 {object} model.ErrorResponse "Pekerjaan tidak ditemukan"
// @Failure 500 {object} model.ErrorResponse "Gagal hapus pekerjaan"
// @Router /api/pekerjaan/{id} [delete]
func (s *pekerjaanService) DeletePekerjaan(c *fiber.Ctx) error {
	id := c.Params("id")
	rows, err := s.pekerjaanRepo.DeletePekerjaan(c.Context(), id)
	if err != nil {
		return c.Status(500).JSON(model.ErrorResponse{Error: "Gagal hapus pekerjaan"})
	}
	if rows == 0 {
		return c.Status(404).JSON(model.ErrorResponse{Error: "Pekerjaan tidak ditemukan"})
	}
	return c.JSON(model.SuccessResponse{Success: true, Message: "Pekerjaan berhasil dihapus"})
}