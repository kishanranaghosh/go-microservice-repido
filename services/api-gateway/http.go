package main

import (
	"encoding/json"
	"log"
	"net/http"
	"ride-sharing/shared/contracts"
	"ride-sharing/shared/types"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {

	var requestBody PreviewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	defer r.Body.Close()
	// validate the request body
	if requestBody.UserID == "" || requestBody.Pickup == (types.Coordinate{}) || requestBody.Destination == (types.Coordinate{}) {
		http.Error(w, "Missing required fields", http.StatusBadRequest)
		return
	}
	log.Println("Received trip preview request:", requestBody)

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	res := contracts.APIResponse{
		Data: map[string]string{"message": "Trip preview request received"},
	}
	err := writeJSONResponse(w, http.StatusOK, res)
	if err != nil {
		log.Printf("Failed to write JSON response: %v", err)
		http.Error(w, "Failed to write JSON response", http.StatusInternalServerError)
		return
	}
	// err := json.NewDecoder(r.Body).Decode(&requestBody)
	// Handle the trip preview request here
}
