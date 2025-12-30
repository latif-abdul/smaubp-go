package handlers

import (
	"net/http"
	"smaubp-go/internal/models"
	"smaubp-go/internal/repositories"
	"smaubp-go/internal/requests"
	"smaubp-go/internal/response"
	"strconv"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type StudentHandler struct {
	DB          *gorm.DB
	StudentRepo repositories.StudentRepositoryInterface
}

func (h *StudentHandler) GetAllStudents(c *gin.Context) {
	var students []models.Student
	if err := h.DB.Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve students"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": students})
}

func (h *StudentHandler) GetStudentsDatatable(c *gin.Context) {
	var req requests.DatatableRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var students []models.StudentDataTable
	var totalRecords int64
	var filteredRecords int64

	status := c.Query("status")

	var query = h.DB.Model(&models.StudentDataTable{})
	var err error

	if status == "new" {
		query, err = h.StudentRepo.GetNewStudents()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve students"})
			return
		}
	} else if status == "passed" {
		query, err = h.StudentRepo.GetPassedStudents()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve students"})
			return
		}
	} else if status == "reregistered" {
		query, err = h.StudentRepo.GetReregisteredStudents()
		if err != nil {
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve students"})
			return
		}
	}

	// query := h.DB

	// Get total records countquery
	query.Count(&totalRecords)

	// Search filter
	if req.Search.Value != "" {
		searchQuery := "%" + req.Search.Value + "%"
		query = query.Where(
			"nama_lengkap ILIKE ? OR no_pendaftaran ILIKE ?",
			searchQuery, searchQuery,
		)
	}

	// Sorting
	if len(req.Order) > 0 {
		order := req.Order[0]
		if order.Column < len(req.Columns) {
			columnName := req.Columns[order.Column].Data
			if order.Dir == "asc" {
				query = query.Order(columnName + " ASC")
			} else {
				query = query.Order(columnName + " DESC")
			}
		}
	}

	// Pagination
	offset := req.Start
	limit := req.Length
	if limit <= 0 {
		limit = 10
	}

	// Get filtered records count
	query.Offset(offset).Limit(limit).Count(&filteredRecords)

	if err := query.Offset(offset).Limit(limit).Find(&students).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve students"})
		return
	}

	response := response.StudentDatatableResponse{
		Draw:            req.Draw,
		RecordsTotal:    totalRecords,
		RecordsFiltered: filteredRecords,
		Data:            students,
	}

	c.JSON(http.StatusOK, response)
}

func (h *StudentHandler) GetStudentByID(c *gin.Context) {
	id := c.Param("id")
	var student models.Student

	if err := h.DB.First(&student, id).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": student})
}

func (h *StudentHandler) CreateStudent(c *gin.Context) {
	var input models.Student

	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := h.StudentRepo.CreateStudent(&input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create student"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": input})
}

func (h *StudentHandler) UpdateStudent(c *gin.Context) {
	var query *gorm.DB
	var err error
	var student *models.Student

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	if student, query, err = h.StudentRepo.GetStudentByID(uint(id)); err != nil {
		if err == gorm.ErrRecordNotFound {
			c.JSON(http.StatusNotFound, gin.H{"error": "Student not found"})
			return
		}
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Database error"})
		return
	}

	var input models.Student
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	if err := query.Updates(input).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update student"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"data": student})
}

func (h *StudentHandler) DeleteStudent(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid student ID"})
		return
	}

	if err := h.StudentRepo.DeleteStudent(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete student"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Student deleted successfully"})
}
