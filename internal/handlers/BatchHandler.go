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

type BatchHandler struct {
	DB        *gorm.DB
	BatchRepo repositories.BatchRepositoryInterface
}

func NewBatchHandler(db *gorm.DB) *BatchHandler {
	return &BatchHandler{
		DB:        db,
		BatchRepo: repositories.NewBatchRepository(db),
	}
}

func (h *BatchHandler) GetBatchDataTable(c *gin.Context) {
	var req requests.DatatableRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	var batches []models.Batch
	var totalRecords int64
	var filteredRecords int64

	query := h.DB.Debug().Model(&models.Batch{})

	// query := h.DB

	// Get total records countquery
	query.Count(&totalRecords)

	// Search filter
	if req.Search.Value != "" {
		searchQuery := "%" + req.Search.Value + "%"
		query = query.Where(
			"name ILIKE ?",
			searchQuery,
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

	if err := query.Preload("SchoolYear").Offset(offset).Limit(limit).Find(&batches).Error; err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to retrieve batches"})
		return
	}

	response := response.BatchDatatableResponse{
		Draw:            req.Draw,
		RecordsTotal:    totalRecords,
		RecordsFiltered: filteredRecords,
		Data:            batches,
	}

	c.JSON(http.StatusOK, response)
}

func (h *BatchHandler) GetBatchByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	batch, _, err := h.BatchRepo.GetBatchByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Batch not found"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"data": batch})
}

func (h *BatchHandler) CreateBatch(c *gin.Context) {
	var req requests.BatchRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	batch := models.Batch{
		Name:             req.Name,
		DateFrom:         req.DateFrom,
		DateTo:           req.DateTo,
		AnnouncementDate: req.AnnouncementDate,
		TestDate:         req.TestDate,
		SchoolYearID:     req.SchoolYearID,
	}

	if err := h.BatchRepo.CreateBatch(&batch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create batch"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Batch created successfully", "data": batch})
}

func (h *BatchHandler) UpdateBatch(c *gin.Context) {
	var req requests.BatchRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request"})
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	batch, _, err := h.BatchRepo.GetBatchByID(uint(id))
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Batch not found"})
		return
	}

	batch.Name = req.Name
	batch.DateFrom = req.DateFrom
	batch.DateTo = req.DateTo
	batch.AnnouncementDate = req.AnnouncementDate
	batch.TestDate = req.TestDate

	if err := h.BatchRepo.UpdateBatch(batch); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update batch"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Batch updated successfully", "data": batch})
}

func (h *BatchHandler) DeleteBatch(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 64)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid ID"})
		return
	}
	if err := h.BatchRepo.DeleteBatch(uint(id)); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete batch"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Batch deleted successfully"})
}
