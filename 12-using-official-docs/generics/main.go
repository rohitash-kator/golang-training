package main

import "fmt"

// Creating type constraint using interfaces
type Number interface {
	int64 | float64
}

func main() {
	ints := map[string]int64{
		"first":  34,
		"second": 12,
	}

	floats := map[string]float64{
		"first":  35.98,
		"second": 26.99,
	}

	fmt.Printf("Non-Generic Sums:%v and %v\n", SumInts(ints), SumFloats(floats))

	// With type arguments
	fmt.Printf("Generic Sums: %v and %v\n",
		SumIntsOrFloat[string, int64](ints),
		SumIntsOrFloat[string, float64](floats),
	)

	// Omitted type arguments
	fmt.Printf("Generic Sums (type parameters inferred using function arguments): %v and %v\n",
		SumIntsOrFloat(ints),
		SumIntsOrFloat(floats),
	)

	// With type type constraint declared using interfaces
	fmt.Printf("Generic Sums with constraints declared using interface: %v and %v\n",
		SumNumbers(ints),
		SumNumbers(floats),
	)
}

func SumInts(m map[string]int64) int64 {
	var sum int64

	for _, value := range m {
		sum += value
	}

	return sum
}

func SumFloats(m map[string]float64) float64 {
	var sum float64

	for _, value := range m {
		sum += value
	}

	return sum
}

func SumIntsOrFloat[K comparable, V int64 | float64](m map[K]V) V {
	var sum V

	for _, value := range m {
		sum += value
	}

	return sum
}

func SumNumbers[K comparable, V Number | float64](m map[K]V) V {
	var sum V

	for _, value := range m {
		sum += value
	}

	return sum
}
