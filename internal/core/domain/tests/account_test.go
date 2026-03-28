package tests

import (
	"testing"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/stretchr/testify/assert"
)

func TestNewAccount(t *testing.T) {
	tests := []struct {
		name           string
		documentNumber int64
		wantErr        bool
		expectedErr    error
	}{
		{
			name:           "Valid document number",
			documentNumber: 12345678900,
			wantErr:        false,
		},
		{
			name:           "Zero document number",
			documentNumber: 0,
			wantErr:        true,
			expectedErr:    domain.ErrInvalidDocument,
		},
		{
			name:           "Negative document number",
			documentNumber: -12345,
			wantErr:        true,
			expectedErr:    domain.ErrInvalidDocument,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			account, err := domain.NewAccount(tt.documentNumber)

			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, tt.expectedErr, err)
				assert.Nil(t, account)
			} else {
				assert.NoError(t, err)
				assert.NotNil(t, account)
				assert.Equal(t, tt.documentNumber, account.DocumentNumber)
				assert.NotZero(t, account.CreatedAt)
				assert.NotZero(t, account.UpdatedAt)
			}
		})
	}
}

func TestAccount_Validate(t *testing.T) {
	tests := []struct {
		name    string
		account domain.Account
		wantErr bool
	}{
		{
			name: "Valid account",
			account: domain.Account{
				DocumentNumber: 12345678900,
			},
			wantErr: false,
		},
		{
			name: "Invalid account - zero document",
			account: domain.Account{
				DocumentNumber: 0,
			},
			wantErr: true,
		},
		{
			name: "Invalid account - negative document",
			account: domain.Account{
				DocumentNumber: -123,
			},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.account.Validate()
			if tt.wantErr {
				assert.Error(t, err)
				assert.Equal(t, domain.ErrInvalidDocument, err)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}