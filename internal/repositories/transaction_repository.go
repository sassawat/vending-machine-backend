package repositories

import (
	"vending-machine-backend/internal/models"

	"gorm.io/gorm"
)

type TransactionRepository interface {
	BeginTransaction() *gorm.DB
	CreateTransaction(transaction *models.Transaction) error
	GetTransactionByID(id string) (*models.Transaction, error)
	GetTransactions(offset, limit int) ([]models.Transaction, error)
	CountTransactions() (int64, error)
}

type transactionRepository struct {
	db *gorm.DB
}

func NewTransactionRepository(db *gorm.DB) TransactionRepository {
	return &transactionRepository{db: db}
}

func (r *transactionRepository) BeginTransaction() *gorm.DB {
	return r.db.Begin()
}

func (r *transactionRepository) CreateTransaction(transaction *models.Transaction) error {
	return r.db.Create(transaction).Error
}

func (r *transactionRepository) GetTransactionByID(id string) (*models.Transaction, error) {
	var transaction models.Transaction
	err := r.db.Where("id = ?", id).First(&transaction).Error
	if err != nil {
		return nil, err
	}
	return &transaction, nil
}

func (r *transactionRepository) GetTransactions(offset, limit int) ([]models.Transaction, error) {
	var transactions []models.Transaction
	err := r.db.Order("created_at DESC").Offset(offset).Limit(limit).Find(&transactions).Error
	return transactions, err
}

func (r *transactionRepository) CountTransactions() (int64, error) {
	var count int64
	err := r.db.Model(&models.Transaction{}).Count(&count).Error
	return count, err
}
