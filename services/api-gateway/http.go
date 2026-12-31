package main

import (
	"encoding/json"
	"log"
	"net/http"
)

func handleTripPreview(w http.ResponseWriter, r *http.Request) {

	var requestBody PreviewTripRequest

	if err := json.NewDecoder(r.Body).Decode(&requestBody); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}
	log.Default().Println("Received trip preview request:", requestBody)
	// err := json.NewDecoder(r.Body).Decode(&requestBody)
	// Handle the trip preview request here
}
