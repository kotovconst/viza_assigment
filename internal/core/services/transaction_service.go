package services

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/ports"
	"github.com/constantine.kotov/pismo-service/pkg/sqlc/postgres"
)

type transactionService struct {
	queries *postgres.Queries
}

func NewTransactionService(db *sql.DB) ports.TransactionService {
	return &transactionService{
		queries: postgres.New(db),
	}
}

func (s *transactionService) CreateTransaction(ctx context.Context, accountID int64, operationType domain.OperationType, amount float64) (*domain.Transaction, error) {
	_, err := s.queries.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, errors.Join(errors.New("account validation"), err)
	}

	transaction, err := domain.NewTransaction(accountID, operationType, amount)
	if err != nil {
		return nil, err
	}

	result, err := s.queries.CreateTransaction(ctx, postgres.CreateTransactionParams{
		AccountID:       transaction.AccountID,
		OperationTypeID: int32(transaction.OperationTypeID),
		Amount:          fmt.Sprintf("%f", transaction.Amount),
	})
	if err != nil {
		return nil, errors.Join(errors.New("creating transaction"), err)
	}

	transaction.ID = result.ID
	transaction.AccountID = result.AccountID
	transaction.OperationTypeID = domain.OperationType(result.OperationTypeID)
	transaction.Amount = result.Amount
	transaction.EventDate = result.EventDate
	transaction.CreatedAt = result.CreatedAt

	return transaction, nil
}

func (s *transactionService) GetTransactionsByAccount(ctx context.Context, accountID int64, limit, offset int) ([]*domain.Transaction, error) {
	if limit <= 0 {
		limit = 50
	}
	if offset < 0 {
		offset = 0
	}

	results, err := s.queries.GetTransactionsByAccountID(ctx, postgres.GetTransactionsByAccountIDParams{
		AccountID: accountID,
		Limit:     int32(limit),
		Offset:    int32(offset),
	})
	if err != nil {
		return nil, errors.Join(errors.New("getting transactions"), err)
	}

	transactions := make([]*domain.Transaction, 0, len(results))
	for _, result := range results {
		transactions = append(transactions, &domain.Transaction{
			ID:              result.ID,
			AccountID:       result.AccountID,
			OperationTypeID: domain.OperationType(result.OperationTypeID),
			Amount:          result.Amount,
			EventDate:       result.EventDate,
			CreatedAt:       result.CreatedAt,
		})
	}

	return transactions, nil
}