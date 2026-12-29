package repository

import "ride-sharing/services/trip-service/internal/domain"

type InMemoryTripRepository struct {
	trips map[string]*domain.TripModel
}
