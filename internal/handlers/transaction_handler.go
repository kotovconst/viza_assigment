package handlers

import (
	"errors"
	"net/http"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/ports"
	"github.com/gin-gonic/gin"
)

type TransactionHandler struct {
	transactionService ports.TransactionService
}

func NewTransactionHandler(transactionService ports.TransactionService) *TransactionHandler {
	return &TransactionHandler{
		transactionService: transactionService,
	}
}

type CreateTransactionRequest struct {
	AccountID       int64                `json:"account_id" binding:"required,min=1" example:"1"`
	OperationTypeID domain.OperationType `json:"operation_type_id" binding:"required,min=1,max=4" example:"1"`
	Amount          float64              `json:"amount" binding:"required" example:"100.50"`
}

func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid request body"})
		return
	}

	transaction, err := h.transactionService.CreateTransaction(
		c.Request.Context(),
		req.AccountID,
		req.OperationTypeID,
		req.Amount,
	)
	if err != nil {
		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			c.JSON(http.StatusNotFound, gin.H{"error": "account not found"})
		case errors.Is(err, domain.ErrInvalidOperationType):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		case errors.Is(err, domain.ErrInvalidAmount):
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
		}
		return
	}

	c.JSON(http.StatusCreated, transaction)
}
