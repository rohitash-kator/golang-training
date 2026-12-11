package main

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"sync"
	"time"
	"unicode/utf8"
)

// A fixed pool bounds goroutine use regardless of the number of input rows.
const WORKER_COUNT = 4

// Eight slots absorb short producer/worker bursts while keeping queue memory fixed.
const CHANNEL_BUFFER_SIZE = 8

// A finite overall deadline prevents an input from keeping the processor alive indefinitely.
const PROCESSING_TIMEOUT = 5 * time.Second

type Summary struct {
	RecordsProcessed     int64 `json:"records_processed"`
	TotalDurationSeconds int64 `json:"total_duration_seconds"`
}

type cdrRecord struct {
	durationSeconds int64
}

type recordResult struct {
	durationSeconds int64
}

type recordProcessor func(context.Context, cdrRecord) int64

func processFile(parentCtx context.Context, path string) (Summary, error) {
	file, err := os.Open(path)
	if err != nil {
		return Summary{}, fmt.Errorf("open CDR file: %w", err)
	}

	summary, processErr := processReader(parentCtx, file, processDuration)
	closeErr := file.Close()
	if closeErr != nil {
		wrappedCloseErr := fmt.Errorf("close CDR file: %w", closeErr)
		if processErr != nil {
			return Summary{}, errors.Join(processErr, wrappedCloseErr)
		}
		return Summary{}, wrappedCloseErr
	}
	if processErr != nil {
		return Summary{}, processErr
	}
	return summary, nil
}

func processReader(parentCtx context.Context, input io.Reader, process recordProcessor) (Summary, error) {
	ctx, cancel := context.WithTimeout(parentCtx, PROCESSING_TIMEOUT)
	defer cancel()

	reader := csv.NewReader(input)
	header, err := reader.Read()
	if err != nil {
		return Summary{}, fmt.Errorf("read CDR header: %w", err)
	}
	if len(header) != 2 || header[0] != "call_id" || header[1] != "duration_seconds" {
		return Summary{}, fmt.Errorf("invalid CDR header: expected call_id,duration_seconds")
	}
	reader.FieldsPerRecord = 2

	// Both channels are bounded to absorb short bursts while keeping memory use fixed.
	jobs := make(chan cdrRecord, CHANNEL_BUFFER_SIZE)
	results := make(chan recordResult, CHANNEL_BUFFER_SIZE)
	producerErrors := make(chan error)
	producerDone := make(chan struct{})
	closerDone := make(chan struct{})

	var workers sync.WaitGroup
	workers.Add(WORKER_COUNT)
	for range WORKER_COUNT {
		go worker(ctx, jobs, results, process, &workers)
	}

	// The closer owns results: it waits until every worker has exited before closing it.
	go func(ctx context.Context) {
		defer close(closerDone)
		workers.Wait()
		close(results)
	}(ctx)

	go produce(ctx, cancel, reader, jobs, producerErrors, producerDone)
	summary, processErr := collect(ctx, cancel, results, producerErrors)

	waitForDone(ctx, producerDone)
	waitForDone(ctx, closerDone)
	if processErr != nil {
		return Summary{}, processErr
	}
	return summary, nil
}

func produce(
	ctx context.Context,
	cancel context.CancelFunc,
	reader *csv.Reader,
	jobs chan<- cdrRecord,
	producerErrors chan<- error,
	producerDone chan<- struct{},
) {
	defer close(producerDone)
	// The producer is the only sender and closer of jobs, so workers can drain it safely.
	defer close(jobs)

	recordNumber := int64(1)
	for {
		if ctx.Err() != nil {
			return
		}

		fields, err := reader.Read()
		if errors.Is(err, io.EOF) {
			return
		}
		recordNumber++
		if err != nil {
			reportProducerError(ctx, cancel, producerErrors, fmt.Errorf("read CDR record %d: %w", recordNumber, err))
			return
		}
		for _, field := range fields {
			if !utf8.ValidString(field) {
				reportProducerError(ctx, cancel, producerErrors, fmt.Errorf("CDR record %d is not valid UTF-8", recordNumber))
				return
			}
		}

		duration, err := strconv.ParseInt(fields[1], 10, 64)
		if err != nil {
			reportProducerError(
				ctx,
				cancel,
				producerErrors,
				fmt.Errorf("CDR record %d duration_seconds: %w", recordNumber, err),
			)
			return
		}

		select {
		case jobs <- cdrRecord{durationSeconds: duration}:
		case <-ctx.Done():
			return
		}
	}
}

func reportProducerError(
	ctx context.Context,
	cancel context.CancelFunc,
	producerErrors chan<- error,
	err error,
) {
	select {
	case producerErrors <- err:
	case <-ctx.Done():
	}
	cancel()
}

func worker(
	ctx context.Context,
	jobs <-chan cdrRecord,
	results chan<- recordResult,
	process recordProcessor,
	workers *sync.WaitGroup,
) {
	defer workers.Done()
	for {
		if ctx.Err() != nil {
			return
		}

		var record cdrRecord
		var ok bool
		select {
		case <-ctx.Done():
			return
		case record, ok = <-jobs:
			if !ok {
				return
			}
		}

		result := recordResult{durationSeconds: process(ctx, record)}
		select {
		case results <- result:
		case <-ctx.Done():
			return
		}
	}
}

func collect(
	ctx context.Context,
	cancel context.CancelFunc,
	results <-chan recordResult,
	producerErrors <-chan error,
) (Summary, error) {
	var summary Summary
	var processingErr error
	ctxDone := ctx.Done()

	for {
		select {
		case <-ctxDone:
			if processingErr == nil {
				processingErr = ctx.Err()
			}
			ctxDone = nil
		case producerErr := <-producerErrors:
			producerErrors = nil
			if producerErr != nil {
				if processingErr == nil ||
					errors.Is(processingErr, context.Canceled) ||
					errors.Is(processingErr, context.DeadlineExceeded) {
					processingErr = producerErr
				}
				cancel()
			}
		case result, ok := <-results:
			if !ok {
				if producerErrors != nil {
					select {
					case producerErr := <-producerErrors:
						if producerErr != nil && (processingErr == nil ||
							errors.Is(processingErr, context.Canceled) ||
							errors.Is(processingErr, context.DeadlineExceeded)) {
							processingErr = producerErr
						}
					default:
					}
				}
				if processingErr != nil {
					return Summary{}, processingErr
				}
				return summary, nil
			}
			if processingErr != nil {
				continue
			}
			if summary.RecordsProcessed == math.MaxInt64 {
				processingErr = fmt.Errorf("CDR record count overflows int64")
				cancel()
				continue
			}
			total, err := addDuration(summary.TotalDurationSeconds, result.durationSeconds)
			if err != nil {
				processingErr = err
				cancel()
				continue
			}
			summary.RecordsProcessed++
			summary.TotalDurationSeconds = total
		}
	}
}

func waitForDone(ctx context.Context, done <-chan struct{}) {
	ctxDone := ctx.Done()
	for {
		select {
		case <-done:
			return
		case <-ctxDone:
			ctxDone = nil
		}
	}
}

func processDuration(_ context.Context, record cdrRecord) int64 {
	return record.durationSeconds
}

func addDuration(total, duration int64) (int64, error) {
	if duration > 0 && total > math.MaxInt64-duration ||
		duration < 0 && total < math.MinInt64-duration {
		return 0, fmt.Errorf("total duration overflows int64 seconds")
	}
	return total + duration, nil
}
