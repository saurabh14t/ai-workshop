package services

import (
	"context"

	"cloud.google.com/go/firestore"
)

type Session struct {
	ID          string   `json:"id" firestore:"-"`
	Title       string   `json:"title" firestore:"title"`
	Description string   `json:"description" firestore:"description"`
	Time        string   `json:"time" firestore:"time"`
	SpeakerIDs  []string `json:"speakerIds" firestore:"speakerIds"`
}

type SessionWithSpeakers struct {
	Session
	Speakers []*Speaker `json:"speakers"`
}

type SessionService struct {
	firestore FirestoreInterface
	speakers  *SpeakerService
}

func NewSessionService(fs FirestoreInterface, speakerService *SpeakerService) *SessionService {
	return &SessionService{
		firestore: fs,
		speakers:  speakerService,
	}
}

func (s *SessionService) Create(ctx context.Context, session *Session) (*Session, error) {
	docRef, _, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Add(ctx, session)
	if err != nil {
		return nil, err
	}
	session.ID = docRef.ID
	return session, nil
}

func (s *SessionService) GetAll(ctx context.Context) ([]*SessionWithSpeakers, error) {
	docs, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	sessions := make([]*SessionWithSpeakers, 0, len(docs))
	for _, doc := range docs {
		var session Session
		if err := doc.DataTo(&session); err != nil {
			continue
		}
		session.ID = doc.Ref.ID

		// Fetch speakers
		speakers := make([]*Speaker, 0)
		for _, speakerID := range session.SpeakerIDs {
			speaker, err := s.speakers.GetByID(ctx, speakerID)
			if err == nil {
				speakers = append(speakers, speaker)
			}
		}

		sessions = append(sessions, &SessionWithSpeakers{
			Session:  session,
			Speakers: speakers,
		})
	}

	return sessions, nil
}

func (s *SessionService) GetByID(ctx context.Context, id string) (*SessionWithSpeakers, error) {
	doc, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := doc.DataTo(&session); err != nil {
		return nil, err
	}
	session.ID = doc.Ref.ID

	// Fetch speakers
	speakers := make([]*Speaker, 0)
	for _, speakerID := range session.SpeakerIDs {
		speaker, err := s.speakers.GetByID(ctx, speakerID)
		if err == nil {
			speakers = append(speakers, speaker)
		}
	}

	return &SessionWithSpeakers{
		Session:  session,
		Speakers: speakers,
	}, nil
}

func (s *SessionService) Update(ctx context.Context, id string, updates map[string]interface{}) (*Session, error) {
	_, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Doc(id).Set(ctx, updates, firestore.MergeAll)
	if err != nil {
		return nil, err
	}

	doc, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var session Session
	if err := doc.DataTo(&session); err != nil {
		return nil, err
	}
	session.ID = doc.Ref.ID
	return &session, nil
}

func (s *SessionService) Delete(ctx context.Context, id string) error {
	_, err := s.firestore.GetCollection(ctx).Doc("sessions").Collection("list").Doc(id).Delete(ctx)
	return err
}

