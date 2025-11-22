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

// MockSessionService is a mock implementation of SessionService
type MockSessionService struct {
	mock.Mock
}

func (m *MockSessionService) Create(ctx context.Context, session *services.Session) (*services.Session, error) {
	args := m.Called(ctx, session)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Session), args.Error(1)
}

func (m *MockSessionService) GetAll(ctx context.Context) ([]*services.SessionWithSpeakers, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*services.SessionWithSpeakers), args.Error(1)
}

func (m *MockSessionService) GetByID(ctx context.Context, id string) (*services.SessionWithSpeakers, error) {
	args := m.Called(ctx, id)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.SessionWithSpeakers), args.Error(1)
}

func (m *MockSessionService) Update(ctx context.Context, id string, updates map[string]interface{}) (*services.Session, error) {
	args := m.Called(ctx, id, updates)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Session), args.Error(1)
}

func (m *MockSessionService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func TestSessionHandler_Create(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockSessionService)
		expectedStatus int
	}{
		{
			name: "successful creation",
			requestBody: services.Session{
				Title:       "Test Session",
				Description: "Test Description",
				Time:        "10:00 AM",
				SpeakerIDs:  []string{"speaker1"},
			},
			mockSetup: func(m *MockSessionService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Session")).
					Return(&services.Session{
						ID:          "test-id",
						Title:       "Test Session",
						Description: "Test Description",
						Time:        "10:00 AM",
						SpeakerIDs:  []string{"speaker1"},
					}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "invalid request body",
			requestBody: map[string]interface{}{
				"invalid": "data",
			},
			mockSetup:      func(m *MockSessionService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			requestBody: services.Session{
				Title: "Test Session",
			},
			mockSetup: func(m *MockSessionService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Session")).
					Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSessionService)
			tt.mockSetup(mockService)

			handler := &SessionHandler{service: mockService}
			router := gin.New()
			router.POST("/api/admin/sessions", handler.Create)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/admin/sessions", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestSessionHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockSessionService)
		expectedStatus int
	}{
		{
			name: "successful get all",
			mockSetup: func(m *MockSessionService) {
				m.On("GetAll", mock.Anything).Return([]*services.SessionWithSpeakers{
					{
						Session: services.Session{
							ID:    "1",
							Title: "Session 1",
						},
						Speakers: []*services.Speaker{},
					},
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			mockSetup: func(m *MockSessionService) {
				m.On("GetAll", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSessionService)
			tt.mockSetup(mockService)

			handler := &SessionHandler{service: mockService}
			router := gin.New()
			router.GET("/api/sessions", handler.GetAll)

			req, _ := http.NewRequest("GET", "/api/sessions", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestSessionHandler_GetByID(t *testing.T) {
	tests := []struct {
		name           string
		sessionID      string
		mockSetup      func(*MockSessionService)
		expectedStatus int
	}{
		{
			name:      "successful get by id",
			sessionID: "test-id",
			mockSetup: func(m *MockSessionService) {
				m.On("GetByID", mock.Anything, "test-id").
					Return(&services.SessionWithSpeakers{
						Session: services.Session{ID: "test-id", Title: "Test Session"},
					}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:      "not found",
			sessionID: "non-existent",
			mockSetup: func(m *MockSessionService) {
				m.On("GetByID", mock.Anything, "non-existent").Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusNotFound,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockSessionService)
			tt.mockSetup(mockService)

			handler := &SessionHandler{service: mockService}
			router := gin.New()
			router.GET("/api/sessions/:id", handler.GetByID)

			req, _ := http.NewRequest("GET", "/api/sessions/"+tt.sessionID, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

