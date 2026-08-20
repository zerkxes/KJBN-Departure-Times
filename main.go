package main

import (
	"context"
	"errors"
	"fmt"
	"os"
)

const tflBaseURL = "https://api.tfl.gov.uk"

type config struct {
	Host string
	Port string
}

func main() {
	ctx := context.Background()
	if err := run(ctx, os.Args, os.Getenv, os.Stdout); err != nil {
		if errors.Is(err, context.Canceled) {
			os.Exit(0) // Peaceful exit on Ctrl+C
		}

		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1) // Failure exit
	}
}
