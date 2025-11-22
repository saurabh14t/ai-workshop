package services

import (
	"context"
	"time"
)

type Attendee struct {
	ID          string    `json:"id" firestore:"-"`
	Name        string    `json:"name" firestore:"name"`
	Email       string    `json:"email" firestore:"email"`
	Designation string    `json:"designation" firestore:"designation"`
	CreatedAt   time.Time `json:"createdAt" firestore:"createdAt"`
}

type AttendeeService struct {
	firestore FirestoreInterface
}

func NewAttendeeService(fs FirestoreInterface) *AttendeeService {
	return &AttendeeService{firestore: fs}
}

func (s *AttendeeService) Create(ctx context.Context, attendee *Attendee) (*Attendee, error) {
	attendee.CreatedAt = time.Now()
	docRef, _, err := s.firestore.GetCollection(ctx).Doc("attendees").Collection("list").Add(ctx, attendee)
	if err != nil {
		return nil, err
	}
	attendee.ID = docRef.ID
	return attendee, nil
}

func (s *AttendeeService) GetAll(ctx context.Context) ([]*Attendee, error) {
	docs, err := s.firestore.GetCollection(ctx).Doc("attendees").Collection("list").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	attendees := make([]*Attendee, 0, len(docs))
	for _, doc := range docs {
		var attendee Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		attendee.ID = doc.Ref.ID
		attendees = append(attendees, &attendee)
	}

	return attendees, nil
}

func (s *AttendeeService) GetCount(ctx context.Context) (int, error) {
	docs, err := s.firestore.GetCollection(ctx).Doc("attendees").Collection("list").Documents(ctx).GetAll()
	if err != nil {
		return 0, err
	}
	return len(docs), nil
}

func (s *AttendeeService) Delete(ctx context.Context, id string) error {
	_, err := s.firestore.GetCollection(ctx).Doc("attendees").Collection("list").Doc(id).Delete(ctx)
	return err
}

func (s *AttendeeService) GetStatsByDesignation(ctx context.Context) (map[string]int, error) {
	docs, err := s.firestore.GetCollection(ctx).Doc("attendees").Collection("list").Documents(ctx).GetAll()
	if err != nil {
		return nil, err
	}

	stats := make(map[string]int)
	for _, doc := range docs {
		var attendee Attendee
		if err := doc.DataTo(&attendee); err != nil {
			continue
		}
		stats[attendee.Designation]++
	}

	return stats, nil
}

