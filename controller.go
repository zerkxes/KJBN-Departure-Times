package main

import (
	"encoding/json"
	"fmt"
	"kjbndeparturetimes/models"
	"net/http"
	"strconv"
)

func ArrivalsHandler(w http.ResponseWriter, r *http.Request) {
	query := r.URL.Query()

	latStr := query.Get("lat")
	lonStr := query.Get("lon")

	if latStr == "" || lonStr == "" {
		http.Error(w, "Missing required query parameters: 'lat' and 'lon'", http.StatusBadRequest)
		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)
	if err1 != nil || err2 != nil {
		http.Error(w, "Invalid 'lat' or 'lon' format", http.StatusBadRequest)
		return
	}

	radius := 500 // default radius in meters
	if rStr := query.Get("radius"); rStr != "" {
		if parsedR, err := strconv.Atoi(rStr); err == nil {
			radius = parsedR
		}
	}

	stops, err := FindNearbyStops(lat, lon, radius, tflAPIKey)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to fetch nearby stops: %v", err), http.StatusInternalServerError)
		return
	}

	// Limit to top 3 closest stops
	limit := 3
	if len(stops) < limit {
		limit = len(stops)
	}

	var responseData models.NearbyArrivalsResponse
	responseData.Latitude = lat
	responseData.Longitude = lon
	responseData.Stops = []models.StopArrivals{}

	for i := 0; i < limit; i++ {
		stop := stops[i]
		predictions, err := GetArrivals(stop.ID, tflAPIKey)

		if err != nil {
			// Skip or log error for individual stop failure, continue others
			continue
		}

		// Limit arrivals per stop to 3
		predLimit := 3
		if len(predictions) < predLimit {
			predLimit = len(predictions)
		}

		responseData.Stops = append(responseData.Stops, models.StopArrivals{
			StopID:   stop.ID,
			StopName: stop.CommonName,
			Distance: stop.Distance,
			Arrivals: predictions[:predLimit],
		})
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(responseData)
}
