package repository

import (
	"context"
	"go-mongo/app/model"
	"time"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

type IFileRepository interface {
	Create(ctx context.Context, file *model.FileMetadata) error
	GetByID(ctx context.Context, id string) (*model.FileMetadata, error)
	// Metode ini tetap ada untuk replace 'sertifikat'
	FindOneByAlumniAndType(ctx context.Context, alumniID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error)
	// BARU: Metode ini untuk replace 'foto'
	FindOneByUserIDAndType(ctx context.Context, userID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error)
	Delete(ctx context.Context, id primitive.ObjectID) (int64, error)
	GetFilesByUserID(ctx context.Context, userID string) ([]model.FileMetadata, error)
}

type fileRepository struct {
	collection *mongo.Collection
}

func NewFileRepository(db *mongo.Database) IFileRepository {
	return &fileRepository{
		collection: db.Collection("files_metadata"),
	}
}

func (r *fileRepository) Create(ctx context.Context, file *model.FileMetadata) error {
	file.CreatedAt = time.Now()
	file.UpdatedAt = time.Now()

	result, err := r.collection.InsertOne(ctx, file)
	if err != nil {
		return err
	}
	file.ID = result.InsertedID.(primitive.ObjectID)
	return nil
}

func (r *fileRepository) GetByID(ctx context.Context, id string) (*model.FileMetadata, error) {
	objID, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, err
	}

	var file model.FileMetadata
	filter := bson.M{"_id": objID}
	if err := r.collection.FindOne(ctx, filter).Decode(&file); err != nil {
		return nil, err
	}
	return &file, nil
}

func (r *fileRepository) FindOneByAlumniAndType(ctx context.Context, alumniID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error) {
	var file model.FileMetadata
	filter := bson.M{"alumni_id": alumniID, "type": fileType}

	if err := r.collection.FindOne(ctx, filter).Decode(&file); err != nil {
		// Jika tidak ditemukan, mongo.ErrNoDocuments akan dikembalikan, itu normal
		return nil, err
	}
	return &file, nil
}

func (r *fileRepository) Delete(ctx context.Context, id primitive.ObjectID) (int64, error) {
	filter := bson.M{"_id": id}
	result, err := r.collection.DeleteOne(ctx, filter)
	if err != nil {
		return 0, err
	}
	return result.DeletedCount, nil
}

func (r *fileRepository) FindOneByUserIDAndType(ctx context.Context, userID primitive.ObjectID, fileType model.FileType) (*model.FileMetadata, error) {
	var file model.FileMetadata
	filter := bson.M{"user_id": userID, "type": fileType}

	if err := r.collection.FindOne(ctx, filter).Decode(&file); err != nil {
		return nil, err
	}
	return &file, nil
}

func (r *fileRepository) GetFilesByUserID(ctx context.Context, userID string) ([]model.FileMetadata, error) {
	objID, err := primitive.ObjectIDFromHex(userID)
	if err != nil {
		return nil, err
	}

	var files []model.FileMetadata
	filter := bson.M{"user_id": objID}

	// Opsi: urutkan berdasarkan yang terbaru
	opts := options.Find().SetSort(bson.D{{Key: "created_at", Value: -1}})

	cursor, err := r.collection.Find(ctx, filter, opts)
	if err != nil {
		return nil, err
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &files); err != nil {
		return nil, err
	}

	// Jika tidak ada file, ini akan mengembalikan array kosong, bukan error
	return files, nil
}