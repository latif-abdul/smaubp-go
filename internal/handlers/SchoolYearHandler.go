package handlers

import (
	"net/http"
	"strconv"

	"smaubp-go/internal/models"
	"smaubp-go/internal/repositories"
	"smaubp-go/internal/requests"
	"smaubp-go/internal/response"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type SchoolYearHandler struct {
	DB             *gorm.DB
	SchoolYearRepo repositories.SchoolYearRepositoryInterface
}

func NewSchoolYearHandler(db *gorm.DB) *SchoolYearHandler {
	return &SchoolYearHandler{
		DB:             db,
		SchoolYearRepo: repositories.NewSchoolYearRepository(db),
	}
}
func (h *SchoolYearHandler) GetAllSchoolYearsDataTable(c *gin.Context) {
	var req requests.DatatableRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var schoolYears []models.SchoolYear
	var totalRecords int64
	var filteredRecords int64

	query := h.DB.Debug().Model(&models.SchoolYear{})

	// Get total records count
	query.Count(&totalRecords)

	// Search filter
	if req.Search.Value != "" {
		searchQuery := "%" + req.Search.Value + "%"
		query = query.Where(
			"tahun_ajaran ILIKE ?",
			searchQuery,
		)
	}

	filteredRecords = int64(len(schoolYears))

	// Sorting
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

	if err := query.Offset(offset).Limit(limit).Find(&schoolYears).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve school years"})
		return
	}

	response := response.SchoolYearResponse{
		Draw:            req.Draw,
		RecordsTotal:    totalRecords,
		RecordsFiltered: filteredRecords,
		Data:            schoolYears,
	}

	c.JSON(http.StatusOK, response)
}

func (h *SchoolYearHandler) GetSchoolYearByID(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid school year ID"})
		return
	}

	schoolYear, err := h.SchoolYearRepo.GetSchoolYearByID(uint(id))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve school year"})
		return
	}

	c.JSON(http.StatusOK, schoolYear)
}

func (h *SchoolYearHandler) CreateSchoolYear(c *gin.Context) {
	var schoolYear models.SchoolYear
	if err := c.ShouldBindJSON(&schoolYear); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	createdSchoolYear, err := h.SchoolYearRepo.CreateSchoolYear(schoolYear)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create school year"})
		return
	}

	c.JSON(http.StatusOK, createdSchoolYear)
}

func (h *SchoolYearHandler) UpdateSchoolYear(c *gin.Context) {
	var schoolYear models.SchoolYear
	if err := c.ShouldBindJSON(&schoolYear); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid input"})
		return
	}

	updatedSchoolYear, err := h.SchoolYearRepo.UpdateSchoolYear(schoolYear)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update school year"})
		return
	}

	c.JSON(http.StatusOK, updatedSchoolYear)
}

func (h *SchoolYearHandler) DeleteSchoolYear(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid school year ID"})
		return
	}

	if err := h.SchoolYearRepo.DeleteSchoolYear(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete school year"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "School year deleted successfully"})
}
