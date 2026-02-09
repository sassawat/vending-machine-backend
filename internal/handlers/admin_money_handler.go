package handlers

import (
	"net/http"
	"strconv"
	"vending-machine-backend/internal/dto"
	"vending-machine-backend/internal/repositories"
	"vending-machine-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AdminMoneyHandler struct {
	moneyRepo repositories.MoneyRepository
}

func NewAdminMoneyHandler(moneyRepo repositories.MoneyRepository) *AdminMoneyHandler {
	return &AdminMoneyHandler{moneyRepo: moneyRepo}
}

func (h *AdminMoneyHandler) GetMoneyStocks(c *gin.Context) {
	moneyStocks, err := h.moneyRepo.GetAllMoneyStocks()
	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	var response []dto.MoneyStockResponse
	for _, stock := range moneyStocks {
		response = append(response, dto.MoneyStockResponse{
			ID:           stock.ID.String(),
			Denomination: stock.Denomination,
			Type:         stock.Type,
			Quantity:     stock.Quantity,
		})
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *AdminMoneyHandler) UpdateMoneyStock(c *gin.Context) {
	denominationStr := c.Param("id")
	denomination, err := strconv.Atoi(denominationStr)
	if err != nil {
		utils.ValidationErrorResponse(c, "Invalid denomination")
		return
	}

	var req dto.UpdateMoneyStockRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	stock, err := h.moneyRepo.GetMoneyStockByDenomination(denomination)
	if err != nil {
		utils.NotFoundResponse(c, "Money stock not found")
		return
	}

	stock.Quantity = req.Quantity

	if err := h.moneyRepo.UpdateMoneyStock(stock); err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	response := dto.MoneyStockResponse{
		ID:           stock.ID.String(),
		Denomination: stock.Denomination,
		Type:         stock.Type,
		Quantity:     stock.Quantity,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *AdminMoneyHandler) RefillMoneyStocks(c *gin.Context) {
	var req dto.RefillMoneyStocksRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	moneyStocks, err := h.moneyRepo.GetAllMoneyStocks()
	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	for _, stock := range moneyStocks {
		if additionalQty, exists := req.Denominations[stock.Denomination]; exists {
			stock.Quantity += additionalQty
		}
	}

	if err := h.moneyRepo.BulkUpdateMoneyStocks(moneyStocks); err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	utils.SuccessMessageResponse(c, http.StatusOK, "Money stocks refilled successfully")
}
