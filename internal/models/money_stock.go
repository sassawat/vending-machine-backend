package models

import (
	"time"

	"github.com/google/uuid"
)

type MoneyStock struct {
	ID           uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	Denomination int       `gorm:"not null;uniqueIndex" json:"denomination"`
	Type         string    `gorm:"type:varchar(20);not null;check:type IN ('coin', 'banknote')" json:"type"`
	Quantity     int       `gorm:"not null;default:0;check:quantity >= 0" json:"quantity"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (MoneyStock) TableName() string {
	return "money_stocks"
}
