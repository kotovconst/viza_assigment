package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/constantine.kotov/pismo-service/internal/core/domain"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAccountService is a mock implementation of AccountService
type MockAccountService struct {
	mock.Mock
}

func (m *MockAccountService) CreateAccount(ctx context.Context, documentNumber int64) (*domain.Account, error) {
	args := m.Called(ctx, documentNumber)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Account), args.Error(1)
}

func (m *MockAccountService) GetAccount(ctx context.Context, accountID int64) (*domain.Account, error) {
	args := m.Called(ctx, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Account), args.Error(1)
}

func TestAccountHandler_CreateAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		requestBody    interface{}
		setupMock      func(*MockAccountService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name: "Successfully create account",
			requestBody: CreateAccountRequest{
				DocumentNumber: 12345678900,
			},
			setupMock: func(m *MockAccountService) {
				m.On("CreateAccount", mock.Anything, int64(12345678900)).
					Return(&domain.Account{
						ID:             1,
						DocumentNumber: 12345678900,
					}, nil)
			},
			expectedStatus: http.StatusCreated,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"account_id":      float64(1),
					"document_number": float64(12345678900),
				},
			},
		},
		{
			name: "Invalid request - missing document number",
			requestBody: map[string]interface{}{
				"document_number": 0,
			},
			setupMock:      func(m *MockAccountService) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_REQUEST",
					"message": "Invalid request body",
				},
			},
		},
		{
			name: "Account already exists",
			requestBody: CreateAccountRequest{
				DocumentNumber: 12345678900,
			},
			setupMock: func(m *MockAccountService) {
				m.On("CreateAccount", mock.Anything, int64(12345678900)).
					Return(nil, domain.ErrAccountAlreadyExists)
			},
			expectedStatus: http.StatusConflict,
			expectedBody: map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "ACCOUNT_ALREADY_EXISTS",
					"message": "account already exists with this document",
				},
			},
		},
		{
			name: "Invalid document number",
			requestBody: CreateAccountRequest{
				DocumentNumber: 12345678900,
			},
			setupMock: func(m *MockAccountService) {
				m.On("CreateAccount", mock.Anything, int64(12345678900)).
					Return(nil, domain.ErrInvalidDocument)
			},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_DOCUMENT_NUMBER",
					"message": "invalid document number",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := new(MockAccountService)
			tt.setupMock(mockService)
			handler := NewAccountHandler(mockService)

			// Create request
			body, _ := json.Marshal(tt.requestBody)
			req := httptest.NewRequest(http.MethodPost, "/accounts", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")

			// Create response recorder
			w := httptest.NewRecorder()

			// Setup Gin context
			c, _ := gin.CreateTestContext(w)
			c.Request = req

			// Execute handler
			handler.CreateAccount(c)

			// Assert status
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Assert body
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedBody, response)

			// Assert mock expectations
			mockService.AssertExpectations(t)
		})
	}
}

func TestAccountHandler_GetAccount(t *testing.T) {
	gin.SetMode(gin.TestMode)

	tests := []struct {
		name           string
		accountID      string
		setupMock      func(*MockAccountService)
		expectedStatus int
		expectedBody   map[string]interface{}
	}{
		{
			name:      "Successfully get account",
			accountID: "1",
			setupMock: func(m *MockAccountService) {
				m.On("GetAccount", mock.Anything, int64(1)).
					Return(&domain.Account{
						ID:             1,
						DocumentNumber: 12345678900,
					}, nil)
			},
			expectedStatus: http.StatusOK,
			expectedBody: map[string]interface{}{
				"success": true,
				"data": map[string]interface{}{
					"account_id":      float64(1),
					"document_number": float64(12345678900),
				},
			},
		},
		{
			name:           "Invalid account ID",
			accountID:      "invalid",
			setupMock:      func(m *MockAccountService) {},
			expectedStatus: http.StatusBadRequest,
			expectedBody: map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "INVALID_ACCOUNT_ID",
					"message": "Invalid account ID",
				},
			},
		},
		{
			name:      "Account not found",
			accountID: "999",
			setupMock: func(m *MockAccountService) {
				m.On("GetAccount", mock.Anything, int64(999)).
					Return(nil, domain.ErrAccountNotFound)
			},
			expectedStatus: http.StatusNotFound,
			expectedBody: map[string]interface{}{
				"success": false,
				"error": map[string]interface{}{
					"code":    "ACCOUNT_NOT_FOUND",
					"message": "account not found",
				},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Setup
			mockService := new(MockAccountService)
			tt.setupMock(mockService)
			handler := NewAccountHandler(mockService)

			// Create request
			req := httptest.NewRequest(http.MethodGet, "/accounts/"+tt.accountID, nil)

			// Create response recorder
			w := httptest.NewRecorder()

			// Setup Gin context
			c, _ := gin.CreateTestContext(w)
			c.Request = req
			c.Params = []gin.Param{{Key: "accountId", Value: tt.accountID}}

			// Execute handler
			handler.GetAccount(c)

			// Assert status
			assert.Equal(t, tt.expectedStatus, w.Code)

			// Assert body
			var response map[string]interface{}
			err := json.Unmarshal(w.Body.Bytes(), &response)
			assert.NoError(t, err)
			assert.Equal(t, tt.expectedBody, response)

			// Assert mock expectations
			mockService.AssertExpectations(t)
		})
	}
}