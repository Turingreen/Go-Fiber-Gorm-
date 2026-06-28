package database

import (
	"bookie/models"
	"log"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

var DB *gorm.DB

func InitDB() {
	var err error
	dsn := "root:000@(127.0.0.1:3306)/bookie_go?charset=utf8mb4&parseTime=True&loc=Local"
	db, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal(err)
	}
	log.Println("Database connection successful.")
	db.Logger = logger.Default.LogMode(logger.Info)
	db.AutoMigrate(&models.Book{})
	DB = db
}
