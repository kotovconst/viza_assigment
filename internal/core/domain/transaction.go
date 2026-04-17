package domain

import (
	"errors"
	"time"
)

var (
	ErrTransactionNotFound    = errors.New("transaction not found")
	ErrInvalidOperationType   = errors.New("invalid operation type")
	ErrInvalidAmount          = errors.New("invalid transaction amount")
	ErrNegativeAmountRequired = errors.New("amount must be negative for this operation")
	ErrPositiveAmountRequired = errors.New("amount must be positive for this operation")
	ErrNoTransactionsToPay    = errors.New("no transactions to pay")
)

type OperationType int

const (
	OperationTypeNormalPurchase           OperationType = 1
	OperationTypePurchaseWithInstallments OperationType = 2
	OperationTypeWithdrawal               OperationType = 3
	OperationTypeCreditVoucher            OperationType = 4
)

var operationDescriptions = map[OperationType]string{
	OperationTypeNormalPurchase:           "Normal Purchase",
	OperationTypePurchaseWithInstallments: "Purchase with installments",
	OperationTypeWithdrawal:               "Withdrawal",
	OperationTypeCreditVoucher:            "Credit Voucher",
}

type Transaction struct {
	ID              int64         `json:"transaction_id" db:"transaction_id"`
	AccountID       int64         `json:"account_id" db:"account_id"`
	OperationTypeID OperationType `json:"operation_type_id" db:"operation_type_id"`
	Amount          float64       `json:"amount" db:"amount"`
	Balance         float64       `json:"balance" db:"balance"`
	EventDate       time.Time     `json:"event_date" db:"event_date"`
	CreatedAt       time.Time     `json:"-" db:"created_at"`
}

func NewTransaction(accountID int64, operationType OperationType, amount float64) (*Transaction, error) {
	if err := ValidateOperationType(operationType); err != nil {
		return nil, err
	}

	if err := ValidateAmount(operationType, amount); err != nil {
		return nil, err
	}

	now := time.Now()
	return &Transaction{
		AccountID:       accountID,
		OperationTypeID: operationType,
		Amount:          amount,
		Balance:         amount,
		EventDate:       now,
		CreatedAt:       now,
	}, nil
}

func ValidateOperationType(opType OperationType) error {
	if _, exists := operationDescriptions[opType]; !exists {
		return ErrInvalidOperationType
	}
	return nil
}

func ValidateAmount(opType OperationType, amount float64) error {
	if amount == 0 {
		return ErrInvalidAmount
	}

	if ShouldBeNegative(opType) {
		if amount > 0 {
			return ErrNegativeAmountRequired
		}
	} else {
		if amount < 0 {
			return ErrPositiveAmountRequired
		}
	}

	return nil
}

func ShouldBeNegative(opType OperationType) bool {
	return opType == OperationTypeNormalPurchase ||
		opType == OperationTypePurchaseWithInstallments ||
		opType == OperationTypeWithdrawal
}

func GetOperationDescription(opType OperationType) string {
	return operationDescriptions[opType]
}

func (t *Transaction) Validate() error {
	if err := ValidateOperationType(t.OperationTypeID); err != nil {
		return err
	}

	if err := ValidateAmount(t.OperationTypeID, t.Amount); err != nil {
		return err
	}

	return nil
}
