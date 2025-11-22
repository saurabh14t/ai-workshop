package services

import (
	"context"

	"cloud.google.com/go/firestore"
)

// MockFirestoreService is a mock implementation of FirestoreService for testing
type MockFirestoreService struct {
	GetCollectionFunc func(ctx context.Context) *firestore.CollectionRef
	CloseFunc         func() error
}

func (m *MockFirestoreService) GetCollection(ctx context.Context) *firestore.CollectionRef {
	if m.GetCollectionFunc != nil {
		return m.GetCollectionFunc(ctx)
	}
	return nil
}

func (m *MockFirestoreService) Close() error {
	if m.CloseFunc != nil {
		return m.CloseFunc()
	}
	return nil
}

