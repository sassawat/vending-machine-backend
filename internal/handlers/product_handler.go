package handlers

import (
	"net/http"
	"vending-machine-backend/internal/dto"
	"vending-machine-backend/internal/services"
	"vending-machine-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService services.ProductService
}

func NewProductHandler(productService services.ProductService) *ProductHandler {
	return &ProductHandler{productService: productService}
}

func (h *ProductHandler) GetProducts(c *gin.Context) {
	products, err := h.productService.GetAvailableProducts()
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
