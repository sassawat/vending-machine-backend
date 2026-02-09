package database

import (
	"vending-machine-backend/internal/models"

	"gorm.io/gorm"
)

func RunMigrations(db *gorm.DB) error {
	// Enable pgcrypto extension for UUID generation
	if err := db.Exec("CREATE EXTENSION IF NOT EXISTS pgcrypto").Error; err != nil {
		return err
	}

	return db.AutoMigrate(
		&models.Product{},
		&models.MoneyStock{},
		&models.Transaction{},
	)
}
