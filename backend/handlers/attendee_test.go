package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockAttendeeService is a mock implementation of AttendeeService
type MockAttendeeService struct {
	mock.Mock
}

func (m *MockAttendeeService) Create(ctx context.Context, attendee *services.Attendee) (*services.Attendee, error) {
	args := m.Called(ctx, attendee)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*services.Attendee), args.Error(1)
}

func (m *MockAttendeeService) GetAll(ctx context.Context) ([]*services.Attendee, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*services.Attendee), args.Error(1)
}

func (m *MockAttendeeService) GetCount(ctx context.Context) (int, error) {
	args := m.Called(ctx)
	return args.Int(0), args.Error(1)
}

func (m *MockAttendeeService) Delete(ctx context.Context, id string) error {
	args := m.Called(ctx, id)
	return args.Error(0)
}

func (m *MockAttendeeService) GetStatsByDesignation(ctx context.Context) (map[string]int, error) {
	args := m.Called(ctx)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(map[string]int), args.Error(1)
}

func setupRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	return gin.New()
}

func TestAttendeeHandler_Register(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockSetup      func(*MockAttendeeService)
		expectedStatus int
	}{
		{
			name: "successful registration",
			requestBody: RegisterRequest{
				Name:        "John Doe",
				Email:       "john@example.com",
				Designation: "Developer",
			},
			mockSetup: func(m *MockAttendeeService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Attendee")).
					Return(&services.Attendee{
						ID:          "test-id",
						Name:        "John Doe",
						Email:       "john@example.com",
						Designation: "Developer",
						CreatedAt:   time.Now(),
					}, nil)
			},
			expectedStatus: http.StatusCreated,
		},
		{
			name: "invalid email",
			requestBody: RegisterRequest{
				Name:        "John Doe",
				Email:       "invalid-email",
				Designation: "Developer",
			},
			mockSetup:      func(m *MockAttendeeService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "missing required fields",
			requestBody: RegisterRequest{
				Name: "John Doe",
			},
			mockSetup:      func(m *MockAttendeeService) {},
			expectedStatus: http.StatusBadRequest,
		},
		{
			name: "service error",
			requestBody: RegisterRequest{
				Name:        "John Doe",
				Email:       "john@example.com",
				Designation: "Developer",
			},
			mockSetup: func(m *MockAttendeeService) {
				m.On("Create", mock.Anything, mock.AnythingOfType("*services.Attendee")).
					Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAttendeeService)
			tt.mockSetup(mockService)

			handler := NewAttendeeHandler(mockService)
			router := setupRouter()
			router.POST("/api/attendees", handler.Register)

			body, _ := json.Marshal(tt.requestBody)
			req, _ := http.NewRequest("POST", "/api/attendees", bytes.NewBuffer(body))
			req.Header.Set("Content-Type", "application/json")
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestAttendeeHandler_GetCount(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockAttendeeService)
		expectedStatus int
		expectedCount  int
	}{
		{
			name: "successful count",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetCount", mock.Anything).Return(5, nil)
			},
			expectedStatus: http.StatusOK,
			expectedCount:  5,
		},
		{
			name: "service error",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetCount", mock.Anything).Return(0, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAttendeeService)
			tt.mockSetup(mockService)

			handler := NewAttendeeHandler(mockService)
			router := setupRouter()
			router.GET("/api/attendees/count", handler.GetCount)

			req, _ := http.NewRequest("GET", "/api/attendees/count", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			if tt.expectedStatus == http.StatusOK {
				var response map[string]int
				json.Unmarshal(w.Body.Bytes(), &response)
				assert.Equal(t, tt.expectedCount, response["count"])
			}
			mockService.AssertExpectations(t)
		})
	}
}

func TestAttendeeHandler_GetAll(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockAttendeeService)
		expectedStatus int
	}{
		{
			name: "successful get all",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetAll", mock.Anything).Return([]*services.Attendee{
					{ID: "1", Name: "John", Email: "john@example.com", Designation: "Developer"},
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetAll", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAttendeeService)
			tt.mockSetup(mockService)

			handler := NewAttendeeHandler(mockService)
			router := setupRouter()
			router.GET("/api/admin/attendees", handler.GetAll)

			req, _ := http.NewRequest("GET", "/api/admin/attendees", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestAttendeeHandler_Delete(t *testing.T) {
	tests := []struct {
		name           string
		attendeeID     string
		mockSetup      func(*MockAttendeeService)
		expectedStatus int
	}{
		{
			name:       "successful delete",
			attendeeID: "test-id",
			mockSetup: func(m *MockAttendeeService) {
				m.On("Delete", mock.Anything, "test-id").Return(nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name:       "service error",
			attendeeID: "test-id",
			mockSetup: func(m *MockAttendeeService) {
				m.On("Delete", mock.Anything, "test-id").Return(assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAttendeeService)
			tt.mockSetup(mockService)

			handler := NewAttendeeHandler(mockService)
			router := setupRouter()
			router.DELETE("/api/admin/attendees/:id", handler.Delete)

			req, _ := http.NewRequest("DELETE", "/api/admin/attendees/"+tt.attendeeID, nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

func TestAttendeeHandler_GetStats(t *testing.T) {
	tests := []struct {
		name           string
		mockSetup      func(*MockAttendeeService)
		expectedStatus int
	}{
		{
			name: "successful stats",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetStatsByDesignation", mock.Anything).Return(map[string]int{
					"Developer": 5,
					"Manager":   3,
				}, nil)
			},
			expectedStatus: http.StatusOK,
		},
		{
			name: "service error",
			mockSetup: func(m *MockAttendeeService) {
				m.On("GetStatsByDesignation", mock.Anything).Return(nil, assert.AnError)
			},
			expectedStatus: http.StatusInternalServerError,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockService := new(MockAttendeeService)
			tt.mockSetup(mockService)

			handler := NewAttendeeHandler(mockService)
			router := setupRouter()
			router.GET("/api/admin/attendees/stats", handler.GetStats)

			req, _ := http.NewRequest("GET", "/api/admin/attendees/stats", nil)
			w := httptest.NewRecorder()

			router.ServeHTTP(w, req)

			assert.Equal(t, tt.expectedStatus, w.Code)
			mockService.AssertExpectations(t)
		})
	}
}

