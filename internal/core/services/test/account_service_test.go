package test

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/DATA-DOG/go-sqlmock"
	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/core/services"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func setupTestDB(t *testing.T) (*sql.DB, sqlmock.Sqlmock) {
	db, mock, err := sqlmock.New()
	require.NoError(t, err)
	return db, mock
}

func TestAccountService_CreateAccount(t *testing.T) {
	tests := []struct {
		name           string
		documentNumber int64
		setupMock      func(sqlmock.Sqlmock)
		wantErr        bool
		expectedErr    error
	}{
		{
			name:           "Successfully create account",
			documentNumber: 12345678900,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT EXISTS`).
					WithArgs(int64(12345678900)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
				mock.ExpectQuery(`INSERT INTO accounts`).
					WithArgs(int64(12345678900)).
					WillReturnRows(sqlmock.NewRows([]string{"id", "document_number", "created_at", "updated_at"}).
						AddRow(1, int64(12345678900), time.Now(), time.Now()))
			},
			wantErr: false,
		},
		{
			name:           "Account already exists",
			documentNumber: 12345678900,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT EXISTS`).
					WithArgs(int64(12345678900)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(true))
			},
			wantErr:     true,
			expectedErr: domain.ErrAccountAlreadyExists,
		},
		{
			name:           "Invalid document number",
			documentNumber: 0,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT EXISTS`).
					WithArgs(int64(0)).
					WillReturnRows(sqlmock.NewRows([]string{"exists"}).AddRow(false))
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidDocument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			defer db.Close()

			tt.setupMock(mock)

			service := services.NewAccountService(db)
			account, err := service.CreateAccount(context.Background(), tt.documentNumber)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != nil {
					assert.ErrorIs(t, err, tt.expectedErr)
				}
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.documentNumber, account.DocumentNumber)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}

func TestAccountService_GetAccount(t *testing.T) {
	tests := []struct {
		name        string
		accountID   int64
		setupMock   func(sqlmock.Sqlmock)
		wantErr     bool
		expectedErr error
	}{
		{
			name:      "Successfully get account",
			accountID: 1,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT (.+) FROM accounts WHERE account_id`).
					WithArgs(int64(1)).
					WillReturnRows(sqlmock.NewRows([]string{"id", "document_number", "created_at", "updated_at"}).
						AddRow(1, int64(12345678900), time.Now(), time.Now()))
			},
			wantErr: false,
		},
		{
			name:      "Account not found",
			accountID: 999,
			setupMock: func(mock sqlmock.Sqlmock) {
				mock.ExpectQuery(`SELECT (.+) FROM accounts WHERE account_id`).
					WithArgs(int64(999)).
					WillReturnError(sql.ErrNoRows)
			},
			wantErr:     true,
			expectedErr: domain.ErrAccountNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			db, mock := setupTestDB(t)
			defer db.Close()

			tt.setupMock(mock)

			service := services.NewAccountService(db)
			account, err := service.GetAccount(context.Background(), tt.accountID)

			if tt.wantErr {
				assert.Error(t, err)
				if tt.expectedErr != nil {
					assert.ErrorIs(t, err, tt.expectedErr)
				}
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.accountID, account.ID)
			}

			assert.NoError(t, mock.ExpectationsWereMet())
		})
	}
}
