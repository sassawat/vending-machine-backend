package handlers

import (
	"net/http"
	"vending-machine-backend/internal/dto"
	"vending-machine-backend/internal/models"
	"vending-machine-backend/internal/services"
	"vending-machine-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AdminProductHandler struct {
	productService services.ProductService
}

func NewAdminProductHandler(productService services.ProductService) *AdminProductHandler {
	return &AdminProductHandler{productService: productService}
}

func (h *AdminProductHandler) GetProducts(c *gin.Context) {
	products, err := h.productService.GetAllProducts()
	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	var response []dto.ProductResponse
	for _, product := range products {
		response = append(response, dto.ProductResponse{
			ID:       product.ID.String(),
			Name:     product.Name,
			Price:    product.Price,
			Stock:    product.Stock,
			ImageURL: product.ImageURL,
		})
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *AdminProductHandler) GetProduct(c *gin.Context) {
	id := c.Param("id")

	product, err := h.productService.GetProductByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Product not found")
		return
	}

	response := dto.ProductResponse{
		ID:       product.ID.String(),
		Name:     product.Name,
		Price:    product.Price,
		Stock:    product.Stock,
		ImageURL: product.ImageURL,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *AdminProductHandler) CreateProduct(c *gin.Context) {
	var req dto.CreateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	product := &models.Product{
		Name:     req.Name,
		Price:    req.Price,
		Stock:    req.Stock,
		ImageURL: req.ImageURL,
	}

	if err := h.productService.CreateProduct(product); err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	response := dto.ProductResponse{
		ID:       product.ID.String(),
		Name:     product.Name,
		Price:    product.Price,
		Stock:    product.Stock,
		ImageURL: product.ImageURL,
	}

	utils.SuccessResponse(c, http.StatusCreated, response)
}

func (h *AdminProductHandler) UpdateProduct(c *gin.Context) {
	id := c.Param("id")

	product, err := h.productService.GetProductByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Product not found")
		return
	}

	var req dto.UpdateProductRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.ImageURL != "" {
		product.ImageURL = req.ImageURL
	}

	if err := h.productService.UpdateProduct(product); err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	response := dto.ProductResponse{
		ID:       product.ID.String(),
		Name:     product.Name,
		Price:    product.Price,
		Stock:    product.Stock,
		ImageURL: product.ImageURL,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *AdminProductHandler) DeleteProduct(c *gin.Context) {
	id := c.Param("id")

	if _, err := h.productService.GetProductByID(id); err != nil {
		utils.NotFoundResponse(c, "Product not found")
		return
	}

	if err := h.productService.DeleteProduct(id); err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	utils.SuccessMessageResponse(c, http.StatusOK, "Product deleted successfully")
}
