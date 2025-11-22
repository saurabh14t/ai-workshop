package handlers

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAdminService is a mock implementation of AdminService
type MockAdminService struct {
	mock.Mock
}

func (m *MockAdminService) ValidatePassword(password string) bool {
	args := m.Called(password)
	return args.Bool(0)
}

func (m *MockAdminService) GenerateToken() (string, error) {
	args := m.Called()
	return args.String(0), args.Error(1)
}

func (m *MockAdminService) ValidateToken(token string) bool {
	args := m.Called(token)
	return args.Bool(0)
}

func TestAdminHandler_Login(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockAdminService)
		expectedStatus int
	}{
		{
			name: "successful login",
			requestBody: LoginRequest{
				Password: "correct-password",
			},
			mockSetup: func(m *MockAdminService) {
				m.On("ValidatePassword", "correct-password").Return(true)
				m.On("GenerateToken").Return("test-token", nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "invalid password",
			requestBody: LoginRequest{
				Password: "wrong-password",
			},
			mockSetup: func(m *MockAdminService) {
				m.On("ValidatePassword", "wrong-password").Return(false)
			},
			expectedStatus: http.StatusUnauthorized,
		},
		{
			name: "missing password",
			requestBody: LoginRequest{
				Password: "",
			},
			mockSetup:      func(m *MockAdminService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "token generation error",
			requestBody: LoginRequest{
				Password: "correct-password",
			},
			mockSetup: func(m *MockAdminService) {
				m.On("ValidatePassword", "correct-password").Return(true)
				m.On("GenerateToken").Return("", assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAdminService)
			tt.mockSetup(mockService)

			handler := NewAdminHandler(mockService)
			router := gin.New()
			router.POST("/api/admin/login", handler.Login)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/admin/login", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedStatus == http.StatusOK {
				var response map[string]interface{}
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.True(t, response["success"].(bool))
				assert.NotEmpty(t, response["token"])
			}
			mockService.AssertExpectations(t)
		})
	}
}

func TestAdminHandler_Verify(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockAdminService)
		expectedStatus int
		expectedValid  bool
	}{
		{
			name: "valid token",
			requestBody: VerifyRequest{
				Token: "valid-token",
			},
			mockSetup: func(m *MockAdminService) {
				m.On("ValidateToken", "valid-token").Return(true)
			},
			expectedStatus: http.StatusOK,
			expectedValid:  true,
		},
		{
			name: "invalid token",
			requestBody: VerifyRequest{
				Token: "invalid-token",
			},
			mockSetup: func(m *MockAdminService) {
				m.On("ValidateToken", "invalid-token").Return(false)
			},
			expectedStatus: http.StatusOK,
			expectedValid:  false,
		},
		{
			name: "missing token",
			requestBody: VerifyRequest{
				Token: "",
			},
			mockSetup:      func(m *MockAdminService) {},
			expectedStatus: http.StatusBadRequest,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAdminService)
			tt.mockSetup(mockService)

			handler := NewAdminHandler(mockService)
			router := gin.New()
			router.POST("/api/admin/verify", handler.Verify)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/admin/verify", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedStatus == http.StatusOK {
				var response map[string]bool
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedValid, response["valid"])
			}
			mockService.AssertExpectations(t)
		})
	}
}

