package models

type SchoolYear struct {
	SchoolYearID uint   `gorm:"primaryKey;column:id" json:"school_year_id"`
	SchoolYear   string `gorm:"type:varchar(255);column:tahun_ajaran" json:"school_year"`
	Status       string `gorm:"type:varchar(255);column:status" json:"status"`
}

func (SchoolYear) TableName() string {
	return "tahun_ajaran"
}
