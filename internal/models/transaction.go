package models

import (
	"time"

	"github.com/google/uuid"
)

type Transaction struct {
	ID              uuid.UUID  `gorm:"type:uuid;primaryKey;default:gen_random_uuid()" json:"id"`
	ProductID       uuid.UUID  `gorm:"type:uuid" json:"product_id"`
	ProductName     string     `gorm:"not null" json:"product_name"`
	ProductPrice    float64    `gorm:"type:decimal(10,2);not null" json:"product_price"`
	AmountPaid      float64    `gorm:"type:decimal(10,2);not null" json:"amount_paid"`
	ChangeReturned  float64    `gorm:"type:decimal(10,2);not null" json:"change_returned"`
	ChangeBreakdown string     `gorm:"type:jsonb" json:"change_breakdown"`
	Status          string     `gorm:"type:varchar(20);not null;check:status IN ('success', 'failed', 'cancelled')" json:"status"`
	ErrorMessage    string     `gorm:"type:text" json:"error_message"`
	CreatedAt       time.Time  `json:"created_at"`
	CompletedAt     *time.Time `json:"completed_at"`
}

func (Transaction) TableName() string {
	return "transactions"
}
