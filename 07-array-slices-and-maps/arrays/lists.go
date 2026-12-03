package main

import "fmt"

type Product struct {
	title string
	id    string
	price float64
}

func main() {
	var productNames [4]string = [4]string{"A Book"}
	// productNames[1] = "Second Value"
	productNames[2] = "A Carpet"

	prices := [5]float64{1.4, 5.4, 3.6, 6.7, 3.4}
	productList := []Product{
		{title: "FaceWash",
			id:    "fw_123134",
			price: 399,
		},
	}

	// n := len(productNames)

	fmt.Println(prices)
	fmt.Println(prices[2])
	fmt.Println(productNames)
	fmt.Println(productList)

	featurePrices := prices[1:3]          // Slice -> extracts elements from the start index up to the last index, excluding the the last index element (Highest index could be the length of the array)
	newFeaturePrices := prices[:5]        // Slice from the begin up to the provided index
	anotherNewFeaturePrices := prices[2:] // Slice from the provided index up to the last index

	highlightedPrices := featurePrices[:1] // Slice from a slice

	fmt.Println(featurePrices)
	fmt.Println(newFeaturePrices)
	fmt.Println(anotherNewFeaturePrices)
	fmt.Println(highlightedPrices)

}
