package handlers

import (
	"encoding/json"
	"net/http"
	"vending-machine-backend/internal/dto"
	"vending-machine-backend/internal/services"
	"vending-machine-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService services.TransactionService
}

func NewTransactionHandler(transactionService services.TransactionService) *TransactionHandler {
	return &TransactionHandler{transactionService: transactionService}
}

func (h *TransactionHandler) GetMoneyStatus(c *gin.Context) {
	moneyStocks, err := h.transactionService.GetMoneyStatus()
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

func (h *TransactionHandler) ValidatePurchase(c *gin.Context) {
	var req dto.ValidateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.transactionService.ValidatePurchase(services.ValidateRequest{
		ProductID:    req.ProductID,
		MoneyInserted: req.MoneyInserted,
	})

	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	if !response.Success {
		utils.ErrorResponse(c, http.StatusBadRequest, response.Message)
		return
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}

func (h *TransactionHandler) Purchase(c *gin.Context) {
	var req dto.PurchaseRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		utils.ValidationErrorResponse(c, err.Error())
		return
	}

	response, err := h.transactionService.Purchase(services.PurchaseRequest{
		ProductID:    req.ProductID,
		MoneyInserted: req.MoneyInserted,
	})

	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	if !response.Success {
		utils.ErrorResponse(c, http.StatusBadRequest, response.Message)
		return
	}

	// Convert change breakdown to JSON string for response
	changeBreakdownJSON, _ := json.Marshal(response.ChangeBreakdown)
	
	if response.Transaction != nil {
		response.Transaction.ChangeBreakdown = string(changeBreakdownJSON)
	}

	utils.SuccessResponse(c, http.StatusCreated, response)
}
