package main

import (
	"context"
	"ride-sharing/services/trip-service/internal/domain"
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
)

func main() {
	// The main function is intentionally left empty as the service is designed to be used as a library.
	ctx := context.Background()
	inmemRepo := repository.NewInMemoryTripRepository()
	svc := service.NewService(inmemRepo)

	fare := &domain.RiderFareModel{
		UserID:            "user123",
		PackageSlug:       "standard",
		TotalPriceInCents: 1500,
	}
	svc.CreateTrip(ctx, *fare)
}
