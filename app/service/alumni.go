package service

import (
	"context"
	"errors"  
	"go-mongo/app/model"
	"go-mongo/app/repository"

	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

type IAlumniService interface {
	CreateAlumniLogic(ctx context.Context, req model.CreateAlumniRequest) (*model.Alumni, error)
	GetAlumniByIDLogic(ctx context.Context, id string) (*model.Alumni, error)
	GetAlumniByUserIDLogic(ctx context.Context, userID string) (*model.Alumni, error)
	GetAllAlumniLogic(ctx context.Context) ([]model.Alumni, error)
	UpdateAlumniLogic(ctx context.Context, id string, req model.UpdateAlumniRequest) (int64, error)
	DeleteAlumniLogic(ctx context.Context, id string) (int64, error)
}

type alumniService struct {
	alumniRepo repository.IAlumniRepository
}

func NewAlumniService(
	alumniRepo repository.IAlumniRepository,
) IAlumniService {
	return &alumniService{
		alumniRepo: alumniRepo,
	}
}

// Create alumni
func (s *alumniService) CreateAlumniLogic(ctx context.Context, req model.CreateAlumniRequest) (*model.Alumni, error) {
	// Validasi Input
	if req.UserID == "" {
		return nil, errors.New("user_id wajib diisi")
	}

	userID, err := primitive.ObjectIDFromHex(req.UserID)
	if err != nil {
		return nil, errors.New("Format user_id tidak valid")
	}

	if req.Nama == "" || req.NIM == "" || req.Email == "" {
		return nil, errors.New("NIM, Nama, dan Email wajib diisi")
	}

	// Cek Duplikat
	_, err = s.alumniRepo.GetAlumniByUserID(ctx, req.UserID)
	if err == nil {
		return nil, errors.New("Alumni dengan user ID tersebut sudah ada")
	} else if err != mongo.ErrNoDocuments {
		return nil, errors.New("Gagal mengecek data alumni: " + err.Error())
	}

	alumni := model.Alumni{
		UserID:     userID,
		NIM:        req.NIM,
		Nama:       req.Nama,
		Jurusan:    req.Jurusan,
		Angkatan:   req.Angkatan,
		TahunLulus: req.TahunLulus,
		Email:      req.Email,
		NoTelepon:  req.NoTelepon,
		Alamat:     req.Alamat,
	}

	if err := s.alumniRepo.CreateAlumni(ctx, &alumni); err != nil {
		return nil, err 
	}

	return &alumni, nil
}

// Get Alumni By ID
func (s *alumniService) GetAlumniByIDLogic(ctx context.Context, id string) (*model.Alumni, error) {
	return s.alumniRepo.GetAlumniByID(ctx, id)
}

// Get All Alumni
func (s *alumniService) GetAllAlumniLogic(ctx context.Context) ([]model.Alumni, error) {
	return s.alumniRepo.GetAllAlumni(ctx)
}

// Update Alumni
func (s *alumniService) UpdateAlumniLogic(ctx context.Context, id string, req model.UpdateAlumniRequest) (int64, error) {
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

	return s.alumniRepo.UpdateAlumni(ctx, id, alumniToUpdate)
}

// Delete Alumni
func (s *alumniService) DeleteAlumniLogic(ctx context.Context, id string) (int64, error) {
	return s.alumniRepo.DeleteAlumni(ctx, id)
}

// Get alumni by user ID
func (s *alumniService) GetAlumniByUserIDLogic(ctx context.Context, userID string) (*model.Alumni, error) {
	if userID == "" {
		return nil, errors.New("UserID param tidak boleh kosong")
	}
	return s.alumniRepo.GetAlumniByUserID(ctx, userID)
}