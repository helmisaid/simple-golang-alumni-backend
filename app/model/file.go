package model

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// FileType mendefinisikan tipe file yang diupload (foto atau sertifikat)
type FileType string

const (
	FileTypeFoto       FileType = "foto"
	FileTypeSertifikat FileType = "sertifikat"
)

// FileMetadata 
type FileMetadata struct {
	ID           primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	AlumniID     primitive.ObjectID `bson:"alumni_id,omitempty" json:"alumni_id,omitempty"` // Opsional
	UserID       primitive.ObjectID `bson:"user_id" json:"user_id"`    
	Type         FileType           `bson:"type" json:"type"`                     
	OriginalName string             `bson:"original_name" json:"original_name"`
	SavedName    string             `bson:"saved_name" json:"saved_name"`       
	SavedPath    string             `bson:"saved_path" json:"saved_path"`       
	MimeType     string             `bson:"mime_type" json:"mime_type"`
	Size         int64              `bson:"size" json:"size"`
	CreatedAt    time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt    time.Time          `bson:"updated_at" json:"updated_at"`
}

// FileUploadResponse 
type FileUploadResponse struct {
	ID           string    `json:"id"`
	AlumniID     string    `json:"alumni_id,omitempty"` // Opsional
	UserID       string    `json:"user_id"`
	Type         FileType  `json:"type"`
	OriginalName string    `json:"original_name"`
	SavedPath    string    `json:"saved_path"` 
	Size         int64     `json:"size"`
	MimeType     string    `json:"mime_type"`
	CreatedAt    time.Time `json:"created_at"`
}