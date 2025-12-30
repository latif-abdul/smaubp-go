package repositories

import (
	"smaubp-go/internal/models"

	"gorm.io/gorm"
)

type BatchRepository struct {
	DB *gorm.DB
}

type BatchRepositoryInterface interface {
	GetAllBatches() ([]models.Batch, error)
	GetBatchByID(id uint) (*models.Batch, *gorm.DB, error)
	CreateBatch(batch *models.Batch) error
	UpdateBatch(batch *models.Batch) error
	DeleteBatch(id uint) error
}

func NewBatchRepository(db *gorm.DB) *BatchRepository {
	return &BatchRepository{
		DB: db,
	}
}

// GetAllBatches retrieves all batches from the database
func (r *BatchRepository) GetAllBatches() ([]models.Batch, error) {
	var batches []models.Batch
	if err := r.DB.Find(&batches).Error; err != nil {
		return nil, err
	}
	return batches, nil
}

func (r *BatchRepository) GetBatchByID(id uint) (*models.Batch, *gorm.DB, error) {
	var batch models.Batch
	var query *gorm.DB
	if query = r.DB.First(&batch, id); query.Error != nil {
		return nil, query, query.Error
	}
	return &batch, query, nil
}

// CreateBatch creates a new batch in the database
func (r *BatchRepository) CreateBatch(batch *models.Batch) error {
	return r.DB.Create(batch).Error
}

// UpdateBatch updates an existing batch in the database
func (r *BatchRepository) UpdateBatch(batch *models.Batch) error {
	return r.DB.Save(batch).Error
}

// DeleteBatch deletes a batch from the database by ID
func (r *BatchRepository) DeleteBatch(id uint) error {
	return r.DB.Delete(&models.Batch{}, id).Error
}
