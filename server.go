package main

import (
	"log/slog"
	"net/http"
	"time"
)

func newServer(logger *slog.JSONHandler) http.Handler {
	mux := http.NewServeMux()
	addRoutes(mux)
	var handler http.Handler = mux
	handler = loggingMiddleware(logger, handler)
	return handler
}

func addRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /FindNearbyStops", ArrivalsHandler)
}

func loggingMiddleware(logger *slog.JSONHandler, next http.Handler) http.Handler {
	log := slog.New(logger)
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		next.ServeHTTP(w, r)
		duration := time.Since(start)

		log.Info("HTTP req. completed", slog.String("method", r.Method),
			slog.String("path", r.URL.Path),
			slog.Int("status", http.StatusOK),
			slog.Duration("duration", duration),
			slog.String("remote_addr", r.RemoteAddr),
		)
	})
}
