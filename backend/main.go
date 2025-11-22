package main

import (
	"context"
	"log"
	"os"

	"appdirect-workshop-backend/handlers"
	"appdirect-workshop-backend/middleware"
	"appdirect-workshop-backend/services"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// Load environment variables
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// For Cloud Run, credentials path can be empty (uses ADC)
	// For local development, use FIREBASE_CREDENTIALS_PATH or default
	firebaseCredsPath := os.Getenv("FIREBASE_CREDENTIALS_PATH")
	// Only set default if not on Cloud Run (check for Cloud Run environment)
	if firebaseCredsPath == "" && os.Getenv("K_SERVICE") == "" {
		firebaseCredsPath = "./firebase-credentials.json"
	}

	subcollectionID := os.Getenv("FIRESTORE_SUBCOLLECTION_ID")
	if subcollectionID == "" {
		subcollectionID = "workshop_2024"
	}

	adminPassword := os.Getenv("ADMIN_PASSWORD")
	if adminPassword == "" {
		log.Fatal("ADMIN_PASSWORD environment variable is required")
	}

	// Initialize Firestore service
	ctx := context.Background()
	firestoreService, err := services.NewFirestoreService(ctx, firebaseCredsPath, subcollectionID)
	if err != nil {
		log.Fatalf("Failed to initialize Firestore: %v", err)
	}

	// Initialize services
	attendeeService := services.NewAttendeeService(firestoreService)
	speakerService := services.NewSpeakerService(firestoreService)
	sessionService := services.NewSessionService(firestoreService, speakerService)
	adminService := services.NewAdminService(adminPassword)

	// Initialize handlers
	attendeeHandler := handlers.NewAttendeeHandler(attendeeService)
	speakerHandler := handlers.NewSpeakerHandler(speakerService)
	sessionHandler := handlers.NewSessionHandler(sessionService)
	adminHandler := handlers.NewAdminHandler(adminService)

	// Setup router
	router := gin.Default()

	// CORS configuration
	config := cors.DefaultConfig()
	config.AllowOrigins = []string{"*"}
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"Origin", "Content-Type", "Authorization"}
	router.Use(cors.New(config))

	// API routes
	api := router.Group("/api")
	{
		// Public routes
		api.GET("/attendees/count", attendeeHandler.GetCount)
		api.POST("/attendees", attendeeHandler.Register)

		api.GET("/sessions", sessionHandler.GetAll)
		api.GET("/sessions/:id", sessionHandler.GetByID)

		api.GET("/speakers", speakerHandler.GetAll)
		api.GET("/speakers/:id", speakerHandler.GetByID)

		// Admin routes
		admin := api.Group("/admin")
		{
			admin.POST("/login", adminHandler.Login)
			admin.POST("/verify", adminHandler.Verify)

			adminProtected := admin.Group("")
			adminProtected.Use(middleware.AdminAuth())
			{
				adminProtected.GET("/attendees", attendeeHandler.GetAll)
				adminProtected.DELETE("/attendees/:id", attendeeHandler.Delete)
				adminProtected.GET("/attendees/stats", attendeeHandler.GetStats)

				adminProtected.POST("/speakers", speakerHandler.Create)
				adminProtected.PUT("/speakers/:id", speakerHandler.Update)
				adminProtected.DELETE("/speakers/:id", speakerHandler.Delete)

				adminProtected.POST("/sessions", sessionHandler.Create)
				adminProtected.PUT("/sessions/:id", sessionHandler.Update)
				adminProtected.DELETE("/sessions/:id", sessionHandler.Delete)
			}
		}
	}

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	// For Cloud Run, backend runs on internal port, nginx handles external port
	backendPort := os.Getenv("BACKEND_PORT")
	if backendPort == "" {
		backendPort = port
	}

	log.Printf("Server starting on port %s", backendPort)
	if err := router.Run(":" + backendPort); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}

