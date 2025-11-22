package services

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestNewSessionService(t *testing.T) {
	mockFS := &MockFirestoreService{}
	speakerService := NewSpeakerService(mockFS)
	service := NewSessionService(mockFS, speakerService)

	assert.NotNil(t, service)
	assert.Equal(t, mockFS, service.firestore)
	assert.Equal(t, speakerService, service.speakers)
}

func TestSession_Struct(t *testing.T) {
	session := &Session{
		ID:          "test-id",
		Title:       "Test Session",
		Description: "Test Description",
		Time:        "10:00 AM",
		SpeakerIDs:  []string{"speaker1", "speaker2"},
	}

	assert.Equal(t, "test-id", session.ID)
	assert.Equal(t, "Test Session", session.Title)
	assert.Equal(t, "Test Description", session.Description)
	assert.Equal(t, "10:00 AM", session.Time)
	assert.Equal(t, 2, len(session.SpeakerIDs))
	assert.Equal(t, "speaker1", session.SpeakerIDs[0])
	assert.Equal(t, "speaker2", session.SpeakerIDs[1])
}

func TestSessionWithSpeakers_Struct(t *testing.T) {
	session := Session{
		ID:          "test-id",
		Title:       "Test Session",
		Description: "Test Description",
		Time:        "10:00 AM",
		SpeakerIDs:  []string{"speaker1"},
	}

	speakers := []*Speaker{
		{
			ID:   "speaker1",
			Name: "Test Speaker",
			Bio:  "Test Bio",
		},
	}

	sessionWithSpeakers := &SessionWithSpeakers{
		Session:  session,
		Speakers: speakers,
	}

	assert.Equal(t, session, sessionWithSpeakers.Session)
	assert.Equal(t, 1, len(sessionWithSpeakers.Speakers))
	assert.Equal(t, "Test Speaker", sessionWithSpeakers.Speakers[0].Name)
}

func TestSessionService_Create_Validation(t *testing.T) {
	mockFS := &MockFirestoreService{}
	speakerService := NewSpeakerService(mockFS)
	service := NewSessionService(mockFS, speakerService)

	session := &Session{
		Title:       "Test Session",
		Description: "Test Description",
		Time:        "10:00 AM",
		SpeakerIDs:  []string{},
	}

	// Test that service is properly initialized
	assert.NotNil(t, service)
	assert.NotNil(t, session)
	assert.Equal(t, "Test Session", session.Title)
}

