package dto

import "vending-machine-backend/internal/models"

type ValidateResponse struct {
	Success         bool              `json:"success"`
	ProductName     string            `json:"product_name"`
	ProductPrice    float64           `json:"product_price"`
	AmountPaid      float64           `json:"amount_paid"`
	ChangeReturned  float64           `json:"change_returned"`
	ChangeBreakdown map[int]int       `json:"change_breakdown"`
	Message         string            `json:"message"`
}

type PurchaseResponse struct {
	Success         bool                    `json:"success"`
	Transaction     *models.Transaction     `json:"transaction,omitempty"`
	ProductName     string                  `json:"product_name"`
	ProductPrice    float64                 `json:"product_price"`
	AmountPaid      float64                 `json:"amount_paid"`
	ChangeReturned  float64                 `json:"change_returned"`
	ChangeBreakdown map[int]int             `json:"change_breakdown"`
	Message         string                  `json:"message"`
}

type ProductResponse struct {
	ID       string  `json:"id"`
	Name     string  `json:"name"`
	Price    float64 `json:"price"`
	Stock    int     `json:"stock"`
	ImageURL string  `json:"image_url"`
}

type MoneyStockResponse struct {
	ID           string `json:"id"`
	Denomination int    `json:"denomination"`
	Type         string `json:"type"`
	Quantity     int    `json:"quantity"`
}

type TransactionResponse struct {
	ID             string  `json:"id"`
	ProductID      string  `json:"product_id"`
	ProductName    string  `json:"product_name"`
	ProductPrice   float64 `json:"product_price"`
	AmountPaid     float64 `json:"amount_paid"`
	ChangeReturned float64 `json:"change_returned"`
	ChangeBreakdown string  `json:"change_breakdown"`
	Status         string  `json:"status"`
	ErrorMessage   string  `json:"error_message"`
	CreatedAt      string  `json:"created_at"`
	CompletedAt    string  `json:"completed_at"`
}

type PaginatedResponse struct {
	Data       interface{} `json:"data"`
	Page       int         `json:"page"`
	PerPage    int         `json:"per_page"`
	Total      int64       `json:"total"`
	TotalPages int         `json:"total_pages"`
}
