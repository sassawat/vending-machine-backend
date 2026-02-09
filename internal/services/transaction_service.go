package services

import (
	"encoding/json"
	"errors"
	"time"
	"vending-machine-backend/internal/models"
	"vending-machine-backend/internal/repositories"

	"github.com/google/uuid"
	"gorm.io/gorm"
)

var (
	ErrProductNotFound   = errors.New("product not found")
	ErrInsufficientStock = errors.New("product out of stock")
)

type TransactionService interface {
	ValidatePurchase(req ValidateRequest) (*ValidateResponse, error)
	Purchase(req PurchaseRequest) (*PurchaseResponse, error)
	GetMoneyStatus() ([]models.MoneyStock, error)
}

type ValidateRequest struct {
	ProductID     string      `json:"product_id" binding:"required,uuid"`
	MoneyInserted map[int]int `json:"money_inserted" binding:"required"`
}

type ValidateResponse struct {
	Success         bool        `json:"success"`
	ProductName     string      `json:"product_name"`
	ProductPrice    float64     `json:"product_price"`
	AmountPaid      float64     `json:"amount_paid"`
	ChangeReturned  float64     `json:"change_returned"`
	ChangeBreakdown map[int]int `json:"change_breakdown"`
	Message         string      `json:"message"`
}

type PurchaseRequest struct {
	ProductID     string      `json:"product_id" binding:"required,uuid"`
	MoneyInserted map[int]int `json:"money_inserted" binding:"required"`
}

type PurchaseResponse struct {
	Success         bool                `json:"success"`
	Transaction     *models.Transaction `json:"transaction,omitempty"`
	ProductName     string              `json:"product_name"`
	ProductPrice    float64             `json:"product_price"`
	AmountPaid      float64             `json:"amount_paid"`
	ChangeReturned  float64             `json:"change_returned"`
	ChangeBreakdown map[int]int         `json:"change_breakdown"`
	Message         string              `json:"message"`
}

type transactionService struct {
	transactionRepo  repositories.TransactionRepository
	productRepo      repositories.ProductRepository
	moneyRepo        repositories.MoneyRepository
	changeCalculator ChangeCalculator
}

func NewTransactionService(
	transactionRepo repositories.TransactionRepository,
	productRepo repositories.ProductRepository,
	moneyRepo repositories.MoneyRepository,
	changeCalculator ChangeCalculator,
) TransactionService {
	return &transactionService{
		transactionRepo:  transactionRepo,
		productRepo:      productRepo,
		moneyRepo:        moneyRepo,
		changeCalculator: changeCalculator,
	}
}

func (s *transactionService) ValidatePurchase(req ValidateRequest) (*ValidateResponse, error) {
	if err := s.changeCalculator.ValidateDenominations(req.MoneyInserted); err != nil {
		return &ValidateResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	product, err := s.productRepo.GetProductByID(req.ProductID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &ValidateResponse{
				Success: false,
				Message: ErrProductNotFound.Error(),
			}, nil
		}
		return nil, err
	}

	if product.Stock <= 0 {
		return &ValidateResponse{
			Success: false,
			Message: ErrInsufficientStock.Error(),
		}, nil
	}

	amountPaid := s.changeCalculator.CalculateTotalAmount(req.MoneyInserted)

	moneyStocks, err := s.moneyRepo.GetAllMoneyStocks()
	if err != nil {
		return nil, err
	}

	moneyStockMap := make(map[int]int)
	for _, stock := range moneyStocks {
		moneyStockMap[stock.Denomination] = stock.Quantity
	}

	changeResult, err := s.changeCalculator.Calculate(amountPaid, product.Price, moneyStockMap)
	if err != nil {
		return &ValidateResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	return &ValidateResponse{
		Success:         true,
		ProductName:     product.Name,
		ProductPrice:    product.Price,
		AmountPaid:      amountPaid,
		ChangeReturned:  changeResult.TotalChange,
		ChangeBreakdown: changeResult.Breakdown,
		Message:         "Purchase can be completed",
	}, nil
}

func (s *transactionService) Purchase(req PurchaseRequest) (*PurchaseResponse, error) {
	if err := s.changeCalculator.ValidateDenominations(req.MoneyInserted); err != nil {
		return &PurchaseResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	amountPaid := s.changeCalculator.CalculateTotalAmount(req.MoneyInserted)

	tx := s.transactionRepo.BeginTransaction()
	defer func() {
		if r := recover(); r != nil {
			tx.Rollback()
		}
	}()

	product, err := s.productRepo.LockProductForUpdate(req.ProductID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return &PurchaseResponse{
				Success: false,
				Message: ErrProductNotFound.Error(),
			}, nil
		}
		return nil, err
	}

	if product.Stock <= 0 {
		tx.Rollback()
		return &PurchaseResponse{
			Success: false,
			Message: ErrInsufficientStock.Error(),
		}, nil
	}

	moneyStocks, err := s.moneyRepo.LockMoneyStocksForUpdate()
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	moneyStockMap := make(map[int]int)
	for _, stock := range moneyStocks {
		moneyStockMap[stock.Denomination] = stock.Quantity
	}

	changeResult, err := s.changeCalculator.Calculate(amountPaid, product.Price, moneyStockMap)
	if err != nil {
		tx.Rollback()
		return &PurchaseResponse{
			Success: false,
			Message: err.Error(),
		}, nil
	}

	product.Stock--
	if err := tx.Save(product).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	for denom, quantity := range req.MoneyInserted {
		for i := range moneyStocks {
			if moneyStocks[i].Denomination == denom {
				moneyStocks[i].Quantity += quantity
				break
			}
		}
	}

	for denom, quantity := range changeResult.Breakdown {
		for i := range moneyStocks {
			if moneyStocks[i].Denomination == denom {
				moneyStocks[i].Quantity -= quantity
				break
			}
		}
	}

	for _, stock := range moneyStocks {
		if err := tx.Save(&stock).Error; err != nil {
			tx.Rollback()
			return nil, err
		}
	}

	changeBreakdownJSON, _ := json.Marshal(changeResult.Breakdown)

	transaction := &models.Transaction{
		ID:              uuid.New(),
		ProductID:       product.ID,
		ProductName:     product.Name,
		ProductPrice:    product.Price,
		AmountPaid:      amountPaid,
		ChangeReturned:  changeResult.TotalChange,
		ChangeBreakdown: string(changeBreakdownJSON),
		Status:          "success",
	}

	if err := tx.Create(transaction).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit().Error; err != nil {
		return nil, err
	}

	completedAt := time.Now()
	transaction.CompletedAt = &completedAt

	return &PurchaseResponse{
		Success:         true,
		Transaction:     transaction,
		ProductName:     product.Name,
		ProductPrice:    product.Price,
		AmountPaid:      amountPaid,
		ChangeReturned:  changeResult.TotalChange,
		ChangeBreakdown: changeResult.Breakdown,
		Message:         "Purchase completed successfully",
	}, nil
}

func (s *transactionService) GetMoneyStatus() ([]models.MoneyStock, error) {
	return s.moneyRepo.GetAllMoneyStocks()
}
