package models

import (
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Product struct {
	ID        uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Name      string     `gorm:"not null" json:"name"`
	Price     float64    `gorm:"type:decimal(10,2);not null;check:price > 0" json:"price"`
	Stock     int        `gorm:"not null;default:0;check:stock >= 0" json:"stock"`
	ImageURL  string     `gorm:"type:varchar(500)" json:"image_url"`
	CreatedAt time.Time  `json:"created_at"`
	UpdatedAt time.Time  `json:"updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"index" json:"-"`
}

func (Product) TableName() string {
	return "products"
}
