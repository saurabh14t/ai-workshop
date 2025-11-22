package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockSpeakerService is a mock implementation of SpeakerService
type MockSpeakerService struct {
	mock.Mock
}

func (m *MockSpeakerService) Create(ctx context.Context, speaker *services.Speaker) (*services.Speaker, error) {
	args := m.Called(ctx, speaker)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Speaker), args.Error(1)
}

func (m *MockSpeakerService) GetAll(ctx context.Context) ([]*services.Speaker, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*services.Speaker), args.Error(1)
}

func (m *MockSpeakerService) GetByID(ctx context.Context, id string) (*services.Speaker, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Speaker), args.Error(1)
}

func (m *MockSpeakerService) Update(ctx context.Context, id string, updates map[string]interface{}) (*services.Speaker, error) {
	args := m.Called(ctx, id, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Speaker), args.Error(1)
}

func (m *MockSpeakerService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestSpeakerHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockSpeakerService)
		expectedStatus int
	}{
		{
			name: "successful creation",
			requestBody: services.Speaker{
				Name:       "Test Speaker",
				Bio:        "Test Bio",
				ImageURL:   "https://example.com/image.jpg",
				LinkedInURL: "https://linkedin.com/in/test",
			},
			mockSetup: func(m *MockSpeakerService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Speaker")).
					Return(&services.Speaker{
						ID:         "test-id",
						Name:       "Test Speaker",
						Bio:        "Test Bio",
						ImageURL:   "https://example.com/image.jpg",
						LinkedInURL: "https://linkedin.com/in/test",
					}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			mockSetup:      func(m *MockSpeakerService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			requestBody: services.Speaker{
				Name: "Test Speaker",
				Bio:  "Test Bio",
			},
			mockSetup: func(m *MockSpeakerService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Speaker")).
					Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSpeakerService)
			tt.mockSetup(mockService)

			handler := &SpeakerHandler{service: mockService}
			router := gin.New()
			router.POST("/api/admin/speakers", handler.Create)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/admin/speakers", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestSpeakerHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockSpeakerService)
		expectedStatus int
	}{
		{
			name: "successful get all",
			mockSetup: func(m *MockSpeakerService) {
				m.On("GetAll", mock.Anything).Return([]*services.Speaker{
					{ID: "1", Name: "Speaker 1", Bio: "Bio 1"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			mockSetup: func(m *MockSpeakerService) {
				m.On("GetAll", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSpeakerService)
			tt.mockSetup(mockService)

			handler := &SpeakerHandler{service: mockService}
			router := gin.New()
			router.GET("/api/speakers", handler.GetAll)

			req, _ := http.NewRequest("GET", "/api/speakers", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestSpeakerHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		speakerID      string
		mockSetup      func(*MockSpeakerService)
		expectedStatus int
	}{
		{
			name:      "successful get by id",
			speakerID: "test-id",
			mockSetup: func(m *MockSpeakerService) {
				m.On("GetByID", mock.Anything, "test-id").
					Return(&services.Speaker{ID: "test-id", Name: "Test Speaker"}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "not found",
			speakerID: "non-existent",
			mockSetup: func(m *MockSpeakerService) {
				m.On("GetByID", mock.Anything, "non-existent").Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSpeakerService)
			tt.mockSetup(mockService)

			handler := &SpeakerHandler{service: mockService}
			router := gin.New()
			router.GET("/api/speakers/:id", handler.GetByID)

			req, _ := http.NewRequest("GET", "/api/speakers/"+tt.speakerID, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

