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

func (s *service) CreateTrip(ctx context.Context, trip domain.TripModel) (*domain.TripModel, error) {
	return s.repo.CreateTrip(ctx, trip)
}

func (s *service) GetTripByID(ctx context.Context, id primitive.ObjectID) (*domain.TripModel, error) {
	return s.repo.GetTripByID(id)
}

func (s *service) UpdateTripStatus(ctx context.Context, id primitive.ObjectID, status string) error {
	return s.repo.UpdateTripStatus(id, status)
}
