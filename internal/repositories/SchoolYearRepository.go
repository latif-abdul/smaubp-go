package repositories

import (
	"smaubp-go/internal/models"

	"gorm.io/gorm"
)

type SchoolYearRepositoryInterface interface {
	GetAllSchoolYears() ([]models.SchoolYear, error)
	GetSchoolYearByID(id uint) (models.SchoolYear, error)
	CreateSchoolYear(schoolYear models.SchoolYear) (models.SchoolYear, error)
	UpdateSchoolYear(schoolYear models.SchoolYear) (models.SchoolYear, error)
	DeleteSchoolYear(id uint) error
}

type SchoolYearRepository struct {
	DB *gorm.DB
}

func NewSchoolYearRepository(db *gorm.DB) SchoolYearRepositoryInterface {
	return &SchoolYearRepository{
		DB: db,
	}
}

func (r *SchoolYearRepository) GetAllSchoolYears() ([]models.SchoolYear, error) {
	var schoolYears []models.SchoolYear
	if err := r.DB.Find(&schoolYears).Error; err != nil {
		return nil, err
	}
	return schoolYears, nil
}

func (r *SchoolYearRepository) GetSchoolYearByID(id uint) (models.SchoolYear, error) {
	var schoolYear models.SchoolYear
	if err := r.DB.First(&schoolYear, id).Error; err != nil {
		return models.SchoolYear{}, err
	}
	return schoolYear, nil
}

func (r *SchoolYearRepository) CreateSchoolYear(schoolYear models.SchoolYear) (models.SchoolYear, error) {
	if err := r.DB.Create(&schoolYear).Error; err != nil {
		return models.SchoolYear{}, err
	}
	return schoolYear, nil
}

func (r *SchoolYearRepository) UpdateSchoolYear(schoolYear models.SchoolYear) (models.SchoolYear, error) {
	if err := r.DB.Save(&schoolYear).Error; err != nil {
		return models.SchoolYear{}, err
	}
	return schoolYear, nil
}

func (r *SchoolYearRepository) DeleteSchoolYear(id uint) error {
	if err := r.DB.Delete(&models.SchoolYear{}, id).Error; err != nil {
		return err
	}
	return nil
}
