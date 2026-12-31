package main

import (
	"ride-sharing/services/trip-service/internal/infrastructure/repository"
	"ride-sharing/services/trip-service/internal/service"
)

func main() {
	// The main function is intentionally left empty as the service is designed to be used as a library.
	inmemRepo := repository.NewInMemoryTripRepository()
	svc := service.NewService(inmemRepo)

	
}
