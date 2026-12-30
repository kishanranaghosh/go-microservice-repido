package repository

import "ride-sharing/services/trip-service/internal/domain"

type InMemoryTripRepository struct {
	trips     map[string]*domain.TripModel
	rideFares map[string]*domain.RiderFareModel
}

func NewInMemoryTripRepository() *InMemoryTripRepository {
	return &InMemoryTripRepository{
		trips:     make(map[string]*domain.TripModel),
		rideFares: make(map[string]*domain.RiderFareModel),
	}
}
