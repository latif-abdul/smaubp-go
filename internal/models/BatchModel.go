package models

type Batch struct {
	BatchID          uint   `gorm:"primaryKey;column:id" json:"batch_id"`
	Name             string `gorm:"type:varchar(255);column:name" json:"name"`
	DateFrom         string `gorm:"type:varchar(100);column:date_from" json:"date_from"`
	DateTo           string `gorm:"type:varchar(100);column:date_to" json:"date_to"`
	AnnouncementDate string `gorm:"type:varchar(100);column:tanggal_pengumuman" json:"announcement_date"`
	TestDate         string `gorm:"type:varchar(100);column:tanggal_tes" json:"test_date"`
	SchoolYearID     uint   `gorm:"column:tahun_ajaran_id" json:"school_year_id"`
}

// TableName ...
func (Batch) TableName() string {
	return "batch"
}
