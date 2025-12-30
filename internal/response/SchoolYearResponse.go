package response

import "smaubp-go/internal/models"

type SchoolYearResponse struct {
	Draw            int                 `json:"draw"`
	RecordsTotal    int64               `json:"recordsTotal"`
	RecordsFiltered int64               `json:"recordsFiltered"`
	Data            []models.SchoolYear `json:"data"`
}
