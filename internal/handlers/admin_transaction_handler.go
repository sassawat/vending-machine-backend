package handlers

import (
	"net/http"
	"strconv"
	"time"
	"vending-machine-backend/internal/dto"
	"vending-machine-backend/internal/repositories"
	"vending-machine-backend/pkg/utils"

	"github.com/gin-gonic/gin"
)

type AdminTransactionHandler struct {
	transactionRepo repositories.TransactionRepository
}

func NewAdminTransactionHandler(transactionRepo repositories.TransactionRepository) *AdminTransactionHandler {
	return &AdminTransactionHandler{transactionRepo: transactionRepo}
}

func (h *AdminTransactionHandler) GetTransactions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	perPage, _ := strconv.Atoi(c.DefaultQuery("per_page", "10"))

	if page < 1 {
		page = 1
	}
	if perPage < 1 || perPage > 100 {
		perPage = 10
	}

	offset := (page - 1) * perPage

	transactions, err := h.transactionRepo.GetTransactions(offset, perPage)
	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	total, err := h.transactionRepo.CountTransactions()
	if err != nil {
		utils.InternalServerErrorResponse(c)
		return
	}

	var response []dto.TransactionResponse
	for _, transaction := range transactions {
		completedAt := ""
		if transaction.CompletedAt != nil {
			completedAt = transaction.CompletedAt.Format(time.RFC3339)
		}

		response = append(response, dto.TransactionResponse{
			ID:             transaction.ID.String(),
			ProductID:      transaction.ProductID.String(),
			ProductName:    transaction.ProductName,
			ProductPrice:   transaction.ProductPrice,
			AmountPaid:     transaction.AmountPaid,
			ChangeReturned: transaction.ChangeReturned,
			ChangeBreakdown: transaction.ChangeBreakdown,
			Status:         transaction.Status,
			ErrorMessage:   transaction.ErrorMessage,
			CreatedAt:      transaction.CreatedAt.Format(time.RFC3339),
			CompletedAt:    completedAt,
		})
	}

	totalPages := int((total + int64(perPage) - 1) / int64(perPage))

	paginatedResponse := dto.PaginatedResponse{
		Data:       response,
		Page:       page,
		PerPage:    perPage,
		Total:      total,
		TotalPages: totalPages,
	}

	utils.SuccessResponse(c, http.StatusOK, paginatedResponse)
}

func (h *AdminTransactionHandler) GetTransaction(c *gin.Context) {
	id := c.Param("id")
	
	transaction, err := h.transactionRepo.GetTransactionByID(id)
	if err != nil {
		utils.NotFoundResponse(c, "Transaction not found")
		return
	}

	completedAt := ""
	if transaction.CompletedAt != nil {
		completedAt = transaction.CompletedAt.Format(time.RFC3339)
	}

	response := dto.TransactionResponse{
		ID:             transaction.ID.String(),
		ProductID:      transaction.ProductID.String(),
		ProductName:    transaction.ProductName,
		ProductPrice:   transaction.ProductPrice,
		AmountPaid:     transaction.AmountPaid,
		ChangeReturned: transaction.ChangeReturned,
		ChangeBreakdown: transaction.ChangeBreakdown,
		Status:         transaction.Status,
		ErrorMessage:   transaction.ErrorMessage,
		CreatedAt:      transaction.CreatedAt.Format(time.RFC3339),
		CompletedAt:    completedAt,
	}

	utils.SuccessResponse(c, http.StatusOK, response)
}
