package tests

import (
	"testing"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewTransaction(t *testing.T) {
	tests := []struct {
		name          string
		accountID     int64
		operationType domain.OperationType
		amount        float64
		expectedSign  float64
		wantErr       bool
		expectedErr   error
	}{
		{
			name:          "Valid purchase - positive amount converted to negative",
			accountID:     1,
			operationType: 1, // Normal Purchase
			amount:        100.50,
			expectedSign:  -100.50,
			wantErr:       false,
		},
		{
			name:          "Valid purchase - negative amount stays negative",
			accountID:     1,
			operationType: 1, // Normal Purchase
			amount:        -100.50,
			expectedSign:  -100.50,
			wantErr:       false,
		},
		{
			name:          "Valid installment purchase - amount converted to negative",
			accountID:     1,
			operationType: 2, // Purchase with installments
			amount:        200.00,
			expectedSign:  -200.00,
			wantErr:       false,
		},
		{
			name:          "Valid withdrawal - amount converted to negative",
			accountID:     1,
			operationType: 3, // Withdrawal
			amount:        50.00,
			expectedSign:  -50.00,
			wantErr:       false,
		},
		{
			name:          "Valid credit voucher - positive amount stays positive",
			accountID:     1,
			operationType: 4, // Credit Voucher
			amount:        300.00,
			expectedSign:  300.00,
			wantErr:       false,
		},
		{
			name:          "Valid credit voucher - negative amount converted to positive",
			accountID:     1,
			operationType: 4, // Credit Voucher
			amount:        -300.00,
			expectedSign:  300.00,
			wantErr:       false,
		},
		{
			name:          "Invalid operation type",
			accountID:     1,
			operationType: 5,
			amount:        100.00,
			wantErr:       true,
			expectedErr:   domain.ErrInvalidOperationType,
		},
		{
			name:          "Invalid amount - zero",
			accountID:     1,
			operationType: 1, // Normal Purchase
			amount:        0,
			wantErr:       true,
			expectedErr:   domain.ErrInvalidAmount,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transaction, err := domain.NewTransaction(tt.accountID, tt.operationType, tt.amount)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Nil(t, transaction)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, transaction)
				assert.Equal(t, tt.accountID, transaction.AccountID)
				assert.Equal(t, tt.operationType, transaction.OperationTypeID)
				assert.Equal(t, tt.expectedSign, transaction.Amount)
				assert.NotZero(t, transaction.EventDate)
				assert.NotZero(t, transaction.CreatedAt)
			}
		})
	}
}

func TestTransaction_Validate(t *testing.T) {
	tests := []struct {
		name        string
		transaction domain.Transaction
		wantErr     bool
		expectedErr error
	}{
		{
			name: "Valid normal purchase - negative amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 1, // Normal Purchase
				Amount:          -100.00,
			},
			wantErr: false,
		},
		{
			name: "Valid installment purchase - negative amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 2, // Purchase with installments
				Amount:          -200.00,
			},
			wantErr: false,
		},
		{
			name: "Valid withdrawal - negative amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 3, // Withdrawal
				Amount:          -50.00,
			},
			wantErr: false,
		},
		{
			name: "Valid credit voucher - positive amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 4, // Credit Voucher
				Amount:          100.00,
			},
			wantErr: false,
		},
		{
			name: "Invalid - normal purchase with positive amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 1, // Normal Purchase (should be negative)
				Amount:          100.00,
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidAmount,
		},
		{
			name: "Invalid - withdrawal with positive amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 3, // Withdrawal (should be negative)
				Amount:          50.00,
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidAmount,
		},
		{
			name: "Invalid - credit voucher with negative amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 4, // Credit Voucher (should be positive)
				Amount:          -100.00,
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidAmount,
		},
		{
			name: "Invalid - zero amount",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 1, // Normal Purchase
				Amount:          0,
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidAmount,
		},
		{
			name: "Invalid operation type",
			transaction: domain.Transaction{
				AccountID:       1,
				OperationTypeID: 99, // Invalid type
				Amount:          100.00,
			},
			wantErr:     true,
			expectedErr: domain.ErrInvalidOperationType,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.transaction.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}