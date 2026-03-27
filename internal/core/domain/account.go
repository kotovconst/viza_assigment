package domain

import (
	"errors"
	"time"
)

var (
	ErrAccountNotFound      = errors.New("account not found")
	ErrAccountAlreadyExists = errors.New("account already exists with this document")
	ErrInvalidDocument      = errors.New("invalid document number")
)

type Account struct {
	ID             int64     `json:"account_id" db:"account_id"`
	DocumentNumber string    `json:"document_number" db:"document_number"`
	CreatedAt      time.Time `json:"-" db:"created_at"`
	UpdatedAt      time.Time `json:"-" db:"updated_at"`
}

func NewAccount(documentNumber string) (*Account, error) {
	if documentNumber == "" {
		return nil, ErrInvalidDocument
	}

	now := time.Now()
	return &Account{
		DocumentNumber: documentNumber,
		CreatedAt:      now,
		UpdatedAt:      now,
	}, nil
}

func (a *Account) Validate() error {
	if a.DocumentNumber == "" {
		return ErrInvalidDocument
	}
	return nil
}