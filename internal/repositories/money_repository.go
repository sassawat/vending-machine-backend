package repositories

import (
	"vending-machine-backend/internal/models"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type MoneyRepository interface {
	GetAllMoneyStocks() ([]models.MoneyStock, error)
	GetMoneyStockByDenomination(denomination int) (*models.MoneyStock, error)
	UpdateMoneyStock(stock *models.MoneyStock) error
	LockMoneyStocksForUpdate() ([]models.MoneyStock, error)
	BulkUpdateMoneyStocks(stocks []models.MoneyStock) error
}

type moneyRepository struct {
	db *gorm.DB
}

func NewMoneyRepository(db *gorm.DB) MoneyRepository {
	return &moneyRepository{db: db}
}

func (r *moneyRepository) GetAllMoneyStocks() ([]models.MoneyStock, error) {
	var stocks []models.MoneyStock
	err := r.db.Find(&stocks).Error
	return stocks, err
}

func (r *moneyRepository) GetMoneyStockByDenomination(denomination int) (*models.MoneyStock, error) {
	var stock models.MoneyStock
	err := r.db.Where("denomination = ?", denomination).First(&stock).Error
	if err != nil {
		return nil, err
	}
	return &stock, nil
}

func (r *moneyRepository) UpdateMoneyStock(stock *models.MoneyStock) error {
	return r.db.Save(stock).Error
}

func (r *moneyRepository) LockMoneyStocksForUpdate() ([]models.MoneyStock, error) {
	var stocks []models.MoneyStock
	err := r.db.Clauses(clause.Locking{Strength: "UPDATE"}).Find(&stocks).Error
	return stocks, err
}

func (r *moneyRepository) BulkUpdateMoneyStocks(stocks []models.MoneyStock) error {
	return r.db.Transaction(func(tx *gorm.DB) error {
		for _, stock := range stocks {
			if err := tx.Save(&stock).Error; err != nil {
				return err
			}
		}
		return nil
	})
}
