package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strconv"
)

func main() {
	os.Exit(run(os.Args[1:], os.Stdout, os.Stderr))
}

func run(args []string, stdout io.Writer, stderr io.Writer) int {
	flags := flag.NewFlagSet("bill", flag.ContinueOnError)
	flags.SetOutput(io.Discard)

	plan := flags.String("plan", "", "usage plan")
	dataValue := flags.String("data-mb", "", "data usage in whole MB")
	voiceValue := flags.String("voice-minutes", "", "voice usage in whole minutes")

	err := flags.Parse(args)
	if err != nil {
		return reportCLIError(stderr, err)
	}

	if flags.NArg() > 0 {
		return reportCLIError(stderr, fmt.Errorf("unexpected positional arguments"))
	}

	if *plan == "" {
		return reportCLIError(stderr, fmt.Errorf("--plan is required"))
	}

	if *dataValue == "" {
		return reportCLIError(stderr, fmt.Errorf("--data-mb is required"))
	}

	if *voiceValue == "" {
		return reportCLIError(stderr, fmt.Errorf("--voice-minutes is required"))
	}

	dataMB, err := strconv.ParseInt(*dataValue, 10, 64)
	if err != nil {
		return reportCLIError(stderr, fmt.Errorf("--data-mb must be an integer: %v", err))
	}

	voiceMinutes, err := strconv.ParseInt(*voiceValue, 10, 64)
	if err != nil {
		return reportCLIError(stderr, fmt.Errorf("--voice-minutes must be an integer: %v", err))
	}

	bill, err := calculateBill(Usage{
		Plan:         *plan,
		DataMB:       dataMB,
		VoiceMinutes: voiceMinutes,
	})

	if err != nil {
		return reportCLIError(stderr, err)
	}

	err = json.NewEncoder(stdout).Encode(bill)
	if err != nil {
		return reportCLIError(stderr, fmt.Errorf("write bill: %v", err))
	}

	return 0
}

func reportCLIError(stderr io.Writer, err error) int {
	_, writeErr := fmt.Fprintf(stderr, "error: %v\n", err)

	if writeErr != nil {
		return 1
	}

	return 2
}
