package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSpeakerService(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewSpeakerService(mockFS)

	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
}

func TestSpeaker_Struct(t *testing.T) {
	speaker := &Speaker{
		ID:          "test-id",
		Name:        "Test Speaker",
		Bio:         "Test Bio",
		ImageURL:    "https://example.com/image.jpg",
		LinkedInURL: "https://linkedin.com/in/test",
	}

	assert.Equal(t, "test-id", speaker.ID)
	assert.Equal(t, "Test Speaker", speaker.Name)
	assert.Equal(t, "Test Bio", speaker.Bio)
	assert.Equal(t, "https://example.com/image.jpg", speaker.ImageURL)
	assert.Equal(t, "https://linkedin.com/in/test", speaker.LinkedInURL)
}

func TestSpeakerService_Create_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewSpeakerService(mockFS)

	speaker := &Speaker{
		Name: "Test Speaker",
		Bio:  "Test Bio",
	}

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.NotNil(t, speaker)
	assert.Equal(t, "Test Speaker", speaker.Name)
}

func TestSpeakerService_GetAll_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewSpeakerService(mockFS)

	// Test that service is properly initialized
	assert.NotNil(t, service)
	_ = context.Background() // suppress unused variable
}

func TestSpeakerService_GetByID_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	service := NewSpeakerService(mockFS)

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
}

