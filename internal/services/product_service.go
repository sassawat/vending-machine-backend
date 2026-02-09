package services

import (
	"vending-machine-backend/internal/models"
	"vending-machine-backend/internal/repositories"
)

type ProductService interface {
	GetAvailableProducts() ([]models.Product, error)
	GetProductByID(id string) (*models.Product, error)
	CreateProduct(product *models.Product) error
	UpdateProduct(product *models.Product) error
	DeleteProduct(id string) error
	GetAllProducts() ([]models.Product, error)
}

type productService struct {
	productRepo repositories.ProductRepository
}

func NewProductService(productRepo repositories.ProductRepository) ProductService {
	return &productService{productRepo: productRepo}
}

func (s *productService) GetAvailableProducts() ([]models.Product, error) {
	return s.productRepo.GetAvailableProducts()
}

func (s *productService) GetProductByID(id string) (*models.Product, error) {
	return s.productRepo.GetProductByID(id)
}

func (s *productService) CreateProduct(product *models.Product) error {
	return s.productRepo.CreateProduct(product)
}

func (s *productService) UpdateProduct(product *models.Product) error {
	return s.productRepo.UpdateProduct(product)
}

func (s *productService) DeleteProduct(id string) error {
	return s.productRepo.DeleteProduct(id)
}

func (s *productService) GetAllProducts() ([]models.Product, error) {
	return s.productRepo.GetAllProducts()
}
