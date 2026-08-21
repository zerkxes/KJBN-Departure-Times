package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kjbndeparturetimes/models"
)

func newTestLogger() *slog.Logger {
	return slog.New(
		slog.NewTextHandler(
			&bytes.Buffer{},
			&slog.HandlerOptions{
				Level: slog.LevelDebug,
			},
		),
	)
}

func TestArrivalsHandler_MissingLat(t *testing.T) {
	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	expected := "Missing required query parameters: 'lat' and 'lon'"

	if !strings.Contains(rec.Body.String(), expected) {
		t.Errorf(
			"body = %q, want it to contain %q",
			rec.Body.String(),
			expected,
		)
	}
}

func TestArrivalsHandler_MissingLon(t *testing.T) {
	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	expected := "Missing required query parameters: 'lat' and 'lon'"

	if !strings.Contains(rec.Body.String(), expected) {
		t.Errorf(
			"body = %q, want it to contain %q",
			rec.Body.String(),
			expected,
		)
	}
}

func TestArrivalsHandler_MissingBothCoordinates(t *testing.T) {
	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}
}

func TestArrivalsHandler_InvalidLatitude(t *testing.T) {
	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=abc&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	expected := "Invalid 'lat' or 'lon' format"

	if !strings.Contains(rec.Body.String(), expected) {
		t.Errorf(
			"body = %q, want it to contain %q",
			rec.Body.String(),
			expected,
		)
	}
}

func TestArrivalsHandler_InvalidLongitude(t *testing.T) {
	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=abc",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusBadRequest,
		)
	}

	expected := "Invalid 'lat' or 'lon' format"

	if !strings.Contains(rec.Body.String(), expected) {
		t.Errorf(
			"body = %q, want it to contain %q",
			rec.Body.String(),
			expected,
		)
	}
}

func TestArrivalsHandler_DefaultRadius(t *testing.T) {
	original := findNearbyStops

	t.Cleanup(func() {
		findNearbyStops = original
	})

	var (
		gotLat    float64
		gotLon    float64
		gotRadius int
	)

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		gotLat = lat
		gotLon = lon
		gotRadius = radius

		return []models.StopPoint{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if gotLat != 51.5074 {
		t.Errorf(
			"latitude = %v, want %v",
			gotLat,
			51.5074,
		)
	}

	if gotLon != -0.1276 {
		t.Errorf(
			"longitude = %v, want %v",
			gotLon,
			-0.1276,
		)
	}

	if gotRadius != 500 {
		t.Errorf(
			"radius = %d, want %d",
			gotRadius,
			500,
		)
	}

	if rec.Code != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}
}

func TestArrivalsHandler_CustomRadius(t *testing.T) {
	original := findNearbyStops

	t.Cleanup(func() {
		findNearbyStops = original
	})

	var gotRadius int

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		gotRadius = radius

		return []models.StopPoint{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276&radius=1000",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if gotRadius != 1000 {
		t.Errorf(
			"radius = %d, want %d",
			gotRadius,
			1000,
		)
	}
}

func TestArrivalsHandler_InvalidRadiusUsesDefault(t *testing.T) {
	original := findNearbyStops

	t.Cleanup(func() {
		findNearbyStops = original
	})

	var gotRadius int

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		gotRadius = radius

		return []models.StopPoint{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276&radius=invalid",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if gotRadius != 500 {
		t.Errorf(
			"radius = %d, want default %d",
			gotRadius,
			500,
		)
	}
}

func TestArrivalsHandler_FindNearbyStopsError(t *testing.T) {
	original := findNearbyStops

	t.Cleanup(func() {
		findNearbyStops = original
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return nil, errors.New("TfL API unavailable")
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusInternalServerError,
		)
	}

	expected := "Failed to fetch nearby stops: TfL API unavailable"

	if !strings.Contains(rec.Body.String(), expected) {
		t.Errorf(
			"body = %q, want it to contain %q",
			rec.Body.String(),
			expected,
		)
	}
}

func TestArrivalsHandler_EmptyStops(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		t.Fatal("getArrivals should not be called when there are no stops")
		return nil, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if len(response.Stops) != 0 {
		t.Errorf(
			"stops length = %d, want 0",
			len(response.Stops),
		)
	}
}

func TestArrivalsHandler_ReturnsStopAndArrivals(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{
			{
				ID:         "940GZZLUWHI",
				CommonName: "Whitechapel Station",
				Distance:   120.5,
				Lines: []models.Line{
					{
						ID:   "district",
						Name: "District",
					},
				},
			},
		}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		if stopID != "940GZZLUWHI" {
			t.Errorf(
				"stopID = %q, want %q",
				stopID,
				"940GZZLUWHI",
			)
		}

		return []models.Prediction{
			{
				ID:              "prediction-1",
				LineID:          "district",
				LineName:        "District",
				PlatformName:    "Platform 1",
				DestinationName: "Upminster",
				TimeToStation:   120,
				ExpectedArrival: "2026-08-21T18:30:00Z",
			},
			{
				ID:              "prediction-2",
				LineID:          "district",
				LineName:        "District",
				PlatformName:    "Platform 1",
				DestinationName: "Upminster",
				TimeToStation:   300,
				ExpectedArrival: "2026-08-21T18:33:00Z",
			},
		}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}

	if got := rec.Header().Get("Content-Type"); got != "application/json" {
		t.Errorf(
			"Content-Type = %q, want %q",
			got,
			"application/json",
		)
	}

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if response.Latitude != 51.5074 {
		t.Errorf(
			"Latitude = %v, want %v",
			response.Latitude,
			51.5074,
		)
	}

	if response.Longitude != -0.1276 {
		t.Errorf(
			"Longitude = %v, want %v",
			response.Longitude,
			-0.1276,
		)
	}

	if len(response.Stops) != 1 {
		t.Fatalf(
			"Stops length = %d, want 1",
			len(response.Stops),
		)
	}

	stop := response.Stops[0]

	if stop.StopID != "940GZZLUWHI" {
		t.Errorf(
			"StopID = %q, want %q",
			stop.StopID,
			"940GZZLUWHI",
		)
	}

	if stop.StopName != "Whitechapel Station" {
		t.Errorf(
			"StopName = %q, want %q",
			stop.StopName,
			"Whitechapel Station",
		)
	}

	if stop.Distance != 120.5 {
		t.Errorf(
			"Distance = %v, want %v",
			stop.Distance,
			120.5,
		)
	}

	if len(stop.Arrivals) != 2 {
		t.Fatalf(
			"Arrivals length = %d, want 2",
			len(stop.Arrivals),
		)
	}

	if stop.Arrivals[0].ID != "prediction-1" {
		t.Errorf(
			"first arrival ID = %q, want %q",
			stop.Arrivals[0].ID,
			"prediction-1",
		)
	}

	if stop.Arrivals[0].LineName != "District" {
		t.Errorf(
			"first arrival LineName = %q, want %q",
			stop.Arrivals[0].LineName,
			"District",
		)
	}

	if stop.Arrivals[0].DestinationName != "Upminster" {
		t.Errorf(
			"first arrival DestinationName = %q, want %q",
			stop.Arrivals[0].DestinationName,
			"Upminster",
		)
	}
}

func TestArrivalsHandler_LimitsStopsToThree(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{
			{ID: "stop1", CommonName: "Stop 1"},
			{ID: "stop2", CommonName: "Stop 2"},
			{ID: "stop3", CommonName: "Stop 3"},
			{ID: "stop4", CommonName: "Stop 4"},
			{ID: "stop5", CommonName: "Stop 5"},
		}, nil
	}

	var calls int

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		calls++
		return []models.Prediction{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if calls != 3 {
		t.Errorf(
			"getArrivals calls = %d, want 3",
			calls,
		)
	}

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if len(response.Stops) != 3 {
		t.Errorf(
			"stops length = %d, want 3",
			len(response.Stops),
		)
	}
}

func TestArrivalsHandler_LimitsArrivalsToThree(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{
			{
				ID:         "stop1",
				CommonName: "Stop 1",
			},
		}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		return []models.Prediction{
			{},
			{},
			{},
			{},
			{},
		}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if len(response.Stops) != 1 {
		t.Fatalf(
			"stops length = %d, want 1",
			len(response.Stops),
		)
	}

	if len(response.Stops[0].Arrivals) != 3 {
		t.Errorf(
			"arrivals length = %d, want 3",
			len(response.Stops[0].Arrivals),
		)
	}
}

func TestArrivalsHandler_ArrivalsErrorContinues(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{
			{
				ID:         "stop1",
				CommonName: "Stop 1",
			},
			{
				ID:         "stop2",
				CommonName: "Stop 2",
			},
		}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		if stopID == "stop1" {
			return nil, errors.New("arrivals API unavailable")
		}

		return []models.Prediction{
			{
				ID:              "prediction-2",
				LineID:          "piccadilly",
				LineName:        "Piccadilly",
				DestinationName: "Cockfosters",
				TimeToStation:   180,
			},
		}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if len(response.Stops) != 1 {
		t.Fatalf(
			"stops length = %d, want 1",
			len(response.Stops),
		)
	}

	if response.Stops[0].StopID != "stop2" {
		t.Errorf(
			"StopID = %q, want %q",
			response.Stops[0].StopID,
			"stop2",
		)
	}

	if len(response.Stops[0].Arrivals) != 1 {
		t.Errorf(
			"arrivals length = %d, want 1",
			len(response.Stops[0].Arrivals),
		)
	}
}

func TestArrivalsHandler_AllArrivalsFail(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
	})

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		return []models.StopPoint{
			{ID: "stop1", CommonName: "Stop 1"},
			{ID: "stop2", CommonName: "Stop 2"},
		}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		return nil, errors.New("API error")
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusOK,
		)
	}

	var response models.NearbyArrivalsResponse

	if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
		t.Fatalf(
			"failed to decode response: %v",
			err,
		)
	}

	if len(response.Stops) != 0 {
		t.Errorf(
			"stops length = %d, want 0",
			len(response.Stops),
		)
	}
}

func TestArrivalsHandler_PassesAPIKey(t *testing.T) {
	originalFind := findNearbyStops
	originalArrivals := getArrivals
	originalAPIKey := tflAPIKey

	t.Cleanup(func() {
		findNearbyStops = originalFind
		getArrivals = originalArrivals
		tflAPIKey = originalAPIKey
	})

	const expectedAPIKey = "test-api-key"

	tflAPIKey = expectedAPIKey

	var gotFindAPIKey string
	var gotArrivalsAPIKey string

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		gotFindAPIKey = apiKey

		return []models.StopPoint{
			{ID: "stop1"},
		}, nil
	}

	getArrivals = func(
		ctx context.Context,
		stopID string,
		apiKey string,
	) ([]models.Prediction, error) {
		gotArrivalsAPIKey = apiKey

		return []models.Prediction{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)

	if gotFindAPIKey != expectedAPIKey {
		t.Errorf(
			"findNearbyStops API key = %q, want %q",
			gotFindAPIKey,
			expectedAPIKey,
		)
	}

	if gotArrivalsAPIKey != expectedAPIKey {
		t.Errorf(
			"getArrivals API key = %q, want %q",
			gotArrivalsAPIKey,
			expectedAPIKey,
		)
	}
}

func TestArrivalsHandler_PassesContext(t *testing.T) {
	original := findNearbyStops

	t.Cleanup(func() {
		findNearbyStops = original
	})

	type contextKey string

	const key contextKey = "test-key"
	const expectedValue = "test-value"

	findNearbyStops = func(
		ctx context.Context,
		lat float64,
		lon float64,
		radius int,
		apiKey string,
	) ([]models.StopPoint, error) {
		got := ctx.Value(key)

		if got != expectedValue {
			t.Errorf(
				"context value = %v, want %v",
				got,
				expectedValue,
			)
		}

		return []models.StopPoint{}, nil
	}

	logger := newTestLogger()

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops?lat=51.5074&lon=-0.1276",
		nil,
	)

	ctx := context.WithValue(
		req.Context(),
		key,
		expectedValue,
	)

	req = req.WithContext(ctx)

	rec := httptest.NewRecorder()

	ArrivalsHandler(logger, rec, req)
}
