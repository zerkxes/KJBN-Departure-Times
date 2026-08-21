package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var tflAPIKey string = ""

func runWithContext(
	ctx context.Context,
	args []string,
	getenv func(string) string,
	stdout io.Writer,
) error {
	fs := flag.NewFlagSet("myapp", flag.ContinueOnError)
	fs.SetOutput(stdout)

	var port string
	fs.StringVar(&port, "port", "", "port to listen on")

	if err := fs.Parse(args[1:]); err != nil {
		return err
	}

	if port == "" {
		port = getenv("PORT")
		if port == "" {
			port = "8080"
		}
	}

	tflAPIKey = getenv("TFL_API_KEY")

	log := slog.New(
		slog.NewJSONHandler(stdout, &slog.HandlerOptions{
			Level: slog.LevelInfo,
		}),
	)

	serverConfig := config{Host: "", Port: port}
	server := newServer(log)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort(serverConfig.Host, serverConfig.Port),
		Handler: server,
	}

	go func() {
		log.InfoContext(ctx, "HTTP server starting",
			slog.String("addr", httpServer.Addr))

		if err := httpServer.ListenAndServe(); err != nil &&
			err != http.ErrServerClosed {
			fmt.Fprintf(stdout, "error listening: %s\n", err)
		}
	}()

	var wg sync.WaitGroup
	wg.Go(func() {
		<-ctx.Done()

		log.InfoContext(ctx, "shutdown signal received",
			slog.String("reason", ctx.Err().Error()))

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			10*time.Second,
		)
		defer cancel()

		if err := httpServer.Shutdown(shutdownCtx); err != nil {
			log.ErrorContext(shutdownCtx, "HTTP server shutdown failed",
				slog.Any("error", err))
			return
		}

		log.InfoContext(shutdownCtx, "HTTP server stopped",
			slog.String("reason", ctx.Err().Error()))
	})

	wg.Wait()
	return nil
}

func run(
	ctx context.Context,
	args []string,
	getenv func(string) string,
	stdout io.Writer,
) error {
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	return runWithContext(ctx, args, getenv, stdout)
}
