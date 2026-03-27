package ports

import (
	"context"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
)

type AccountService interface {
	CreateAccount(ctx context.Context, documentNumber string) (*domain.Account, error)
	GetAccount(ctx context.Context, accountID int64) (*domain.Account, error)
}

type TransactionService interface {
	CreateTransaction(ctx context.Context, accountID int64, operationType domain.OperationType, amount float64) (*domain.Transaction, error)
	GetTransactionsByAccount(ctx context.Context, accountID int64, limit, offset int) ([]*domain.Transaction, error)
}