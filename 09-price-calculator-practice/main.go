package main

import "fmt"

func main() {
	prices := []float64{10, 20, 30}
	taxRates := []float64{0, 7, 10, 15}

	result := make(map[float64][]float64)

	for _, taxRate := range taxRates {
		taxIncludedPrices := make([]float64, len(prices))

		for priceIdx, price := range prices {
			taxIncludedPrices[priceIdx] = price * (1 + taxRate/100)
		}

		result[taxRate] = taxIncludedPrices
	}

	fmt.Println(result)
}
