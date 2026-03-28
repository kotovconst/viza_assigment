package services

import (
	"context"
	"database/sql"
	"errors"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/ports"
	"github.com/constantine.kotov/pismo-service/pkg/sqlc/postgres"
)

type accountService struct {
	queries *postgres.Queries
}

func NewAccountService(db *sql.DB) ports.AccountService {
	return &accountService{
		queries: postgres.New(db),
	}
}

func (s *accountService) CreateAccount(ctx context.Context, documentNumber int64) (*domain.Account, error) {
	exists, err := s.queries.ExistsByDocumentNumber(ctx, documentNumber)
	if err != nil {
		return nil, errors.Join(errors.New("checking account existence"), err)
	}

	if exists {
		return nil, domain.ErrAccountAlreadyExists
	}

	account, err := domain.NewAccount(documentNumber)
	if err != nil {
		return nil, err
	}

	result, err := s.queries.CreateAccount(ctx, account.DocumentNumber)
	if err != nil {
		return nil, errors.Join(errors.New("creating account"), err)
	}

	account.ID = result.ID
	account.DocumentNumber = result.DocumentNumber
	account.CreatedAt = result.CreatedAt
	account.UpdatedAt = result.UpdatedAt

	return account, nil
}

func (s *accountService) GetAccount(ctx context.Context, accountID int64) (*domain.Account, error) {
	result, err := s.queries.GetAccountByID(ctx, accountID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, domain.ErrAccountNotFound
		}
		return nil, errors.Join(errors.New("getting account"), err)
	}

	return &domain.Account{
		ID:             result.ID,
		DocumentNumber: result.DocumentNumber,
		CreatedAt:      result.CreatedAt,
		UpdatedAt:      result.UpdatedAt,
	}, nil
}