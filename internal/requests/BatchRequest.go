package requests

type BatchRequest struct {
	Name             string `json:"name" binding:"required"`
	DateFrom         string `json:"date_from" binding:"required"`
	DateTo           string `json:"date_to" binding:"required"`
	AnnouncementDate string `json:"announcement_date" binding:"required"`
	TestDate         string `json:"test_date" binding:"required"`
	SchoolYearID     uint   `json:"school_year_id" binding:"required"`
}
