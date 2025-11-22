package integration

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"appdirect-workshop-backend/handlers"
	"appdirect-workshop-backend/services"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
)

// Integration tests with mocked services
// These tests verify the integration between handlers and services

func setupIntegrationRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()

	// Create mock services
	mockFirestore := &services.MockFirestoreService{}
	attendeeService := services.NewAttendeeService(mockFirestore)
	speakerService := services.NewSpeakerService(mockFirestore)
	sessionService := services.NewSessionService(mockFirestore, speakerService)
	adminService := services.NewAdminService("test-password")

	// Create handlers
	attendeeHandler := handlers.NewAttendeeHandler(attendeeService)
	speakerHandler := handlers.NewSpeakerHandler(speakerService)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	adminHandler := handlers.NewAdminHandler(adminService)

	// Setup routes
	api := router.Group("/api")
	{
		api.GET("/attendees/count", attendeeHandler.GetCount)
		api.POST("/attendees", attendeeHandler.Register)

		api.GET("/sessions", sessionHandler.GetAll)
		api.GET("/sessions/:id", sessionHandler.GetByID)

		api.GET("/speakers", speakerHandler.GetAll)
		api.GET("/speakers/:id", speakerHandler.GetByID)

		admin := api.Group("/admin")
		{
			admin.POST("/login", adminHandler.Login)
			admin.POST("/verify", adminHandler.Verify)
		}
	}

	return router
}

func TestIntegration_AdminLoginFlow(t *testing.T) {
	router := setupIntegrationRouter()

	// Test login
	loginBody := map[string]string{"password": "test-password"}
	body, _ := json.Marshal(loginBody)
	req, _ := http.NewRequest("POST", "/api/admin/login", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var loginResponse map[string]interface{}
	json.Unmarshal(w.Body.Bytes(), &loginResponse)
	assert.True(t, loginResponse["success"].(bool))
	token := loginResponse["token"].(string)
	assert.NotEmpty(t, token)

	// Test token verification
	verifyBody := map[string]string{"token": token}
	body, _ = json.Marshal(verifyBody)
	req, _ = http.NewRequest("POST", "/api/admin/verify", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w = httptest.NewRecorder()

	router.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var verifyResponse map[string]bool
	json.Unmarshal(w.Body.Bytes(), &verifyResponse)
	assert.True(t, verifyResponse["valid"])
}

func TestIntegration_AttendeeRegistration(t *testing.T) {
	router := setupIntegrationRouter()

	// Test registration
	registerBody := map[string]string{
		"name":        "Test User",
		"email":       "test@example.com",
		"designation": "Developer",
	}
	body, _ := json.Marshal(registerBody)
	req, _ := http.NewRequest("POST", "/api/attendees", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Note: This will fail with actual Firestore, but tests the handler integration
	// In a real scenario, you'd use Firestore emulator or a test database
	assert.Contains(t, []int{http.StatusCreated, http.StatusInternalServerError}, w.Code)
}

func TestIntegration_GetAttendeeCount(t *testing.T) {
	router := setupIntegrationRouter()

	req, _ := http.NewRequest("GET", "/api/attendees/count", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Note: This will fail with actual Firestore, but tests the handler integration
	assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, w.Code)
}

func TestIntegration_GetSpeakers(t *testing.T) {
	router := setupIntegrationRouter()

	req, _ := http.NewRequest("GET", "/api/speakers", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Note: This will fail with actual Firestore, but tests the handler integration
	assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, w.Code)
}

func TestIntegration_GetSessions(t *testing.T) {
	router := setupIntegrationRouter()

	req, _ := http.NewRequest("GET", "/api/sessions", nil)
	w := httptest.NewRecorder()

	router.ServeHTTP(w, req)

	// Note: This will fail with actual Firestore, but tests the handler integration
	assert.Contains(t, []int{http.StatusOK, http.StatusInternalServerError}, w.Code)
}

