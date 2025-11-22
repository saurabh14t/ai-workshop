package services

import (
	"context"

	"cloud.google.com/go/firestore"
)

type Speaker struct {
	ID         string `json:"id" firestore:"-"`
	Name       string `json:"name" firestore:"name"`
	Bio        string `json:"bio" firestore:"bio"`
	ImageURL   string `json:"imageUrl,omitempty" firestore:"imageUrl,omitempty"`
	LinkedInURL string `json:"linkedinUrl,omitempty" firestore:"linkedinUrl,omitempty"`
}

type SpeakerService struct {
	firestore FirestoreInterface
}

func NewSpeakerService(fs FirestoreInterface) *SpeakerService {
	return &SpeakerService{firestore: fs}
}

func (s *SpeakerService) Create(ctx context.Context, speaker *Speaker) (*Speaker, error) {
	docRef, _, err := s.firestore.GetCollection(ctx).Doc("speakers").Collection("list").Add(ctx, speaker)
	if err != nil {
		return nil, err
	}
	speaker.ID = docRef.ID
	return speaker, nil
}

func (s *SpeakerService) GetAll(ctx context.Context) ([]*Speaker, error) {
	docs, err := s.firestore.GetCollection(ctx).Doc("speakers").Collection("list").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	speakers := make([]*Speaker, 0, len(docs))
	for _, doc := range docs {
		var speaker Speaker
		if err := doc.DataTo(&speaker); err != nil {
			continue
		}
		speaker.ID = doc.Ref.ID
		speakers = append(speakers, &speaker)
	}

	return speakers, nil
}

func (s *SpeakerService) GetByID(ctx context.Context, id string) (*Speaker, error) {
	doc, err := s.firestore.GetCollection(ctx).Doc("speakers").Collection("list").Doc(id).Get(ctx)
	if err != nil {
		return nil, err
	}

	var speaker Speaker
	if err := doc.DataTo(&speaker); err != nil {
		return nil, err
	}
	speaker.ID = doc.Ref.ID
	return &speaker, nil
}

func (s *SpeakerService) Update(ctx context.Context, id string, updates map[string]interface{}) (*Speaker, error) {
	_, err := s.firestore.GetCollection(ctx).Doc("speakers").Collection("list").Doc(id).Set(ctx, updates, firestore.MergeAll)
	if err != nil {
		return nil, err
	}
	return s.GetByID(ctx, id)
}

func (s *SpeakerService) Delete(ctx context.Context, id string) error {
	_, err := s.firestore.GetCollection(ctx).Doc("speakers").Collection("list").Doc(id).Delete(ctx)
	return err
}

