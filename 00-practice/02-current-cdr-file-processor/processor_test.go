package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

const validCDR = "call_id,duration_seconds\ncdr-1,60\ncdr-2,125\ncdr-3,30\n"

func TestProcessReaderNormalCompletion(t *testing.T) {
	got, err := processReader(context.Background(), strings.NewReader(validCDR), processDuration)
	if err != nil {
		t.Fatalf("processReader() error = %v, want nil", err)
	}
	want := Summary{RecordsProcessed: 3, TotalDurationSeconds: 215}
	if got != want {
		t.Fatalf("processReader() = %+v, want %+v", got, want)
	}
}

func TestProcessReaderUsesFixedWorkerPool(t *testing.T) {
	input := "call_id,duration_seconds\n"
	for range WORKER_COUNT * 3 {
		input += "cdr,1\n"
	}

	started := make(chan struct{}, WORKER_COUNT)
	release := make(chan struct{})
	done := make(chan struct {
		summary Summary
		err     error
	}, 1)
	var processCalls atomic.Int32

	go func() {
		summary, err := processReader(context.Background(), strings.NewReader(input), func(ctx context.Context, record cdrRecord) int64 {
			if processCalls.Add(1) <= WORKER_COUNT {
				select {
				case started <- struct{}{}:
				case <-ctx.Done():
					return record.durationSeconds
				}
			}
			select {
			case <-release:
			case <-ctx.Done():
			}
			return record.durationSeconds
		})
		done <- struct {
			summary Summary
			err     error
		}{summary: summary, err: err}
	}()

	for range WORKER_COUNT {
		select {
		case <-started:
		case <-time.After(time.Second):
			close(release)
			t.Fatal("timed out waiting for all fixed workers to start")
		}
	}
	close(release)

	select {
	case result := <-done:
		if result.err != nil {
			t.Fatalf("processReader() error = %v, want nil", result.err)
		}
		if result.summary.RecordsProcessed != WORKER_COUNT*3 {
			t.Errorf("RecordsProcessed = %d, want %d", result.summary.RecordsProcessed, WORKER_COUNT*3)
		}
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for processor shutdown")
	}
}

func TestProcessReaderTimeout(t *testing.T) {
	parentCtx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	started := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		_, err := processReader(parentCtx, strings.NewReader(validCDR), func(ctx context.Context, record cdrRecord) int64 {
			select {
			case started <- struct{}{}:
			case <-ctx.Done():
				return record.durationSeconds
			}
			select {
			case <-ctx.Done():
				return record.durationSeconds
			}
		})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		t.Fatal("timed out waiting for worker to start")
	}
	select {
	case err := <-done:
		if !errors.Is(err, context.DeadlineExceeded) {
			t.Fatalf("processReader() error = %v, want context.DeadlineExceeded", err)
		}
	case <-time.After(time.Second):
		t.Fatal("processor did not stop after context deadline")
	}
}

func TestProcessReaderCancellation(t *testing.T) {
	parentCtx, cancel := context.WithCancel(context.Background())
	started := make(chan struct{}, 1)
	done := make(chan error, 1)
	go func() {
		_, err := processReader(parentCtx, strings.NewReader(validCDR), func(ctx context.Context, record cdrRecord) int64 {
			select {
			case started <- struct{}{}:
			case <-ctx.Done():
				return record.durationSeconds
			}
			select {
			case <-ctx.Done():
				return record.durationSeconds
			}
		})
		done <- err
	}()

	select {
	case <-started:
	case <-time.After(time.Second):
		cancel()
		t.Fatal("timed out waiting for worker to start")
	}
	cancel()

	select {
	case err := <-done:
		if !errors.Is(err, context.Canceled) {
			t.Fatalf("processReader() error = %v, want context.Canceled", err)
		}
	case <-time.After(time.Second):
		t.Fatal("processor did not stop after cancellation")
	}
}

func TestProcessReaderMalformedInput(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantErrPart string
	}{
		{
			name:        "missing header field",
			input:       "call_id\ncdr-1\n",
			wantErrPart: "invalid CDR header",
		},
		{
			name:        "wrong number of record fields",
			input:       "call_id,duration_seconds\ncdr-1\n",
			wantErrPart: "wrong number of fields",
		},
		{
			name:        "invalid duration",
			input:       "call_id,duration_seconds\ncdr-1,not-a-number\n",
			wantErrPart: "CDR record 2 duration_seconds",
		},
		{
			name:        "invalid UTF-8",
			input:       "call_id,duration_seconds\ncdr-1,\xff\n",
			wantErrPart: "not valid UTF-8",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			summary, err := processReader(context.Background(), strings.NewReader(test.input), processDuration)
			if err == nil || !strings.Contains(err.Error(), test.wantErrPart) {
				t.Fatalf("processReader() error = %v, want text %q", err, test.wantErrPart)
			}
			if summary != (Summary{}) {
				t.Errorf("processReader() summary = %+v, want zero summary on failure", summary)
			}
		})
	}
}

func TestProcessReaderTotalOverflow(t *testing.T) {
	input := fmt.Sprintf("call_id,duration_seconds\nlarge,%d\nsmall,1\n", math.MaxInt64)
	summary, err := processReader(context.Background(), strings.NewReader(input), processDuration)
	if err == nil || err.Error() != "total duration overflows int64 seconds" {
		t.Fatalf("processReader() error = %v, want total duration overflow", err)
	}
	if summary != (Summary{}) {
		t.Errorf("processReader() summary = %+v, want zero summary on failure", summary)
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantCode int
		wantOut  string
		wantErr  string
	}{
		{
			name:     "prints JSON summary",
			args:     []string{"--input", "testdata/cdr.csv"},
			wantCode: 0,
			wantOut:  "{\"records_processed\":3,\"total_duration_seconds\":215}\n",
		},
		{
			name:     "missing input",
			wantCode: 1,
			wantErr:  "error: --input is required\n",
		},
		{
			name:     "unknown flag",
			args:     []string{"--unknown"},
			wantCode: 1,
			wantErr:  "error: flag provided but not defined: -unknown\n",
		},
		{
			name:     "extra positional argument",
			args:     []string{"--input", "testdata/cdr.csv", "extra"},
			wantCode: 1,
			wantErr:  "error: unexpected positional arguments\n",
		},
		{
			name:     "input file missing",
			args:     []string{"--input", "testdata/missing.csv"},
			wantCode: 1,
			wantErr:  "error: open CDR file: open testdata/missing.csv: no such file or directory\n",
		},
		{
			name:     "output write failure",
			args:     []string{"--input", "testdata/cdr.csv"},
			wantCode: 1,
			wantErr:  "error: Write summary: output failure\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout strings.Builder
			var stderr strings.Builder
			var output io.Writer = &stdout
			if test.name == "output write failure" {
				output = failingWriter{}
			}

			code := run(context.Background(), test.args, output, &stderr)
			if code != test.wantCode {
				t.Errorf("run() code = %d, want %d", code, test.wantCode)
			}
			if got := stdout.String(); got != test.wantOut {
				t.Errorf("stdout = %q, want %q", got, test.wantOut)
			}
			if got := stderr.String(); got != test.wantErr {
				t.Errorf("stderr = %q, want %q", got, test.wantErr)
			}
		})
	}
}

func TestRunReportsStderrWriteFailureWithFailureCode(t *testing.T) {
	code := run(context.Background(), []string{"--input", "testdata/missing.csv"}, io.Discard, failingWriter{})
	if code != 2 {
		t.Fatalf("run() code = %d, want 2 when stderr cannot be written", code)
	}
}

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, fmt.Errorf("output failure")
}
