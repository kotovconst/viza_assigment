package http

const (
	ErrCodeInvalidRequest = "INVALID_REQUEST"
	ErrCodeInternalError  = "INTERNAL_ERROR"
	ErrCodeNotFound       = "NOT_FOUND"
	ErrCodeConflict       = "CONFLICT"

	ErrCodeAccountNotFound       = "ACCOUNT_NOT_FOUND"
	ErrCodeAccountAlreadyExists  = "ACCOUNT_ALREADY_EXISTS"
	ErrCodeInvalidDocumentNumber = "INVALID_DOCUMENT_NUMBER"
	ErrCodeInvalidAccountID      = "INVALID_ACCOUNT_ID"
	ErrCodeInvalidOperationType  = "INVALID_OPERATION_TYPE"
	ErrCodeInvalidAmount         = "INVALID_AMOUNT"
	ErrCodeTransactionFailed     = "TRANSACTION_FAILED"
)

const (
	MsgInvalidRequestBody    = "Invalid request body"
	MsgInternalServerError   = "An internal server error occurred"
	MsgAccountNotFound       = "Account not found"
	MsgAccountAlreadyExists  = "Account with this document number already exists"
	MsgInvalidDocumentNumber = "Invalid document number format"
	MsgInvalidAccountID      = "Invalid account ID"
	MsgInvalidOperationType  = "Invalid operation type"
	MsgInvalidAmount         = "Invalid amount"
	MsgTransactionFailed     = "Transaction processing failed"
)
