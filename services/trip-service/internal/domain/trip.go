package domain

import (
	"context"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type TripModel struct {
	ID        primitive.ObjectID
	UserID    string         `json:"user_id"`
	Status    string         `json:"status"`
	RiderFare *RiderFareModel `json:"rider_fare"`
}

type TripRepository interface {
	CreateTrip(ctx context.Context, trip TripModel) (*TripModel, error)
	GetTripByID(id primitive.ObjectID) (*TripModel, error)
	UpdateTripStatus(id primitive.ObjectID, status string) error
}

type TripService interface {
	CreateTrip(ctx context.Context, trip TripModel) (*TripModel, error)
	GetTripByID(id primitive.ObjectID) (*TripModel, error)
	UpdateTripStatus(id primitive.ObjectID, status string) error
}
