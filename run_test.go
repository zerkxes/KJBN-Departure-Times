package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"
)

func TestRunWithContext_InvalidFlag(t *testing.T) {
	var stdout bytes.Buffer

	getenv := func(string) string {
		return ""
	}

	err := runWithContext(
		context.Background(),
		[]string{"myapp", "-unknown"},
		getenv,
		&stdout,
	)

	if err == nil {
		t.Fatal("expected error, got nil")
	}

	if !strings.Contains(err.Error(), "unknown") {
		t.Fatalf("expected unknown flag error, got %v", err)
	}
}

func TestRunWithContext_UsesDefaultPort(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp"},
			func(string) string {
				return ""
			},
			&stdout,
		)
	}()

	// Give the server time to start.
	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}

	output := stdout.String()

	if !strings.Contains(output, `"HTTP server starting"`) {
		t.Errorf("expected server-start log, got:\n%s", output)
	}

	if !strings.Contains(output, `"addr":":8080"`) {
		t.Errorf("expected default port 8080, got:\n%s", output)
	}
}

func TestRunWithContext_UsesPortFlag(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp", "-port", "18080"},
			func(string) string {
				return ""
			},
			&stdout,
		)
	}()

	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}

	if !strings.Contains(stdout.String(), `"addr":":18080"`) {
		t.Errorf("expected port 18080, got:\n%s", stdout.String())
	}
}

func TestRunWithContext_UsesEnvironmentPort(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp"},
			func(key string) string {
				if key == "PORT" {
					return "19090"
				}
				return ""
			},
			&stdout,
		)
	}()

	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}

	if !strings.Contains(stdout.String(), `"addr":":19090"`) {
		t.Errorf("expected port 19090, got:\n%s", stdout.String())
	}
}

func TestRunWithContext_PortFlagOverridesEnvironment(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)
	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp", "-port", "18080"},
			func(key string) string {
				if key == "PORT" {
					return "19090"
				}
				return ""
			},
			&stdout,
		)
	}()

	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}

	output := stdout.String()

	if !strings.Contains(output, `"addr":":18080"`) {
		t.Errorf("expected flag port 18080, got:\n%s", output)
	}

	if strings.Contains(output, `"addr":":19090"`) {
		t.Errorf("environment port incorrectly overrode flag")
	}
}

func TestRunWithContext_ReadsTFLAPIKey(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan error, 1)

	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp", "-port", "18081"},
			func(key string) string {
				if key == "TFL_API_KEY" {
					return "test-api-key"
				}
				return ""
			},
			&stdout,
		)
	}()

	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("runWithContext() did not shut down")
	}

	if tflAPIKey != "test-api-key" {
		t.Errorf("tflAPIKey = %q, want %q",
			tflAPIKey, "test-api-key")
	}
}

func TestRunWithContext_GracefulShutdown(t *testing.T) {
	var stdout bytes.Buffer

	ctx, cancel := context.WithCancel(context.Background())

	done := make(chan error, 1)

	go func() {
		done <- runWithContext(
			ctx,
			[]string{"myapp", "-port", "18082"},
			func(string) string {
				return ""
			},
			&stdout,
		)
	}()

	time.Sleep(50 * time.Millisecond)

	cancel()

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("runWithContext() error = %v", err)
		}

	case <-time.After(2 * time.Second):
		t.Fatal("server did not shut down gracefully")
	}

	output := stdout.String()

	if !strings.Contains(output, "shutdown signal received") {
		t.Errorf("expected shutdown log, got:\n%s", output)
	}

	if !strings.Contains(output, "HTTP server stopped") {
		t.Errorf("expected stopped log, got:\n%s", output)
	}
}
