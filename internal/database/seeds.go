package database

import (
	"fmt"
	"log"
	"vending-machine-backend/internal/models"

	"gorm.io/gorm"
)

func SeedData(db *gorm.DB) error {
	// Check if data already exists
	var count int64
	if err := db.Model(&models.Product{}).Count(&count).Error; err == nil && count > 0 {
		log.Println("Data already seeded")
		return nil
	}

	// Seed products
	products := []models.Product{
		{
			Name:     "Coca Cola",
			Price:    20.00,
			Stock:    10,
			ImageURL: "https://example.com/coca-cola.jpg",
		},
		{
			Name:     "Pepsi",
			Price:    20.00,
			Stock:    8,
			ImageURL: "https://example.com/pepsi.jpg",
		},
		{
			Name:     "Sprite",
			Price:    20.00,
			Stock:    5,
			ImageURL: "https://example.com/sprite.jpg",
		},
		{
			Name:     "Lays Chips",
			Price:    25.00,
			Stock:    15,
			ImageURL: "https://example.com/lays.jpg",
		},
		{
			Name:     "Bottled Water",
			Price:    15.00,
			Stock:    20,
			ImageURL: "https://example.com/water.jpg",
		},
	}

	for _, product := range products {
		if err := db.Create(&product).Error; err != nil {
			return fmt.Errorf("failed to seed product %s: %w", product.Name, err)
		}
	}

	// Seed money stocks
	moneyStocks := []models.MoneyStock{
		{Denomination: 1, Type: "coin", Quantity: 100},
		{Denomination: 5, Type: "coin", Quantity: 50},
		{Denomination: 10, Type: "coin", Quantity: 30},
		{Denomination: 20, Type: "banknote", Quantity: 20},
		{Denomination: 50, Type: "banknote", Quantity: 15},
		{Denomination: 100, Type: "banknote", Quantity: 10},
		{Denomination: 500, Type: "banknote", Quantity: 5},
		{Denomination: 1000, Type: "banknote", Quantity: 2},
	}

	for _, stock := range moneyStocks {
		if err := db.Create(&stock).Error; err != nil {
			return fmt.Errorf("failed to seed money stock %d: %w", stock.Denomination, err)
		}
	}

	log.Println("Database seeded successfully!")
	return nil
}
