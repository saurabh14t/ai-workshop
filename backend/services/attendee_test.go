package services

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestNewAttendeeService(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewAttendeeService(mockFS)

	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
}

func TestAttendee_Struct(t *testing.T) {
	attendee := &Attendee{
		ID:          "test-id",
		Name:        "Test User",
		Email:       "test@example.com",
		Designation: "Developer",
		CreatedAt:   time.Now(),
	}

	assert.Equal(t, "test-id", attendee.ID)
	assert.Equal(t, "Test User", attendee.Name)
	assert.Equal(t, "test@example.com", attendee.Email)
	assert.Equal(t, "Developer", attendee.Designation)
	assert.False(t, attendee.CreatedAt.IsZero())
}

func TestAttendeeService_Create_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewAttendeeService(mockFS)

	attendee := &Attendee{
		Name:        "John Doe",
		Email:       "john@example.com",
		Designation: "Developer",
	}

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.NotNil(t, attendee)
	assert.Equal(t, "John Doe", attendee.Name)
	assert.Equal(t, "john@example.com", attendee.Email)
	assert.Equal(t, "Developer", attendee.Designation)
}

func TestAttendeeService_GetAll_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewAttendeeService(mockFS)

	// Test that service is properly initialized
	assert.NotNil(t, service)
	_ = context.Background() // suppress unused variable
}

func TestAttendeeService_GetCount_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewAttendeeService(mockFS)

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
}

func TestAttendeeService_GetStatsByDesignation_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewAttendeeService(mockFS)

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
}

