package repositories

import (
	"log"
	"smaubp-go/internal/models"

	"gorm.io/gorm"
)

type StudentRepository struct {
	DB *gorm.DB
}

type StudentRepositoryInterface interface {
	GetStudentByID(id uint) (*models.Student, *gorm.DB, error)
	CreateStudent(student *models.Student) error
	UpdateStudent(student *models.Student) error
	DeleteStudent(id uint) error
	GetNewStudents() (*gorm.DB, error)
	GetPassedStudents() (*gorm.DB, error)
	GetReregisteredStudents() (*gorm.DB, error)
}

func NewStudentRepository(db *gorm.DB) *StudentRepository {
	return &StudentRepository{DB: db}
}

func (r *StudentRepository) GetStudentByID(id uint) (*models.Student, *gorm.DB, error) {
	var student models.Student
	var query *gorm.DB
	if query = r.DB.First(&student, id); query.Error != nil {
		return nil, query, query.Error
	}
	return &student, query, nil
}

func (r *StudentRepository) CreateStudent(student *models.Student) error {
	return r.DB.Create(student).Error
}

func (r *StudentRepository) UpdateStudent(student *models.Student) error {
	return r.DB.Save(student).Error
}

func (r *StudentRepository) DeleteStudent(id uint) error {
	return r.DB.Delete(&models.Student{}, id).Error
}

func (r *StudentRepository) GetNewStudents() (*gorm.DB, error) {
	// var student models.Student
	// var result []StudentReregistration

	query := r.DB.Debug().Model(&models.Student{}).
		Select("santris.id, santris.nama_lengkap, santris.no_pendaftaran").
		Joins("left join daful d on santris.id = d.id_santris").
		Joins("left join batch b on santris.batch_id = b.id").
		Joins("left join tahun_ajaran ta on b.tahun_ajaran_id = ta.id").
		Where("d.id_santris is null").
		Where("santris.status_lulus = false").
		Where("santris.deleted_at is null").
		Where("b.deleted_at is null").
		Where("ta.deleted_at is null").
		Order("santris.id desc")
	if query.Error != nil {
		log.Fatal("Error executing query : ", query.Error)
	}
	return query, query.Error
}

func (r *StudentRepository) GetPassedStudents() (*gorm.DB, error) {
	// var student models.Student
	// var result []StudentReregistration

	query := r.DB.Debug().Model(&models.Student{}).
		Select("santris.id, santris.nama_lengkap, santris.no_pendaftaran").
		Joins("left join daful d on santris.id = d.id_santris").
		Joins("left join batch b on santris.batch_id = b.id").
		Joins("left join tahun_ajaran ta on b.tahun_ajaran_id = ta.id").
		Where(r.DB.Where("d.id_santris is null").Or(r.DB.Where("d.id_santris is not null").Where("d.deleted_at is not null"))).
		Where("santris.status_lulus = true").
		Where("santris.deleted_at is null").
		Where("b.deleted_at is null").
		Where("ta.deleted_at is null")
	if query.Error != nil {
		log.Fatal("Error executing query : ", query.Error)
	}
	return query, query.Error
}

func (r *StudentRepository) GetReregisteredStudents() (*gorm.DB, error) {
	// var student models.Student
	// var result []StudentReregistration

	query := r.DB.Debug().Model(&models.Student{}).
		Select("santris.id, santris.nama_lengkap, santris.no_pendaftaran").
		Joins("left join daful d on santris.id = d.id_santris").
		Joins("left join batch b on santris.batch_id = b.id").
		Joins("left join tahun_ajaran ta on b.tahun_ajaran_id = ta.id").
		Where("d.id_santris is not null").
		Where("santris.status_lulus = true").
		Where("santris.deleted_at is null").
		Where("b.deleted_at is null").
		Where("ta.deleted_at is null").
		Where("d.deleted_at is null").
		Order("santris.id desc")
	if query.Error != nil {
		log.Fatal("Error executing query : ", query.Error)
	}
	return query, query.Error
}
