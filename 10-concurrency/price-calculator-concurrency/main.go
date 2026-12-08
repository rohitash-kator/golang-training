package main

import (
	"fmt"

	"example.com/price-calculator/files_manager"
	"example.com/price-calculator/prices"
)

func main() {
	taxRates := []float64{0, 7, 10, 15}
	doneChannels := make([]chan bool, len(taxRates))

	for index, taxRate := range taxRates {
		doneChannels[index] = make(chan bool)
		fm := files_manager.New("prices.txt", fmt.Sprintf("result_%.0f.json", taxRate))
		priceJob, err := prices.NewTaxIncludedPriceJob(fm, taxRate)

		// cm := cmd_manager.New()
		// priceJob, err := prices.NewTaxIncludedPriceJob(cm, taxRate)

		if err != nil {
			fmt.Println(err)
			return
		}

		go priceJob.Process(doneChannels[index])
		// if err != nil {
		// 	fmt.Println("Could not process the job")
		// 	fmt.Println(err)
		// 	return
		// }
	}

	for _, done := range doneChannels {
		<-done
	}

}
