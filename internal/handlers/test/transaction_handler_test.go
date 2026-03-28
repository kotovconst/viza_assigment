package test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/constantine.kotov/pismo-service/internal/handlers"
	httpPkg "github.com/constantine.kotov/pismo-service/pkg/http"
)

type MockTransactionService struct {
	mock.Mock
}

func (m *MockTransactionService) CreateTransaction(ctx context.Context, accountID int64, operationType domain.OperationType, amount float64) (*domain.Transaction, error) {
	args := m.Called(ctx, accountID, operationType, amount)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Transaction), args.Error(1)
}

func (m *MockTransactionService) GetTransactionsByAccount(ctx context.Context, accountID int64, limit, offset int) ([]*domain.Transaction, error) {
	args := m.Called(ctx, accountID, limit, offset)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Transaction), args.Error(1)
}

func setupTransactionHandlerTest() (*gin.Engine, *MockTransactionService) {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	mockService := new(MockTransactionService)
	handler := handlers.NewTransactionHandler(mockService)

	router.POST("/transactions", handler.CreateTransaction)

	return router, mockService
}

func TestTransactionHandler_CreateTransaction_Success(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	tests := []struct {
		name            string
		requestBody     handlers.CreateTransactionRequest
		mockTransaction *domain.Transaction
		expectedStatus  int
	}{
		{
			name: "Normal Purchase - Success",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          100.50,
			},
			mockTransaction: &domain.Transaction{
				ID:              123,
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          -100.50,
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Credit Voucher - Success",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       2,
				OperationTypeID: domain.OperationTypeCreditVoucher,
				Amount:          50.00,
			},
			mockTransaction: &domain.Transaction{
				ID:              124,
				AccountID:       2,
				OperationTypeID: domain.OperationTypeCreditVoucher,
				Amount:          50.00,
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Withdrawal - Success",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       3,
				OperationTypeID: domain.OperationTypeWithdrawal,
				Amount:          75.25,
			},
			mockTransaction: &domain.Transaction{
				ID:              125,
				AccountID:       3,
				OperationTypeID: domain.OperationTypeWithdrawal,
				Amount:          -75.25,
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Purchase with Installments - Success",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       4,
				OperationTypeID: domain.OperationTypePurchaseWithInstallments,
				Amount:          200.00,
			},
			mockTransaction: &domain.Transaction{
				ID:              126,
				AccountID:       4,
				OperationTypeID: domain.OperationTypePurchaseWithInstallments,
				Amount:          -200.00,
			},
			expectedStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService.On("CreateTransaction",
				mock.Anything,
				tt.requestBody.AccountID,
				tt.requestBody.OperationTypeID,
				tt.requestBody.Amount,
			).Return(tt.mockTransaction, nil).Once()

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)

			var response httpPkg.Response
			err = json.Unmarshal(rec.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.True(t, response.Success)
			assert.NotNil(t, response.Data)

			data, ok := response.Data.(map[string]interface{})
			require.True(t, ok)

			assert.Equal(t, float64(tt.mockTransaction.ID), data["transaction_id"])
			assert.Equal(t, float64(tt.mockTransaction.AccountID), data["account_id"])
			assert.Equal(t, float64(tt.mockTransaction.OperationTypeID), data["operation_type_id"])
			assert.Equal(t, tt.mockTransaction.Amount, data["amount"])

			mockService.AssertExpectations(t)
		})
	}
}

func TestTransactionHandler_CreateTransaction_ValidationErrors(t *testing.T) {
	router, _ := setupTransactionHandlerTest()

	tests := []struct {
		name           string
		requestBody    interface{}
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Missing AccountID",
			requestBody: map[string]interface{}{
				"operation_type_id": 1,
				"amount":            100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Invalid AccountID - Zero",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       0,
				OperationTypeID: 1,
				Amount:          100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Invalid AccountID - Negative",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       -1,
				OperationTypeID: 1,
				Amount:          100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Missing OperationTypeID",
			requestBody: map[string]interface{}{
				"account_id": 1,
				"amount":     100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Invalid OperationTypeID - Zero",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: 0,
				Amount:          100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Invalid OperationTypeID - Greater than 4",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: 5,
				Amount:          100.50,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name: "Missing Amount",
			requestBody: map[string]interface{}{
				"account_id":        1,
				"operation_type_id": 1,
			},
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name:           "Invalid JSON",
			requestBody:    `{"account_id": "not_a_number", "operation_type_id": 1, "amount": 100.50}`,
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
		{
			name:           "Empty Body",
			requestBody:    "",
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var body []byte
			var err error

			switch v := tt.requestBody.(type) {
			case string:
				body = []byte(v)
			default:
				body, err = json.Marshal(tt.requestBody)
				require.NoError(t, err)
			}

			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)

			var response httpPkg.Response
			err = json.Unmarshal(rec.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.False(t, response.Success)
			assert.NotNil(t, response.Error)
			assert.Equal(t, tt.expectedError, response.Error.Code)
		})
	}
}

func TestTransactionHandler_CreateTransaction_ServiceErrors(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	tests := []struct {
		name           string
		requestBody    handlers.CreateTransactionRequest
		mockError      error
		expectedStatus int
		expectedError  string
	}{
		{
			name: "Account Not Found",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       999,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          100.50,
			},
			mockError:      domain.ErrAccountNotFound,
			expectedStatus: http.StatusNotFound,
			expectedError:  httpPkg.ErrCodeAccountNotFound,
		},
		{
			name: "Invalid Operation Type",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: 99,
				Amount:          100.50,
			},
			mockError:      nil, // Won't reach service due to request validation
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest, // Caught by request validation
		},
		{
			name: "Invalid Amount",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          0,
			},
			mockError:      nil, // Won't reach service due to request validation
			expectedStatus: http.StatusBadRequest,
			expectedError:  httpPkg.ErrCodeInvalidRequest, // Caught by request validation
		},
		{
			name: "Database Error",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          100.50,
			},
			mockError:      errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectedError:  httpPkg.ErrCodeTransactionFailed,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mockError != nil {
				mockService.On("CreateTransaction",
					mock.Anything,
					tt.requestBody.AccountID,
					tt.requestBody.OperationTypeID,
					tt.requestBody.Amount,
				).Return(nil, tt.mockError).Once()
			}

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)

			var response httpPkg.Response
			err = json.Unmarshal(rec.Body.Bytes(), &response)
			require.NoError(t, err)

			assert.False(t, response.Success)
			assert.NotNil(t, response.Error)
			assert.Equal(t, tt.expectedError, response.Error.Code)
			assert.NotEmpty(t, response.Error.Message)

			if tt.mockError != nil {
				mockService.AssertExpectations(t)
			}
		})
	}
}

func TestTransactionHandler_CreateTransaction_EdgeCases(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	tests := []struct {
		name            string
		requestBody     handlers.CreateTransactionRequest
		mockTransaction *domain.Transaction
		mockError       error
		expectedStatus  int
	}{
		{
			name: "Very Large Amount",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          999999999.99,
			},
			mockTransaction: &domain.Transaction{
				ID:              127,
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          -999999999.99,
			},
			mockError:      nil,
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Very Small Amount",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeCreditVoucher,
				Amount:          0.01,
			},
			mockTransaction: &domain.Transaction{
				ID:              128,
				AccountID:       1,
				OperationTypeID: domain.OperationTypeCreditVoucher,
				Amount:          0.01,
			},
			mockError:      nil,
			expectedStatus: http.StatusCreated,
		},
		{
			name: "Negative Amount Input",
			requestBody: handlers.CreateTransactionRequest{
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          -100.50,
			},
			mockTransaction: &domain.Transaction{
				ID:              129,
				AccountID:       1,
				OperationTypeID: domain.OperationTypeNormalPurchase,
				Amount:          -100.50,
			},
			mockError:      nil,
			expectedStatus: http.StatusCreated,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.mockError != nil {
				mockService.On("CreateTransaction",
					mock.Anything,
					tt.requestBody.AccountID,
					tt.requestBody.OperationTypeID,
					tt.requestBody.Amount,
				).Return(nil, tt.mockError).Once()
			} else {
				mockService.On("CreateTransaction",
					mock.Anything,
					tt.requestBody.AccountID,
					tt.requestBody.OperationTypeID,
					tt.requestBody.Amount,
				).Return(tt.mockTransaction, nil).Once()
			}

			body, err := json.Marshal(tt.requestBody)
			require.NoError(t, err)

			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestTransactionHandler_CreateTransaction_ContentType(t *testing.T) {
	router, _ := setupTransactionHandlerTest()

	tests := []struct {
		name           string
		contentType    string
		expectedStatus int
	}{
		{
			name:           "Valid Content-Type",
			contentType:    "application/json",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Content-Type with charset",
			contentType:    "application/json; charset=utf-8",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Missing Content-Type",
			contentType:    "",
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "Invalid Content-Type",
			contentType:    "text/plain",
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer([]byte("{}")))
			if tt.contentType != "" {
				req.Header.Set("Content-Type", tt.contentType)
			}
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, tt.expectedStatus, rec.Code)
		})
	}
}

func TestTransactionHandler_CreateTransaction_ConcurrentRequests(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	mockService.On("CreateTransaction",
		mock.Anything,
		mock.AnythingOfType("int64"),
		mock.AnythingOfType("domain.OperationType"),
		mock.AnythingOfType("float64"),
	).Return(&domain.Transaction{
		ID:              1,
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          -100.50,
	}, nil)

	requestBody := handlers.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          100.50,
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	concurrency := 10
	done := make(chan bool, concurrency)

	for i := 0; i < concurrency; i++ {
		go func() {
			req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			rec := httptest.NewRecorder()

			router.ServeHTTP(rec, req)

			assert.Equal(t, http.StatusCreated, rec.Code)
			done <- true
		}()
	}

	for i := 0; i < concurrency; i++ {
		<-done
	}

	mockService.AssertNumberOfCalls(t, "CreateTransaction", concurrency)
}

func TestTransactionHandler_ResponseFormat(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	mockTransaction := &domain.Transaction{
		ID:              123,
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          -100.50,
	}

	mockService.On("CreateTransaction",
		mock.Anything,
		int64(1),
		domain.OperationTypeNormalPurchase,
		100.50,
	).Return(mockTransaction, nil).Once()

	requestBody := handlers.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          100.50,
	}

	body, err := json.Marshal(requestBody)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)
	assert.Equal(t, "application/json; charset=utf-8", rec.Header().Get("Content-Type"))

	var response httpPkg.Response
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response.Success)
	assert.NotNil(t, response.Data)

	data, ok := response.Data.(map[string]interface{})
	require.True(t, ok)

	assert.Contains(t, data, "transaction_id")
	assert.Contains(t, data, "account_id")
	assert.Contains(t, data, "operation_type_id")
	assert.Contains(t, data, "amount")

	assert.IsType(t, float64(0), data["transaction_id"])
	assert.IsType(t, float64(0), data["account_id"])
	assert.IsType(t, float64(0), data["operation_type_id"])
	assert.IsType(t, float64(0), data["amount"])
}

func TestTransactionHandler_LargePayload(t *testing.T) {
	router, mockService := setupTransactionHandlerTest()

	mockTransaction := &domain.Transaction{
		ID:              1,
		AccountID:       1,
		OperationTypeID: 1,
		Amount:          -100.50,
		EventDate:       time.Now(),
	}
	mockService.On("CreateTransaction", mock.Anything, int64(1), domain.OperationType(1), 100.50).
		Return(mockTransaction, nil).Once()

	largeData := make(map[string]interface{})
	largeData["account_id"] = 1
	largeData["operation_type_id"] = 1
	largeData["amount"] = 100.50

	for i := 0; i < 1000; i++ {
		largeData[string(rune(i))] = "extra_data_that_should_be_ignored"
	}

	body, err := json.Marshal(largeData)
	require.NoError(t, err)

	req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()

	router.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusCreated, rec.Code)

	var response httpPkg.Response
	err = json.Unmarshal(rec.Body.Bytes(), &response)
	require.NoError(t, err)

	assert.True(t, response.Success)
	assert.NotNil(t, response.Data)

	mockService.AssertExpectations(t)
}

func BenchmarkTransactionHandler_CreateTransaction(b *testing.B) {
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()

	mockService := new(MockTransactionService)
	handler := handlers.NewTransactionHandler(mockService)
	router.POST("/transactions", handler.CreateTransaction)

	mockService.On("CreateTransaction",
		mock.Anything,
		mock.AnythingOfType("int64"),
		mock.AnythingOfType("domain.OperationType"),
		mock.AnythingOfType("float64"),
	).Return(&domain.Transaction{
		ID:              1,
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          -100.50,
	}, nil)

	requestBody := handlers.CreateTransactionRequest{
		AccountID:       1,
		OperationTypeID: domain.OperationTypeNormalPurchase,
		Amount:          100.50,
	}

	body, _ := json.Marshal(requestBody)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)
	}
}

func TestTransactionHandler_Integration(t *testing.T) {
	if testing.Short() {
		t.Skip("Skipping integration test")
	}

	router, mockService := setupTransactionHandlerTest()

	accountID := int64(1)

	transactions := []struct {
		operationType  domain.OperationType
		amount         float64
		expectedAmount float64
	}{
		{domain.OperationTypeNormalPurchase, 100.00, -100.00},
		{domain.OperationTypeCreditVoucher, 50.00, 50.00},
		{domain.OperationTypeWithdrawal, 25.00, -25.00},
	}

	for i, tr := range transactions {
		mockService.On("CreateTransaction",
			mock.Anything,
			accountID,
			tr.operationType,
			tr.amount,
		).Return(&domain.Transaction{
			ID:              int64(i + 1),
			AccountID:       accountID,
			OperationTypeID: tr.operationType,
			Amount:          tr.expectedAmount,
		}, nil).Once()

		requestBody := handlers.CreateTransactionRequest{
			AccountID:       accountID,
			OperationTypeID: tr.operationType,
			Amount:          tr.amount,
		}

		body, err := json.Marshal(requestBody)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/transactions", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusCreated, rec.Code)

		var response httpPkg.Response
		err = json.Unmarshal(rec.Body.Bytes(), &response)
		require.NoError(t, err)

		assert.True(t, response.Success)
		assert.NotNil(t, response.Data)

		data, ok := response.Data.(map[string]interface{})
		require.True(t, ok)

		assert.Equal(t, tr.expectedAmount, data["amount"])
	}

	mockService.AssertExpectations(t)
}
