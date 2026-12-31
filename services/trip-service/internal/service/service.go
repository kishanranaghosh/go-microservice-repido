package service

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type service struct {
	repo domain.TripRepository
}

func NewService(repo domain.TripRepository) *service {
	return &service{
		repo: repo,
	}
}

func (s *service) CreateTrip(ctx context.Context, fare domain.RiderFareModel) (*domain.TripModel, error) {
	t := &domain.TripModel{
		ID:        primitive.NewObjectID(),
		UserID:    fare.UserID,
		Status:    "created",
		RiderFare: &fare,
	}

	return s.repo.CreateTrip(ctx, *t)
}

func (s *service) GetTripByID(ctx context.Context, id primitive.ObjectID) (*domain.TripModel, error) {
	return s.repo.GetTripByID(id)
}

func (s *service) UpdateTripStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	return s.repo.UpdateTripStatus(id, status)
}
