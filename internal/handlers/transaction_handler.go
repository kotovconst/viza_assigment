package handlers

import (
	"errors"
	"log/slog"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/ports"
	httpPkg "github.com/constantine.kotov/pismo-service/pkg/http"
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

// CreateTransaction godoc
// @Summary Create a new transaction
// @Description Create a new transaction for an account
// @Tags transactions
// @Accept json
// @Produce json
// @Param transaction body CreateTransactionRequest true "Transaction details"
// @Success 201 {object} domain.Transaction
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /transactions [post]
func (h *TransactionHandler) CreateTransaction(c *gin.Context) {
	resp := httpPkg.NewResponseBuilder(c)

	var req CreateTransactionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(httpPkg.ErrCodeInvalidRequest, httpPkg.MsgInvalidRequestBody)
		return
	}

	transaction, err := h.transactionService.CreateTransaction(
		c.Request.Context(),
		req.AccountID,
		req.OperationTypeID,
		req.Amount,
	)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "Failed to create transaction",
			"account_id", req.AccountID,
			"operation_type", req.OperationTypeID,
			"amount", req.Amount,
			"error", err)

		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			resp.NotFound(httpPkg.ErrCodeAccountNotFound, httpPkg.MsgAccountNotFound)
		case errors.Is(err, domain.ErrInvalidOperationType):
			resp.BadRequest(httpPkg.ErrCodeInvalidOperationType, err.Error())
		case errors.Is(err, domain.ErrInvalidAmount):
			resp.BadRequest(httpPkg.ErrCodeInvalidAmount, err.Error())
		case errors.Is(err, domain.ErrNegativeAmountRequired):
			resp.BadRequest(httpPkg.ErrCodeInvalidAmount, err.Error())
		case errors.Is(err, domain.ErrPositiveAmountRequired):
			resp.BadRequest(httpPkg.ErrCodeInvalidAmount, err.Error())
		default:
			resp.InternalServerError(httpPkg.ErrCodeTransactionFailed, httpPkg.MsgTransactionFailed)
		}
		return
	}

	slog.InfoContext(c.Request.Context(), "Transaction created successfully",
		"transaction_id", transaction.ID,
		"account_id", transaction.AccountID,
		"operation_type", transaction.OperationTypeID,
		"amount", transaction.Amount)

	resp.Created(transaction)
}
