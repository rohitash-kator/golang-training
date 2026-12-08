package prices

import (
	"fmt"

	"example.com/price-calculator/conversion"
	"example.com/price-calculator/io_manager"
)

type TaxIncludedPriceJob struct {
	IOManager         io_manager.IOManager `json:"-"`
	TaxRate           float64              `json:"tax_rate"`
	InputPrices       []float64            `json:"input_prices"`
	TaxIncludedPrices map[string]string    `json:"tax_included_prices"`
}

func (job *TaxIncludedPriceJob) LoadPrices() error {
	lines, err := job.IOManager.ReadLines()

	if err != nil {
		return err
	}

	prices, err := conversion.StringsToFloats(lines)

	if err != nil {
		return err
	}

	job.InputPrices = prices

	return nil
}

func (job *TaxIncludedPriceJob) Process(done chan bool, errorChannel chan error) {
	err := job.LoadPrices()

	// errorChannel <- errors.New("An error!")

	if err != nil {
		// return err
		errorChannel <- err
		return
	}

	result := make(map[string]string)

	for _, price := range job.InputPrices {
		result[fmt.Sprintf("%.2f", price)] = fmt.Sprintf("%0.2f", price*(1+job.TaxRate/100))
	}

	job.TaxIncludedPrices = result

	job.IOManager.WriteResult(job)

	done <- true
}

func NewTaxIncludedPriceJob(fm io_manager.IOManager, taxRate float64) (*TaxIncludedPriceJob, error) {

	if taxRate < 0 {
		return nil, fmt.Errorf("Tax rate must be a positive number.")
	}

	return &TaxIncludedPriceJob{
		IOManager: fm,
		TaxRate:   taxRate,
	}, nil
}
