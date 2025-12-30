package models

type User struct {
	// UserID   uint
	Name     string `gorm:"type:varchar(255)"`
	Email    string `gorm:"type:varchar(255)"`
	Password string `gorm:"type:varchar(255)"`
}

// TableName ...
func (User) TableName() string {
	return "users"
}
