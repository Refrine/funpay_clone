package db

import (
	"log"

	"funpay_clone/internal/models"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func New(dsn string) *gorm.DB {
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("failed connect db: %v", err)
	}
	if err := db.AutoMigrate(&models.User{}, &models.Product{}); err != nil {
		log.Fatalf("migrate: %v", err)
	}
	return db
}