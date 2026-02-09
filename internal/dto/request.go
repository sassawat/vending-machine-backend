package dto

type PurchaseRequest struct {
	ProductID    string            `json:"product_id" binding:"required,uuid"`
	MoneyInserted map[int]int      `json:"money_inserted" binding:"required"`
}

type ValidateRequest struct {
	ProductID    string            `json:"product_id" binding:"required,uuid"`
	MoneyInserted map[int]int      `json:"money_inserted" binding:"required"`
}

type CreateProductRequest struct {
	Name     string  `json:"name" binding:"required"`
	Price    float64 `json:"price" binding:"required,gt=0"`
	Stock    int     `json:"stock" binding:"required,gte=0"`
	ImageURL string  `json:"image_url"`
}

type UpdateProductRequest struct {
	Name     string  `json:"name" binding:"omitempty"`
	Price    float64 `json:"price" binding:"omitempty,gt=0"`
	Stock    int     `json:"stock" binding:"omitempty,gte=0"`
	ImageURL string  `json:"image_url"`
}

type UpdateMoneyStockRequest struct {
	Quantity int `json:"quantity" binding:"required,gte=0"`
}

type RefillMoneyStocksRequest struct {
	Denominations map[int]int `json:"denominations" binding:"required"`
}
