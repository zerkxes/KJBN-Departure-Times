package main

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestStatusResponseWriter_WriteHeader(t *testing.T) {
	rec := httptest.NewRecorder()

	rw := &statusResponseWriter{
		ResponseWriter: rec,
	}

	rw.WriteHeader(http.StatusCreated)

	if rw.status != http.StatusCreated {
		t.Errorf("status = %d, want %d",
			rw.status, http.StatusCreated)
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("response code = %d, want %d",
			rec.Code, http.StatusCreated)
	}
}

func TestStatusResponseWriter_Write(t *testing.T) {
	rec := httptest.NewRecorder()

	rw := &statusResponseWriter{
		ResponseWriter: rec,
	}

	body := []byte("hello")

	n, err := rw.Write(body)
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if n != len(body) {
		t.Errorf("Write() wrote %d bytes, want %d", n, len(body))
	}

	if rw.status != http.StatusOK {
		t.Errorf("status = %d, want %d",
			rw.status, http.StatusOK)
	}

	if rec.Code != http.StatusOK {
		t.Errorf("response code = %d, want %d",
			rec.Code, http.StatusOK)
	}

	if rec.Body.String() != "hello" {
		t.Errorf("body = %q, want %q",
			rec.Body.String(), "hello")
	}
}

func TestStatusResponseWriter_WriteHeaderThenWrite(t *testing.T) {
	rec := httptest.NewRecorder()

	rw := &statusResponseWriter{
		ResponseWriter: rec,
	}

	rw.WriteHeader(http.StatusNotFound)

	_, err := rw.Write([]byte("not found"))
	if err != nil {
		t.Fatalf("Write() error = %v", err)
	}

	if rw.status != http.StatusNotFound {
		t.Errorf("status = %d, want %d",
			rw.status, http.StatusNotFound)
	}

	if rec.Code != http.StatusNotFound {
		t.Errorf("response code = %d, want %d",
			rec.Code, http.StatusNotFound)
	}
}

func TestStatusResponseWriter_StatusRemainsZeroUntilWrite(t *testing.T) {
	rec := httptest.NewRecorder()

	rw := &statusResponseWriter{
		ResponseWriter: rec,
	}

	if rw.status != 0 {
		t.Errorf("initial status = %d, want 0", rw.status)
	}
}

func TestEnableCORS(t *testing.T) {
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
		w.WriteHeader(http.StatusCreated)
	})

	handler := enableCORS(next)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if !nextCalled {
		t.Fatal("expected next handler to be called")
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf(
			"Access-Control-Allow-Origin = %q, want %q",
			got,
			"*",
		)
	}

	if got := rec.Header().Get("Access-Control-Allow-Methods"); got != "GET, POST, PUT, DELETE, OPTIONS" {
		t.Errorf(
			"Access-Control-Allow-Methods = %q, want %q",
			got,
			"GET, POST, PUT, DELETE, OPTIONS",
		)
	}

	if got := rec.Header().Get("Access-Control-Allow-Headers"); got != "Content-Type, Authorization" {
		t.Errorf(
			"Access-Control-Allow-Headers = %q, want %q",
			got,
			"Content-Type, Authorization",
		)
	}

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d",
			rec.Code, http.StatusCreated)
	}
}

func TestEnableCORS_OPTIONS(t *testing.T) {
	nextCalled := false

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		nextCalled = true
	})

	handler := enableCORS(next)

	req := httptest.NewRequest(
		http.MethodOptions,
		"/test",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if nextCalled {
		t.Error("next handler should not be called for OPTIONS")
	}

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d",
			rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf(
			"Access-Control-Allow-Origin = %q, want %q",
			got,
			"*",
		)
	}
}

func TestLoggingMiddleware_LogsRequest(t *testing.T) {
	var logs bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&logs, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusCreated)
	})

	handler := loggingMiddleware(logger, next)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("status = %d, want %d",
			rec.Code, http.StatusCreated)
	}

	output := logs.String()

	if !strings.Contains(output, "HTTP req. completed") {
		t.Errorf("expected completion log, got %q", output)
	}

	if !strings.Contains(output, `"method":"GET"`) {
		t.Errorf("expected method in log, got %q", output)
	}

	if !strings.Contains(output, `"path":"/test"`) {
		t.Errorf("expected path in log, got %q", output)
	}

	if !strings.Contains(output, `"status":201`) {
		t.Errorf("expected status 201 in log, got %q", output)
	}
}

func TestLoggingMiddleware_DefaultsTo200(t *testing.T) {
	var logs bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(&logs, &slog.HandlerOptions{}),
	)

	next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Handler doesn't explicitly call WriteHeader.
	})

	handler := loggingMiddleware(logger, next)

	req := httptest.NewRequest(
		http.MethodGet,
		"/test",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	output := logs.String()

	if !strings.Contains(output, `"status":200`) {
		t.Errorf("expected status 200 in log, got %q", output)
	}
}

func TestAddRoutes_FindNearbyStops(t *testing.T) {
	mux := http.NewServeMux()

	logger := slog.New(
		slog.NewTextHandler(
			&bytes.Buffer{},
			nil,
		),
	)

	addRoutes(mux, logger)

	req := httptest.NewRequest(
		http.MethodGet,
		"/FindNearbyStops",
		nil,
	)

	rec := httptest.NewRecorder()

	mux.ServeHTTP(rec, req)

	// The route should exist. The exact response depends on
	// ArrivalsHandler and its dependencies.
	if rec.Code == http.StatusNotFound {
		t.Error("GET /FindNearbyStops returned 404; route was not registered")
	}
}

func TestNewServer_CORS(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(
			&bytes.Buffer{},
			nil,
		),
	)

	handler := newServer(logger)

	req := httptest.NewRequest(
		http.MethodOptions,
		"/FindNearbyStops",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d",
			rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf(
			"Access-Control-Allow-Origin = %q, want %q",
			got,
			"*",
		)
	}
}

func TestNewServer_UnknownRoute(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(
			&bytes.Buffer{},
			nil,
		),
	)

	handler := newServer(logger)

	req := httptest.NewRequest(
		http.MethodGet,
		"/does-not-exist",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusNotFound,
		)
	}
}

func TestNewServer_UnsupportedMethod(t *testing.T) {
	logger := slog.New(
		slog.NewTextHandler(
			&bytes.Buffer{},
			nil,
		),
	)

	handler := newServer(logger)

	req := httptest.NewRequest(
		http.MethodPost,
		"/FindNearbyStops",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	// Go's ServeMux method-specific routing returns 405.
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf(
			"status = %d, want %d",
			rec.Code,
			http.StatusMethodNotAllowed,
		)
	}
}

func TestNewServer_CORSAndLogging(t *testing.T) {
	var logs bytes.Buffer

	logger := slog.New(
		slog.NewJSONHandler(
			&logs,
			&slog.HandlerOptions{
				Level: slog.LevelInfo,
			},
		),
	)

	handler := newServer(logger)

	req := httptest.NewRequest(
		http.MethodOptions,
		"/FindNearbyStops",
		nil,
	)

	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want %d",
			rec.Code, http.StatusOK)
	}

	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf(
			"Access-Control-Allow-Origin = %q, want %q",
			got,
			"*",
		)
	}

	output := logs.String()

	if !strings.Contains(output, "HTTP req. completed") {
		t.Errorf("expected request completion log, got %q", output)
	}

	if !strings.Contains(output, `"method":"OPTIONS"`) {
		t.Errorf("expected OPTIONS method in log, got %q", output)
	}

	if !strings.Contains(output, `"status":200`) {
		t.Errorf("expected status 200 in log, got %q", output)
	}
}
