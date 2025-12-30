package requests

type SchoolYear struct {
	SchoolYearID uint   `json:"school_year_id"`
	SchoolYear   string `json:"school_year"`
	Status       string `json:"status"`
}
