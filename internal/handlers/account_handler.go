package handlers

import (
	"errors"
	"log/slog"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/ports"
	httpPkg "github.com/constantine.kotov/pismo-service/pkg/http"
)

type AccountHandler struct {
	accountService ports.AccountService
}

func NewAccountHandler(accountService ports.AccountService) *AccountHandler {
	return &AccountHandler{
		accountService: accountService,
	}
}

type CreateAccountRequest struct {
	DocumentNumber int64 `json:"document_number" binding:"required,min=1" example:"12345678900"`
}

// CreateAccount godoc
// @Summary Create a new account
// @Description Create a new account with a document number
// @Tags accounts
// @Accept json
// @Produce json
// @Param account body CreateAccountRequest true "Account details"
// @Success 201 {object} domain.Account
// @Failure 400 {object} map[string]interface{}
// @Failure 409 {object} map[string]interface{}
// @Router /accounts [post]
func (h *AccountHandler) CreateAccount(c *gin.Context) {
	resp := httpPkg.NewResponseBuilder(c)

	var req CreateAccountRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		resp.BadRequest(httpPkg.ErrCodeInvalidRequest, httpPkg.MsgInvalidRequestBody)
		return
	}

	account, err := h.accountService.CreateAccount(c.Request.Context(), req.DocumentNumber)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "Failed to create account",
			"document_number", req.DocumentNumber,
			"error", err)

		switch {
		case errors.Is(err, domain.ErrInvalidDocument):
			resp.BadRequest(httpPkg.ErrCodeInvalidDocumentNumber, err.Error())
		case errors.Is(err, domain.ErrAccountAlreadyExists):
			resp.Conflict(httpPkg.ErrCodeAccountAlreadyExists, err.Error())
		default:
			resp.InternalServerError(httpPkg.ErrCodeInternalError, httpPkg.MsgInternalServerError)
		}
		return
	}

	slog.InfoContext(c.Request.Context(), "Account created successfully",
		"account_id", account.ID,
		"document_number", account.DocumentNumber)

	resp.Created(account)
}

// GetAccount godoc
// @Summary Get an account by ID
// @Description Get account details by account ID
// @Tags accounts
// @Accept json
// @Produce json
// @Param accountId path int true "Account ID"
// @Success 200 {object} domain.Account
// @Failure 400 {object} map[string]interface{}
// @Failure 404 {object} map[string]interface{}
// @Router /accounts/{accountId} [get]
func (h *AccountHandler) GetAccount(c *gin.Context) {
	resp := httpPkg.NewResponseBuilder(c)

	accountIDStr := c.Param("accountId")
	accountID, err := strconv.ParseInt(accountIDStr, 10, 64)
	if err != nil {
		resp.BadRequest(httpPkg.ErrCodeInvalidAccountID, httpPkg.MsgInvalidAccountID)
		return
	}

	account, err := h.accountService.GetAccount(c.Request.Context(), accountID)
	if err != nil {
		slog.ErrorContext(c.Request.Context(), "Failed to get account",
			"account_id", accountID,
			"error", err)

		switch {
		case errors.Is(err, domain.ErrAccountNotFound):
			resp.NotFound(httpPkg.ErrCodeAccountNotFound, err.Error())
		default:
			resp.InternalServerError(httpPkg.ErrCodeInternalError, httpPkg.MsgInternalServerError)
		}
		return
	}

	resp.Success(account)
}
