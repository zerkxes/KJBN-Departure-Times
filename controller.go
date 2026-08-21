package main

import (
	"encoding/json"
	"fmt"
	"kjbndeparturetimes/models"
	"log/slog"
	"net/http"
	"strconv"
)

var (
	findNearbyStops = FindNearbyStops
	getArrivals     = GetArrivals
)

func ArrivalsHandler(logger *slog.Logger, w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	query := r.URL.Query()

	latStr := query.Get("lat")
	lonStr := query.Get("lon")

	if latStr == "" || lonStr == "" {
		logger.WarnContext(
			ctx,
			"missing required query parameters",
			slog.String("path", r.URL.Path),
		)

		http.Error(
			w,
			"Missing required query parameters: 'lat' and 'lon'",
			http.StatusBadRequest,
		)

		return
	}

	lat, err1 := strconv.ParseFloat(latStr, 64)
	lon, err2 := strconv.ParseFloat(lonStr, 64)

	if err1 != nil || err2 != nil {
		logger.WarnContext(
			ctx,
			"invalid coordinates",
			slog.String("lat", latStr),
			slog.String("lon", lonStr),
		)

		http.Error(
			w,
			"Invalid 'lat' or 'lon' format",
			http.StatusBadRequest,
		)

		return
	}

	radius := 500

	if radiusStr := query.Get("radius"); radiusStr != "" {
		parsedRadius, err := strconv.Atoi(radiusStr)
		if err != nil {
			logger.WarnContext(
				ctx,
				"invalid radius, using default",
				slog.String("radius", radiusStr),
				slog.Any("error", err),
			)
		} else {
			radius = parsedRadius
		}
	}

	stops, err := findNearbyStops(
		ctx,
		lat,
		lon,
		radius,
		tflAPIKey,
	)
	if err != nil {
		logger.ErrorContext(
			ctx,
			"failed to fetch nearby stops",
			slog.Float64("latitude", lat),
			slog.Float64("longitude", lon),
			slog.Int("radius", radius),
			slog.Any("error", err),
		)

		http.Error(
			w,
			fmt.Sprintf("Failed to fetch nearby stops: %v", err),
			http.StatusInternalServerError,
		)

		return
	}

	limit := 3
	if len(stops) < limit {
		limit = len(stops)
	}

	responseData := models.NearbyArrivalsResponse{
		Latitude:  lat,
		Longitude: lon,
		Stops:     []models.StopArrivals{},
	}

	for i := 0; i < limit; i++ {
		stop := stops[i]

		predictions, err := getArrivals(
			ctx,
			stop.ID,
			tflAPIKey,
		)
		if err != nil {
			logger.ErrorContext(
				ctx,
				"failed to fetch arrivals",
				slog.String("stop_id", stop.ID),
				slog.Any("error", err),
			)

			// Continue processing the remaining stops.
			continue
		}

		predLimit := 3
		if len(predictions) < predLimit {
			predLimit = len(predictions)
		}

		responseData.Stops = append(
			responseData.Stops,
			models.StopArrivals{
				StopID:   stop.ID,
				StopName: stop.CommonName,
				Distance: stop.Distance,
				Arrivals: predictions[:predLimit],
			},
		)
	}

	w.Header().Set("Content-Type", "application/json")

	if err := json.NewEncoder(w).Encode(responseData); err != nil {
		logger.ErrorContext(
			ctx,
			"failed to encode arrivals response",
			slog.Any("error", err),
		)
	}
}
