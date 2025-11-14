package service

import (
	"context"
	"errors"
	"go-mongo/app/model"
	"go-mongo/app/repository"
	"time"
	"go.mongodb.org/mongo-driver/bson/primitive"
)

// Helper murni
func parseTanggal(tgl string) (time.Time, error) {
	return time.Parse("2006-01-02", tgl)
}

type IPekerjaanService interface {
	CreatePekerjaanLogic(ctx context.Context, req model.CreatePekerjaanRequest) (*model.Pekerjaan, error)
	GetPekerjaanByIDLogic(ctx context.Context, id string) (*model.Pekerjaan, error)
	GetPekerjaanByAlumniIDLogic(ctx context.Context, alumniID string) ([]model.Pekerjaan, error)
	GetAllPekerjaanLogic(ctx context.Context) ([]model.Pekerjaan, error)
	UpdatePekerjaanLogic(ctx context.Context, id string, req model.UpdatePekerjaanRequest) (int64, error)
	DeletePekerjaanLogic(ctx context.Context, id string) (int64, error)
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

// Create Pekerjaan
func (s *pekerjaanService) CreatePekerjaanLogic(ctx context.Context, req model.CreatePekerjaanRequest) (*model.Pekerjaan, error) {
	if req.AlumniID == "" || req.NamaPerusahaan == "" || req.PosisiJabatan == "" || req.TanggalMulaiKerja == "" {
		return nil, errors.New("AlumniID, NamaPerusahaan, PosisiJabatan, dan TanggalMulaiKerja wajib diisi")
	}

	alumniObjID, err := primitive.ObjectIDFromHex(req.AlumniID)
	if err != nil {
		return nil, errors.New("Format AlumniID tidak valid")
	}

	_, err = s.alumniRepo.GetAlumniByID(ctx, req.AlumniID)
	if err != nil {
		return nil, err
	}

	tanggalMulai, err := parseTanggal(req.TanggalMulaiKerja)
	if err != nil {
		return nil, errors.New("Format tanggal_mulai_kerja harus YYYY-MM-DD")
	}

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		t, err := parseTanggal(*req.TanggalSelesaiKerja)
		if err != nil {
			return nil, errors.New("Format tanggal_selesai_kerja harus YYYY-MM-DD")
		}
		tanggalSelesai = &t
	}

	pekerjaan := model.Pekerjaan{
		AlumniID:          alumniObjID,
		NamaPerusahaan:    req.NamaPerusahaan,
		PosisiJabatan:     req.PosisiJabatan,
		BidangIndustri:    req.BidangIndustri,
		LokasiKerja:       req.LokasiKerja,
		GajiRange:         req.GajiRange,
		TanggalMulaiKerja: tanggalMulai,
		TanggalSelesaiKerja: tanggalSelesai,
		StatusPekerjaan:   req.StatusPekerjaan,
		DeskripsiPekerjaan:  req.DeskripsiPekerjaan,
	}

	if err := s.pekerjaanRepo.CreatePekerjaan(ctx, &pekerjaan); err != nil {
		return nil, err
	}

	return &pekerjaan, nil
}

// Get Pekerjaan By ID
func (s *pekerjaanService) GetPekerjaanByIDLogic(ctx context.Context, id string) (*model.Pekerjaan, error) {
	return s.pekerjaanRepo.GetPekerjaanByID(ctx, id)
}

// Get Pekerjaan By Alumni ID
func (s *pekerjaanService) GetPekerjaanByAlumniIDLogic(ctx context.Context, alumniID string) ([]model.Pekerjaan, error) {
	alumniObjID, err := primitive.ObjectIDFromHex(alumniID)
	if err != nil {
		return nil, errors.New("Format AlumniID tidak valid")
	}

	return s.pekerjaanRepo.GetPekerjaanByAlumniID(ctx, alumniObjID)
}

// Get All Pekerjaan
func (s *pekerjaanService) GetAllPekerjaanLogic(ctx context.Context) ([]model.Pekerjaan, error) {
	return s.pekerjaanRepo.GetAllPekerjaan(ctx)
}

// Update Pekerjaan
func (s *pekerjaanService) UpdatePekerjaanLogic(ctx context.Context, id string, req model.UpdatePekerjaanRequest) (int64, error) {
	tanggalMulai, err := parseTanggal(req.TanggalMulaiKerja)
	if err != nil {
		return 0, errors.New("Format tanggal_mulai_kerja harus YYYY-MM-DD")
	}

	var tanggalSelesai *time.Time
	if req.TanggalSelesaiKerja != nil {
		t, err := parseTanggal(*req.TanggalSelesaiKerja)
		if err != nil {
			return 0, errors.New("Format tanggal_selesai_kerja harus YYYY-MM-DD")
		}
		tanggalSelesai = &t
	}

	pekerjaan := model.Pekerjaan{
		NamaPerusahaan:    req.NamaPerusahaan,
		PosisiJabatan:     req.PosisiJabatan,
		BidangIndustri:    req.BidangIndustri,
		LokasiKerja:       req.LokasiKerja,
		GajiRange:         req.GajiRange,
		TanggalMulaiKerja: tanggalMulai,
		TanggalSelesaiKerja: tanggalSelesai,
		StatusPekerjaan:   req.StatusPekerjaan,
		DeskripsiPekerjaan:  req.DeskripsiPekerjaan,
	}

	return s.pekerjaanRepo.UpdatePekerjaan(ctx, id, &pekerjaan)
}

// Delete Pekerjaan
func (s *pekerjaanService) DeletePekerjaanLogic(ctx context.Context, id string) (int64, error) {
	return s.pekerjaanRepo.DeletePekerjaan(ctx, id)
}