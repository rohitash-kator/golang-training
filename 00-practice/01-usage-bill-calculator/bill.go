package main

import (
	"fmt"
	"math"
)

type Usage struct {
	Plan         string
	DataMB       int64
	VoiceMinutes int64
}

type Bill struct {
	Plan          string `json:"plan"`
	SubtotalCents int64  `json:"subtotal_cents"`
	TaxCents      int64  `json:"tax_cents"`
	TotalCents    int64  `json:"total_cents"`
}

func calculateBill(usage Usage) (Bill, error) {
	if usage.DataMB < 0 {
		return Bill{}, fmt.Errorf("data usage must be non-negative")
	}

	if usage.VoiceMinutes < 0 {
		return Bill{}, fmt.Errorf("voice usage must be non-negative")

	}

	var baseCents, includedDataMB, includedVoiceMinutes, dataRateCents, voiceRateCents int64
	switch usage.Plan {
	case "basic":
		baseCents = 1000
		includedDataMB = 1000
		includedVoiceMinutes = 300
		dataRateCents = 1
		voiceRateCents = 2
	case "plus":
		baseCents = 2000
		includedDataMB = 5000
		includedVoiceMinutes = 1000
		dataRateCents = 1
		voiceRateCents = 1
	default:
		return Bill{}, fmt.Errorf("unknown plan %q", usage.Plan)
	}

	dataOverageMB := usage.DataMB - includedDataMB
	if dataOverageMB < 0 {
		dataOverageMB = 0
	}

	voiceOverageMinutes := usage.VoiceMinutes - includedVoiceMinutes
	if voiceOverageMinutes < 0 {
		voiceOverageMinutes = 0
	}

	dataCost, err := multiplyCents(dataOverageMB, dataRateCents)
	if err != nil {
		return Bill{}, err
	}

	voiceCost, err := multiplyCents(voiceOverageMinutes, voiceRateCents)
	if err != nil {
		return Bill{}, err
	}

	subtotalCents, err := addCents(baseCents, dataCost)
	if err != nil {
		return Bill{}, err
	}

	subtotalCents, err = addCents(subtotalCents, voiceCost)
	if err != nil {
		return Bill{}, err
	}

	taxCents := subtotalCents / 10
	if subtotalCents%10 >= 5 {
		taxCents += 1
	}

	totalCents, err := addCents(subtotalCents, taxCents)
	if err != nil {
		return Bill{}, err
	}

	return Bill{
		Plan:          usage.Plan,
		SubtotalCents: subtotalCents,
		TaxCents:      taxCents,
		TotalCents:    totalCents,
	}, nil
}

func multiplyCents(units int64, rateCents int64) (int64, error) {
	if rateCents != 0 && units > math.MaxInt64/rateCents {
		return 0, fmt.Errorf("overage amount overflows int64 cents")
	}

	return units * rateCents, nil
}

func addCents(left int64, right int64) (int64, error) {
	if right > math.MaxInt64-left {
		return 0, fmt.Errorf("bill amount overflows int64 cents")
	}

	return left + right, nil
}
