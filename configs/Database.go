package configs

import (
	"fmt"
	"log"

	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB() {
	config, err := LoadConfig()
	if err != nil {
		log.Fatal("Could not load config:", err)
	}

	host := config.Database.Host
	user := config.Database.User
	password := config.Database.Password
	port := config.Database.Port
	dbname := config.Database.DBName

	var dsn string
	if password == "" {
		dsn = fmt.Sprintf("host=%s port=%d user=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai", host, port, user, dbname)
	} else {
		dsn = fmt.Sprintf("host=%s port=%d user=%s password=%s dbname=%s sslmode=disable TimeZone=Asia/Shanghai", host, port, user, password, dbname)
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	DB = db
	fmt.Println("Database connection established")
}

func GetDB() *gorm.DB {
	return DB
}

func DBMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Set("db", DB)
		c.Next()
	}
}
