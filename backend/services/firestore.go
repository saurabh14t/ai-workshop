package services

import (
	"context"
	"encoding/json"
	"log"
	"os"

	"cloud.google.com/go/firestore"
	"google.golang.org/api/option"
)

// FirestoreInterface defines the interface for Firestore operations
type FirestoreInterface interface {
	GetCollection(ctx context.Context) *firestore.CollectionRef
	Close() error
}

type FirestoreService struct {
	client         *firestore.Client
	subcollectionID string
}

func NewFirestoreService(ctx context.Context, credentialsPath, subcollectionID string) (*FirestoreService, error) {
	// Get project ID from environment variable (required for Cloud Run)
	projectID := os.Getenv("GOOGLE_PROJECT_ID")
	if projectID == "" {
		// Try to read from credentials file if provided (for local development)
		if credentialsPath != "" {
			creds, err := os.ReadFile(credentialsPath)
			if err == nil {
				// Parse credentials to get project ID
				var credsJSON map[string]interface{}
				if err := json.Unmarshal(creds, &credsJSON); err == nil {
					if pid, ok := credsJSON["project_id"].(string); ok {
						projectID = pid
					}
				}
			}
		}
		
		if projectID == "" {
			log.Fatal("GOOGLE_PROJECT_ID environment variable is required")
		}
	}

	var client *firestore.Client
	var err error

	// Check if running on Cloud Run (no credentials file needed, uses Application Default Credentials)
	if credentialsPath == "" || os.Getenv("GOOGLE_APPLICATION_CREDENTIALS") == "" {
		// Use Application Default Credentials (ADC) for Cloud Run
		// This works automatically on Cloud Run, GCE, App Engine, etc.
		client, err = firestore.NewClient(ctx, projectID)
		if err != nil {
			return nil, err
		}
	} else {
		// Use credentials file for local development
		creds, err := os.ReadFile(credentialsPath)
		if err != nil {
			return nil, err
		}
		client, err = firestore.NewClient(ctx, projectID, option.WithCredentialsJSON(creds))
		if err != nil {
			return nil, err
		}
	}

	return &FirestoreService{
		client:         client,
		subcollectionID: subcollectionID,
	}, nil
}

func (fs *FirestoreService) GetCollection(ctx context.Context) *firestore.CollectionRef {
	return fs.client.Collection(fs.subcollectionID)
}

func (fs *FirestoreService) Close() error {
	return fs.client.Close()
}

