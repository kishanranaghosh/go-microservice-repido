package repository

import (
	"context"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"ride-sharing/services/trip-service/internal/domain"
)

type InMemoryTripRepository struct {
	trips     map[string]*domain.TripModel
	rideFares map[string]*domain.RiderFareModel
}

// GetTripByID implements [domain.TripRepository].
func (r *InMemoryTripRepository) GetTripByID(id primitive.ObjectID) (*domain.TripModel, error) {
	panic("unimplemented")
}

// UpdateTripStatus implements [domain.TripRepository].
func (r *InMemoryTripRepository) UpdateTripStatus(id primitive.ObjectID, status string) error {
	panic("unimplemented")
}

func NewInMemoryTripRepository() *InMemoryTripRepository {
	return &InMemoryTripRepository{
		trips:     make(map[string]*domain.TripModel),
		rideFares: make(map[string]*domain.RiderFareModel),
	}
}

func (r *InMemoryTripRepository) CreateTrip(ctx context.Context, trip domain.TripModel) (*domain.TripModel, error) {
	r.trips[trip.ID.Hex()] = &trip
	return &trip, nil
}
