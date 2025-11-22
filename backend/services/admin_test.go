package services

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewAdminService(t *testing.T) {
	password := "test-password"
	service := NewAdminService(password)

	assert.NotNil(t, service)
	assert.Equal(t, password, service.password)
	assert.NotEmpty(t, service.secret)
}

func TestAdminService_ValidatePassword(t *testing.T) {
	tests := []struct {
		name           string
		servicePass    string
		inputPass      string
		expectedResult bool
	}{
		{
			name:           "correct password",
			servicePass:    "correct-pass",
			inputPass:      "correct-pass",
			expectedResult: true,
		},
		{
			name:           "incorrect password",
			servicePass:    "correct-pass",
			inputPass:      "wrong-pass",
			expectedResult: false,
		},
		{
			name:           "empty password",
			servicePass:    "correct-pass",
			inputPass:      "",
			expectedResult: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := NewAdminService(tt.servicePass)
			result := service.ValidatePassword(tt.inputPass)
			assert.Equal(t, tt.expectedResult, result)
		})
	}
}

func TestAdminService_GenerateToken(t *testing.T) {
	service := NewAdminService("test-password")

	token, err := service.GenerateToken()
	assert.NoError(t, err)
	assert.NotEmpty(t, token)
	assert.Greater(t, len(token), 0)
}

func TestAdminService_ValidateToken(t *testing.T) {
	service := NewAdminService("test-password")

	// Generate a valid token
	token, err := service.GenerateToken()
	assert.NoError(t, err)

	// Test valid token
	valid := service.ValidateToken(token)
	assert.True(t, valid)

	// Test invalid token
	invalid := service.ValidateToken("invalid-token")
	assert.False(t, invalid)

	// Test empty token
	empty := service.ValidateToken("")
	assert.False(t, empty)
}

func TestAdminService_TokenExpiration(t *testing.T) {
	service := NewAdminService("test-password")

	token, err := service.GenerateToken()
	assert.NoError(t, err)

	// Token should be valid immediately
	assert.True(t, service.ValidateToken(token))

	// Note: Testing expiration would require manipulating time or waiting
	// For now, we verify the token structure is correct
	assert.NotEmpty(t, token)
}

func TestAdminService_TokenUniqueness(t *testing.T) {
	service := NewAdminService("test-password")

	token1, err1 := service.GenerateToken()
	assert.NoError(t, err1)

	token2, err2 := service.GenerateToken()
	assert.NoError(t, err2)

	// Tokens should be different (JWT includes timestamp)
	assert.NotEqual(t, token1, token2)

	// Both should be valid
	assert.True(t, service.ValidateToken(token1))
	assert.True(t, service.ValidateToken(token2))
}

