package main

import (
	"context"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"sync"
	"syscall"
	"time"
)

var tflAPIKey string = ""

func run(ctx context.Context, args []string, getenv func(string) string, stdout io.Writer) error {
	ctx, cancel := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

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
			port = "8080" // default fallback
		}
	}

	tflAPIKey = getenv("TFL_API_KEY")

	log := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo})

	serverConfig := config{Host: "", Port: port}
	server := newServer(log)

	httpServer := &http.Server{
		Addr:    net.JoinHostPort(serverConfig.Host, serverConfig.Port),
		Handler: server,
	}

	go func() {
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			fmt.Fprintf(stdout, "error listening: %s\n", err)
		}
	}()

	var wg sync.WaitGroup
	wg.Go(func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		httpServer.Shutdown(shutdownCtx)
	})

	wg.Wait()
	return nil
}
