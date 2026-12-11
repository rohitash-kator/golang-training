package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
)

func main() {
	os.Exit(run(context.Background(), os.Args[1:], os.Stdout, os.Stderr))
}

func run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("cdr-processor", flag.ContinueOnError)
	flags.SetOutput(io.Discard)
	input := flags.String("input", "", "path to the CDR CSV file.")
	err := flags.Parse(args)

	if err != nil {
		return reportError(stderr, err)
	}
	if flags.NArg() > 0 {
		return reportError(stderr, fmt.Errorf("unexpected positional arguments"))
	}
	if *input == "" {
		return reportError(stderr, fmt.Errorf("--input is required"))
	}

	summary, err := processFile(ctx, *input)
	if err != nil {
		return reportError(stderr, err)
	}

	err = json.NewEncoder(stdout).Encode(summary)
	if err != nil {
		return reportError(stderr, fmt.Errorf("Write summary: %w", err))
	}

	return 0
}

func reportError(stderr io.Writer, err error) int {
	_, writerErr := fmt.Fprintf(stderr, "error: %v\n", err)
	if writerErr != nil {
		return 2
	}

	return 1
}
