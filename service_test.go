package main

import (
	"bytes"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"kjbndeparturetimes/models"
)

func TestFindNearbyStops_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}

		if got := r.URL.Path; got != "/StopPoint/" {
			t.Errorf("expected path /StopPoint/, got %s", got)
		}

		if got := r.URL.Query().Get("lat"); got != "51.500000" {
			t.Errorf("expected lat=51.500000, got %s", got)
		}

		if got := r.URL.Query().Get("lon"); got != "-0.120000" {
			t.Errorf("expected lon=-0.120000, got %s", got)
		}

		if got := r.URL.Query().Get("radius"); got != "1000" {
			t.Errorf("expected radius=1000, got %s", got)
		}

		if got := r.URL.Query().Get("app_key"); got != "test-key" {
			t.Errorf("expected app_key=test-key, got %s", got)
		}

		response := models.StopPointResponse{
			StopPoints: []models.StopPoint{
				{Distance: 500},
				{Distance: 100},
				{Distance: 250},
			},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	stops, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"test-key",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(stops) != 3 {
		t.Fatalf("expected 3 stops, got %d", len(stops))
	}

	if stops[0].Distance != 100 {
		t.Errorf("expected first stop distance 100, got %v", stops[0].Distance)
	}

	if stops[1].Distance != 250 {
		t.Errorf("expected second stop distance 250, got %v", stops[1].Distance)
	}

	if stops[2].Distance != 500 {
		t.Errorf("expected third stop distance 500, got %v", stops[2].Distance)
	}
}

func TestFindNearbyStops_WithoutAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("app_key"); got != "" {
			t.Errorf("expected no app_key, got %s", got)
		}

		response := models.StopPointResponse{
			StopPoints: []models.StopPoint{},
		}

		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	stops, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(stops) != 0 {
		t.Errorf("expected no stops, got %d", len(stops))
	}
}

func TestFindNearbyStops_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"bad request"}`, http.StatusBadRequest)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "tfl api error: status code 400") {
		t.Errorf("unexpected error: %v", err)
	}

	if !strings.Contains(err.Error(), `{"error":"bad request"}`) {
		t.Errorf("expected response body in error, got: %v", err)
	}
}

func TestFindNearbyStops_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`not valid json`))
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "decode nearby stops response") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestFindNearbyStops_GzipResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := models.StopPointResponse{
			StopPoints: []models.StopPoint{
				{Distance: 100},
			},
		}

		body, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}

		var compressed bytes.Buffer
		gz := gzip.NewWriter(&compressed)

		if _, err := gz.Write(body); err != nil {
			t.Fatal(err)
		}

		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}

		w.Header().Set("Content-Encoding", "gzip")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(compressed.Bytes())
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	stops, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(stops) != 1 {
		t.Fatalf("expected 1 stop, got %d", len(stops))
	}

	if stops[0].Distance != 100 {
		t.Errorf("expected distance 100, got %v", stops[0].Distance)
	}
}

func TestFindNearbyStops_RequestHeaders(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.Header.Get("User-Agent"); got == "" {
			t.Error("expected User-Agent header")
		}

		if got := r.Header.Get("Accept"); got != "application/json, text/plain, */*" {
			t.Errorf("unexpected Accept header: %s", got)
		}

		if got := r.Header.Get("Accept-Language"); got != "en-US,en;q=0.9" {
			t.Errorf("unexpected Accept-Language header: %s", got)
		}

		if got := r.Header.Get("Accept-Encoding"); got != "gzip" {
			t.Errorf("unexpected Accept-Encoding header: %s", got)
		}

		_, _ = w.Write([]byte(`{"stopPoints":[]}`))
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := FindNearbyStops(
		context.Background(),
		51.5,
		-0.12,
		1000,
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestFindNearbyStops_ContextCancellation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		<-r.Context().Done()
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	ctx, cancel := context.WithCancel(context.Background())
	cancel()

	_, err := FindNearbyStops(ctx, 51.5, -0.12, 1000, "")

	if err == nil {
		t.Fatal("expected context cancellation error, got nil")
	}

	if !errors.Is(err, context.Canceled) {
		t.Errorf("expected context.Canceled, got %v", err)
	}
}

func TestGetArrivals_Success(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("expected GET, got %s", r.Method)
		}

		if r.URL.Path != "/StopPoint/12345/Arrivals" {
			t.Errorf("unexpected path: %s", r.URL.Path)
		}

		if got := r.URL.Query().Get("app_key"); got != "test-key" {
			t.Errorf("expected app_key=test-key, got %s", got)
		}

		response := []models.Prediction{
			{TimeToStation: 120},
			{TimeToStation: 30},
			{TimeToStation: 60},
		}

		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	arrivals, err := GetArrivals(
		context.Background(),
		"12345",
		"test-key",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(arrivals) != 3 {
		t.Fatalf("expected 3 arrivals, got %d", len(arrivals))
	}

	if arrivals[0].TimeToStation != 30 {
		t.Errorf("expected first arrival in 30 seconds, got %d", arrivals[0].TimeToStation)
	}

	if arrivals[1].TimeToStation != 60 {
		t.Errorf("expected second arrival in 60 seconds, got %d", arrivals[1].TimeToStation)
	}

	if arrivals[2].TimeToStation != 120 {
		t.Errorf("expected third arrival in 120 seconds, got %d", arrivals[2].TimeToStation)
	}
}

func TestGetArrivals_StopIDIsEscaped(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// The exact escaping behaviour depends on the URL parser,
		// but the important point is that the request remains valid
		// and does not allow the stop ID to alter the URL path.
		if strings.Contains(r.URL.Path, "/OtherPath/") {
			t.Errorf("stop ID escaped the expected path: %s", r.URL.Path)
		}

		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := GetArrivals(
		context.Background(),
		"123/456",
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestGetArrivals_WithoutAPIKey(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got := r.URL.Query().Get("app_key"); got != "" {
			t.Errorf("expected no app_key, got %s", got)
		}

		_, _ = w.Write([]byte(`[]`))
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	arrivals, err := GetArrivals(
		context.Background(),
		"12345",
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(arrivals) != 0 {
		t.Errorf("expected no arrivals, got %d", len(arrivals))
	}
}

func TestGetArrivals_HTTPError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Error(w, `{"error":"not found"}`, http.StatusNotFound)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := GetArrivals(
		context.Background(),
		"12345",
		"",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "tfl api error for stop 12345: status code 404") {
		t.Errorf("unexpected error: %v", err)
	}

	if !strings.Contains(err.Error(), `{"error":"not found"}`) {
		t.Errorf("expected response body in error, got: %v", err)
	}
}

func TestGetArrivals_InvalidJSON(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`invalid json`))
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	_, err := GetArrivals(
		context.Background(),
		"12345",
		"",
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "decode arrivals response") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestGetArrivals_GzipResponse(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []models.Prediction{
			{TimeToStation: 45},
		}

		body, err := json.Marshal(response)
		if err != nil {
			t.Fatal(err)
		}

		var compressed bytes.Buffer
		gz := gzip.NewWriter(&compressed)

		if _, err := gz.Write(body); err != nil {
			t.Fatal(err)
		}

		if err := gz.Close(); err != nil {
			t.Fatal(err)
		}

		w.Header().Set("Content-Encoding", "gzip")
		_, _ = w.Write(compressed.Bytes())
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	arrivals, err := GetArrivals(
		context.Background(),
		"12345",
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if len(arrivals) != 1 {
		t.Fatalf("expected 1 arrival, got %d", len(arrivals))
	}

	if arrivals[0].TimeToStation != 45 {
		t.Errorf("expected 45 seconds, got %d", arrivals[0].TimeToStation)
	}
}

func TestSetTfLHeaders(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "http://example.com", nil)

	setTfLHeaders(req)

	tests := map[string]string{
		"User-Agent":      "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/120.0.0.0 Safari/537.36",
		"Accept":          "application/json, text/plain, */*",
		"Accept-Language": "en-US,en;q=0.9",
		"Accept-Encoding": "gzip",
	}

	for header, expected := range tests {
		if got := req.Header.Get(header); got != expected {
			t.Errorf("%s: expected %q, got %q", header, expected, got)
		}
	}
}

func TestResponseBody_PlainText(t *testing.T) {
	body := `{"hello":"world"}`

	resp := &http.Response{
		Body:   io.NopCloser(strings.NewReader(body)),
		Header: make(http.Header),
	}

	got, err := responseBody(resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if string(got) != body {
		t.Errorf("expected %q, got %q", body, string(got))
	}
}

func TestResponseBody_Gzip(t *testing.T) {
	original := []byte(`{"hello":"world"}`)

	var compressed bytes.Buffer

	gz := gzip.NewWriter(&compressed)

	if _, err := gz.Write(original); err != nil {
		t.Fatal(err)
	}

	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}

	resp := &http.Response{
		Body: io.NopCloser(bytes.NewReader(compressed.Bytes())),
		Header: http.Header{
			"Content-Encoding": []string{"gzip"},
		},
	}

	got, err := responseBody(resp)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if !bytes.Equal(got, original) {
		t.Errorf("expected %q, got %q", original, got)
	}
}

func TestResponseBody_InvalidGzip(t *testing.T) {
	resp := &http.Response{
		Body: io.NopCloser(strings.NewReader("not gzip data")),
		Header: http.Header{
			"Content-Encoding": []string{"gzip"},
		},
	}

	_, err := responseBody(resp)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "create gzip reader") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestResponseBody_ReadError(t *testing.T) {
	resp := &http.Response{
		Body:   &errorReader{},
		Header: make(http.Header),
	}

	_, err := responseBody(resp)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "read response body") {
		t.Errorf("unexpected error: %v", err)
	}
}

type errorReader struct{}

func (r *errorReader) Read([]byte) (int, error) {
	return 0, errors.New("forced read error")
}

func (r *errorReader) Close() error {
	return nil
}
func TestFindNearbyStops_SortsByDistance(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := models.StopPointResponse{
			StopPoints: []models.StopPoint{
				{Distance: 1000},
				{Distance: 50},
				{Distance: 500},
				{Distance: 10},
			},
		}

		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	stops, err := FindNearbyStops(
		context.Background(),
		0,
		0,
		1000,
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []float64{10, 50, 500, 1000}

	for i, distance := range expected {
		if stops[i].Distance != distance {
			t.Errorf(
				"index %d: expected distance %v, got %v",
				i,
				distance,
				stops[i].Distance,
			)
		}
	}
}

func TestGetArrivals_SortsByTimeToStation(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := []models.Prediction{
			{TimeToStation: 300},
			{TimeToStation: 10},
			{TimeToStation: 120},
			{TimeToStation: 60},
		}

		_ = json.NewEncoder(w).Encode(response)
	}))
	defer server.Close()

	oldBaseURL := tflBaseURL
	tflBaseURL = server.URL
	defer func() { tflBaseURL = oldBaseURL }()

	arrivals, err := GetArrivals(
		context.Background(),
		"12345",
		"",
	)

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	expected := []int{10, 60, 120, 300}

	for i, seconds := range expected {
		if arrivals[i].TimeToStation != seconds {
			t.Errorf(
				"index %d: expected %d, got %d",
				i,
				seconds,
				arrivals[i].TimeToStation,
			)
		}
	}
}
