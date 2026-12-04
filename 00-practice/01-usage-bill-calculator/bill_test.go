package main

import (
	"bytes"
	"fmt"
	"io"
	"math"
	"testing"
)

func TestCalculateBill(t *testing.T) {
	tests := []struct {
		name    string
		usage   Usage
		want    Bill
		wantErr string
	}{
		{
			name:  "basic at included allowances",
			usage: Usage{Plan: "basic", DataMB: 1000, VoiceMinutes: 300},
			want:  Bill{Plan: "basic", SubtotalCents: 1000, TaxCents: 100, TotalCents: 1100},
		},
		{
			name:  "basic over both allowances",
			usage: Usage{Plan: "basic", DataMB: 1001, VoiceMinutes: 301},
			want:  Bill{Plan: "basic", SubtotalCents: 1003, TaxCents: 100, TotalCents: 1103},
		},
		{
			name:  "plus at included allowances",
			usage: Usage{Plan: "plus", DataMB: 5000, VoiceMinutes: 1000},
			want:  Bill{Plan: "plus", SubtotalCents: 2000, TaxCents: 200, TotalCents: 2200},
		},
		{
			name:  "tax below half cent rounds down",
			usage: Usage{Plan: "basic", DataMB: 1004, VoiceMinutes: 300},
			want:  Bill{Plan: "basic", SubtotalCents: 1004, TaxCents: 100, TotalCents: 1104},
		},
		{
			name:  "tax at half cent rounds up",
			usage: Usage{Plan: "basic", DataMB: 1005, VoiceMinutes: 300},
			want:  Bill{Plan: "basic", SubtotalCents: 1005, TaxCents: 101, TotalCents: 1106},
		},
		{
			name:    "negative data usage",
			usage:   Usage{Plan: "basic", DataMB: -1},
			wantErr: "data usage must be non-negative",
		},
		{
			name:    "negative voice usage",
			usage:   Usage{Plan: "basic", VoiceMinutes: -1},
			wantErr: "voice usage must be non-negative",
		},
		{
			name:    "unknown plan",
			usage:   Usage{Plan: "unknown"},
			wantErr: `unknown plan "unknown"`,
		},
		{
			name:    "overage multiplication overflows",
			usage:   Usage{Plan: "basic", VoiceMinutes: math.MaxInt64/2 + 1000},
			wantErr: "overage amount overflows int64 cents",
		},
		{
			name:    "subtotal addition overflows",
			usage:   Usage{Plan: "basic", DataMB: math.MaxInt64, VoiceMinutes: 301},
			wantErr: "bill amount overflows int64 cents",
		},
		{
			name:    "total addition overflows",
			usage:   Usage{Plan: "basic", VoiceMinutes: (math.MaxInt64 - 1000) / 2},
			wantErr: "bill amount overflows int64 cents",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, err := calculateBill(test.usage)
			if test.wantErr != "" {
				if err == nil || err.Error() != test.wantErr {
					t.Fatalf("calculateBill() error = %v, want %q", err, test.wantErr)
				}
				return
			}
			if err != nil {
				t.Fatalf("calculateBill() error = %v, want nil", err)
			}
			if got != test.want {
				t.Errorf("calculateBill() = %+v, want %+v", got, test.want)
			}
		})
	}
}

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		failStdout bool
		wantCode   int
		wantOut    string
		wantErr    string
	}{
		{
			name:     "prints JSON bill",
			args:     []string{"--plan", "basic", "--data-mb", "1001", "--voice-minutes", "301"},
			wantCode: 0,
			wantOut:  "{\"plan\":\"basic\",\"subtotal_cents\":1003,\"tax_cents\":100,\"total_cents\":1103}\n",
		},
		{
			name:     "missing plan",
			args:     []string{"--data-mb", "0", "--voice-minutes", "0"},
			wantCode: 2,
			wantErr:  "error: --plan is required\n",
		},
		{
			name:     "missing data",
			args:     []string{"--plan", "basic", "--voice-minutes", "0"},
			wantCode: 2,
			wantErr:  "error: --data-mb is required\n",
		},
		{
			name:     "missing voice",
			args:     []string{"--plan", "basic", "--data-mb", "0"},
			wantCode: 2,
			wantErr:  "error: --voice-minutes is required\n",
		},
		{
			name:     "invalid data integer",
			args:     []string{"--plan", "basic", "--data-mb", "bad", "--voice-minutes", "0"},
			wantCode: 2,
			wantErr:  "error: --data-mb must be an integer: strconv.ParseInt: parsing \"bad\": invalid syntax\n",
		},
		{
			name:     "invalid voice integer",
			args:     []string{"--plan", "basic", "--data-mb", "0", "--voice-minutes", "bad"},
			wantCode: 2,
			wantErr:  "error: --voice-minutes must be an integer: strconv.ParseInt: parsing \"bad\": invalid syntax\n",
		},
		{
			name:     "unknown flag",
			args:     []string{"--unknown"},
			wantCode: 2,
			wantErr:  "error: flag provided but not defined: -unknown\n",
		},
		{
			name:     "extra positional argument",
			args:     []string{"--plan", "basic", "--data-mb", "0", "--voice-minutes", "0", "extra"},
			wantCode: 2,
			wantErr:  "error: unexpected positional arguments\n",
		},
		{
			name:     "invalid plan",
			args:     []string{"--plan", "bad", "--data-mb", "0", "--voice-minutes", "0"},
			wantCode: 2,
			wantErr:  "error: unknown plan \"bad\"\n",
		},
		{
			name:       "bill output write failure",
			args:       []string{"--plan", "basic", "--data-mb", "0", "--voice-minutes", "0"},
			failStdout: true,
			wantCode:   2,
			wantErr:    "error: write bill: output failure\n",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			var stdout bytes.Buffer
			var stderr bytes.Buffer
			var output io.Writer = &stdout
			if test.failStdout {
				output = failingWriter{}
			}

			code := run(test.args, output, &stderr)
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

type failingWriter struct{}

func (failingWriter) Write([]byte) (int, error) {
	return 0, fmt.Errorf("output failure")
}

func TestRunReportsStderrWriteFailureWithFailureCode(t *testing.T) {
	code := run([]string{"--plan", "bad", "--data-mb", "0", "--voice-minutes", "0"}, io.Discard, failingWriter{})
	if code != 1 {
		t.Fatalf("run() code = %d, want 1 when stderr cannot be written", code)
	}
}
