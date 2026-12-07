package main

import (
	"fmt"

	"example.com/price-calculator/files_manager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRates := []float64{0, 7, 10, 15}

	for _, taxRate := range taxRates {
		fm := files_manager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate))
		priceJob, err := prices.NewTaxIncludedPriceJob(fm, taxRate)

		// cm := cmd_manager.New()
		// priceJob, err := prices.NewTaxIncludedPriceJob(cm, taxRate)

		if err != nil {
			fmt.Println(err)
			return
		}

		err = priceJob.Process()
		if err != nil {
			fmt.Println("Could not process the job")
			fmt.Println(err)
			return
		}
	}

}
